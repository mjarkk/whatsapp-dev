// Package meta mocks the Graph API objects around the business number: the phone number, its WhatsApp Business
// Account (WABA), templates and media.
package meta

import (
	"fmt"
	"math/rand"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/mjarkk/whatsapp-dev/go/lib/graph"
	"github.com/mjarkk/whatsapp-dev/go/lib/webhook"
	"github.com/mjarkk/whatsapp-dev/go/models"
	"github.com/mjarkk/whatsapp-dev/go/state"
)

// RequireWaba guards routes with a :wabaId param.
func RequireWaba(c *fiber.Ctx) error {
	if c.Params("wabaId") != state.WabaID.Get() {
		return graph.ErrNodeNotFound(c.Params("wabaId")).Send(c)
	}
	return c.Next()
}

// RequirePhoneNumber guards routes with a :phoneNumberId param.
func RequirePhoneNumber(c *fiber.Ctx) error {
	if c.Params("phoneNumberId") != state.PhoneNumberID.Get() {
		return graph.ErrNodeNotFound(c.Params("phoneNumberId")).Send(c)
	}
	return c.Next()
}

// pickFields applies Graph's ?fields= selection; id is always returned.
func pickFields(c *fiber.Ctx, all fiber.Map, defaults []string) fiber.Map {
	fields := defaults
	if requested := c.Query("fields"); requested != "" {
		fields = strings.Split(requested, ",")
	}
	picked := fiber.Map{"id": all["id"]}
	for _, field := range fields {
		field = strings.TrimSpace(field)
		if value, ok := all[field]; ok {
			picked[field] = value
		}
	}
	return picked
}

// phoneNumber has the fields documented for GET /{phone-number-id}; a coexistence number reports
// is_on_biz_app true with platform_type CLOUD_API.
// https://developers.facebook.com/documentation/business-messaging/whatsapp/embedded-signup/onboarding-business-app-users
func phoneNumber() (fiber.Map, error) {
	account, err := models.GetAccount()
	if err != nil {
		return nil, err
	}

	status, platformType := "CONNECTED", "CLOUD_API"
	if account.Disconnected() {
		status, platformType = "DISCONNECTED", "NOT_APPLICABLE"
	}
	return fiber.Map{
		"id":                       state.PhoneNumberID.Get(),
		"display_phone_number":     state.PhoneNumber.Get(),
		"verified_name":            state.DisplayName.Get(),
		"code_verification_status": "VERIFIED",
		"quality_rating":           "GREEN",
		"platform_type":            platformType,
		"is_on_biz_app":            true,
		"status":                   status,
		"name_status":              "APPROVED",
		"throughput":               fiber.Map{"level": "STANDARD"},
		"messaging_limit_tier":     "TIER_1K",
		"webhook_configuration":    fiber.Map{"application": state.WebhookURL.Get()},
	}, nil
}

var phoneNumberDefaultFields = []string{"display_phone_number", "verified_name", "quality_rating"}

func GetNode(c *fiber.Ctx) error {
	id := c.Params("id")
	switch id {
	case state.PhoneNumberID.Get():
		number, err := phoneNumber()
		if err != nil {
			return err
		}
		return c.JSON(pickFields(c, number, phoneNumberDefaultFields))
	case state.WabaID.Get():
		return c.JSON(pickFields(c, fiber.Map{
			"id":                           id,
			"name":                         state.DisplayName.Get(),
			"currency":                     "EUR",
			"timezone_id":                  "1",
			"message_template_namespace":   "whatsapp_dev_" + id,
			"account_review_status":        "APPROVED",
			"business_verification_status": "verified",
		}, []string{"name", "currency", "timezone_id", "message_template_namespace"}))
	}

	media, err := models.FindMedia(id)
	if err != nil {
		return graph.ErrNodeNotFound(id).Send(c)
	}
	return c.JSON(mediaNode(c, media))
}

