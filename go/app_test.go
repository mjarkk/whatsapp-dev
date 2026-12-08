package src

import (
	"bytes"
	"embed"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/mjarkk/whatsapp-dev/go/db"
	"github.com/mjarkk/whatsapp-dev/go/lib/delivery"
	"github.com/mjarkk/whatsapp-dev/go/lib/webhook"
	"github.com/mjarkk/whatsapp-dev/go/models"
	"github.com/mjarkk/whatsapp-dev/go/state"
)

const (
	testToken    = "static-test-token"
	testPhoneID  = "100000000000001"
	testWabaID   = "200000000000002"
	testAppID    = "3000000000000003"
	testSecret   = "test-app-secret"
	testCustomer = "31612345678"
)

var (
	dbCounter atomic.Int64
	// Deliver is swapped once: background status goroutines of an earlier test may still call it.
	webhookSink atomic.Pointer[chan map[string]any]
)

func TestMain(m *testing.M) {
	webhook.ForcedRedeliveries = false
	webhook.Deliver = func(payload []byte) error {
		data := map[string]any{}
		if err := json.Unmarshal(payload, &data); err != nil {
			return err
		}
		if sink := webhookSink.Load(); sink != nil {
			*sink <- data
		}
		return nil
	}
	os.Exit(m.Run())
}

type testEnv struct {
	t        *testing.T
	app      *fiber.App
	webhooks chan map[string]any
}

func setup(t *testing.T) *testEnv {
	// Status webhooks of the previous test run in the background against the shared database.
	time.Sleep(50 * time.Millisecond)
	db.Connect(fmt.Sprintf("file:test%d?mode=memory&cache=shared", dbCounter.Add(1)))
	if err := models.Migrate(); err != nil {
		t.Fatal(err)
	}

	state.GraphToken.Set(testToken)
	state.AppSecret.Set(testSecret)
	state.PhoneNumber.Set("31600000000")
	state.PhoneNumberID.Set(testPhoneID)
	state.WabaID.Set(testWabaID)
	state.AppID.Set(testAppID)
	state.BusinessID.Set("400000000000004")
	state.PartnerBusinessID.Set("5000000000000005")
	state.DisplayName.Set("Atelier Test")
	webhook.SetMetaUnreachable(false)
	delivery.StepDelay = 5 * time.Millisecond

	env := &testEnv{t: t, webhooks: make(chan map[string]any, 100)}
	webhookSink.Store(&env.webhooks)
	env.app = NewApp(StartWebserverOptions{Dist: embed.FS{}, DisableLogger: true})
	return env
}

func (e *testEnv) do(method, path string, body any, headers ...string) (int, map[string]any, []byte) {
	e.t.Helper()
	var reader io.Reader
	contentType := ""
	switch b := body.(type) {
	case nil:
	case *multipartBody:
		reader, contentType = b.buf, b.contentType
	case string:
		// What curl -d sends.
		reader, contentType = strings.NewReader(b), "application/x-www-form-urlencoded"
	default:
		encoded, _ := json.Marshal(b)
		reader, contentType = bytes.NewReader(encoded), "application/json"
	}
	req := httptest.NewRequest(method, path, reader)
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}
	for i := 0; i+1 < len(headers); i += 2 {
		req.Header.Set(headers[i], headers[i+1])
	}
	resp, err := e.app.Test(req, 5000)
	if err != nil {
		e.t.Fatal(err)
	}
	raw, _ := io.ReadAll(resp.Body)
	data := map[string]any{}
	json.Unmarshal(raw, &data)
	return resp.StatusCode, data, raw
}

func (e *testEnv) graph(method, path string, body any, token string) (int, map[string]any) {
	e.t.Helper()
	status, data, _ := e.do(method, path, body, "Authorization", "Bearer "+token)
	return status, data
}

func (e *testEnv) webhook(field string) map[string]any {
	e.t.Helper()
	timeout := time.After(3 * time.Second)
	for {
		select {
		case payload := <-e.webhooks:
			entry := payload["entry"].([]any)[0].(map[string]any)
			change := entry["changes"].([]any)[0].(map[string]any)
			if change["field"] == field {
				value := change["value"].(map[string]any)
				value["_entry_id"] = entry["id"]
				return value
			}
		case <-timeout:
			e.t.Fatalf("no %s webhook received", field)
			return nil
		}
	}
}

func (e *testEnv) noWebhook(wait time.Duration) {
	e.t.Helper()
	select {
	case payload := <-e.webhooks:
		e.t.Fatalf("unexpected webhook: %v", payload)
	case <-time.After(wait):
	}
}

type multipartBody struct {
	buf         *bytes.Buffer
	contentType string
}

func multipartFile(fields map[string]string, filename, mimeType string, content []byte) *multipartBody {
	buf := &bytes.Buffer{}
	w := multipart.NewWriter(buf)
	for k, v := range fields {
		w.WriteField(k, v)
	}
	header := make(map[string][]string)
	header["Content-Disposition"] = []string{fmt.Sprintf(`form-data; name="file"; filename="%s"`, filename)}
	header["Content-Type"] = []string{mimeType}
	part, _ := w.CreatePart(header)
	part.Write(content)
	w.Close()
	return &multipartBody{buf: buf, contentType: w.FormDataContentType()}
}

func get(m any, path ...any) any {
	for _, key := range path {
		switch k := key.(type) {
		case string:
			m = m.(map[string]any)[k]
		case int:
			m = m.([]any)[k]
		}
	}
	return m
}

