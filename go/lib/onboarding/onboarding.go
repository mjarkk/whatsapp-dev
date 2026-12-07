// Package onboarding connects and disconnects the mocked WhatsApp Business app number to the app (coexistence).
package onboarding

import (
	"time"

	"github.com/mjarkk/whatsapp-dev/go/controller/websocket"
	"github.com/mjarkk/whatsapp-dev/go/lib/webhook"
	"github.com/mjarkk/whatsapp-dev/go/models"
)

// Onboard is what finishing Embedded Signup does: the number is connected again and the
// one-time contacts and history syncs become available for 24 hours.
func Onboard(shareHistory bool) error {
	account, err := models.GetAccount()
	if err != nil {
		return err
	}
	now := time.Now()
	account.OnboardedAt = &now
	account.DisconnectedAt = nil
	account.DisconnectedReason = ""
	account.ShareHistory = shareHistory
	account.HistorySyncedAt = nil
	account.StateSyncedAt = nil
	err = account.Save()
	if err != nil {
		return err
	}

	websocket.SendJSON(map[string]string{"type": "account"})
	return webhook.NotifyPartnerEvent("PARTNER_ADDED", nil)
}

// DisconnectReasons maps each disconnection_info.reason Meta documents to its initiated_by.
// https://developers.facebook.com/documentation/business-messaging/whatsapp/webhooks/reference/account_update
var DisconnectReasons = map[string]string{
	"ACCOUNT_DISCONNECTED": "USER",
	"BUSINESS_DOWNGRADE":   "USER",
	"CHANGE_NUMBER":        "USER",
	"COMPANION_INACTIVITY": "SYSTEM",
	"PRIMARY_INACTIVITY":   "SYSTEM",
	"USER_RE_REGISTERED":   "USER",
}

// Disconnect offboards the number. An empty reason is the business tapping "Disconnect" in the
// WhatsApp Business app, for which Meta sends PARTNER_REMOVED without disconnection_info.
// Tokens from Embedded Signup are revoked; the static token keeps working for non phone number calls.
func Disconnect(reason string) error {
	var disconnection *webhook.Disconnection
	if reason != "" {
		disconnection = &webhook.Disconnection{Reason: reason, InitiatedBy: DisconnectReasons[reason]}
	}

	account, err := models.GetAccount()
	if err != nil {
		return err
	}
	now := time.Now()
	account.DisconnectedAt = &now
	account.DisconnectedReason = reason
	err = account.Save()
	if err != nil {
		return err
	}
	err = models.RevokeAccessTokens()
	if err != nil {
		return err
	}

	websocket.SendJSON(map[string]string{"type": "account"})
	return webhook.NotifyPartnerEvent("PARTNER_REMOVED", disconnection)
}
