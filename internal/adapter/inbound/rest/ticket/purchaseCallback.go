package ticket

import (
	"go-projects/order-service/internal/adapter/inbound/rest/ticket/entity"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/log"
	"go.uber.org/zap"
)

// PurchaseCallback menerima notifikasi callback Duitku
// (application/x-www-form-urlencoded, lihat entity.PurchaseCallbackRequest).
// Selalu balas 200 "OK" -- balasan non-200 membuat Duitku retry notifikasi
// terus-menerus; error internal cukup dilog di sini.
func (h *Handler) PurchaseCallback(fctx *fiber.Ctx) error {
	var request entity.PurchaseCallbackRequest

	if err := fctx.BodyParser(&request); err != nil {
		log.Error("failed to parse duitku callback payload", zap.Error(err))
		return fctx.Status(fiber.StatusOK).SendString("OK")
	}

	if err := h.Service.Ticket.PurchaseCallback(fctx.UserContext(), request.ToUcEntity()); err != nil {
		log.Error("failed to process duitku callback", zap.Error(err))
	}

	return fctx.Status(fiber.StatusOK).SendString("OK")
}
