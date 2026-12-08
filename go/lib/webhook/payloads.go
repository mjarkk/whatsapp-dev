package webhook

import (
	"errors"
	"strconv"
	"strings"
	"time"

	. "github.com/mjarkk/whatsapp-dev/go/db"
	"github.com/mjarkk/whatsapp-dev/go/models"
	"github.com/mjarkk/whatsapp-dev/go/state"
)

// Payload shapes come from the webhook reference pages under
// https://developers.facebook.com/documentation/business-messaging/whatsapp/webhooks/reference/

func contact(conversation *models.Conversation) M {
	return M{
		"profile": M{"name": conversation.Name()},
		"wa_id":   conversation.PhoneNumber,
		"user_id": conversation.UserID,
	}
}

func timestamp(unix int64) string {
	return strconv.FormatInt(unix, 10)
}

// baseURL is where media urls point to; Meta added the url to incoming media payloads next to the id.
func content(message models.Message, baseURL string) M {
	switch message.WebhookType() {
	case models.MessageTypeButton:
		return M{"payload": *message.Payload, "text": message.Message}
	case models.MessageTypeImage, models.MessageTypeDocument:
		media := M{}
		if message.Message != "" {
			media["caption"] = message.Message
		}
		if message.MediaID != nil {
			if stored, err := models.FindMedia(*message.MediaID); err == nil {
				media["mime_type"] = stored.MimeType
				media["sha256"] = stored.Sha256
				media["id"] = stored.MetaID
				media["url"] = stored.URL(baseURL)
				if message.WebhookType() == models.MessageTypeDocument {
					media["filename"] = stored.Filename
				}
			}
		} else if message.MediaLink != nil {
			media["link"] = *message.MediaLink
		}
		return media
	default:
		return M{"body": message.Message}
	}
}

func loadConversation(id uint) (*models.Conversation, error) {
	conversation := &models.Conversation{}
	err := DB.First(conversation, id).Error
	if err != nil {
		return nil, err
	}
	return conversation, conversation.EnsureUserID()
}

// NotivyMessage sends a message the customer wrote to the business.
// https://developers.facebook.com/documentation/business-messaging/whatsapp/webhooks/reference/messages/text
func NotivyMessage(baseURL string, message models.Message, awaitResponse bool) error {
	conversation, err := loadConversation(message.ConversationID)
	if err != nil {
		return err
	}

	messageType := message.WebhookType()
	return sendForNumber("messages", M{
		"contacts": []M{contact(conversation)},
		"messages": []M{{
			"from":              conversation.PhoneNumber,
			"from_user_id":      conversation.UserID,
			"id":                message.WhatsappID,
			"timestamp":         timestamp(message.Timestamp),
			"type":              messageType,
			string(messageType): content(message, baseURL),
		}},
	}, awaitResponse)
}

// NotifyEcho reports a message the business sent from the WhatsApp Business app.
// https://developers.facebook.com/documentation/business-messaging/whatsapp/webhooks/reference/smb_message_echoes
func NotifyEcho(baseURL string, message models.Message) error {
	conversation, err := loadConversation(message.ConversationID)
	if err != nil {
		return err
	}

	messageType := message.WebhookType()
	return sendForNumber("smb_message_echoes", M{
		"contacts": []M{{"wa_id": conversation.PhoneNumber, "user_id": conversation.UserID}},
		"message_echoes": []M{{
			"from":              state.PhoneNumber.Get(),
			"to":                conversation.PhoneNumber,
			"to_user_id":        conversation.UserID,
			"id":                message.WhatsappID,
			"timestamp":         timestamp(message.Timestamp),
			"type":              messageType,
			string(messageType): content(message, baseURL),
		}},
	}, false)
}

type StatusError struct {
	Code    int
	Title   string
	Details string
}

var (
	ErrReEngagement = StatusError{
		Code:    131047,
		Title:   "Re-engagement message",
		Details: "Message failed to send because more than 24 hours have passed since the customer last replied to this number.",
	}
	ErrUndeliverable = StatusError{
		Code:    131026,
		Title:   "Message Undeliverable",
		Details: "Unable to deliver message. Reasons can include: the recipient phone number is not a WhatsApp phone number, or the recipient blocked the business.",
	}
)

