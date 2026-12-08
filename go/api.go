package src

import (
	"github.com/gofiber/fiber/v2"
	"github.com/mjarkk/whatsapp-dev/go/controller/account"
	"github.com/mjarkk/whatsapp-dev/go/controller/conversations"
	"github.com/mjarkk/whatsapp-dev/go/controller/templates"
	"github.com/mjarkk/whatsapp-dev/go/controller/webhooks"
	"github.com/mjarkk/whatsapp-dev/go/controller/websocket"
	"github.com/mjarkk/whatsapp-dev/go/lib/webhook"
	"github.com/mjarkk/whatsapp-dev/go/models"
	"github.com/mjarkk/whatsapp-dev/go/state"
)

func apiRoutes(r fiber.Router) {
	r.Use(func(c *fiber.Ctx) error {
		err := c.Next()
		if err == nil {
			return nil
		}

		return c.Status(400).JSON(ErrorResponse{
			Error: err.Error(),
		})
	})

	r.Get("/events", websocket.EventsRoute)

	r.Get("/info", func(c *fiber.Ctx) error {
		return c.JSON(struct {
			GraphToken         string `json:"graphToken"`
			AppSecret          string `json:"appSecret"`
			PhoneNumber        string `json:"phoneNumber"`
			PhoneNumberID      string `json:"phoneNumberID"`
			WebhookURL         string `json:"webhookURL"`
			WebhookVerifyToken string `json:"webhookVerifyToken"`
			AppID              string `json:"appID"`
			WabaID             string `json:"wabaID"`
			BusinessID         string `json:"businessID"`
			DisplayName        string `json:"displayName"`
		}{
			GraphToken:         state.GraphToken.Get(),
			AppSecret:          state.AppSecret.Get(),
			PhoneNumber:        state.PhoneNumber.Get(),
			PhoneNumberID:      state.PhoneNumberID.Get(),
			WebhookURL:         state.WebhookURL.Get(),
			WebhookVerifyToken: state.WebhookVerifyToken.Get(),
			AppID:              state.AppID.Get(),
			WabaID:             state.WabaID.Get(),
			BusinessID:         state.BusinessID.Get(),
			DisplayName:        state.DisplayName.Get(),
		})
	})

	r.Get("/conversations", conversations.Index)
	r.Post("/conversations", conversations.Create)
	r.Post("/conversations/:id", conversations.CreateMessage)
	r.Patch("/conversations/:id", conversations.Update)
	r.Delete("/conversations/:id", conversations.Delete)
	r.Post("/conversations/:id/media", conversations.CreateMediaMessage)
	r.Post("/conversations/:id/age", conversations.Age)
	r.Post("/conversations/:id/btnQuickReply/:btnId", conversations.BtnQuickReply)

	r.Get("/templates", templates.Index)
	r.Post("/templates", templates.Create)
	r.Patch("/templates/:id", templates.Update)
	r.Delete("/templates/:id", templates.Delete)
	r.Post("/templates/:id/status", templates.SetStatus)

	r.Get("/media/:id", func(c *fiber.Ctx) error {
		media, err := models.FindMedia(c.Params("id"))
		if err != nil {
			return err
		}
		c.Set(fiber.HeaderContentType, media.MimeType)
		return c.Send(media.Data)
	})

	r.Get("/account", account.Get)
	r.Post("/account/disconnect", account.Disconnect)
	r.Post("/account/offboard", account.Offboard)
	r.Post("/account/reconnect", account.Reconnect)
	r.Post("/account/meta-unreachable", account.SetMetaUnreachable)

	r.Get("/webhooks", webhooks.Index)
	r.Post("/webhook/test", webhooks.Test)

	r.Post("/reset", func(c *fiber.Ctx) error {
		err := models.Reset()
		if err != nil {
			return err
		}
		webhook.Reset()
		websocket.SendJSON(fiber.Map{"type": "reset"})
		return c.SendStatus(fiber.StatusNoContent)
	})
}
