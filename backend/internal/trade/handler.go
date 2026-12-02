package trade

import "github.com/gofiber/fiber/v2"

type Handler struct {
	svc *Service
}

func NewHandler(svc *Service) *Handler {
	return &Handler{svc: svc}
}

func (h *Handler) ListTrades(c *fiber.Ctx) error {
	trades, err := h.svc.ListTrades(c.Context(), c.Locals("account_id").(string))
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}
	return c.JSON(fiber.Map{"trades": trades})
}

func (h *Handler) InitiateTrade(c *fiber.Ctx) error {
	var req InitiateTradeRequest
	if err := c.BodyParser(&req); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "invalid request body")
	}
	t, err := h.svc.InitiateTrade(c.Context(), c.Locals("account_id").(string), req)
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	}
	return c.Status(fiber.StatusCreated).JSON(fiber.Map{"trade": t})
}

func (h *Handler) ConfirmTrade(c *fiber.Ctx) error {
	t, err := h.svc.ConfirmTrade(c.Context(), c.Locals("account_id").(string), c.Params("id"))
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	}
	return c.JSON(fiber.Map{"trade": t})
}

func (h *Handler) CancelTrade(c *fiber.Ctx) error {
	if err := h.svc.CancelTrade(c.Context(), c.Locals("account_id").(string), c.Params("id")); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	}
	return c.JSON(fiber.Map{"status": "cancelled"})
}
