package conversations

import (
	"errors"
	"io"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/mjarkk/whatsapp-dev/go/controller/websocket"
	. "github.com/mjarkk/whatsapp-dev/go/db"
	"github.com/mjarkk/whatsapp-dev/go/lib/webhook"
	"github.com/mjarkk/whatsapp-dev/go/models"
	"github.com/mjarkk/whatsapp-dev/go/utils/phonenumber"
	"gorm.io/gorm"
)

func Index(c *fiber.Ctx) error {
	conversation := []models.Conversation{}
	err := DB.Model(&models.Conversation{}).Preload("Messages.Buttons").Find(&conversation).Error
	if err != nil {
		return err
	}

	return c.JSON(conversation)
}

func Create(c *fiber.Ctx) error {
	request := struct {
		PhoneNumber string `json:"phoneNumber"`
		ProfileName string `json:"profileName"`
		Message     string `json:"message"`
	}{}
	err := c.BodyParser(&request)
	if err != nil {
		return err
	}

	if request.PhoneNumber == "" {
		return errors.New("missing phone number")
	}
	if request.Message == "" {
		return errors.New("missing message")
	}

	parsedPhoneNumber, err := phonenumber.Parse(request.PhoneNumber, true)
	if err != nil {
		return err
	}

	profileName := strings.TrimSpace(request.ProfileName)
	conversation, err := models.FindOrCreateConversation(parsedPhoneNumber.Parsed, profileName)
	if err != nil {
		return err
	}
	if profileName != "" && conversation.ProfileName != profileName {
		err = DB.Model(conversation).Update("profile_name", profileName).Error
		if err != nil {
			return err
		}
	}

	message := models.Message{
		ConversationID: conversation.ID,
		WhatsappID:     parsedPhoneNumber.WhatsappMessageID,
		Direction:      models.DirectionOut,
		Type:           models.MessageTypeText,
		Message:        request.Message,
		Timestamp:      time.Now().Unix(),
	}
	err = DB.Create(&message).Error
	if err != nil {
		return err
	}

	webhook.NotivyMessage(c.BaseURL(), message, false)

	return respondConversation(c, conversation.ID)
}

func getConversationFromParam(c *fiber.Ctx) (*models.Conversation, error) {
	id, err := c.ParamsInt("id")
	if err != nil {
		return nil, err
	}
	if id <= 0 {
		return nil, errors.New("invalid conversation id")
	}

	conversation := &models.Conversation{}
	err = DB.Model(&models.Conversation{}).Preload("Messages.Buttons").First(conversation, id).Error
	return conversation, err
}

func respondConversation(c *fiber.Ctx, id uint) error {
	conversation := models.Conversation{}
	err := DB.Model(&models.Conversation{}).Preload("Messages.Buttons").First(&conversation, id).Error
	if err != nil {
		return err
	}
	return c.JSON(conversation)
}

func addMessage(c *fiber.Ctx, conversation *models.Conversation, message models.Message, fromBusinessApp bool) error {
	message.ConversationID = conversation.ID
	message.WhatsappID = phonenumber.CreateWhatsappID(conversation.PhoneNumber)
	message.Timestamp = time.Now().Unix()
	message.Direction = models.DirectionOut
	if fromBusinessApp {
		message.Direction = models.DirectionIn
		message.Source = models.SourceBusinessApp
		message.Status = "read"
	}

	err := DB.Create(&message).Error
	if err != nil {
		return err
	}

	if fromBusinessApp {
		webhook.NotifyEcho(c.BaseURL(), message)
	} else {
		webhook.NotivyMessage(c.BaseURL(), message, false)
	}

	return respondConversation(c, conversation.ID)
}

func CreateMessage(c *fiber.Ctx) error {
	request := struct {
		Message         string
		FromBusinessApp bool `json:"fromBusinessApp"`
	}{}
	err := c.BodyParser(&request)
	if err != nil {
		return err
	}
	if request.Message == "" {
		return errors.New("missing message")
	}

	conversation, err := getConversationFromParam(c)
	if err != nil {
		return err
	}

	return addMessage(c, conversation, models.Message{
		Type:    models.MessageTypeText,
		Message: request.Message,
	}, request.FromBusinessApp)
}

