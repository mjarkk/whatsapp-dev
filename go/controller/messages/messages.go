package messages

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/mjarkk/whatsapp-dev/go/controller/websocket"
	. "github.com/mjarkk/whatsapp-dev/go/db"
	"github.com/mjarkk/whatsapp-dev/go/lib/delivery"
	"github.com/mjarkk/whatsapp-dev/go/lib/graph"
	"github.com/mjarkk/whatsapp-dev/go/models"
	"github.com/mjarkk/whatsapp-dev/go/utils/phonenumber"
)

func Create(c *fiber.Ctx) error {
	c.Response().Header.Set("facebook-api-version", "v18.0")

	mediaType, _, _ := strings.Cut(c.Get(fiber.HeaderContentType), ";")
	if strings.ToLower(strings.TrimSpace(mediaType)) != "application/json" {
		return graph.AuthError(c, graph.AuthTokenInvalidContentType)
	}

	// Validate request content

	bodyBytes := c.Body()
	body := struct {
		MessagingProduct string           `json:"messaging_product"`
		To               string           `json:"to"`
		Type             string           `json:"type"` // "template", "text"
		Template         *TemplateOptions `json:"template"`
		Text             *TextOptions     `json:"text"`
		Image            *MediaOptions    `json:"image"`
		Document         *MediaOptions    `json:"document"`
	}{}
	err := json.Unmarshal(bodyBytes, &body)
	if err != nil {
		return customError(c, "(#100) The parameter messaging_product is required.", "Invalid JSON, err: "+err.Error())
	}
	if body.To == "" {
		return customError(c, "The parameter to is required.")
	}
	if strings.ToLower(body.MessagingProduct) != "whatsapp" {
		messagingProductJSON, _ := json.Marshal(body.MessagingProduct)
		messagingProductJSONStr := string(messagingProductJSON)
		errMsg := fmt.Sprintf("(#100) Param messaging_product must be one of {WHATSAPP} - got %s.", messagingProductJSONStr)
		return customError(c, errMsg)
	}

	to, err := phonenumber.Parse(body.To, false)
	if err != nil {
		return graph.AuthError(c, graph.RecipientPhoneNumberNotAllowed)
	}

	switch strings.ToLower(body.Type) {
	case "", "text":
		if body.Text == nil {
			return customError(c, "(#100) Invalid parameter", "Parameter 'text' is mandatory for type 'text'")
		}
		return handleSendTextMessage(c, *body.Text, to)
	case "template":
		if body.Template == nil {
			return customError(c, "(#100) Invalid parameter", "Parameter 'template' is mandatory for type 'template'")
		}
		return handleSendTemplateMessage(c, *body.Template, to)
	case "image":
		if body.Image == nil {
			return customError(c, "(#100) Invalid parameter", "Parameter 'image' is mandatory for type 'image'")
		}
		return handleSendMediaMessage(c, models.MessageTypeImage, *body.Image, to)
	case "document":
		if body.Document == nil {
			return customError(c, "(#100) Invalid parameter", "Parameter 'document' is mandatory for type 'document'")
		}
		return handleSendMediaMessage(c, models.MessageTypeDocument, *body.Document, to)
	default:
		return customError(c, "(#100) Invalid parameter", "Parameter 'type' must be one of {TEXT, TEMPLATE, IMAGE, DOCUMENT}")
	}
}

type TextOptions struct {
	Body string `json:"body"`
}

func handleSendTextMessage(c *fiber.Ctx, text TextOptions, to *phonenumber.ParsedPhoneNumber) error {
	if text.Body == "" {
		return customError(c, "(#100) The parameter text['body'] is required.")
	}

	conversation, err := models.FindConversationByNumber(to.Parsed)
	if err != nil {
		return graph.AuthError(c, graph.RecipientPhoneNumberNotAllowed)
	}

	return acceptMessage(c, to, conversation, &models.Message{
		Type:    models.MessageTypeText,
		Message: text.Body,
	}, "service")
}

type MediaOptions struct {
	ID       string `json:"id"`
	Link     string `json:"link"`
	Caption  string `json:"caption"`
	Filename string `json:"filename"`
}

func handleSendMediaMessage(c *fiber.Ctx, messageType models.MessageType, options MediaOptions, to *phonenumber.ParsedPhoneNumber) error {
	param := string(messageType)
	if (options.ID == "") == (options.Link == "") {
		return customError(c, "(#100) Invalid parameter", fmt.Sprintf("Exactly one of %s['id'] or %s['link'] is required", param, param))
	}

	message := &models.Message{
		Type:    messageType,
		Message: options.Caption,
	}
	if options.Filename != "" {
		message.Filename = &options.Filename
	}
	if options.ID != "" {
		media, err := models.FindMedia(options.ID)
		if err != nil {
			return customError(c, fmt.Sprintf("(#100) Param %s['id'] is not a valid whatsapp business account media attachment ID", param))
		}
		message.MediaID = &media.MetaID
		message.MimeType = &media.MimeType
		if message.Filename == nil && media.Filename != "" {
			message.Filename = &media.Filename
		}
	} else {
		message.MediaLink = &options.Link
	}

	conversation, err := models.FindConversationByNumber(to.Parsed)
	if err != nil {
		return graph.AuthError(c, graph.RecipientPhoneNumberNotAllowed)
	}

	return acceptMessage(c, to, conversation, message, "service")
}

