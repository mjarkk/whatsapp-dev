// Package graph holds what every mocked Graph API endpoint shares: Meta's error envelope, token checks and the outage switch.
//
// Error shapes follow https://developers.facebook.com/documentation/business-messaging/whatsapp/support/error-codes
package graph

import (
	"crypto/rand"
	"encoding/base64"
	"errors"
	"fmt"
	"strconv"
	"strings"

	"github.com/gofiber/fiber/v2"
	"github.com/mjarkk/whatsapp-dev/go/models"
	"github.com/mjarkk/whatsapp-dev/go/state"
)

type ErrorKind uint8

const (
	AuthTokenMalformed ErrorKind = iota
	AuthTokenInvalidAuthKind
	AuthTokenMissingAuthKind
	AuthTokenCannotBeDecrypted
	AuthTokenInvalidContentType
	RecipientPhoneNumberNotAllowed
)

func ErrValues(kind ErrorKind) (status int, code int, message string) {
	switch kind {
	case AuthTokenMalformed:
		return 400, 190, "Malformed access token"
	case AuthTokenInvalidAuthKind:
		return 401, 190, "Invalid auth type in access token"
	case AuthTokenMissingAuthKind:
		return 400, 190, "Missing authentication header"
	case AuthTokenCannotBeDecrypted:
		return 401, 190, "The access token could not be decrypted"
	case AuthTokenInvalidContentType:
		return 400, 190, "Invalid content type (application/json)"
	case RecipientPhoneNumberNotAllowed:
		return 400, 131030, "(#131030) Recipient phone number not in allowed list"
	default:
		return 400, 102, "Unknown error kind"
	}
}

func AuthError(c *fiber.Ctx, kind ErrorKind) error {
	httpStatusCode, code, message := ErrValues(kind)

	c.Response().Header.Set("www-authenticate", `OAuth "Facebook Platform" "invalid_request" "`+message+`"`)

	return c.Status(httpStatusCode).JSON(fiber.Map{"error": fiber.Map{
		"message":    message,
		"type":       "OAuthException",
		"code":       code,
		"fbtrace_id": TraceID(),
	}})
}

// CustomError is a (#100) style parameter error; details becomes error_data.details.
func CustomError(c *fiber.Ctx, message string, details ...string) error {
	c.Response().Header.Set("www-authenticate", `OAuth "Facebook Platform" "invalid_request" "`+message+`"`)
	return Error{Status: 400, Code: 100, Message: message, Details: strings.Join(details, "")}.Send(c)
}

type Error struct {
	Status    int
	Code      int
	Subcode   int
	Message   string
	Details   string
	UserTitle string
	UserMsg   string
	Transient bool
}

func (e Error) Body() fiber.Map {
	body := fiber.Map{
		"message":    e.Message,
		"type":       "OAuthException",
		"code":       e.Code,
		"fbtrace_id": TraceID(),
	}
	if e.Details != "" {
		body["error_data"] = fiber.Map{"messaging_product": "whatsapp", "details": e.Details}
	}
	if e.Subcode != 0 {
		body["error_subcode"] = e.Subcode
	}
	if e.UserTitle != "" {
		body["error_user_title"] = e.UserTitle
		body["error_user_msg"] = e.UserMsg
	}
	if e.Transient {
		body["is_transient"] = true
	}
	return fiber.Map{"error": body}
}

func (e Error) Send(c *fiber.Ctx) error {
	status := e.Status
	if status == 0 {
		status = 400
	}
	return c.Status(status).JSON(e.Body())
}

func TraceID() string {
	b := make([]byte, 17)
	rand.Read(b)
	return base64.RawURLEncoding.EncodeToString(b)
}

var (
	ErrNotRegistered = Error{
		Code:    133010,
		Message: "(#133010) Account not registered",
		Details: "Phone number not registered on the WhatsApp Business Platform.",
	}
	ErrUnavailable = Error{
		Status:    503,
		Code:      2,
		Message:   "An unexpected error has occurred. Please retry your request later.",
		Transient: true,
	}
)

