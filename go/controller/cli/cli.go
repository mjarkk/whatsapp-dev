// Package cli is a plain text API for curl and coding agents, documented at GET /docs. Bodies are read
// raw whatever content type curl sends, so `curl -d 'Hello' …/cli/31612345678` is a whole request.
package cli

import (
	_ "embed"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/mjarkk/whatsapp-dev/go/controller/account"
	"github.com/mjarkk/whatsapp-dev/go/controller/conversations"
	"github.com/mjarkk/whatsapp-dev/go/controller/signup"
	"github.com/mjarkk/whatsapp-dev/go/controller/templates"
	"github.com/mjarkk/whatsapp-dev/go/controller/websocket"
	. "github.com/mjarkk/whatsapp-dev/go/db"
	"github.com/mjarkk/whatsapp-dev/go/lib/onboarding"
	"github.com/mjarkk/whatsapp-dev/go/lib/webhook"
	"github.com/mjarkk/whatsapp-dev/go/models"
	"github.com/mjarkk/whatsapp-dev/go/state"
	"github.com/mjarkk/whatsapp-dev/go/utils/phonenumber"
	"gorm.io/gorm"
)

// {{base}} in the docs becomes this server's URL. Not text/template: templates in the docs use {{1}}.
//
//go:embed docs.md
var docs string

func Docs(c *fiber.Ctx) error {
	c.Set(fiber.HeaderContentType, "text/markdown; charset=utf-8")
	return c.SendString(strings.ReplaceAll(docs, "{{base}}", c.BaseURL()))
}

func Routes(r fiber.Router) {
	r.Use(errorsAsText)

	r.Get("/info", info)
	r.Get("/conversations", listConversations)

	r.Get("/templates", listTemplates)
	r.Post("/templates/:name", createTemplate)
	r.Delete("/templates/:name", deleteTemplate)
	r.Post("/templates/:name/approve", setTemplateStatus("APPROVED"))
	r.Post("/templates/:name/reject", setTemplateStatus("REJECTED"))

	r.Get("/webhooks", listWebhooks)
	r.Post("/webhooks/verify", verifyWebhook)
	r.Get("/webhooks/:id", showWebhook)

	r.Post("/signup", finishSignup)
	r.Post("/disconnect", disconnect)
	r.Post("/offboard", offboard)
	r.Post("/meta-unreachable", metaUnreachable)
	r.Post("/reset", reset)

	// Only digits, so a mistyped fixed path gets the "no route" error.
	const number = "/:number<regex(\\+?[0-9]+)>"
	r.Get(number, showConversation)
	r.Post(number, customerMessage)
	r.Delete(number, deleteConversation)
	r.Post(number+"/tap", tapButton)
	r.Post(number+"/business-app", businessAppMessage)
	r.Post(number+"/name", setName)
	r.Post(number+"/age", age)
	r.Post(number+"/fail-outgoing", failOutgoing)

	r.Use(func(c *fiber.Ctx) error {
		return fiber.NewError(fiber.StatusNotFound, fmt.Sprintf("no route %s %s, see %s/docs", c.Method(), c.Path(), c.BaseURL()))
	})
}

func errorsAsText(c *fiber.Ctx) error {
	err := c.Next()
	if err == nil {
		return nil
	}
	status := fiber.StatusBadRequest
	var fiberErr *fiber.Error
	if errors.As(err, &fiberErr) {
		status = fiberErr.Code
	}
	return c.Status(status).SendString("error: " + err.Error() + "\n")
}

func reply(c *fiber.Ctx, text string) error {
	return c.SendString(strings.TrimRight(text, "\n") + "\n")
}

func bodyText(c *fiber.Ctx) string {
	return strings.TrimSpace(string(c.Body()))
}

func requiredBodyText(c *fiber.Ctx, what string) (string, error) {
	text := bodyText(c)
	if text == "" {
		return "", fmt.Errorf("missing %s: send it as the body, e.g. curl -d '...'", what)
	}
	return text, nil
}

func onOff(c *fiber.Ctx) (bool, error) {
	switch bodyText(c) {
	case "on":
		return true, nil
	case "off":
		return false, nil
	default:
		return false, errors.New("send on or off as the body, e.g. curl -d on")
	}
}