// NotifyStatus reports the delivery status of a message the business sent with the API.
// pricingCategory is the lowercase template category, or "service" for a free-form message.
// The conversation object is left out as for v24.0+ webhooks, and pricing goes on sent only (Meta puts it on
// sent or on delivered/read, never both), per https://developers.facebook.com/documentation/business-messaging/whatsapp/webhooks/reference/messages/status
func NotifyStatus(message models.Message, status string, pricingCategory string, statusErr *StatusError) error {
	conversation, err := loadConversation(message.ConversationID)
	if err != nil {
		return err
	}

	statusObj := M{
		"id":           message.WhatsappID,
		"status":       status,
		"timestamp":    timestamp(time.Now().Unix()),
		"recipient_id": conversation.PhoneNumber,
	}
	value := M{"statuses": []M{statusObj}}

	if statusErr != nil {
		statusObj["errors"] = []M{{
			"code":       statusErr.Code,
			"title":      statusErr.Title,
			"message":    statusErr.Title,
			"error_data": M{"details": statusErr.Details},
			"href":       "/documentation/business-messaging/whatsapp/support/error-codes",
		}}
		return sendForNumber("messages", value, false)
	}

	value["contacts"] = []M{contact(conversation)}
	statusObj["recipient_user_id"] = conversation.UserID
	if status == "sent" {
		pricing := M{
			"billable":      true,
			"pricing_model": "PMP",
			"type":          "regular",
			"category":      pricingCategory,
		}
		if pricingCategory == "service" {
			pricing["billable"] = false
			pricing["type"] = "free_customer_service"
			pricing["subtype"] = "free_tier"
		}
		statusObj["pricing"] = pricing
	}
	return sendForNumber("messages", value, false)
}

// SendHistory shares the last 6 months of conversations in the three phases Meta uses
// (day 0-1, day 1-90, day 90-180), or the declined-sharing error. It blocks until every chunk is
// delivered so the chunk with progress 100 comes last.
// https://developers.facebook.com/documentation/business-messaging/whatsapp/webhooks/reference/history
func SendHistory(baseURL string, shared bool) error {
	if !shared {
		return sendForNumber("history", M{"history": []M{{"errors": []M{{
			"code":       2593109,
			"title":      "History sync is turned off by the business from the WhatsApp Business App",
			"message":    "History sync is turned off by the business from the WhatsApp Business App",
			"error_data": M{"details": "History sharing is turned off by the business"},
		}}}}}, false)
	}

	conversations := []models.Conversation{}
	err := DB.Preload("Messages").Find(&conversations).Error
	if err != nil {
		return err
	}

	now := time.Now()
	day := 24 * time.Hour
	phaseStart := []time.Time{now.Add(-day), now.Add(-90 * day), now.Add(-180 * day)}
	phaseOf := func(ts int64) int {
		for phase, start := range phaseStart {
			if !time.Unix(ts, 0).Before(start) {
				return phase
			}
		}
		return -1
	}

	threadsPerPhase := make([][]M, len(phaseStart))
	mediaFollowUps := []M{}
	for idx := range conversations {
		conversation := &conversations[idx]
		err = conversation.EnsureUserID()
		if err != nil {
			return err
		}

		messagesPerPhase := make([][]M, len(phaseStart))
		for _, message := range conversation.Messages {
			phase := phaseOf(message.Timestamp)
			if phase < 0 {
				continue
			}
			item, followUp := historyMessage(conversation, message, baseURL)
			messagesPerPhase[phase] = append(messagesPerPhase[phase], item)
			if followUp != nil {
				mediaFollowUps = append(mediaFollowUps, followUp)
			}
		}

		for phase, messages := range messagesPerPhase {
			if len(messages) == 0 {
				continue
			}
			threadsPerPhase[phase] = append(threadsPerPhase[phase], M{
				"id":       conversation.PhoneNumber,
				"context":  M{"wa_id": conversation.PhoneNumber, "user_id": conversation.UserID},
				"messages": messages,
			})
		}
	}

	for phase, threads := range threadsPerPhase {
		if threads == nil {
			threads = []M{}
		}
		err = sendForNumber("history", M{"history": []M{{
			"metadata": M{
				"phase":       phase,
				"chunk_order": 1,
				"progress":    (phase + 1) * 100 / len(phaseStart),
			},
			"threads": threads,
		}}}, true)
		if !keepSyncing(err) {
			return err
		}
	}

	for _, followUp := range mediaFollowUps {
		err = sendForNumber("history", M{"messages": []M{followUp}}, true)
		if !keepSyncing(err) {
			return err
		}
	}
	return nil
}

// keepSyncing is false when the app cannot be reached; when it rejects one chunk, Meta still sends
// the rest, and the failure is in the delivery log.
func keepSyncing(err error) bool {
	var rejected *ResponseError
	return err == nil || errors.As(err, &rejected)
}

