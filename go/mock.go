package src

import (
	"github.com/gofiber/fiber/v2"
	"github.com/mjarkk/whatsapp-dev/go/controller/messages"
	"github.com/mjarkk/whatsapp-dev/go/controller/meta"
	"github.com/mjarkk/whatsapp-dev/go/controller/signup"
	"github.com/mjarkk/whatsapp-dev/go/lib/graph"
)

// mockRoutes are the routes an app calls instead of Meta's: graph.facebook.com, connect.facebook.net,
// the facebook.com signup dialog and lookaside.fbsbx.com media downloads.
func mockRoutes(r fiber.Router) {
	r.Get("/sdk.js", signup.SDK)
	r.Get("/:locale/sdk.js", signup.SDK)
	r.Get("/v:version/dialog/oauth", signup.Dialog)
	r.Post("/whatsapp-dev/signup/complete", signup.Complete)

	r.Get("/whatsapp_business/attachments", graph.Unreachable, graph.Authenticate, meta.DownloadMedia)

	// Middleware is passed per route: a group Use on "/v:version" would also catch UI paths like "/vite.svg".
	v := r.Group("/v:version")
	route := func(handlers ...fiber.Handler) []fiber.Handler {
		return append([]fiber.Handler{graph.Unreachable, graph.Version}, handlers...)
	}
	auth := graph.Authenticate
	phone := func(handler fiber.Handler) []fiber.Handler {
		return route(auth, meta.RequirePhoneNumber, graph.RequireRegistered, handler)
	}
	waba := func(handler fiber.Handler) []fiber.Handler {
		return route(auth, meta.RequireWaba, handler)
	}

	v.Get("/oauth/access_token", route(signup.ExchangeCode)...)
	v.Get("/debug_token", route(graph.AuthenticateApp, signup.DebugToken)...)

	v.Post("/:phoneNumberId/messages", route(auth, graph.RequireRegistered, messages.Create)...)
	v.Post("/:phoneNumberId/media", phone(meta.UploadMedia)...)
	v.Post("/:phoneNumberId/smb_app_data", phone(meta.SyncAppData)...)

	v.Get("/:wabaId/phone_numbers", waba(meta.PhoneNumbers)...)
	v.Get("/:wabaId/subscribed_apps", waba(meta.SubscribedApps)...)
	v.Post("/:wabaId/subscribed_apps", waba(meta.Subscribe)...)
	v.Delete("/:wabaId/subscribed_apps", waba(meta.Unsubscribe)...)
	v.Get("/:wabaId/message_templates", waba(meta.ListTemplates)...)
	v.Post("/:wabaId/message_templates", waba(meta.CreateTemplate)...)
	v.Delete("/:wabaId/message_templates", waba(meta.DeleteTemplate)...)

	v.Get("/:id", route(auth, meta.GetNode)...)
}