func conversationsChanged() {
	websocket.SendJSON(fiber.Map{"type": "conversations"})
}

func templatesChanged() {
	websocket.SendJSON(fiber.Map{"type": "templates"})
}

func numberParam(c *fiber.Ctx) (string, error) {
	parsed, err := phonenumber.Parse(c.Params("number"), false)
	if err != nil {
		return "", fmt.Errorf("%q is not a phone number in international format: %w", c.Params("number"), err)
	}
	return parsed.Parsed, nil
}

func findConversation(c *fiber.Ctx) (*models.Conversation, error) {
	number, err := numberParam(c)
	if err != nil {
		return nil, err
	}
	conversation, err := models.FindConversationByNumber(number)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, fiber.NewError(fiber.StatusNotFound, fmt.Sprintf("no conversation with %s, the customer starts one by writing: curl -d 'Hello' %s/cli/%s", number, c.BaseURL(), number))
	}
	return conversation, err
}

func findOrCreateConversation(c *fiber.Ctx) (*models.Conversation, error) {
	number, err := numberParam(c)
	if err != nil {
		return nil, err
	}
	return models.FindOrCreateConversation(number, "")
}

func loadMessages(conversationID uint, fromID uint) ([]models.Message, error) {
	messages := []models.Message{}
	err := DB.Preload("Buttons").
		Where("conversation_id = ? AND id >= ?", conversationID, fromID).
		Order("id").
		Find(&messages).Error
	return messages, err
}

func info(c *fiber.Ctx) error {
	status, err := accountStatus()
	if err != nil {
		return err
	}
	return reply(c, table(append([]string{
		"Graph API base URL", c.BaseURL() + " (instead of https://graph.facebook.com)",
		"Graph token", state.GraphToken.Get(),
		"Phone number", state.PhoneNumber.Get(),
		"Phone number id", state.PhoneNumberID.Get(),
		"WABA id", state.WabaID.Get(),
		"Business id", state.BusinessID.Get(),
		"App id", state.AppID.Get(),
		"App secret", state.AppSecret.Get(),
		"Display name", state.DisplayName.Get(),
		"Webhook URL", state.WebhookURL.Get(),
		"Webhook verify token", state.WebhookVerifyToken.Get(),
	}, status...)...))
}

func listConversations(c *fiber.Ctx) error {
	list := []models.Conversation{}
	err := DB.Preload("Messages", func(db *gorm.DB) *gorm.DB { return db.Order("id") }).Order("id").Find(&list).Error
	if err != nil {
		return err
	}
	if len(list) == 0 {
		return reply(c, fmt.Sprintf("No conversations yet. A customer starts one by writing: curl -d 'Hello' %s/cli/31612345678", c.BaseURL()))
	}

	rows := []string{}
	for _, conversation := range list {
		last := "no messages"
		if n := len(conversation.Messages); n > 0 {
			message := conversation.Messages[n-1]
			count := fmt.Sprintf("%d messages", n)
			if n == 1 {
				count = "1 message"
			}
			last = fmt.Sprintf("%s, last %s %s: %s", count, formatTime(message.Timestamp), sender(message), preview(message))
		}
		rows = append(rows, "+"+conversation.PhoneNumber, conversation.Name(), last)
	}
	return reply(c, columns(3, rows...))
}

func showConversation(c *fiber.Ctx) error {
	conversation, err := findConversation(c)
	if err != nil {
		return err
	}
	conversation.Messages, err = loadMessages(conversation.ID, 0)
	if err != nil {
		return err
	}
	header, err := conversationHeader(conversation)
	if err != nil {
		return err
	}
	return reply(c, header+"\n"+formatMessages(c.BaseURL(), conversation.Messages))
}

const maxWait = 60 * time.Second

// Replies often come as several messages: waiting stops once the business stayed quiet this long.
const replyQuiet = time.Second