// pricingCategory is the lowercase template category, or "service" for free-form messages.
func acceptMessage(c *fiber.Ctx, to *phonenumber.ParsedPhoneNumber, conversation *models.Conversation, message *models.Message, pricingCategory string) error {
	message.ConversationID = conversation.ID
	message.WhatsappID = to.WhatsappMessageID
	message.Direction = models.DirectionIn
	message.Status = "accepted"
	message.Timestamp = time.Now().Unix()
	for idx := range message.Buttons {
		message.Buttons[idx].ConversationID = conversation.ID
	}
	err := DB.Create(message).Error
	if err != nil {
		return customError(c, "(#100) WhatsApp-Dev Error creating message", err.Error())
	}

	websocket.SendMessage(*message)

	err = delivery.Track(*message, conversation, pricingCategory)
	if err != nil {
		return err
	}

	// message_status is only part of the response for template messages.
	responseMessage := fiber.Map{"id": message.WhatsappID}
	if message.Type == models.MessageTypeTemplate {
		responseMessage["message_status"] = "accepted"
	}
	return c.JSON(fiber.Map{
		"messaging_product": "whatsapp",
		"contacts": []fiber.Map{{
			"input": to.Original,
			"wa_id": to.Parsed,
		}},
		"messages": []fiber.Map{responseMessage},
	})
}

type TemplateOptions struct {
	Name     string `json:"name"` // "hello_world",
	Language struct {
		Code   string `json:"code"`   // "en_US", "en"
		Policy string `json:"policy"` // "deterministic"
	} `json:"language"` // { "code": "en_US" }
	Components []TemplateComponent `json:"components"`
}

type TemplateComponent struct {
	Type       string `json:"type"`     // "body", "button"
	SubType    string `json:"sub_type"` // "quick_reply" (in case of button)
	Index      string `json:"index"`    // "0" (in case of button)
	Parameters []struct {
		Type    string `json:"type"`    // "header", "text", "payload"
		Payload string `json:"payload"` // "hello_world" (in case of payload)
		Text    string `json:"text"`    // "Hello World" (in case of text)
	} `json:"parameters"`
}

