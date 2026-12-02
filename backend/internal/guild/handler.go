package guild

import (
	"strconv"

	"github.com/gofiber/fiber/v2"
)

type Handler struct {
	svc *Service
}

func NewHandler(svc *Service) *Handler {
	return &Handler{svc: svc}
}

func (h *Handler) ListGuilds(c *fiber.Ctx) error {
	limit, _ := strconv.Atoi(c.Query("limit", "25"))
	guilds, err := h.svc.ListGuilds(c.Context(), limit)
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}
	return c.JSON(fiber.Map{"guilds": guilds})
}

func (h *Handler) CreateGuild(c *fiber.Ctx) error {
	var req CreateGuildRequest
	if err := c.BodyParser(&req); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "invalid request body")
	}
	g, err := h.svc.CreateGuild(c.Context(), c.Locals("account_id").(string), req)
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	}
	return c.Status(fiber.StatusCreated).JSON(fiber.Map{"guild": g})
}

func (h *Handler) GetMyGuild(c *fiber.Ctx) error {
	g, err := h.svc.GetMyGuild(c.Context(), c.Locals("account_id").(string))
	if err != nil {
		return fiber.NewError(fiber.StatusNotFound, err.Error())
	}
	return c.JSON(fiber.Map{"guild": g})
}

func (h *Handler) JoinGuild(c *fiber.Ctx) error {
	if err := h.svc.JoinGuild(c.Context(), c.Locals("account_id").(string), c.Params("id")); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	}
	return c.JSON(fiber.Map{"status": "joined"})
}

func (h *Handler) LeaveGuild(c *fiber.Ctx) error {
	if err := h.svc.LeaveGuild(c.Context(), c.Locals("account_id").(string)); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	}
	return c.JSON(fiber.Map{"status": "left"})
}

func (h *Handler) DonateVault(c *fiber.Ctx) error {
	var req DonateRequest
	if err := c.BodyParser(&req); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "invalid request body")
	}
	if err := h.svc.DonateVault(c.Context(), c.Locals("account_id").(string), req.AmountDP); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	}
	return c.JSON(fiber.Map{"status": "donated"})
}

func (h *Handler) PlayWarBattle(c *fiber.Ctx) error {
	res, err := h.svc.PlayWarBattle(c.Context(), c.Locals("account_id").(string))
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	}
	return c.JSON(fiber.Map{"war_battle": res})
}