// respondSent prints sent and every later message, after waiting for the app's reply on ?wait=<seconds>.
func respondSent(c *fiber.Ctx, sent models.Message) error {
	wait := time.Duration(c.QueryInt("wait")) * time.Second
	wait = min(wait, maxWait)
	replied := wait <= 0
	if !replied {
		var err error
		replied, err = waitForReplies(sent, wait)
		if err != nil {
			return err
		}
	}

	messages, err := loadMessages(sent.ConversationID, sent.ID)
	if err != nil {
		return err
	}
	text := formatMessages(c.BaseURL(), messages)
	if !replied {
		text += fmt.Sprintf("\nNo reply from the business within %s.", wait)
	}
	return reply(c, text)
}

func waitForReplies(sent models.Message, wait time.Duration) (bool, error) {
	deadline := time.Now().Add(wait)
	var lastID uint
	var lastChange time.Time
	for {
		var latest uint
		err := DB.Model(&models.Message{}).
			Where("conversation_id = ? AND id > ? AND direction = ? AND source = ?", sent.ConversationID, sent.ID, models.DirectionIn, models.SourceAPI).
			Select("COALESCE(MAX(id), 0)").
			Scan(&latest).Error
		if err != nil {
			return false, err
		}
		if latest != lastID {
			lastID = latest
			lastChange = time.Now()
		}
		if lastID != 0 && time.Since(lastChange) >= replyQuiet {
			return true, nil
		}
		if time.Now().After(deadline) {
			return lastID != 0, nil
		}
		time.Sleep(100 * time.Millisecond)
	}
}

// messageFromBody reads curl -d 'Hello' as a text message and curl -F file=@photo.jpg [-F caption=...]
// as media.
func messageFromBody(c *fiber.Ctx) (models.Message, error) {
	if !strings.HasPrefix(string(c.Request().Header.ContentType()), fiber.MIMEMultipartForm) {
		text, err := requiredBodyText(c, "message")
		return models.Message{Type: models.MessageTypeText, Message: text}, err
	}
	header, err := c.FormFile("file")
	if err != nil {
		return models.Message{}, errors.New("send text with -d 'Hello' and files with -F file=@photo.jpg")
	}
	return conversations.MediaMessage(header, c.FormValue("caption"))
}

func sendMessage(c *fiber.Ctx, fromBusinessApp bool) error {
	message, err := messageFromBody(c)
	if err != nil {
		return err
	}
	conversation, err := findOrCreateConversation(c)
	if err != nil {
		return err
	}
	message, err = conversations.AddMessage(c.BaseURL(), conversation, message, fromBusinessApp)
	if err != nil {
		return err
	}
	return respondSent(c, message)
}

func customerMessage(c *fiber.Ctx) error {
	return sendMessage(c, false)
}

func businessAppMessage(c *fiber.Ctx) error {
	return sendMessage(c, true)
}

func tapButton(c *fiber.Ctx) error {
	text, err := requiredBodyText(c, "button text")
	if err != nil {
		return err
	}
	conversation, err := findConversation(c)
	if err != nil {
		return err
	}
	button := models.MessageButton{}
	err = DB.Where("conversation_id = ? AND text = ?", conversation.ID, text).Order("id DESC").Limit(1).Find(&button).Error
	if err != nil {
		return err
	}
	if button.ID == 0 {
		return fiber.NewError(fiber.StatusNotFound, fmt.Sprintf("no button %q in the conversation with %s", text, conversation.PhoneNumber))
	}
	message, err := conversations.AddMessage(c.BaseURL(), conversation, button.Reply(), false)
	if err != nil {
		return err
	}
	return respondSent(c, message)
}

func setName(c *fiber.Ctx) error {
	name, err := requiredBodyText(c, "profile name")
	if err != nil {
		return err
	}
	number, err := numberParam(c)
	if err != nil {
		return err
	}
	conversation, err := models.FindOrCreateConversation(number, name)
	if err != nil {
		return err
	}
	err = DB.Model(conversation).Update("profile_name", name).Error
	if err != nil {
		return err
	}
	conversationsChanged()
	return reply(c, fmt.Sprintf("+%s is now called %s.", conversation.PhoneNumber, name))
}