func (e *testEnv) newConversation(message string) map[string]any {
	e.t.Helper()
	status, conversation, raw := e.do("POST", "/api/conversations", map[string]string{
		"phoneNumber": "+31 6 1234 5678",
		"profileName": "Sanne de Vries",
		"message":     message,
	})
	if status != 200 {
		e.t.Fatalf("create conversation: %d %s", status, raw)
	}
	return conversation
}

// onboard finishes Embedded Signup and returns the business token.
func (e *testEnv) onboard() string {
	e.t.Helper()
	_, completed, _ := e.do("POST", "/whatsapp-dev/signup/complete", map[string]any{"client_id": testAppID})
	e.webhook("account_update")
	_, token, _ := e.do("GET", "/v21.0/oauth/access_token?client_id="+testAppID+"&client_secret="+testSecret+"&code="+url.QueryEscape(completed["code"].(string)), nil)
	return token["access_token"].(string)
}

func (e *testEnv) sendText(token, body string) (int, map[string]any) {
	return e.graph("POST", "/v21.0/"+testPhoneID+"/messages", map[string]any{
		"messaging_product": "whatsapp",
		"to":                testCustomer,
		"type":              "text",
		"text":              map[string]string{"body": body},
	}, token)
}

func TestIncomingMessageWebhookHasProfileAndBusinessScopedUserID(t *testing.T) {
	e := setup(t)
	e.newConversation("Hoi, is mijn jurk klaar?")

	value := e.webhook("messages")
	if value["_entry_id"] != testWabaID {
		t.Errorf("entry id = %v, want the WABA id", value["_entry_id"])
	}
	contact := get(value, "contacts", 0).(map[string]any)
	if get(contact, "profile", "name") != "Sanne de Vries" || contact["wa_id"] != testCustomer {
		t.Errorf("contact = %v", contact)
	}
	userID, _ := contact["user_id"].(string)
	if !strings.HasPrefix(userID, "NL.") || len(userID) != 23 {
		t.Errorf("user_id = %q, want NL.<20 digits>", userID)
	}
	message := get(value, "messages", 0).(map[string]any)
	if message["from"] != testCustomer || message["from_user_id"] != userID || get(message, "text", "body") != "Hoi, is mijn jurk klaar?" {
		t.Errorf("message = %v", message)
	}
}