func handleSendTemplateMessage(c *fiber.Ctx, template TemplateOptions, to *phonenumber.ParsedPhoneNumber) error {
	if template.Language.Code == "" {
		return customError(c, "(#100) The parameter template['language']['code'] is required.")
	}
	switch strings.ToLower(template.Language.Policy) {
	case "", "deterministic":
		// In case the policy is not set or the value is uppercased
		template.Language.Policy = "deterministic"
	default:
		return customError(c, "(#100) The parameter template['language']['policy'] must be one of {DETERMINISTIC}.")
	}

	msgTemplate := models.Template{}
	err := DB.Model(&models.Template{}).
		Where("name = ? AND (language = ? OR language = '' OR language IS NULL) AND status = ?", template.Name, template.Language.Code, "APPROVED").
		Preload("TemplateCustomButtons").
		First(&msgTemplate).Error
	if err != nil {
		return graph.Error{
			Status:  404,
			Code:    132001,
			Message: "(#132001) Template name does not exist in the translation",
			Details: fmt.Sprintf("template name (%s) does not exist in %s", template.Name, template.Language.Code),
		}.Send(c)
	}

	var requestBodyVariables []string
	var requestHeaderVariables []string
	var buttons []TemplateComponent
	for idx, component := range template.Components {
		switch component.Type {
		case "button":
			buttons = append(buttons, component)
		case "body":
			if requestBodyVariables != nil {
				return customError(c, "There can be at max 1 body component")
			}
			for j, parameter := range component.Parameters {
				if strings.ToLower(parameter.Type) != "text" {
					msg := fmt.Sprintf("Param template['components'][%d]['parameters'][%d]['type'] must be one of {TEXT}", idx, j)
					return customError(c, msg)
				}
				if invalidParamText(parameter.Text) {
					return errInvalidParamText.Send(c)
				}
				requestBodyVariables = append(requestBodyVariables, parameter.Text)
			}
		case "header":
			if requestHeaderVariables != nil {
				return customError(c, "There can be at max 1 header component")
			}
			for j, parameter := range component.Parameters {
				if strings.ToLower(parameter.Type) != "text" {
					msg := fmt.Sprintf("Param template['components'][%d]['parameters'][%d]['type'] must be one of {TEXT}", idx, j)
					return customError(c, msg)
				}
				if invalidParamText(parameter.Text) {
					return errInvalidParamText.Send(c)
				}
				requestHeaderVariables = append(requestHeaderVariables, parameter.Text)
			}
		}
	}

	header := msgTemplate.Header
	body := msgTemplate.Body
	footer := msgTemplate.Footer

	templateBodyVariables := models.Variables(body)
	if len(templateBodyVariables) > 0 {
		if len(requestBodyVariables) != len(templateBodyVariables) {
			msg := "(#132000) Number of parameters does not match the expected number of params"
			detials := fmt.Sprintf(
				"body: number of localizable_params (%d) does not match the expected number of params (%d)",
				len(requestBodyVariables),
				len(templateBodyVariables),
			)
			return customError(c, msg, detials)
		}

		body = models.ReplaceVariables(body, requestBodyVariables)
	}

	if msgTemplate.Header != nil {
		templateHeaderVariables := models.Variables(*msgTemplate.Header)
		if len(templateHeaderVariables) > 0 {
			if len(requestHeaderVariables) != len(templateHeaderVariables) {
				msg := "(#132000) Number of parameters does not match the expected number of params"
				detials := fmt.Sprintf(
					"header: number of localizable_params (%d) does not match the expected number of params (%d)",
					len(requestHeaderVariables),
					len(templateHeaderVariables),
				)
				return customError(c, msg, detials)
			}

			newHeader := models.ReplaceVariables(*header, requestHeaderVariables)
			header = &newHeader
		}
	}

	if len(msgTemplate.TemplateCustomButtons) != len(buttons) {
		msg := "(#132000) Number of parameters does not match the expected number of params"
		details := fmt.Sprintf(
			"number of buttons (%d) does not match the expected number of params (%d)",
			len(buttons),
			len(msgTemplate.TemplateCustomButtons),
		)
		return customError(c, msg, details)
	}

	messageButtons := []models.MessageButton{}
	if buttons != nil {
		type ButtonPayload struct {
			Seen    bool
			Payload string
		}

		buttonsPayload := make([]ButtonPayload, len(buttons))

		for idx, button := range buttons {
			prefix := fmt.Sprintf("template['components'][%d]", idx)

			if button.Index == "" {
				return customError(c, fmt.Sprintf("Param %s['index'] is required", prefix))
			}
			if button.SubType == "" {
				return customError(c, fmt.Sprintf("Param %s['sub_type'] is required", prefix))
			}
			if button.SubType != "quick_reply" {
				return customError(c, fmt.Sprintf("Param %s['sub_type'] must be one of {QUICK_REPLY}", prefix))
			}

			switch len(button.Parameters) {
			case 0:
				return customError(c, fmt.Sprintf("Param %s['parameters'] is required", prefix))
			case 1:
				// continue
			default:
				return customError(c, fmt.Sprintf("Param %s['parameters'] must have at max 1 element", prefix))
			}
			firstParam := button.Parameters[0]
			if firstParam.Type == "" {
				return customError(c, fmt.Sprintf("Param %s['parameters'][0]['type'] is required", prefix))
			}
			if firstParam.Type != "payload" {
				return customError(c, fmt.Sprintf("Param %s['parameters'][0]['type'] must be one of {PAYLOAD}", prefix))
			}
			if firstParam.Payload == "" {
				return customError(c, fmt.Sprintf("Param %s['parameters'][0]['payload'] is required", prefix))
			}

			buttonIndex, err := strconv.Atoi(button.Index)
			if err != nil {
				return customError(c, fmt.Sprintf("Param %s['index'] must be a number", prefix))
			}
			if buttonIndex < 0 || buttonIndex >= len(buttonsPayload) {
				return customError(c, fmt.Sprintf("Param %s['index'] must be between 0 and %d", prefix, len(buttonsPayload)-1))
			}

			buttonsPayload[buttonIndex] = ButtonPayload{
				Seen:    true,
				Payload: firstParam.Payload,
			}

		}

		for idx, btn := range buttonsPayload {
			if !btn.Seen {
				return customError(c, fmt.Sprintf("Button with index %d missing", idx))
			}
			messageButtons = append(messageButtons, models.MessageButton{
				Text:    msgTemplate.TemplateCustomButtons[idx].Text,
				Payload: &btn.Payload,
			})
		}

	}

	// Templates can be sent to everyone, also outside the customer service window.
	conversation, err := models.FindOrCreateConversation(to.Parsed, "")
	if err != nil {
		return err
	}

	return acceptMessage(c, to, conversation, &models.Message{
		Type:          models.MessageTypeTemplate,
		HeaderMessage: header,
		Message:       body,
		FooterMessage: footer,
		Buttons:       messageButtons,
	}, strings.ToLower(msgTemplate.Category))
}

// Meta answers errInvalidParamText at send time from Graph v23.0; whatsapp-dev does on every version.
// https://developers.facebook.com/documentation/business-messaging/whatsapp/templates/template-management
var errInvalidParamText = graph.Error{
	Code:    132018,
	Message: "(#132018) There was an issue with the parameters in your template.",
	Details: "Param text cannot have new-line/tab characters or more than 4 consecutive spaces",
}

func invalidParamText(text string) bool {
	return strings.ContainsAny(text, "\n\t") || strings.Contains(text, "     ")
}

var customError = graph.CustomError
