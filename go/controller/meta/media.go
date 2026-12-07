package meta

import (
	"io"
	"strconv"

	"github.com/gofiber/fiber/v2"
	"github.com/mjarkk/whatsapp-dev/go/lib/graph"
	"github.com/mjarkk/whatsapp-dev/go/models"
)

// mediaNode https://developers.facebook.com/documentation/business-messaging/whatsapp/reference/media/media-download-api
func mediaNode(c *fiber.Ctx, media *models.Media) fiber.Map {
	return fiber.Map{
		"messaging_product": "whatsapp",
		"url":               media.URL(c.BaseURL()),
		"mime_type":         media.MimeType,
		"sha256":            media.Sha256,
		"file_size":         strconv.FormatInt(media.FileSize, 10),
		"id":                media.MetaID,
	}
}

// DownloadMedia serves the bytes behind a media url; like Meta it needs the bearer token and
// answers 404 once the url expired.
func DownloadMedia(c *fiber.Ctx) error {
	if !models.ValidMediaURL(c.Query("mid"), c.Query("ext"), c.Query("hash")) {
		return c.SendStatus(fiber.StatusNotFound)
	}
	media, err := models.FindMedia(c.Query("mid"))
	if err != nil {
		return c.SendStatus(fiber.StatusNotFound)
	}
	c.Set(fiber.HeaderContentType, media.MimeType)
	return c.Send(media.Data)
}

// UploadMedia https://developers.facebook.com/documentation/business-messaging/whatsapp/business-phone-numbers/media#upload-media
func UploadMedia(c *fiber.Ctx) error {
	if c.FormValue("messaging_product") != "whatsapp" {
		return graph.CustomError(c, "(#100) The parameter messaging_product is required.")
	}
	header, err := c.FormFile("file")
	if err != nil {
		return graph.CustomError(c, "(#100) The parameter file is required.")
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

	mimeType := c.FormValue("type", header.Header.Get(fiber.HeaderContentType))
	media, err := models.CreateMedia(data, mimeType, header.Filename)
	if err != nil {
		return err
	}
	return c.JSON(fiber.Map{"id": media.MetaID})
}