func TestEmbeddedSignupCoexistenceFlow(t *testing.T) {
	e := setup(t)

	status, _, sdk := e.do("GET", "/en_US/sdk.js", nil)
	if status != 200 || !bytes.Contains(sdk, []byte("FB")) {
		t.Fatalf("sdk.js: %d", status)
	}

	extras := url.QueryEscape(`{"setup":{},"featureType":"whatsapp_business_app_onboarding","sessionInfoVersion":"3"}`)
	_, _, page := e.do("GET", "/v21.0/dialog/oauth?client_id="+testAppID+"&config_id=1&extras="+extras+"&opener_origin=http%3A%2F%2Flocalhost%3A5173", nil)
	if !bytes.Contains(page, []byte("Confirm in the WhatsApp Business app")) || !bytes.Contains(page, []byte(`"coexistence":true`)) {
		t.Errorf("dialog does not show the coexistence flow:\n%s", page)
	}
	_, _, page = e.do("GET", "/v21.0/dialog/oauth?client_id=123&config_id=1&opener_origin=http%3A%2F%2Flocalhost", nil)
	if !bytes.Contains(page, []byte("Invalid App ID")) {
		t.Errorf("dialog accepts a wrong app id")
	}

	status, completed, _ := e.do("POST", "/whatsapp-dev/signup/complete", map[string]any{"client_id": testAppID, "share_history": true})
	code, _ := completed["code"].(string)
	if status != 200 || code == "" {
		t.Fatalf("complete: %d %v", status, completed)
	}
	added := e.webhook("account_update")
	if added["event"] != "PARTNER_ADDED" || get(added, "waba_info", "waba_id") != testWabaID || added["_entry_id"] != "5000000000000005" {
		t.Errorf("PARTNER_ADDED = %v", added)
	}

	exchange := "/v21.0/oauth/access_token?client_id=" + testAppID + "&client_secret=" + testSecret + "&code=" + url.QueryEscape(code)
	status, token, _ := e.do("GET", exchange, nil)
	businessToken, _ := token["access_token"].(string)
	if status != 200 || token["token_type"] != "bearer" || !strings.HasPrefix(businessToken, "EAA") {
		t.Fatalf("code exchange: %d %v", status, token)
	}
	status, reused, _ := e.do("GET", exchange, nil)
	if status != 400 || get(reused, "error", "error_subcode") != float64(36009) {
		t.Errorf("reusing a code: %d %v", status, reused)
	}
	status, wrongSecret, _ := e.do("GET", strings.Replace(exchange, testSecret, "nope", 1), nil)
	if status != 400 || get(wrongSecret, "error", "message") != "Error validating client secret." {
		t.Errorf("wrong secret: %d %v", status, wrongSecret)
	}

	status, number := e.graph("GET", "/v21.0/"+testPhoneID+"?fields=is_on_biz_app,platform_type", nil, businessToken)
	if status != 200 || number["is_on_biz_app"] != true || number["platform_type"] != "CLOUD_API" || number["id"] != testPhoneID {
		t.Errorf("phone number: %d %v", status, number)
	}
	_, number = e.graph("GET", "/v21.0/"+testPhoneID, nil, businessToken)
	if number["verified_name"] != "Atelier Test" || number["display_phone_number"] != "31600000000" || number["platform_type"] != nil {
		t.Errorf("phone number default fields: %v", number)
	}
	_, numbers := e.graph("GET", "/v21.0/"+testWabaID+"/phone_numbers", nil, businessToken)
	if get(numbers, "data", 0, "id") != testPhoneID {
		t.Errorf("phone_numbers: %v", numbers)
	}
	status, _ = e.graph("GET", "/v21.0/999/phone_numbers", nil, businessToken)
	if status != 400 {
		t.Errorf("unknown WABA: %d", status)
	}

	_, subscribed := e.graph("POST", "/v21.0/"+testWabaID+"/subscribed_apps", nil, businessToken)
	_, apps := e.graph("GET", "/v21.0/"+testWabaID+"/subscribed_apps", nil, businessToken)
	if subscribed["success"] != true || get(apps, "data", 0, "whatsapp_business_api_data", "id") != testAppID {
		t.Errorf("subscribed_apps: %v %v", subscribed, apps)
	}
	e.graph("DELETE", "/v21.0/"+testWabaID+"/subscribed_apps", nil, businessToken)
	_, apps = e.graph("GET", "/v21.0/"+testWabaID+"/subscribed_apps", nil, businessToken)
	if len(apps["data"].([]any)) != 0 {
		t.Errorf("unsubscribe left %v", apps)
	}

	e.newConversation("Wanneer is de pasafspraak?")
	e.webhook("messages")

	sync := func(syncType string) (int, map[string]any) {
		return e.graph("POST", "/v21.0/"+testPhoneID+"/smb_app_data", map[string]string{"messaging_product": "whatsapp", "sync_type": syncType}, businessToken)
	}
	status, synced := sync("smb_app_state_sync")
	if status != 200 || synced["messaging_product"] != "whatsapp" || synced["request_id"] == "" {
		t.Fatalf("state sync: %d %v", status, synced)
	}
	contacts := e.webhook("smb_app_state_sync")
	contact := get(contacts, "state_sync", 0).(map[string]any)
	if contact["type"] != "contact" || contact["action"] != "add" || get(contact, "contact", "full_name") != "Sanne de Vries" || get(contact, "contact", "first_name") != "Sanne" {
		t.Errorf("state sync contact: %v", contact)
	}

	sync("history")
	phase0 := e.webhook("history")
	chunk := get(phase0, "history", 0).(map[string]any)
	thread := get(chunk, "threads", 0).(map[string]any)
	if get(chunk, "metadata", "phase") != float64(0) || thread["id"] != testCustomer || get(thread, "messages", 0, "history_context", "status") != "READ" {
		t.Errorf("history phase 0: %v", chunk)
	}
	e.webhook("history")
	last := e.webhook("history")
	if get(last, "history", 0, "metadata", "progress") != float64(100) {
		t.Errorf("last history chunk is not complete: %v", last)
	}

	status, again := sync("history")
	if status != 400 || get(again, "error", "code") != float64(2593107) {
		t.Errorf("second history sync: %d %v", status, again)
	}
}

func TestEmbeddedSignupRedirectFlow(t *testing.T) {
	e := setup(t)
	redirectURI := "https://kleermaker.test/whatsapp/callback"
	dialog := "/v24.0/dialog/oauth?" + url.Values{
		"client_id":                      {testAppID},
		"config_id":                      {"1"},
		"redirect_uri":                   {redirectURI},
		"state":                          {"st4te"},
		"response_type":                  {"code"},
		"override_default_response_type": {"true"},
		"extras":                         {`{"setup":{},"featureType":"whatsapp_business_app_onboarding","sessionInfoVersion":"3"}`},
	}.Encode()
	_, _, page := e.do("GET", dialog, nil)
	for _, want := range []string{"Confirm in the WhatsApp Business app", `"redirect":true`, `"redirectUri":"https://kleermaker.test/whatsapp/callback"`, `"state":"st4te"`} {
		if !bytes.Contains(page, []byte(want)) {
			t.Errorf("redirect dialog lacks %s:\n%s", want, page)
		}
	}
	_, _, page = e.do("GET", strings.Replace(dialog, "redirect_uri=", "no_redirect_uri=", 1), nil)
	if !bytes.Contains(page, []byte("The parameter redirect_uri is required.")) {
		t.Errorf("dialog without redirect_uri:\n%s", page)
	}
	_, _, page = e.do("GET", strings.Replace(dialog, "client_id="+testAppID, "client_id=123", 1), nil)
	if !bytes.Contains(page, []byte("Invalid App ID")) {
		t.Errorf("dialog accepts a wrong app id")
	}

	_, completed, _ := e.do("POST", "/whatsapp-dev/signup/complete", map[string]any{"client_id": testAppID, "redirect_uri": redirectURI})
	e.webhook("account_update")
	exchange := "/v24.0/oauth/access_token?client_id=" + testAppID + "&client_secret=" + testSecret + "&code=" + url.QueryEscape(completed["code"].(string))
	for _, wrong := range []string{"", "&redirect_uri=" + url.QueryEscape(redirectURI+"/")} {
		status, mismatch, _ := e.do("GET", exchange+wrong, nil)
		if status != 400 || get(mismatch, "error", "code") != float64(100) || get(mismatch, "error", "error_subcode") != float64(36008) ||
			get(mismatch, "error", "message") != "Error validating verification code. Please make sure your redirect_uri is identical to the one you used in the OAuth dialog request" {
			t.Errorf("redirect_uri %q: %d %v", wrong, status, mismatch)
		}
	}
	status, token, _ := e.do("GET", exchange+"&redirect_uri="+url.QueryEscape(redirectURI), nil)
	if status != 200 || !strings.HasPrefix(token["access_token"].(string), "EAA") {
		t.Fatalf("exchange with the dialog's redirect_uri: %d %v", status, token)
	}

	_, popupCode, _ := e.do("POST", "/whatsapp-dev/signup/complete", map[string]any{"client_id": testAppID})
	e.webhook("account_update")
	status, mismatch, _ := e.do("GET", "/v24.0/oauth/access_token?client_id="+testAppID+"&client_secret="+testSecret+"&redirect_uri="+url.QueryEscape(redirectURI)+"&code="+url.QueryEscape(popupCode["code"].(string)), nil)
	if status != 400 || get(mismatch, "error", "error_subcode") != float64(36008) {
		t.Errorf("popup code with a redirect_uri: %d %v", status, mismatch)
	}
}

