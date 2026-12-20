package tournament

import "github.com/gofiber/fiber/v2"

type Handler struct {
	svc *Service
}

func NewHandler(svc *Service) *Handler {
	return &Handler{svc: svc}
}

func (h *Handler) List(c *fiber.Ctx) error {
	callerID := c.Locals("account_id").(string)
	list, err := h.svc.ListTournaments(c.Context(), callerID)
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}
	return c.JSON(fiber.Map{"tournaments": list})
}

func (h *Handler) Get(c *fiber.Ctx) error {
	callerID := c.Locals("account_id").(string)
	d, err := h.svc.GetDetail(c.Context(), callerID, c.Params("id"))
	if err != nil {
		return fiber.NewError(fiber.StatusNotFound, err.Error())
	}
	return c.JSON(d)
}

func (h *Handler) Create(c *fiber.Ctx) error {
	callerID := c.Locals("account_id").(string)
	var req CreateTournamentRequest
	if err := c.BodyParser(&req); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "invalid request body")
	}
	d, err := h.svc.Create(c.Context(), callerID, req)
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	}
	return c.Status(fiber.StatusCreated).JSON(d)
}

func (h *Handler) Join(c *fiber.Ctx) error {
	callerID := c.Locals("account_id").(string)
	d, err := h.svc.Join(c.Context(), callerID, c.Params("id"))
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	}
	return c.JSON(d)
}

func (h *Handler) Leave(c *fiber.Ctx) error {
	callerID := c.Locals("account_id").(string)
	d, err := h.svc.Leave(c.Context(), callerID, c.Params("id"))
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	}
	return c.JSON(d)
}

func (h *Handler) Cancel(c *fiber.Ctx) error {
	callerID := c.Locals("account_id").(string)
	if err := h.svc.Cancel(c.Context(), callerID, c.Params("id")); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	}
	return c.JSON(fiber.Map{"ok": true, "cancelled": true})
}
