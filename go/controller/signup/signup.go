// Package signup mocks Meta's Embedded Signup: the Facebook JS SDK, its signup dialog and the code exchange.
package signup

import (
	"crypto/rand"
	"crypto/sha256"
	_ "embed"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"html/template"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/gofiber/fiber/v2"
	. "github.com/mjarkk/whatsapp-dev/go/db"
	"github.com/mjarkk/whatsapp-dev/go/lib/graph"
	"github.com/mjarkk/whatsapp-dev/go/lib/onboarding"
	"github.com/mjarkk/whatsapp-dev/go/models"
	"github.com/mjarkk/whatsapp-dev/go/state"
)

//go:embed sdk.js
var sdkJS []byte

//go:embed dialog.html
var dialogHTML string

var dialogTemplate = template.Must(template.New("dialog").Parse(dialogHTML))

func SDK(c *fiber.Ctx) error {
	c.Set(fiber.HeaderContentType, "application/javascript; charset=utf-8")
	c.Set(fiber.HeaderAccessControlAllowOrigin, "*")
	return c.Send(sdkJS)
}

// coexistence follows the extras of FB.login: featureType whatsapp_business_app_onboarding opts in,
// and Embedded Signup v5 has it on unless features disables it.
// https://developers.facebook.com/documentation/business-messaging/whatsapp/embedded-signup/version-5
func coexistence(extras map[string]any) (coexistence bool, v5 bool) {
	version, _ := extras["version"].(string)
	v5 = strings.HasPrefix(version, "v5")
	coexistence = extras["featureType"] == "whatsapp_business_app_onboarding" || v5

	features, _ := extras["features"].([]any)
	for _, feature := range features {
		feature, _ := feature.(map[string]any)
		if feature["name"] == "whatsapp_business_app_onboarding" && feature["enabled"] == false {
			coexistence = false
		}
	}
	return coexistence, v5
}

// Dialog is the popup FB.login opens, or, without the SDK, the page an app redirects to; that form
// sends the browser back to redirect_uri as in Meta's manual login flow.
// https://developers.facebook.com/docs/facebook-login/guides/advanced/manual-flow
func Dialog(c *fiber.Ctx) error {
	data := struct {
		Error       string
		Coexistence bool
		Redirect    bool
		AppID       string
		DisplayName string
		PhoneNumber string
		BusinessID  string
		WabaID      string
		Config      any
	}{
		AppID:       state.AppID.Get(),
		DisplayName: state.DisplayName.Get(),
		PhoneNumber: state.PhoneNumber.Get(),
		BusinessID:  state.BusinessID.Get(),
		WabaID:      state.WabaID.Get(),
	}

	extras := map[string]any{}
	json.Unmarshal([]byte(c.Query("extras", "{}")), &extras)
	coexistence, v5 := coexistence(extras)
	data.Coexistence = coexistence

	redirectURI := c.Query("redirect_uri")
	data.Redirect = c.Query("opener_origin") == ""
	switch {
	case c.Query("client_id") != state.AppID.Get():
		data.Error = "Invalid App ID: The provided app ID does not look like a valid app ID. whatsapp-dev's app id is " + state.AppID.Get() + "."
	case c.Query("config_id") == "":
		data.Error = "Embedded Signup needs a config_id."
	case !data.Redirect && !absoluteURL(c.Query("opener_origin")):
		data.Error = "Open this dialog with FB.login from whatsapp-dev's sdk.js."
	case data.Redirect && redirectURI == "":
		data.Error = "The parameter redirect_uri is required."
	case data.Redirect && !absoluteURL(redirectURI):
		data.Error = "URL blocked: redirect_uri must be an absolute http or https URL."
	}

	data.Config = map[string]any{
		"appId":         state.AppID.Get(),
		"phoneNumberId": state.PhoneNumberID.Get(),
		"wabaId":        state.WabaID.Get(),
		"businessId":    state.BusinessID.Get(),
		"coexistence":   coexistence,
		"v5":            v5,
		"openerOrigin":  c.Query("opener_origin"),
		"redirect":      data.Redirect,
		"redirectUri":   redirectURI,
		"state":         c.Query("state"),
		"completeUrl":   "/whatsapp-dev/signup/complete",
	}

	c.Set(fiber.HeaderContentType, fiber.MIMETextHTMLCharsetUTF8)
	return dialogTemplate.Execute(c.Response().BodyWriter(), data)
}

func absoluteURL(raw string) bool {
	parsed, err := url.Parse(raw)
	return err == nil && (parsed.Scheme == "http" || parsed.Scheme == "https") && parsed.Host != ""
}

// codeLifetime is the "time-to-live of 5 minutes" Meta documents for the exchangeable code.
const codeLifetime = 5 * time.Minute

var (
	codesLock sync.Mutex
	codes     = map[string]*issuedCode{}
)

type issuedCode struct {
	expires time.Time
	used    bool
	// redirectURI is empty for codes from the FB.login popup.
	redirectURI string
}

func randomString(size int) string {
	b := make([]byte, size)
	rand.Read(b)
	return base64.RawURLEncoding.EncodeToString(b)
}