func TestDebugToken(t *testing.T) {
	e := setup(t)
	businessToken := e.onboard()
	appToken := url.QueryEscape(testAppID + "|" + testSecret)
	debug := func(input, accessToken string) (int, map[string]any) {
		status, body, _ := e.do("GET", "/v24.0/debug_token?input_token="+url.QueryEscape(input)+"&access_token="+accessToken, nil)
		return status, body
	}

	status, debugged := debug(businessToken, appToken)
	data, _ := debugged["data"].(map[string]any)
	if status != 200 || data["is_valid"] != true || data["app_id"] != testAppID || data["type"] != "SYSTEM_USER" || data["expires_at"] != float64(0) || data["user_id"] == "" || data["issued_at"] == nil {
		t.Fatalf("debug_token: %d %v", status, debugged)
	}
	for i, scope := range []string{"whatsapp_business_management", "whatsapp_business_messaging"} {
		if get(data, "granular_scopes", i, "scope") != scope || get(data, "granular_scopes", i, "target_ids", 0) != testWabaID {
			t.Errorf("granular_scopes = %v", data["granular_scopes"])
		}
	}
	if status, debugged = debug(businessToken, testToken); status != 200 || get(debugged, "data", "is_valid") != true {
		t.Errorf("debug_token with the static token: %d %v", status, debugged)
	}

	status, debugged = debug("EAAnope", appToken)
	if status != 200 || get(debugged, "data", "is_valid") != false || get(debugged, "data", "error", "code") != float64(190) {
		t.Errorf("unknown input token: %d %v", status, debugged)
	}

	if status, debugged = debug(businessToken, url.QueryEscape(testAppID+"|wrong")); status != 400 || get(debugged, "error", "code") != float64(190) {
		t.Errorf("wrong app secret: %d %v", status, debugged)
	}
	if status, debugged = debug(businessToken, url.QueryEscape(businessToken)); status != 400 || get(debugged, "error", "code") != float64(100) {
		t.Errorf("business token as access_token: %d %v", status, debugged)
	}

	e.do("POST", "/api/account/disconnect", map[string]string{})
	e.webhook("account_update")
	status, debugged = debug(businessToken, appToken)
	if status != 200 || get(debugged, "data", "is_valid") != false || get(debugged, "data", "error", "subcode") != float64(458) || get(debugged, "data", "granular_scopes") != nil {
		t.Errorf("revoked input token: %d %v", status, debugged)
	}
}

func TestDisconnectRevokesTokensAndStopsTheNumber(t *testing.T) {
	e := setup(t)
	businessToken := e.onboard()
	e.newConversation("Hallo")
	e.webhook("messages")

	status, _, _ := e.do("POST", "/api/account/disconnect", map[string]string{"reason": "PRIMARY_INACTIVITY"})
	if status != 200 {
		t.Fatalf("disconnect: %d", status)
	}
	removed := e.webhook("account_update")
	if removed["event"] != "PARTNER_REMOVED" || get(removed, "disconnection_info", "reason") != "PRIMARY_INACTIVITY" || get(removed, "disconnection_info", "initiated_by") != "SYSTEM" {
		t.Errorf("PARTNER_REMOVED = %v", removed)
	}

	status, revoked := e.sendText(businessToken, "Hoi")
	if status != 400 || get(revoked, "error", "code") != float64(190) {
		t.Errorf("revoked token: %d %v", status, revoked)
	}
	status, unregistered := e.sendText(testToken, "Hoi")
	if status != 400 || get(unregistered, "error", "code") != float64(133010) {
		t.Errorf("disconnected number: %d %v", status, unregistered)
	}

	e.do("POST", "/api/conversations", map[string]string{"phoneNumber": testCustomer, "message": "nog iemand?"})
	e.noWebhook(200 * time.Millisecond)

	e.do("POST", "/api/account/reconnect", nil)
	if e.webhook("account_update")["event"] != "PARTNER_ADDED" {
		t.Error("reconnect did not send PARTNER_ADDED")
	}
	e.noWebhook(200 * time.Millisecond)
	status, _ = e.sendText(testToken, "Hoi")
	if status != 200 {
		t.Errorf("send after reconnect: %d", status)
	}
}

