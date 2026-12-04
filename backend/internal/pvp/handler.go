package pvp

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

func (h *Handler) PlayMatch(c *fiber.Ctx) error {
	res, err := h.svc.PlayRankedMatch(c.Context(), c.Locals("account_id").(string))
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	}
	return c.JSON(fiber.Map{"match": res})
}

func (h *Handler) PlayCasualMatch(c *fiber.Ctx) error {
	res, err := h.svc.PlayCasualMatch(c.Context(), c.Locals("account_id").(string))
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	}
	return c.JSON(fiber.Map{"match": res})
}

func (h *Handler) GetHistory(c *fiber.Ctx) error {
	items, err := h.svc.GetMatchHistory(c.Context(), c.Locals("account_id").(string), 15)
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}
	return c.JSON(fiber.Map{"history": items})
}

func (h *Handler) GetRank(c *fiber.Ctx) error {
	info, err := h.svc.GetRank(c.Context(), c.Locals("account_id").(string))
	if err != nil {
		return fiber.NewError(fiber.StatusNotFound, err.Error())
	}
	return c.JSON(info)
}

func (h *Handler) GetLeaderboard(c *fiber.Ctx) error {
	limit, _ := strconv.ParseInt(c.Query("limit", "50"), 10, 64)
	entries, err := h.svc.GetLeaderboard(c.Context(), limit)
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}
	return c.JSON(fiber.Map{"season": 1, "leaderboard": entries})
}