// ErrNodeNotFound is Graph's answer for an id that does not exist or the token may not see.
func ErrNodeNotFound(id string) Error {
	return Error{
		Code:    100,
		Subcode: 33,
		Message: fmt.Sprintf("Unsupported get request. Object with ID '%s' does not exist, cannot be loaded due to missing permissions, or does not support this operation. Please read the Graph API documentation at https://developers.facebook.com/docs/graph-api", id),
	}
}

// Unreachable makes every Graph endpoint answer as during a Meta outage while the UI switch is on.
func Unreachable(c *fiber.Ctx) error {
	if state.MetaUnreachable.Get() {
		return ErrUnavailable.Send(c)
	}
	return c.Next()
}

// Version accepts any Graph version above v10, like whatsapp-dev always did.
func Version(c *fiber.Ctx) error {
	major, err := strconv.Atoi(strings.Split(c.Params("version"), ".")[0])
	if err != nil {
		return err
	}
	if major <= 10 {
		return errors.New("incorrect facebook grapth api version, only major version higher than 10 are supported")
	}
	return c.Next()
}

func bearerToken(c *fiber.Ctx) (token string, errKind ErrorKind, ok bool) {
	if token := c.Query("access_token"); token != "" {
		return token, 0, true
	}
	header := c.Get(fiber.HeaderAuthorization)
	if header == "" {
		return "", AuthTokenMissingAuthKind, false
	}
	_, token, found := strings.Cut(header, "Bearer ")
	if !found {
		return "", AuthTokenInvalidAuthKind, false
	}
	return token, 0, true
}

// Authenticate accepts the static graph token and tokens issued by the Embedded Signup code exchange.
// Meta also accepts the token as access_token query parameter.
func Authenticate(c *fiber.Ctx) error {
	token, errKind, ok := bearerToken(c)
	if !ok {
		return AuthError(c, errKind)
	}
	if token == state.GraphToken.Get() {
		return c.Next()
	}

	issued, err := models.FindAccessToken(token)
	if err != nil {
		return err
	}
	if issued == nil {
		return AuthError(c, AuthTokenMalformed)
	}
	if issued.RevokedAt != nil {
		return Error{
			Status:  400,
			Code:    190,
			Subcode: 458,
			Message: fmt.Sprintf("Error validating access token: The user has not authorized application %s.", state.AppID.Get()),
		}.Send(c)
	}
	return c.Next()
}

// AuthenticateApp accepts the app access token "{app-id}|{app-secret}", and the static graph token so
// apps configured with only that keep working.
func AuthenticateApp(c *fiber.Ctx) error {
	token, errKind, ok := bearerToken(c)
	if !ok {
		return AuthError(c, errKind)
	}
	if token == state.GraphToken.Get() {
		return c.Next()
	}

	appID, secret, isAppToken := strings.Cut(token, "|")
	switch {
	case isAppToken && appID != state.AppID.Get():
		return Error{Code: 101, Message: "Error validating application. Invalid application ID."}.Send(c)
	case isAppToken && secret != state.AppSecret.Get():
		return Error{Code: 190, Message: "Invalid OAuth access token signature."}.Send(c)
	case isAppToken:
		return c.Next()
	}

	issued, err := models.FindAccessToken(token)
	if err != nil {
		return err
	}
	if issued != nil {
		return Error{Code: 100, Message: "(#100) You must provide an app access token, or a user access token that is an owner or developer of the app"}.Send(c)
	}
	return AuthError(c, AuthTokenMalformed)
}

// RequireRegistered fails phone number calls after the business disconnected the number from the app.
func RequireRegistered(c *fiber.Ctx) error {
	account, err := models.GetAccount()
	if err != nil {
		return err
	}
	if account.Disconnected() {
		return ErrNotRegistered.Send(c)
	}
	return c.Next()
}