func TestDeviceChangeOffboardsUntilTheBusinessOnboardsAgain(t *testing.T) {
	e := setup(t)
	businessToken := e.onboard()
	e.newConversation("Hallo")
	e.webhook("messages")

	status, account, _ := e.do("POST", "/api/account/offboard", nil)
	if status != 200 || account["disconnected"] != true || get(account, "account", "disconnectedEvent") != "ACCOUNT_OFFBOARDED" {
		t.Fatalf("offboard: %d %v", status, account)
	}
	offboarded := e.webhook("account_update")
	if offboarded["event"] != "ACCOUNT_OFFBOARDED" || offboarded["_entry_id"] != testWabaID || len(offboarded) != 2 {
		t.Errorf("ACCOUNT_OFFBOARDED = %v, want only the event, under the WABA id", offboarded)
	}

	for _, token := range []string{businessToken, testToken} {
		status, body := e.sendText(token, "Hoi")
		if status != 400 || get(body, "error", "code") != float64(133010) {
			t.Errorf("send while offboarded: %d %v", status, body)
		}
	}
	_, debugged, _ := e.do("GET", "/v24.0/debug_token?input_token="+url.QueryEscape(businessToken)+"&access_token="+url.QueryEscape(testAppID+"|"+testSecret), nil)
	if get(debugged, "data", "is_valid") != true {
		t.Errorf("business token while offboarded: %v", debugged)
	}
	e.do("POST", "/api/conversations", map[string]string{"phoneNumber": testCustomer, "message": "hallo?"})
	e.noWebhook(200 * time.Millisecond)

	e.do("POST", "/api/account/reconnect", nil)
	events := map[any]map[string]any{}
	for range 2 {
		value := e.webhook("account_update")
		events[value["event"]] = value
	}
	if reconnected := events["ACCOUNT_RECONNECTED"]; reconnected == nil || reconnected["_entry_id"] != testWabaID || len(reconnected) != 2 || events["PARTNER_ADDED"] == nil {
		t.Errorf("onboarding after ACCOUNT_OFFBOARDED sent %v, want ACCOUNT_RECONNECTED and PARTNER_ADDED", events)
	}
	_, account, _ = e.do("GET", "/api/account", nil)
	if account["disconnected"] != false || get(account, "account", "disconnectedEvent") != "" {
		t.Errorf("account after reconnect = %v", account)
	}
	status, _ = e.sendText(businessToken, "Hoi")
	if status != 200 {
		t.Errorf("send after reconnect: %d", status)
	}
}

func TestMetaUnreachableFailsGraphAndHoldsWebhooks(t *testing.T) {
	e := setup(t)
	e.newConversation("Hallo")
	e.webhook("messages")

	e.do("POST", "/api/account/meta-unreachable", map[string]bool{"unreachable": true})
	_, account, _ := e.do("GET", "/api/account", nil)
	heldBefore := account["heldWebhooks"].(float64)
	status, body := e.sendText(testToken, "Hoi")
	if status != 503 || get(body, "error", "code") != float64(2) || get(body, "error", "is_transient") != true {
		t.Errorf("outage response: %d %v", status, body)
	}

	e.do("POST", "/api/conversations", map[string]string{"phoneNumber": testCustomer, "message": "zijn jullie er?"})
	e.noWebhook(200 * time.Millisecond)
	_, account, _ = e.do("GET", "/api/account", nil)
	if account["heldWebhooks"] != heldBefore+1 {
		t.Errorf("held webhooks = %v", account["heldWebhooks"])
	}

	e.do("POST", "/api/account/meta-unreachable", map[string]bool{"unreachable": false})
	if get(e.webhook("messages"), "messages", 0, "text", "body") != "zijn jullie er?" {
		t.Error("held webhook was not delivered")
	}
	status, _ = e.sendText(testToken, "Hoi")
	if status != 200 {
		t.Errorf("send after outage: %d", status)
	}
}