// Complete is what confirming in the WhatsApp Business app does: the number gets onboarded and a code is issued.
func Complete(c *fiber.Ctx) error {
	request := struct {
		ClientID     string `json:"client_id"`
		ShareHistory bool   `json:"share_history"`
		RedirectURI  string `json:"redirect_uri"`
	}{}
	err := c.BodyParser(&request)
	if err != nil {
		return err
	}
	if request.ClientID != state.AppID.Get() {
		return errors.New("invalid app id")
	}

	code, err := Finish(request.ShareHistory, request.RedirectURI)
	if err != nil {
		return err
	}
	return c.JSON(fiber.Map{"code": code})
}

// Finish onboards the number as finishing the signup dialog does and returns the code the app exchanges
// for a business token. The exchange must pass the same redirectURI, which is empty for popup signups.
func Finish(shareHistory bool, redirectURI string) (string, error) {
	err := onboarding.Onboard(shareHistory)
	if err != nil {
		return "", err
	}

	code := "AQ" + randomString(96)
	codesLock.Lock()
	for oldCode, issued := range codes {
		if time.Now().After(issued.expires) {
			delete(codes, oldCode)
		}
	}
	codes[code] = &issuedCode{expires: time.Now().Add(codeLifetime), redirectURI: redirectURI}
	codesLock.Unlock()
	return code, nil
}

// ExchangeCode https://developers.facebook.com/documentation/business-messaging/whatsapp/embedded-signup/onboarding-customers-as-a-tech-provider
// Meta's docs do not show the errors for a bad code; these are the messages Graph is known to return.
func ExchangeCode(c *fiber.Ctx) error {
	if c.Query("client_id") != state.AppID.Get() {
		return graph.Error{Code: 101, Message: "Error validating application. Invalid application ID."}.Send(c)
	}
	if c.Query("client_secret") != state.AppSecret.Get() {
		return graph.Error{Code: 1, Message: "Error validating client secret."}.Send(c)
	}
	code := c.Query("code")
	if code == "" {
		return graph.Error{Code: 1, Message: "Missing authorization code"}.Send(c)
	}

	codesLock.Lock()
	issued, ok := codes[code]
	var codeErr *graph.Error
	switch {
	case !ok:
		codeErr = &graph.Error{Code: 100, Subcode: 36008, Message: "Invalid verification code format."}
	case issued.used:
		codeErr = &graph.Error{Code: 100, Subcode: 36009, Message: "This authorization code has been used."}
	case time.Now().After(issued.expires):
		codeErr = &graph.Error{Code: 100, Subcode: 36007, Message: "This authorization code has expired."}
	// Also for popup codes: Meta refuses them when the exchange passes any redirect_uri.
	case c.Query("redirect_uri") != issued.redirectURI:
		codeErr = &graph.Error{Code: 100, Subcode: 36008, Message: "Error validating verification code. Please make sure your redirect_uri is identical to the one you used in the OAuth dialog request"}
	default:
		issued.used = true
	}
	codesLock.Unlock()
	if codeErr != nil {
		return codeErr.Send(c)
	}

	token := models.AccessToken{Token: "EAA" + randomString(150)}
	err := DB.Create(&token).Error
	if err != nil {
		return err
	}

	// Business integration system user tokens do not expire, so there is no expires_in.
	return c.JSON(fiber.Map{
		"access_token": token.Token,
		"token_type":   "bearer",
	})
}

// DebugToken https://developers.facebook.com/docs/graph-api/reference/debug_token/
// Embedded Signup tokens belong to the business integration system user Meta makes for the business
// and app, so they report type SYSTEM_USER, never expire, and carry the shared WABA in granular_scopes.
func DebugToken(c *fiber.Ctx) error {
	input := c.Query("input_token")
	if input == "" {
		return graph.Error{Code: 100, Message: "(#100) The parameter input_token is required"}.Send(c)
	}

	var issuedAt *time.Time
	var revoked bool
	if input != state.GraphToken.Get() {
		issued, err := models.FindAccessToken(input)
		if err != nil {
			return err
		}
		if issued == nil {
			return c.JSON(fiber.Map{"data": fiber.Map{
				"error":    fiber.Map{"code": 190, "message": "Invalid OAuth access token."},
				"is_valid": false,
				"scopes":   []string{},
			}})
		}
		issuedAt = &issued.CreatedAt
		revoked = issued.RevokedAt != nil
	}

	data := fiber.Map{
		"app_id":                 state.AppID.Get(),
		"type":                   "SYSTEM_USER",
		"application":            "whatsapp-dev",
		"data_access_expires_at": 0,
		"expires_at":             0,
		"is_valid":               !revoked,
		"user_id":                systemUserID(),
	}
	if issuedAt != nil {
		data["issued_at"] = issuedAt.Unix()
	}
	if revoked {
		data["error"] = fiber.Map{
			"code":    190,
			"message": "Error validating access token: The user has not authorized application " + state.AppID.Get() + ".",
			"subcode": 458,
		}
		data["scopes"] = []string{}
	} else {
		wabaIDs := []string{state.WabaID.Get()}
		data["scopes"] = []string{"whatsapp_business_management", "whatsapp_business_messaging"}
		data["granular_scopes"] = []fiber.Map{
			{"scope": "whatsapp_business_management", "target_ids": wabaIDs},
			{"scope": "whatsapp_business_messaging", "target_ids": wabaIDs},
		}
	}
	return c.JSON(fiber.Map{"data": data})
}

func systemUserID() string {
	sum := sha256.Sum256([]byte(state.AppID.Get() + "|" + state.BusinessID.Get()))
	return fmt.Sprintf("1%014d", binary.BigEndian.Uint64(sum[:8])%1e14)
}
