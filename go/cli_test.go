package src

import (
	"strings"
	"testing"
	"time"

	"github.com/mjarkk/whatsapp-dev/go/models"
)

func (e *testEnv) cli(method, path string, body any) (int, string) {
	e.t.Helper()
	status, _, raw := e.do(method, path, body)
	return status, string(raw)
}

func TestCLICustomerWaitsForTheReply(t *testing.T) {
	e := setup(t)
	go func() {
		<-e.webhooks
		time.Sleep(100 * time.Millisecond)
		e.sendText(testToken, "Je jurk is klaar!")
	}()

	status, out := e.cli("POST", "/cli/+"+testCustomer+"?wait=4", "Is mijn jurk klaar?")
	if status != 200 || !strings.Contains(out, "customer      Is mijn jurk klaar?") || !strings.Contains(out, "business      Je jurk is klaar!") {
		t.Fatalf("send with wait: %d\n%s", status, out)
	}

	_, out = e.cli("GET", "/cli/"+testCustomer, nil)
	if !strings.Contains(out, "+"+testCustomer) || !strings.Contains(out, "Service window  open") || strings.Count(out, "\n20") != 2 {
		t.Errorf("conversation:\n%s", out)
	}
}

func TestCLITapSendsTheButtonPayload(t *testing.T) {
	e := setup(t)
	payload := "confirm-42"
	err := (&models.Message{
		Direction: models.DirectionIn,
		Type:      models.MessageTypeTemplate,
		Message:   "Kom je morgen passen?",
		Buttons:   []models.MessageButton{{Text: "Ja", Payload: &payload}, {Text: "Nee"}},
	}).CreateOrAppend(testCustomer)
	if err != nil {
		t.Fatal(err)
	}

	status, out := e.cli("POST", "/cli/"+testCustomer+"/tap", "Ja")
	if status != 200 || !strings.Contains(out, "tapped [Ja]") {
		t.Fatalf("tap: %d %s", status, out)
	}
	message := get(e.webhook("messages"), "messages", 0).(map[string]any)
	if message["type"] != "button" || get(message, "button", "payload") != payload || get(message, "button", "text") != "Ja" {
		t.Errorf("button webhook: %v", message)
	}

	status, out = e.cli("POST", "/cli/"+testCustomer+"/tap", "Misschien")
	if status != 404 || !strings.HasPrefix(out, "error: ") {
		t.Errorf("unknown button: %d %s", status, out)
	}
}

func TestCLITemplates(t *testing.T) {
	e := setup(t)
	for range 2 {
		status, out := e.cli("POST", "/cli/templates/fitting", "body=Hoi {{1}}, je passing is om {{2}}&button=Ja&button=Nee")
		if status != 200 {
			t.Fatalf("create: %d %s", status, out)
		}
	}
	var fitting []map[string]any
	for _, template := range e.list("/api/templates") {
		if template["name"] == "fitting" {
			fitting = append(fitting, template)
		}
	}
	if len(fitting) != 1 || fitting[0]["body"] != "Hoi {{1}}, je passing is om {{2}}" || len(fitting[0]["templateCustomButtons"].([]any)) != 2 {
		t.Fatalf("created twice, want it replaced: %v", fitting)
	}

	status, out := e.cli("POST", "/cli/templates/fitting/reject", "")
	if status != 200 || !strings.Contains(out, "REJECTED (INVALID_FORMAT)") {
		t.Errorf("reject: %d %s", status, out)
	}
	update := e.webhook("message_template_status_update")
	if update["event"] != "REJECTED" || update["message_template_name"] != "fitting" {
		t.Errorf("status webhook: %v", update)
	}

	status, out = e.cli("POST", "/cli/templates/broken", "body=Hoi {{2}}")
	if status != 400 {
		t.Errorf("invalid variables: %d %s", status, out)
	}
}

func TestCLIErrorsAndDocs(t *testing.T) {
	e := setup(t)
	status, out := e.cli("GET", "/cli/"+testCustomer, nil)
	if status != 404 || !strings.Contains(out, "curl -d 'Hello'") {
		t.Errorf("unknown conversation: %d %s", status, out)
	}
	status, out = e.cli("POST", "/cli/info", "")
	if status != 404 || !strings.Contains(out, "/docs") {
		t.Errorf("unknown route: %d %s", status, out)
	}

	status, out = e.cli("GET", "/docs", nil)
	if status != 200 || !strings.Contains(out, "curl http://example.com/cli/info") || !strings.Contains(out, "{{1}}") || strings.Contains(out, "{{base}}") {
		t.Errorf("docs: %d %.300s", status, out)
	}
}

func TestCLIFileIsAMediaMessage(t *testing.T) {
	e := setup(t)
	status, out := e.cli("POST", "/cli/"+testCustomer, multipartFile(map[string]string{"caption": "Deze?"}, "jurk.jpg", "image/jpeg", []byte("jpeg")))
	if status != 200 || !strings.Contains(out, "[image] Deze?") || !strings.Contains(out, "media: http://example.com/api/media/") {
		t.Fatalf("file: %d %s", status, out)
	}
	message := get(e.webhook("messages"), "messages", 0).(map[string]any)
	if message["type"] != "image" || get(message, "image", "caption") != "Deze?" {
		t.Errorf("image webhook: %v", message)
	}

	status, out = e.cli("POST", "/cli/"+testCustomer, multipartFile(map[string]string{}, "", "", nil))
	if status != 400 {
		t.Errorf("multipart without a file: %d %s", status, out)
	}
}
