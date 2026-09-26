package rest

import (
	"go-projects/order-service/internal/adapter/inbound/rest/middleware"
	"go-projects/order-service/pkg/token"

	"github.com/gofiber/fiber/v2"
)

func (i Inbound) ApiRoutes(app *fiber.App) {
	app.Get("/health-check", func(ctx *fiber.Ctx) error {
		return ctx.SendString("OK LURD")
	})

	v1Api := app.Group("order/v1")
	user := v1Api.Group("users")
	user.Get("/", i.User.GetAll)
	v1Api.Post("/register", i.User.RegisterUser)

	// browsing event kini di backoffice-service (GET /v1/api/events di sana).

	// user ticket
	ticket := v1Api.Group("tickets")
	ticket.Post("/init-order", i.Ticket.InitOrder)
	ticket.Post("/claim", i.Ticket.Purchase)
	ticket.Post("/redeem", i.Ticket.Redeem)
	// webhook publik Duitku (lihat DUITKU_CALLBACK_URL); otentikasi lewat
	// signature body, bukan middleware auth.
	ticket.Post("/purchase-callback", i.Ticket.PurchaseCallback)

	// author area. Register/login/refresh dan CRUD event kini ada di
	// backoffice-service; token yang diterbitkan di sana divalidasi di sini
	// lewat JWT_SECRET yang sama (lihat readme.md).
	author := v1Api.Group("authors")
	author.Use(middleware.Auth(token.RoleAuthor, token.RoleAdmin))

	// pengelolaan user: pakai ulang daftar user yang sudah ada.
	author.Get("/users", i.User.GetAll)

	authorEvent := author.Group("events")
	authorEvent.Get("/:id/tickets", i.Ticket.GetEventTickets)
	authorEvent.Get("/:id/tickets/export", i.Ticket.ExportEventTickets)
}