// PhoneNumbers https://developers.facebook.com/documentation/business-messaging/whatsapp/solution-providers/manage-phone-numbers
func PhoneNumbers(c *fiber.Ctx) error {
	number, err := phoneNumber()
	if err != nil {
		return err
	}
	return c.JSON(fiber.Map{
		"data": []fiber.Map{pickFields(c, number, []string{
			"verified_name", "code_verification_status", "display_phone_number", "quality_rating",
			"platform_type", "throughput", "webhook_configuration",
		})},
		"paging": paging(),
	})
}

func paging() fiber.Map {
	return fiber.Map{"cursors": fiber.Map{"before": "QVFIUwhatsappdev", "after": "QVFIUwhatsappdev"}}
}

// SubscribedApps https://developers.facebook.com/documentation/business-messaging/whatsapp/reference/whatsapp-business-account/subscribed-apps-api
func SubscribedApps(c *fiber.Ctx) error {
	account, err := models.GetAccount()
	if err != nil {
		return err
	}
	data := []fiber.Map{}
	if account.SubscribedAt != nil {
		data = append(data, fiber.Map{"whatsapp_business_api_data": fiber.Map{
			"id":   state.AppID.Get(),
			"link": "https://www.facebook.com/games/?app_id=" + state.AppID.Get(),
			"name": "WhatsApp Dev app",
		}})
	}
	return c.JSON(fiber.Map{"data": data})
}

func Subscribe(c *fiber.Ctx) error {
	return setSubscribed(c, true)
}

func Unsubscribe(c *fiber.Ctx) error {
	return setSubscribed(c, false)
}

func setSubscribed(c *fiber.Ctx, subscribed bool) error {
	account, err := models.GetAccount()
	if err != nil {
		return err
	}
	account.SubscribedAt = nil
	if subscribed {
		now := time.Now()
		account.SubscribedAt = &now
	}
	err = account.Save()
	if err != nil {
		return err
	}
	return c.JSON(fiber.Map{"success": true})
}

// SyncAppData starts the one-time contacts or history sync of a coexistence number.
// https://developers.facebook.com/documentation/business-messaging/whatsapp/embedded-signup/onboarding-business-app-users#synchronizing-whatsapp-business-app-data
func SyncAppData(c *fiber.Ctx) error {
	body := struct {
		MessagingProduct string `json:"messaging_product"`
		SyncType         string `json:"sync_type"`
	}{}
	err := c.BodyParser(&body)
	if err != nil || body.MessagingProduct != "whatsapp" {
		return graph.CustomError(c, "(#100) The parameter messaging_product is required.")
	}

	account, err := models.GetAccount()
	if err != nil {
		return err
	}
	if account.OnboardedAt == nil || time.Since(*account.OnboardedAt) > 24*time.Hour {
		return graph.Error{
			Code:    2593108,
			Message: "(#2593108) Synchronization request can only be made within 24 hours of onboarding",
			Details: "Synchronization request can only be made within 24 hours of onboarding",
		}.Send(c)
	}

	var syncedAt **time.Time
	var start func() error
	switch body.SyncType {
	case "smb_app_state_sync":
		syncedAt, start = &account.StateSyncedAt, webhook.SendContacts
	case "history":
		baseURL, shared := c.BaseURL(), account.ShareHistory
		syncedAt, start = &account.HistorySyncedAt, func() error { return webhook.SendHistory(baseURL, shared) }
	default:
		return graph.CustomError(c, "(#100) Param sync_type must be one of {SMB_APP_STATE_SYNC, HISTORY}")
	}
	if *syncedAt != nil {
		return graph.Error{
			Code:    2593107,
			Message: "(#2593107) You have exceeded the maximum number of times to call the synchronization api for this phone number.",
			Details: "You have exceeded the maximum number of times to call the synchronization api for this phone number.",
		}.Send(c)
	}

	now := time.Now()
	*syncedAt = &now
	err = account.Save()
	if err != nil {
		return err
	}

	go func() {
		// Meta answers first and streams the sync afterwards.
		time.Sleep(time.Second)
		err := start()
		if err != nil {
			fmt.Println("failed to sync app data:", err.Error())
		}
	}()

	return c.JSON(fiber.Map{
		"messaging_product": "whatsapp",
		"request_id":        fmt.Sprintf("%016x", rand.Uint64()),
	})
}