func age(c *fiber.Ctx) error {
	hours := 25
	if text := bodyText(c); text != "" {
		var err error
		hours, err = strconv.Atoi(text)
		if err != nil {
			return errors.New("send the number of hours as the body, e.g. curl -d 25")
		}
	}
	conversation, err := findConversation(c)
	if err != nil {
		return err
	}
	err = conversation.Age(hours)
	if err != nil {
		return err
	}
	conversationsChanged()
	header, err := conversationHeader(conversation)
	if err != nil {
		return err
	}
	return reply(c, fmt.Sprintf("The customer's last message is now %d hours old.\n%s", hours, header))
}

func failOutgoing(c *fiber.Ctx) error {
	fail, err := onOff(c)
	if err != nil {
		return err
	}
	conversation, err := findConversation(c)
	if err != nil {
		return err
	}
	err = DB.Model(conversation).Update("fail_outgoing", fail).Error
	if err != nil {
		return err
	}
	conversationsChanged()
	if fail {
		return reply(c, fmt.Sprintf("Messages to +%s now fail with 131026.", conversation.PhoneNumber))
	}
	return reply(c, fmt.Sprintf("Messages to +%s are delivered again.", conversation.PhoneNumber))
}

func deleteConversation(c *fiber.Ctx) error {
	conversation, err := findConversation(c)
	if err != nil {
		return err
	}
	err = models.DeleteConversation(conversation.ID)
	if err != nil {
		return err
	}
	conversationsChanged()
	return reply(c, fmt.Sprintf("Deleted the conversation with +%s.", conversation.PhoneNumber))
}

// templatesNamed returns every language of the template.
func templatesNamed(name string) ([]models.Template, error) {
	list := []models.Template{}
	err := DB.Preload("TemplateCustomButtons").Where("name = ?", name).Order("id").Find(&list).Error
	return list, err
}

func existingTemplatesNamed(name string) ([]models.Template, error) {
	list, err := templatesNamed(name)
	if err == nil && len(list) == 0 {
		err = fiber.NewError(fiber.StatusNotFound, fmt.Sprintf("no template named %q", name))
	}
	return list, err
}

func listTemplates(c *fiber.Ctx) error {
	list := []models.Template{}
	err := DB.Preload("TemplateCustomButtons").Order("name, language").Find(&list).Error
	if err != nil {
		return err
	}
	if len(list) == 0 {
		return reply(c, "No templates.")
	}
	parts := []string{}
	for _, t := range list {
		parts = append(parts, formatTemplate(t))
	}
	return reply(c, strings.Join(parts, "\n"))
}

// formValues reads a repeatable field from a urlencoded (curl -d) or multipart (curl -F) body.
func formValues(c *fiber.Ctx, key string) []string {
	if form, err := c.MultipartForm(); err == nil {
		return form.Value[key]
	}
	values := []string{}
	for _, value := range c.Request().PostArgs().PeekMulti(key) {
		values = append(values, string(value))
	}
	return values
}

func formValue(c *fiber.Ctx, key string) *string {
	values := formValues(c, key)
	if len(values) == 0 {
		return nil
	}
	value := strings.TrimSpace(values[0])
	return &value
}

func createTemplate(c *fiber.Ctx) error {
	body := formValue(c, "body")
	if body == nil || *body == "" {
		return fmt.Errorf("missing body, e.g. curl -d 'body=Hi {{1}}, your order shipped' %s/cli/templates/%s", c.BaseURL(), c.Params("name"))
	}
	template := models.Template{
		Name:   c.Params("name"),
		Header: formValue(c, "header"),
		Body:   *body,
		Footer: formValue(c, "footer"),
	}
	err := template.Validate()
	if err != nil {
		return err
	}

	existing, err := templatesNamed(template.Name)
	if err != nil {
		return err
	}
	for _, t := range existing {
		err = models.DeleteTemplate(t.ID)
		if err != nil {
			return err
		}
	}
	err = DB.Create(&template).Error
	if err != nil {
		return err
	}
	for _, text := range formValues(c, "button") {
		err = template.CreateCustomButton(strings.TrimSpace(text))
		if err != nil {
			return err
		}
	}
	templatesChanged()
	return reply(c, formatTemplate(template))
}