func TestTemplatesViaGraph(t *testing.T) {
	e := setup(t)
	templates := "/v21.0/" + testWabaID + "/message_templates"
	status, created := e.graph("POST", templates, map[string]any{
		"name":     "fitting_reminder",
		"language": "nl",
		"category": "utility",
		"components": []map[string]any{{
			"type":    "body",
			"text":    "Hoi {{1}}, je pasafspraak is op {{2}}.",
			"example": map[string]any{"body_text": [][]string{{"Sanne", "vrijdag"}}},
		}},
	}, testToken)
	if status != 200 || created["status"] != "PENDING" || created["category"] != "UTILITY" {
		t.Fatalf("create template: %d %v", status, created)
	}
	status, duplicate := e.graph("POST", templates, map[string]any{
		"name": "fitting_reminder", "language": "nl", "category": "UTILITY",
		"components": []map[string]any{{"type": "BODY", "text": "x"}},
	}, testToken)
	if status != 400 || get(duplicate, "error", "error_subcode") != float64(2388024) {
		t.Errorf("duplicate template: %d %v", status, duplicate)
	}

	_, list := e.graph("GET", templates+"?name=fitting_reminder", nil, testToken)
	if get(list, "data", 0, "status") != "PENDING" || get(list, "data", 0, "components", 0, "type") != "BODY" {
		t.Errorf("list: %v", list)
	}

	send := func() (int, map[string]any) {
		return e.graph("POST", "/v21.0/"+testPhoneID+"/messages", map[string]any{
			"messaging_product": "whatsapp",
			"to":                testCustomer,
			"type":              "template",
			"template": map[string]any{
				"name":     "fitting_reminder",
				"language": map[string]string{"code": "nl"},
				"components": []map[string]any{{"type": "body", "parameters": []map[string]string{
					{"type": "text", "text": "Sanne"}, {"type": "text", "text": "vrijdag"},
				}}},
			},
		}, testToken)
	}
	status, notApproved := send()
	if status != 404 || get(notApproved, "error", "code") != float64(132001) {
		t.Errorf("sending a pending template: %d %v", status, notApproved)
	}

	status, _, _ = e.do("POST", "/api/templates/"+created["id"].(string)+"/status", map[string]string{"status": "APPROVED"})
	if status != 200 {
		t.Fatalf("approve: %d", status)
	}
	update := e.webhook("message_template_status_update")
	if update["event"] != "APPROVED" || update["message_template_name"] != "fitting_reminder" || update["message_template_language"] != "nl" || update["reason"] != "NONE" {
		t.Errorf("template status webhook: %v", update)
	}

	status, sent := send()
	if status != 200 || get(sent, "messages", 0, "message_status") != "accepted" {
		t.Fatalf("send approved template: %d %v", status, sent)
	}
	sentStatus := get(e.webhook("messages"), "statuses", 0).(map[string]any)
	if sentStatus["status"] != "sent" || get(sentStatus, "pricing", "category") != "utility" || get(sentStatus, "pricing", "billable") != true {
		t.Errorf("template sent status: %v", sentStatus)
	}

	_, deleted := e.graph("DELETE", templates+"?name=fitting_reminder", nil, testToken)
	if deleted["success"] != true {
		t.Errorf("delete: %v", deleted)
	}
}

func TestMediaBothWays(t *testing.T) {
	e := setup(t)
	conversation := e.newConversation("Hallo")
	e.webhook("messages")
	id := fmt.Sprint(conversation["ID"])

	image := []byte("\x89PNG fake image")
	status, _, raw := e.do("POST", "/api/conversations/"+id+"/media", multipartFile(map[string]string{"caption": "de stof"}, "stof.png", "image/png", image))
	if status != 200 {
		t.Fatalf("upload: %d %s", status, raw)
	}
	incoming := get(e.webhook("messages"), "messages", 0).(map[string]any)
	media := incoming["image"].(map[string]any)
	if incoming["type"] != "image" || media["caption"] != "de stof" || media["mime_type"] != "image/png" || media["sha256"] == "" || media["url"] == "" {
		t.Fatalf("image webhook: %v", incoming)
	}

	status, node := e.graph("GET", "/v21.0/"+media["id"].(string), nil, testToken)
	if status != 200 || node["file_size"] != fmt.Sprint(len(image)) || node["sha256"] != media["sha256"] {
		t.Fatalf("media node: %d %v", status, node)
	}
	downloadURL, _ := url.Parse(node["url"].(string))
	status, _, body := e.do("GET", downloadURL.RequestURI(), nil, "Authorization", "Bearer "+testToken)
	if status != 200 || !bytes.Equal(body, image) {
		t.Errorf("download: %d %q", status, body)
	}
	status, _, _ = e.do("GET", downloadURL.RequestURI(), nil)
	if status == 200 {
		t.Error("download works without a token")
	}
	status, _, _ = e.do("GET", strings.Replace(downloadURL.RequestURI(), "hash=", "hash=x", 1), nil, "Authorization", "Bearer "+testToken)
	if status != 404 {
		t.Errorf("tampered url: %d", status)
	}

	status, _, _ = e.do("POST", "/api/conversations/"+id+"/media", multipartFile(nil, "maten.pdf", "application/pdf", []byte("%PDF")))
	document := get(e.webhook("messages"), "messages", 0, "document").(map[string]any)
	if status != 200 || document["filename"] != "maten.pdf" || document["mime_type"] != "application/pdf" {
		t.Errorf("document webhook: %v", document)
	}

	status, sent := e.graph("POST", "/v21.0/"+testPhoneID+"/messages", map[string]any{
		"messaging_product": "whatsapp", "to": testCustomer, "type": "image",
		"image": map[string]string{"link": "https://example.com/jurk.jpg", "caption": "zo wordt hij"},
	}, testToken)
	if status != 200 || get(sent, "messages", 0, "message_status") != nil {
		t.Errorf("send image by link: %d %v", status, sent)
	}

	status, uploaded, _ := e.do("POST", "/v21.0/"+testPhoneID+"/media", multipartFile(map[string]string{"messaging_product": "whatsapp", "type": "application/pdf"}, "factuur.pdf", "application/pdf", []byte("%PDF")), "Authorization", "Bearer "+testToken)
	if status != 200 || uploaded["id"] == nil {
		t.Fatalf("graph upload: %d %v", status, uploaded)
	}
	status, _ = e.graph("POST", "/v21.0/"+testPhoneID+"/messages", map[string]any{
		"messaging_product": "whatsapp", "to": testCustomer, "type": "document",
		"document": map[string]string{"id": uploaded["id"].(string), "filename": "factuur.pdf"},
	}, testToken)
	if status != 200 {
		t.Errorf("send uploaded document: %d", status)
	}
}

