package farming

import "github.com/gofiber/fiber/v2"

type Handler struct{ svc *Service }

func NewHandler(svc *Service) *Handler { return &Handler{svc: svc} }

func (h *Handler) ListZones(c *fiber.Ctx) error {
	acctID, _ := c.Locals("account_id").(string)
	zones, playerLvl, playerRank, err := h.svc.ListZones(c.Context(), acctID)
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}
	return c.JSON(fiber.Map{
		"zones":          zones,
		"player_level":   playerLvl,
		"player_rank":    playerRank,
		"spotlight_week": currentSpotlightWeek(),
	})
}

func (h *Handler) StartFarm(c *fiber.Ctx) error {
	accountID := c.Locals("account_id").(string)
	var req struct {
		ZoneID    int `json:"zone_id"`
		SubZoneID int `json:"subzone_id"`
	}
	if err := c.BodyParser(&req); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "invalid body")
	}
	sess, autoCollected, err := h.svc.StartFarm(c.Context(), accountID, req.ZoneID, req.SubZoneID)
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	}
	return c.JSON(fiber.Map{
		"session":        sess,
		"auto_collected": autoCollected,
	})
}

func (h *Handler) StopFarm(c *fiber.Ctx) error {
	autoCollected, err := h.svc.StopFarm(c.Context(), c.Locals("account_id").(string))
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	}
	return c.JSON(fiber.Map{
		"stopped":        true,
		"auto_collected": autoCollected,
	})
}

func (h *Handler) CollectFarm(c *fiber.Ctx) error {
	reward, err := h.svc.CollectFarm(c.Context(), c.Locals("account_id").(string))
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	}
	return c.JSON(fiber.Map{"reward": reward})
}

func (h *Handler) GetFarmStatus(c *fiber.Ctx) error {
	st, err := h.svc.GetFarmStatus(c.Context(), c.Locals("account_id").(string))
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}
	return c.JSON(st)
}