func CreateMediaMessage(c *fiber.Ctx) error {
	conversation, err := getConversationFromParam(c)
	if err != nil {
		return err
	}

	header, err := c.FormFile("file")
	if err != nil {
		return errors.New("missing file")
	}
	file, err := header.Open()
	if err != nil {
		return err
	}
	defer file.Close()
	data, err := io.ReadAll(file)
	if err != nil {
		return err
	}

	mimeType := header.Header.Get(fiber.HeaderContentType)
	if mimeType == "" {
		mimeType = "application/octet-stream"
	}
	media, err := models.CreateMedia(data, mimeType, header.Filename)
	if err != nil {
		return err
	}

	message := models.Message{
		Type:     models.MessageTypeDocument,
		Message:  c.FormValue("caption"),
		MediaID:  &media.MetaID,
		MimeType: &media.MimeType,
		Filename: &media.Filename,
	}
	if strings.HasPrefix(mimeType, "image/") {
		message.Type = models.MessageTypeImage
		message.Filename = nil
	}

	return addMessage(c, conversation, message, c.FormValue("fromBusinessApp") == "true")
}

func Update(c *fiber.Ctx) error {
	request := struct {
		ProfileName  *string `json:"profileName"`
		FailOutgoing *bool   `json:"failOutgoing"`
	}{}
	err := c.BodyParser(&request)
	if err != nil {
		return err
	}

	conversation, err := getConversationFromParam(c)
	if err != nil {
		return err
	}

	update := map[string]any{}
	if request.ProfileName != nil {
		update["profile_name"] = strings.TrimSpace(*request.ProfileName)
	}
	if request.FailOutgoing != nil {
		update["fail_outgoing"] = *request.FailOutgoing
	}
	err = DB.Model(conversation).Updates(update).Error
	if err != nil {
		return err
	}

	return respondConversation(c, conversation.ID)
}

func Delete(c *fiber.Ctx) error {
	conversation, err := getConversationFromParam(c)
	if err != nil {
		return err
	}
	err = models.DeleteConversation(conversation.ID)
	if err != nil {
		return err
	}
	websocket.SendJSON(fiber.Map{"type": "conversations"})
	return c.SendStatus(fiber.StatusNoContent)
}

// Age lets the 24 hour customer service window expire without waiting.
func Age(c *fiber.Ctx) error {
	request := struct {
		Hours int `json:"hours"`
	}{}
	err := c.BodyParser(&request)
	if err != nil {
		return err
	}
	if request.Hours <= 0 {
		return errors.New("hours must be positive")
	}

	conversation, err := getConversationFromParam(c)
	if err != nil {
		return err
	}
	last, err := conversation.LastCustomerMessageAt()
	if err != nil {
		return err
	}
	if last.IsZero() {
		return errors.New("the customer never wrote in this conversation")
	}

	shift := last.Unix() - time.Now().Add(-time.Duration(request.Hours)*time.Hour).Unix()
	if shift > 0 {
		err = DB.Model(&models.Message{}).
			Where("conversation_id = ?", conversation.ID).
			Update("timestamp", gorm.Expr("timestamp - ?", shift)).Error
		if err != nil {
			return err
		}
	}

	return respondConversation(c, conversation.ID)
}

func BtnQuickReply(c *fiber.Ctx) error {
	conversation, err := getConversationFromParam(c)
	if err != nil {
		return err
	}

	btnID, err := c.ParamsInt("btnId")
	if err != nil {
		return err
	}
	button := &models.MessageButton{}
	err = DB.Model(&models.MessageButton{}).First(button, btnID).Error
	if err != nil {
		return err
	}
	if button.ConversationID != conversation.ID {
		return errors.New("button does not belong to conversation")
	}

	return addMessage(c, conversation, models.Message{
		Type:    models.MessageTypeButton,
		Message: button.Text,
		Payload: button.Payload,
	}, false)
}