func TestStatusesWindowAndFailures(t *testing.T) {
	e := setup(t)
	conversation := e.newConversation("Hallo")
	e.webhook("messages")
	id := fmt.Sprint(conversation["ID"])

	status, sent := e.sendText(testToken, "Hoi Sanne!")
	if status != 200 {
		t.Fatalf("send: %d %v", status, sent)
	}
	wamid := get(sent, "messages", 0, "id")
	for _, want := range []string{"sent", "delivered", "read"} {
		value := e.webhook("messages")
		statusObj := get(value, "statuses", 0).(map[string]any)
		if statusObj["status"] != want || statusObj["id"] != wamid || statusObj["recipient_id"] != testCustomer {
			t.Fatalf("status %s: %v", want, statusObj)
		}
		if want == "sent" && (get(statusObj, "pricing", "category") != "service" || get(statusObj, "pricing", "billable") != false) {
			t.Errorf("sent pricing: %v", statusObj["pricing"])
		}
		if want != "sent" && statusObj["pricing"] != nil {
			t.Errorf("%s has pricing", want)
		}
	}

	e.do("POST", "/api/conversations/"+id+"/age", map[string]int{"hours": 25})
	status, _ = e.sendText(testToken, "Ben je er nog?")
	if status != 200 {
		t.Fatalf("send outside window: %d", status)
	}
	failed := get(e.webhook("messages"), "statuses", 0).(map[string]any)
	if failed["status"] != "failed" || get(failed, "errors", 0, "code") != float64(131047) {
		t.Errorf("outside window: %v", failed)
	}

	e.do("PATCH", "/api/conversations/"+id, map[string]bool{"failOutgoing": true})
	e.do("POST", "/api/conversations/"+id, map[string]string{"message": "nieuw bericht"})
	e.webhook("messages")
	e.sendText(testToken, "Hoi")
	failed = get(e.webhook("messages"), "statuses", 0).(map[string]any)
	if failed["status"] != "failed" || get(failed, "errors", 0, "code") != float64(131026) {
		t.Errorf("fail switch: %v", failed)
	}
}

func TestWindowOpensOnlyForMessagesAfterOnboarding(t *testing.T) {
	e := setup(t)
	conversation := e.newConversation("Hallo, nog van voor de koppeling")
	e.webhook("messages")
	id := fmt.Sprint(conversation["ID"])
	replyStatus := func() map[string]any {
		t.Helper()
		_, sent := e.sendText(testToken, "Hoi Sanne!")
		for {
			statuses, _ := e.webhook("messages")["statuses"].([]any)
			if len(statuses) > 0 && get(statuses, 0, "id") == get(sent, "messages", 0, "id") {
				return statuses[0].(map[string]any)
			}
		}
	}

	if s := replyStatus(); s["status"] != "sent" {
		t.Errorf("never onboarded, every customer message counts: %v", s)
	}

	e.do("POST", "/api/conversations/"+id+"/age", map[string]int{"hours": 1})
	e.onboard()
	if s := replyStatus(); s["status"] != "failed" || get(s, "errors", 0, "code") != float64(131047) {
		t.Errorf("customer wrote an hour before onboarding: %v", s)
	}

	e.do("POST", "/api/conversations/"+id, map[string]string{"message": "en nu na de koppeling"})
	e.webhook("messages")
	if s := replyStatus(); s["status"] != "sent" {
		t.Errorf("customer wrote after onboarding: %v", s)
	}
}

func TestTemplateTextParamsRefuseNewlinesTabsAndSpaceRuns(t *testing.T) {
	e := setup(t)
	e.do("POST", "/api/templates", map[string]any{"name": "dress_ready", "header": "Order {{1}}", "body": "Hoi {{1}}, je jurk is klaar."})
	send := func(header, body string) (int, map[string]any) {
		return e.graph("POST", "/v21.0/"+testPhoneID+"/messages", map[string]any{
			"messaging_product": "whatsapp",
			"to":                testCustomer,
			"type":              "template",
			"template": map[string]any{
				"name":     "dress_ready",
				"language": map[string]string{"code": "nl"},
				"components": []map[string]any{
					{"type": "header", "parameters": []map[string]string{{"type": "text", "text": header}}},
					{"type": "body", "parameters": []map[string]string{{"type": "text", "text": body}}},
				},
			},
		}, testToken)
	}

	for _, params := range [][2]string{
		{"A12", "Sanne\nde Vries"},
		{"A12", "Sanne\tde Vries"},
		{"A12", "Sanne     de Vries"},
		{"A\n12", "Sanne"},
	} {
		status, body := send(params[0], params[1])
		if status != 400 || get(body, "error", "code") != float64(132018) ||
			get(body, "error", "message") != "(#132018) There was an issue with the parameters in your template." ||
			get(body, "error", "error_data", "details") != "Param text cannot have new-line/tab characters or more than 4 consecutive spaces" {
			t.Errorf("header %q, body %q: %d %v", params[0], params[1], status, body)
		}
	}
	if status, body := send("A12", "Sanne    de Vries"); status != 200 {
		t.Errorf("four spaces in a row: %d %v", status, body)
	}
}

func TestBusinessAppEcho(t *testing.T) {
	e := setup(t)
	conversation := e.newConversation("Hallo")
	e.webhook("messages")

	e.do("POST", "/api/conversations/"+fmt.Sprint(conversation["ID"]), map[string]any{"message": "Je jurk is klaar!", "fromBusinessApp": true})
	echo := e.webhook("smb_message_echoes")
	message := get(echo, "message_echoes", 0).(map[string]any)
	if message["from"] != "31600000000" || message["to"] != testCustomer || message["to_user_id"] != get(echo, "contacts", 0, "user_id") || get(message, "text", "body") != "Je jurk is klaar!" {
		t.Errorf("echo: %v", echo)
	}
}

