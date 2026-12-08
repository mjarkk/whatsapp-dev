package templates

import (
	"errors"

	"github.com/gofiber/fiber/v2"
	. "github.com/mjarkk/whatsapp-dev/go/db"
	"github.com/mjarkk/whatsapp-dev/go/lib/webhook"
	"github.com/mjarkk/whatsapp-dev/go/models"
)

func Index(c *fiber.Ctx) error {
	templates := []models.Template{}
	err := DB.Model(&models.Template{}).Preload("TemplateCustomButtons").Find(&templates).Error
	if err != nil {
		return err
	}

	return c.JSON(templates)
}

func Create(c *fiber.Ctx) error {
	request := models.Template{}
	err := c.BodyParser(&request)
	if err != nil {
		return err
	}

	if request.Name == "" {
		return errors.New("name is required")
	}
	if request.Body == "" {
		return errors.New("body is required")
	}

	template := models.Template{
		Name:   request.Name,
		Header: request.Header,
		Body:   request.Body,
		Footer: request.Footer,
	}
	template.Validate()

	err = DB.Create(&template).Error
	if err != nil {
		return err
	}
	template.TemplateCustomButtons = []models.TemplateCustomButton{}

	for _, btn := range request.TemplateCustomButtons {
		template.CreateCustomButton(btn.Text)
	}

	return c.JSON(template)
}

func Update(c *fiber.Ctx) error {
	id, err := c.ParamsInt("id")
	if err != nil {
		return err
	}
	if id < 1 {
		return errors.New("invalid id")
	}

	request := models.Template{}
	err = c.BodyParser(&request)
	if err != nil {
		return err
	}

	template := models.Template{}
	err = DB.Find(&template, id).Error
	if err != nil {
		return err
	}

	template.Name = request.Name
	template.Header = request.Header
	template.Body = request.Body
	template.Footer = request.Footer
	template.Validate()

	err = DB.Where("template_id = ?", id).Delete(&models.TemplateCustomButton{}).Error
	if err != nil {
		return err
	}

	err = DB.Save(&template).Error
	if err != nil {
		return err
	}

	template.TemplateCustomButtons = []models.TemplateCustomButton{}
	for _, btn := range request.TemplateCustomButtons {
		template.CreateCustomButton(btn.Text)
	}

	return c.JSON(template)
}

func Delete(c *fiber.Ctx) error {
	id, err := c.ParamsInt("id")
	if err != nil {
		return err
	}
	if id < 1 {
		return errors.New("invalid id")
	}

	template := models.Template{}
	err = DB.Find(&template, id).Error
	if err != nil {
		return err
	}

	err = models.DeleteTemplate(template.ID)
	if err != nil {
		return err
	}

	return c.SendStatus(fiber.StatusNoContent)
}

func SetStatus(c *fiber.Ctx) error {
	id, err := c.ParamsInt("id")
	if err != nil {
		return err
	}
	request := struct {
		Status string `json:"status"`
		Reason string `json:"reason"`
	}{}
	err = c.BodyParser(&request)
	if err != nil {
		return err
	}

	template := models.Template{}
	err = DB.Preload("TemplateCustomButtons").First(&template, id).Error
	if err != nil {
		return err
	}

	err = UpdateStatus(&template, request.Status, request.Reason)
	if err != nil {
		return err
	}
	return c.JSON(template)
}

// UpdateStatus accepts APPROVED, REJECTED and PENDING; reason only counts for REJECTED and defaults
// to INVALID_FORMAT there. The app gets a message_template_status_update.
func UpdateStatus(template *models.Template, status string, reason string) error {
	switch status {
	case "APPROVED", "PENDING":
		template.RejectedReason = ""
	case "REJECTED":
		template.RejectedReason = reason
		if template.RejectedReason == "" {
			template.RejectedReason = "INVALID_FORMAT"
		}
	default:
		return errors.New("status must be one of APPROVED, REJECTED or PENDING")
	}
	template.Status = status

	err := DB.Model(template).Select("status", "rejected_reason").Updates(template).Error
	if err != nil {
		return err
	}
	return webhook.NotifyTemplateStatus(*template)
}
