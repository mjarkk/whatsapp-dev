// Package delivery plays the customer's phone for messages the business sends with the API:
// it moves them through sent, delivered and read, or fails them like Meta would.
package delivery

import (
	"fmt"
	"time"

	"github.com/mjarkk/whatsapp-dev/go/controller/websocket"
	. "github.com/mjarkk/whatsapp-dev/go/db"
	"github.com/mjarkk/whatsapp-dev/go/lib/webhook"
	"github.com/mjarkk/whatsapp-dev/go/models"
)

// StepDelay spaces the status webhooks so they usually arrive in order; Meta does not guarantee that either.
var StepDelay = 2 * time.Second

// CustomerServiceWindow is how long after the customer's last message free-form messages are allowed.
const CustomerServiceWindow = 24 * time.Hour

// WindowOpen is false when the customer never wrote or last wrote more than 24 hours ago. Once the
// number onboarded, only customer messages since the last onboarding count; a number that never
// onboarded is a plain Cloud API number, where all of them do.
// https://developers.facebook.com/documentation/business-messaging/whatsapp/embedded-signup/onboarding-business-app-users
func WindowOpen(conversation *models.Conversation) (bool, error) {
	account, err := models.GetAccount()
	if err != nil {
		return false, err
	}
	last, err := conversation.LastCustomerMessageAt()
	if err != nil || last.IsZero() || time.Since(last) >= CustomerServiceWindow {
		return false, err
	}
	// Message timestamps are whole seconds.
	return account.OnboardedAt == nil || last.Unix() >= account.OnboardedAt.Unix(), nil
}

// Track must be called for a stored message the API accepted.
// pricingCategory is the lowercase template category, or "service" for a free-form message.
func Track(message models.Message, conversation *models.Conversation, pricingCategory string) error {
	var failure *webhook.StatusError
	if conversation.FailOutgoing {
		failure = &webhook.ErrUndeliverable
	} else if pricingCategory == "service" {
		open, err := WindowOpen(conversation)
		if err != nil {
			return err
		}
		if !open {
			failure = &webhook.ErrReEngagement
		}
	}

	go func() {
		if failure != nil {
			time.Sleep(StepDelay)
			setStatus(message, "failed", pricingCategory, failure)
			return
		}
		for _, status := range []string{"sent", "delivered", "read"} {
			time.Sleep(StepDelay)
			setStatus(message, status, pricingCategory, nil)
		}
	}()
	return nil
}

func setStatus(message models.Message, status string, pricingCategory string, failure *webhook.StatusError) {
	update := map[string]any{"status": status}
	if failure != nil {
		details := fmt.Sprintf("(#%d) %s", failure.Code, failure.Title)
		update["status_error"] = details
		message.StatusError = &details
	}
	err := DB.Model(&models.Message{}).Where("id = ?", message.ID).Updates(update).Error
	if err != nil {
		fmt.Println("failed to update message status:", err.Error())
		return
	}

	message.Status = status
	websocket.SendMessage(message)

	err = webhook.NotifyStatus(message, status, pricingCategory, failure)
	if err != nil {
		fmt.Println("failed to send status webhook:", err.Error())
	}
}