func TestGraphAuth(t *testing.T) {
	e := setup(t)
	status, body := e.graph("GET", "/v21.0/"+testPhoneID, nil, "nope")
	if status != 400 || get(body, "error", "code") != float64(190) {
		t.Errorf("bad token: %d %v", status, body)
	}
	status, _, _ = e.do("GET", "/v21.0/"+testPhoneID+"?access_token="+testToken, nil)
	if status != 200 {
		t.Errorf("access_token query parameter: %d", status)
	}
	status, body = e.graph("GET", "/v21.0/123456", nil, testToken)
	if status != 400 || get(body, "error", "error_subcode") != float64(33) {
		t.Errorf("unknown node: %d %v", status, body)
	}
	req := httptest.NewRequest("GET", "/v9.0/"+testPhoneID, nil)
	resp, _ := e.app.Test(req)
	if resp.StatusCode == http.StatusOK {
		t.Error("v9.0 is accepted")
	}
}

func (e *testEnv) deliveriesFor(phoneNumber string, after uint64) []webhook.Delivery {
	e.t.Helper()
	_, _, raw := e.do("GET", "/api/webhooks", nil)
	all := []webhook.Delivery{}
	if err := json.Unmarshal(raw, &all); err != nil {
		e.t.Fatal(err)
	}
	matching := []webhook.Delivery{}
	for _, d := range all {
		if d.ID > after && d.PhoneNumber == phoneNumber {
			matching = append(matching, d)
		}
	}
	return matching
}

func TestWebhookDeliveryLogFollowsHeldWebhooks(t *testing.T) {
	env := setup(t)
	before := uint64(0)
	if all := webhook.Deliveries(); len(all) > 0 {
		before = all[len(all)-1].ID
	}

	env.do("POST", "/api/account/meta-unreachable", map[string]bool{"unreachable": true})
	env.newConversation("Hi there")
	held := env.deliveriesFor(testCustomer, before)
	if len(held) != 1 || held[0].Kind != "messages · text" || held[0].Status != webhook.DeliveryHeld {
		t.Fatalf("expected one held text message webhook, got %+v", held)
	}

	env.do("POST", "/api/account/meta-unreachable", map[string]bool{"unreachable": false})
	env.webhook("messages")
	deadline := time.Now().Add(3 * time.Second)
	for {
		got := env.deliveriesFor(testCustomer, before)
		if len(got) == 1 && got[0].Status == webhook.DeliveryDelivered {
			return
		}
		if time.Now().After(deadline) {
			t.Fatalf("held webhook was not marked delivered: %+v", got)
		}
		time.Sleep(10 * time.Millisecond)
	}
}

func (e *testEnv) list(path string) []map[string]any {
	e.t.Helper()
	_, _, raw := e.do("GET", path, nil)
	items := []map[string]any{}
	if err := json.Unmarshal(raw, &items); err != nil {
		e.t.Fatalf("%s: %v %s", path, err, raw)
	}
	return items
}

func TestDeleteConversation(t *testing.T) {
	e := setup(t)
	first := e.newConversation("Hallo")
	e.webhook("messages")

	status, _, raw := e.do("DELETE", fmt.Sprintf("/api/conversations/%v", first["ID"]), nil)
	if status != 204 {
		t.Fatalf("delete: %d %s", status, raw)
	}
	if left := e.list("/api/conversations"); len(left) != 0 {
		t.Fatalf("conversations after delete = %v", left)
	}

	second := e.newConversation("Opnieuw")
	if second["ID"] == first["ID"] || len(second["messages"].([]any)) != 1 {
		t.Errorf("same number after delete = %v, want a new conversation with one message", second)
	}
}

func TestResetEmptiesEverything(t *testing.T) {
	e := setup(t)
	e.newConversation("Hallo")
	e.webhook("messages")
	e.do("POST", "/api/templates", map[string]any{"name": "order_shipped", "body": "Shipped"})
	e.do("POST", "/api/account/meta-unreachable", map[string]bool{"unreachable": true})
	e.do("POST", "/api/conversations", map[string]string{"phoneNumber": testCustomer, "message": "held"})
	lastBefore := webhook.Deliveries()[len(webhook.Deliveries())-1].ID

	status, _, raw := e.do("POST", "/api/reset", nil)
	if status != 204 {
		t.Fatalf("reset: %d %s", status, raw)
	}

	if left := e.list("/api/conversations"); len(left) != 0 {
		t.Errorf("conversations after reset = %v", left)
	}
	templates := e.list("/api/templates")
	if len(templates) != 1 || templates[0]["name"] != "hello_world" {
		t.Errorf("templates after reset = %v, want only the hello_world sample", templates)
	}
	_, account, _ := e.do("GET", "/api/account", nil)
	if account["metaUnreachable"] != false || account["heldWebhooks"] != float64(0) {
		t.Errorf("account after reset = %v", account)
	}
	for _, d := range webhook.Deliveries() {
		if d.ID <= lastBefore {
			t.Errorf("delivery %d survived the reset", d.ID)
		}
	}
	e.noWebhook(200 * time.Millisecond)
}