// historyMessage turns media into a media_placeholder; customer media of the last 14 days
// is shared again in a follow-up webhook, as Meta does.
func historyMessage(conversation *models.Conversation, message models.Message, baseURL string) (item M, mediaFollowUp M) {
	fromCustomer := message.Direction == models.DirectionOut
	item = M{
		"from":            state.PhoneNumber.Get(),
		"id":              message.WhatsappID,
		"timestamp":       timestamp(message.Timestamp),
		"history_context": M{"status": historyStatus(message)},
	}
	if fromCustomer {
		item["from"] = conversation.PhoneNumber
		item["from_user_id"] = conversation.UserID
	}

	messageType := message.WebhookType()
	if messageType == models.MessageTypeTemplate {
		messageType = models.MessageTypeText
	}
	if !message.IsMedia() {
		item["type"] = messageType
		item[string(messageType)] = content(message, baseURL)
		return item, nil
	}

	item["type"] = "media_placeholder"
	if !fromCustomer || message.MediaID == nil || time.Since(time.Unix(message.Timestamp, 0)) > 14*24*time.Hour {
		return item, nil
	}
	mediaContent := content(message, baseURL)
	delete(mediaContent, "url")
	return item, M{
		"from":              conversation.PhoneNumber,
		"from_user_id":      conversation.UserID,
		"id":                message.WhatsappID,
		"timestamp":         timestamp(message.Timestamp),
		"type":              messageType,
		string(messageType): mediaContent,
	}
}

// historyStatus uses the uppercase values of the history reference example; the onboarding guide shows them lowercase.
func historyStatus(message models.Message) string {
	if message.Direction == models.DirectionOut {
		return "READ"
	}
	switch message.Status {
	case "sent", "delivered", "read", "failed":
		if message.Status == "failed" {
			return "ERROR"
		}
		return strings.ToUpper(message.Status)
	default:
		return "READ"
	}
}

// SendContacts shares the business app's contact book.
// https://developers.facebook.com/documentation/business-messaging/whatsapp/webhooks/reference/smb_app_state_sync
func SendContacts() error {
	conversations := []models.Conversation{}
	err := DB.Find(&conversations).Error
	if err != nil {
		return err
	}

	contacts := []M{}
	for idx := range conversations {
		conversation := &conversations[idx]
		err = conversation.EnsureUserID()
		if err != nil {
			return err
		}
		fullName := conversation.Name()
		firstName, _, _ := strings.Cut(fullName, " ")
		contacts = append(contacts, M{
			"type": "contact",
			"contact": M{
				"full_name":    fullName,
				"first_name":   firstName,
				"phone_number": conversation.PhoneNumber,
				"user_id":      conversation.UserID,
			},
			"action":   "add",
			"metadata": M{"timestamp": timestamp(time.Now().Unix())},
		})
	}

	return sendForNumber("smb_app_state_sync", M{"state_sync": contacts}, false)
}

type Disconnection struct {
	Reason      string
	InitiatedBy string
}

// NotifyPartnerEvent sends PARTNER_ADDED, or PARTNER_REMOVED with disconnectionInfo for coexistence offboarding.
// Its entry id is the partner's business, not the WABA.
// https://developers.facebook.com/documentation/business-messaging/whatsapp/webhooks/reference/account_update
func NotifyPartnerEvent(event string, disconnection *Disconnection) error {
	value := M{
		"event": event,
		"waba_info": M{
			"waba_id":           state.WabaID.Get(),
			"owner_business_id": state.BusinessID.Get(),
		},
	}
	if disconnection != nil {
		value["disconnection_info"] = M{
			"reason":       disconnection.Reason,
			"initiated_by": disconnection.InitiatedBy,
		}
	}
	return send(state.PartnerBusinessID.Get(), true, "account_update", value, false)
}

// NotifyAccountEvent sends ACCOUNT_OFFBOARDED or ACCOUNT_RECONNECTED. Unlike the partner events their
// entry id is the WABA and the value holds nothing but the event.
// https://developers.facebook.com/documentation/business-messaging/whatsapp/webhooks/reference/account_update
func NotifyAccountEvent(event string) error {
	return send(state.WabaID.Get(), true, "account_update", M{"event": event}, false)
}

// NotifyTemplateStatus https://developers.facebook.com/documentation/business-messaging/whatsapp/webhooks/reference/message_template_status_update
func NotifyTemplateStatus(template models.Template) error {
	reason := template.RejectedReason
	if reason == "" {
		reason = "NONE"
	}
	return send(state.WabaID.Get(), true, "message_template_status_update", M{
		"event":                     template.Status,
		"message_template_id":       template.ID,
		"message_template_name":     template.Name,
		"message_template_language": template.Language,
		"reason":                    reason,
		"message_template_category": template.Category,
	}, false)
}