func deleteTemplate(c *fiber.Ctx) error {
	list, err := existingTemplatesNamed(c.Params("name"))
	if err != nil {
		return err
	}
	for _, t := range list {
		err = models.DeleteTemplate(t.ID)
		if err != nil {
			return err
		}
	}
	templatesChanged()
	return reply(c, fmt.Sprintf("Deleted template %s.", c.Params("name")))
}

func setTemplateStatus(status string) fiber.Handler {
	return func(c *fiber.Ctx) error {
		list, err := existingTemplatesNamed(c.Params("name"))
		if err != nil {
			return err
		}
		parts := []string{}
		for _, t := range list {
			err = templates.UpdateStatus(&t, status, bodyText(c))
			if err != nil {
				return err
			}
			parts = append(parts, formatTemplate(t))
		}
		templatesChanged()
		return reply(c, strings.Join(parts, "\n"))
	}
}

func listWebhooks(c *fiber.Ctx) error {
	deliveries := webhook.Deliveries()
	last := c.QueryInt("last", 20)
	if last > 0 && len(deliveries) > last {
		deliveries = deliveries[len(deliveries)-last:]
	}
	if len(deliveries) == 0 {
		return reply(c, "No webhooks sent yet.")
	}
	rows := []string{}
	for _, d := range deliveries {
		rows = append(rows, deliveryRow(d)...)
	}
	return reply(c, columns(6, rows...))
}

func showWebhook(c *fiber.Ctx) error {
	id, err := strconv.ParseUint(c.Params("id"), 10, 64)
	if err != nil {
		return errors.New("webhook ids are numbers, see " + c.BaseURL() + "/cli/webhooks")
	}
	for _, d := range webhook.Deliveries() {
		if d.ID == id {
			return reply(c, columns(6, deliveryRow(d)...)+"\n"+indentJSON(d.Payload))
		}
	}
	return fiber.NewError(fiber.StatusNotFound, fmt.Sprintf("no webhook #%d, only the newest 500 are kept", id))
}

func verifyWebhook(c *fiber.Ctx) error {
	err := webhook.Validate()
	if err != nil {
		return err
	}
	return reply(c, state.WebhookURL.Get()+" answered the verification challenge.")
}

func finishSignup(c *fiber.Ctx) error {
	shareHistory := true
	switch bodyText(c) {
	case "":
	case "no-history":
		shareHistory = false
	default:
		return errors.New("the body is empty, or no-history to decline sharing the chat history")
	}
	code, err := signup.Finish(shareHistory, "")
	if err != nil {
		return err
	}
	return reply(c, "Embedded Signup finished, the app got PARTNER_ADDED.\n"+table(
		"Code", code,
		"Phone number id", state.PhoneNumberID.Get(),
		"WABA id", state.WabaID.Get(),
		"Business id", state.BusinessID.Get(),
		"Exchange", fmt.Sprintf("%s/v21.0/oauth/access_token?client_id=%s&client_secret=%s&code=%s", c.BaseURL(), state.AppID.Get(), state.AppSecret.Get(), code),
	))
}

func respondAccount(c *fiber.Ctx) error {
	status, err := accountStatus()
	if err != nil {
		return err
	}
	return reply(c, table(status...))
}

func disconnect(c *fiber.Ctx) error {
	err := onboarding.Disconnect(bodyText(c))
	if err != nil {
		return err
	}
	return respondAccount(c)
}

func offboard(c *fiber.Ctx) error {
	err := onboarding.Offboard()
	if err != nil {
		return err
	}
	return respondAccount(c)
}

func metaUnreachable(c *fiber.Ctx) error {
	unreachable, err := onOff(c)
	if err != nil {
		return err
	}
	webhook.SetMetaUnreachable(unreachable)
	websocket.SendJSON(fiber.Map{"type": "account"})
	return respondAccount(c)
}

func reset(c *fiber.Ctx) error {
	err := account.ResetEverything()
	if err != nil {
		return err
	}
	return reply(c, "Deleted all conversations, templates, media and webhooks and undid the onboarding. The hello_world template is back.")
}
