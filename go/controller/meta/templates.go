package meta

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"github.com/gofiber/fiber/v2"
	"github.com/mjarkk/whatsapp-dev/go/controller/websocket"
	. "github.com/mjarkk/whatsapp-dev/go/db"
	"github.com/mjarkk/whatsapp-dev/go/lib/graph"
	"github.com/mjarkk/whatsapp-dev/go/models"
)

// Template management: https://developers.facebook.com/documentation/business-messaging/whatsapp/templates/template-management

type templateComponent struct {
	Type    string `json:"type"`
	Format  string `json:"format,omitempty"`
	Text    string `json:"text,omitempty"`
	Example any    `json:"example,omitempty"`
	Buttons []struct {
		Type string `json:"type"`
		Text string `json:"text"`
	} `json:"buttons,omitempty"`
}

var templateNameRegex = regexp.MustCompile(`^[a-z0-9_]{1,512}$`)

func invalidTemplate(c *fiber.Ctx, userMsg string) error {
	return graph.Error{
		Code:      100,
		Message:   "Invalid parameter",
		UserTitle: "Invalid parameter",
		UserMsg:   userMsg,
	}.Send(c)
}

func CreateTemplate(c *fiber.Ctx) error {
	body := struct {
		Name       string              `json:"name"`
		Language   string              `json:"language"`
		Category   string              `json:"category"`
		Components []templateComponent `json:"components"`
	}{}
	err := c.BodyParser(&body)
	if err != nil {
		return graph.CustomError(c, "(#100) Invalid parameter", err.Error())
	}

	if !templateNameRegex.MatchString(body.Name) {
		return invalidTemplate(c, "Template name can only contain lowercase alphanumeric characters and underscores.")
	}
	if body.Language == "" {
		return graph.CustomError(c, "(#100) The parameter language is required.")
	}
	category := strings.ToUpper(body.Category)
	switch category {
	case "MARKETING", "UTILITY", "AUTHENTICATION":
	default:
		return graph.CustomError(c, "(#100) Param category must be one of {AUTHENTICATION, MARKETING, UTILITY}")
	}

	template := models.Template{
		Name:     body.Name,
		Language: body.Language,
		Category: category,
		Status:   "PENDING",
	}
	buttons := []string{}
	for _, component := range body.Components {
		switch strings.ToUpper(component.Type) {
		case "HEADER":
			if format := strings.ToUpper(component.Format); format != "" && format != "TEXT" {
				return invalidTemplate(c, "whatsapp-dev only supports TEXT headers.")
			}
			header := component.Text
			template.Header = &header
		case "BODY":
			template.Body = component.Text
		case "FOOTER":
			footer := component.Text
			template.Footer = &footer
		case "BUTTONS":
			for _, button := range component.Buttons {
				if strings.ToUpper(button.Type) != "QUICK_REPLY" {
					return invalidTemplate(c, "whatsapp-dev only supports QUICK_REPLY buttons.")
				}
				buttons = append(buttons, button.Text)
			}
		default:
			return graph.CustomError(c, "(#100) Param components[type] must be one of {HEADER, BODY, FOOTER, BUTTONS}")
		}
	}
	if template.Body == "" {
		return invalidTemplate(c, "A template needs a BODY component with text.")
	}
	err = template.Validate()
	if err != nil {
		return invalidTemplate(c, err.Error())
	}

	existing := int64(0)
	err = DB.Model(&models.Template{}).Where("name = ? AND language = ?", template.Name, template.Language).Count(&existing).Error
	if err != nil {
		return err
	}
	if existing > 0 {
		return graph.Error{
			Code:      100,
			Subcode:   2388024,
			Message:   "Invalid parameter",
			UserTitle: "Content in This Language Already Exists",
			UserMsg:   fmt.Sprintf("There is already %s content for this template. You can create a new template and try again.", template.Language),
		}.Send(c)
	}

	err = DB.Create(&template).Error
	if err != nil {
		return err
	}
	for _, text := range buttons {
		err = template.CreateCustomButton(text)
		if err != nil {
			return err
		}
	}

	websocket.SendJSON(fiber.Map{"type": "templates"})
	return c.JSON(fiber.Map{
		"id":       strconv.FormatUint(uint64(template.ID), 10),
		"status":   template.Status,
		"category": template.Category,
	})
}

func templateNode(template models.Template) fiber.Map {
	components := []templateComponent{}
	if template.Header != nil {
		components = append(components, templateComponent{Type: "HEADER", Format: "TEXT", Text: *template.Header})
	}
	components = append(components, templateComponent{Type: "BODY", Text: template.Body})
	if template.Footer != nil {
		components = append(components, templateComponent{Type: "FOOTER", Text: *template.Footer})
	}
	if len(template.TemplateCustomButtons) > 0 {
		buttons := templateComponent{Type: "BUTTONS"}
		for _, button := range template.TemplateCustomButtons {
			buttons.Buttons = append(buttons.Buttons, struct {
				Type string `json:"type"`
				Text string `json:"text"`
			}{"QUICK_REPLY", button.Text})
		}
		components = append(components, buttons)
	}

	language := template.Language
	if language == "" {
		language = "en_US"
	}
	return fiber.Map{
		"id":               strconv.FormatUint(uint64(template.ID), 10),
		"name":             template.Name,
		"language":         language,
		"status":           template.Status,
		"category":         template.Category,
		"parameter_format": "POSITIONAL",
		"components":       components,
	}
}

func ListTemplates(c *fiber.Ctx) error {
	query := DB.Model(&models.Template{}).Preload("TemplateCustomButtons")
	if name := c.Query("name"); name != "" {
		query = query.Where("name = ?", name)
	}
	if status := c.Query("status"); status != "" {
		query = query.Where("status = ?", strings.ToUpper(status))
	}
	templates := []models.Template{}
	err := query.Find(&templates).Error
	if err != nil {
		return err
	}

	data := []fiber.Map{}
	for _, template := range templates {
		data = append(data, pickFields(c, templateNode(template), []string{
			"name", "language", "status", "category", "parameter_format", "components",
		}))
	}
	return c.JSON(fiber.Map{"data": data, "paging": paging()})
}

// DeleteTemplate deletes every language of ?name=, or the single template ?hsm_id= when given.
func DeleteTemplate(c *fiber.Ctx) error {
	name := c.Query("name")
	if name == "" {
		return graph.CustomError(c, "(#100) The parameter name is required.")
	}
	query := DB.Where("name = ?", name)
	if id := c.Query("hsm_id"); id != "" {
		query = query.Where("id = ?", id)
	}
	templates := []models.Template{}
	err := query.Find(&templates).Error
	if err != nil {
		return err
	}
	if len(templates) == 0 {
		return graph.CustomError(c, "(#100) Invalid parameter", fmt.Sprintf("Message template %q not found", name))
	}
	for _, template := range templates {
		err = models.DeleteTemplate(template.ID)
		if err != nil {
			return err
		}
	}
	websocket.SendJSON(fiber.Map{"type": "templates"})
	return c.JSON(fiber.Map{"success": true})
}
