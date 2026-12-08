package account

import (
	"github.com/gofiber/fiber/v2"
	"github.com/mjarkk/whatsapp-dev/go/controller/websocket"
	"github.com/mjarkk/whatsapp-dev/go/lib/onboarding"
	"github.com/mjarkk/whatsapp-dev/go/lib/webhook"
	"github.com/mjarkk/whatsapp-dev/go/models"
	"github.com/mjarkk/whatsapp-dev/go/state"
)

func Get(c *fiber.Ctx) error {
	account, err := models.GetAccount()
	if err != nil {
		return err
	}
	return c.JSON(fiber.Map{
		"account":         account,
		"disconnected":    account.Disconnected(),
		"metaUnreachable": state.MetaUnreachable.Get(),
		"heldWebhooks":    webhook.HeldCount(),
	})
}

func Disconnect(c *fiber.Ctx) error {
	request := struct {
		Reason string `json:"reason"`
	}{}
	err := c.BodyParser(&request)
	if err != nil {
		return err
	}
	err = onboarding.Disconnect(request.Reason)
	if err != nil {
		return err
	}
	return Get(c)
}

func Offboard(c *fiber.Ctx) error {
	err := onboarding.Offboard()
	if err != nil {
		return err
	}
	return Get(c)
}

func Reconnect(c *fiber.Ctx) error {
	err := onboarding.Onboard(true)
	if err != nil {
		return err
	}
	return Get(c)
}

func SetMetaUnreachable(c *fiber.Ctx) error {
	request := struct {
		Unreachable bool `json:"unreachable"`
	}{}
	err := c.BodyParser(&request)
	if err != nil {
		return err
	}
	webhook.SetMetaUnreachable(request.Unreachable)
	websocket.SendJSON(map[string]string{"type": "account"})
	return Get(c)
}

// ResetEverything deletes all conversations, templates, media and the webhook log and undoes the
// onboarding; identifiers and secrets stay.
func ResetEverything() error {
	err := models.Reset()
	if err != nil {
		return err
	}
	webhook.Reset()
	websocket.SendJSON(fiber.Map{"type": "reset"})
	return nil
}

func Reset(c *fiber.Ctx) error {
	err := ResetEverything()
	if err != nil {
		return err
	}
	return c.SendStatus(fiber.StatusNoContent)
}
