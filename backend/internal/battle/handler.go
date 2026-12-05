package battle

import "github.com/gofiber/fiber/v2"

type Handler struct {
	svc *Service
}

func NewHandler(svc *Service) *Handler {
	return &Handler{svc: svc}
}

func (h *Handler) StartPvEDuel(c *fiber.Ctx) error {
	var req StartDuelRequest
	if err := c.BodyParser(&req); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "invalid request body")
	}
	if req.ZoneID <= 0 {
		req.ZoneID = 1
	}
	res, err := h.svc.RunPvEDuel(c.Context(), c.Locals("account_id").(string), req)
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	}
	return c.JSON(fiber.Map{"duel": res})
}

func (h *Handler) ListLogs(c *fiber.Ctx) error {
	logs, err := h.svc.ListDuelLogs(c.Context(), c.Locals("account_id").(string))
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}
	return c.JSON(fiber.Map{"duels": logs})
}

func (h *Handler) ListAnimeDuelists(c *fiber.Ctx) error {
	accountID, _ := c.Locals("account_id").(string)
	duelists, unlockedCount, unlockedEditions, playerLvl, err := h.svc.ListAnimeDuelists(c.Context(), accountID)
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}
	return c.JSON(fiber.Map{
		"duelists":          duelists,
		"unlocked_count":    unlockedCount,
		"total_count":       len(duelists),
		"unlocked_editions": unlockedEditions,
		"player_level":      playerLvl,
	})
}
