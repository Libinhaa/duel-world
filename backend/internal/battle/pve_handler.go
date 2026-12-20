package battle

import "github.com/gofiber/fiber/v2"

func (h *Handler) GetCampaign(c *fiber.Ctx) error {
	items, totalStars, err := h.svc.GetCampaignOverview(c.Context(), c.Locals("account_id").(string))
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}
	return c.JSON(fiber.Map{"subzones": items, "total_stars": totalStars, "max_stars": len(items) * 9})
}

func (h *Handler) QuickSweep(c *fiber.Ctx) error {
	var req struct {
		SubZoneID  int    `json:"subzone_id"`
		Difficulty string `json:"difficulty"`
		Runs       int    `json:"runs"`
	}
	if err := c.BodyParser(&req); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "invalid request body")
	}
	res, err := h.svc.QuickSweepSubZone(c.Context(), c.Locals("account_id").(string), req.SubZoneID, req.Difficulty, req.Runs)
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	}
	return c.JSON(fiber.Map{"sweep": res})
}

func (h *Handler) GetTower(c *fiber.Ctx) error {
	st, err := h.svc.GetTowerStatus(c.Context(), c.Locals("account_id").(string))
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}
	return c.JSON(fiber.Map{"tower": st})
}

func (h *Handler) GetTowerLeaderboard(c *fiber.Ctx) error {
	limit := c.QueryInt("limit", 50)
	list, me, err := h.svc.GetTowerLeaderboard(c.Context(), c.Locals("account_id").(string), limit)
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}
	return c.JSON(fiber.Map{"leaderboard": list, "my_rank": me, "season": 1})
}

func (h *Handler) FightTower(c *fiber.Ctx) error {
	res, err := h.svc.FightTowerFloor(c.Context(), c.Locals("account_id").(string))
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	}
	return c.JSON(fiber.Map{"result": res})
}

func (h *Handler) StartTowerDuel(c *fiber.Ctx) error {
	st, err := h.svc.StartTowerDuel(c.Context(), c.Locals("account_id").(string))
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	}
	return c.JSON(fiber.Map{"duel": st})
}

func (h *Handler) ChooseTowerBlessing(c *fiber.Ctx) error {
	var req struct {
		Choice string `json:"choice"`
	}
	if err := c.BodyParser(&req); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "invalid request body")
	}
	st, err := h.svc.ChooseTowerBlessing(c.Context(), c.Locals("account_id").(string), req.Choice)
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	}
	return c.JSON(fiber.Map{"tower": st})
}

func (h *Handler) ListPuzzles(c *fiber.Ctx) error {
	list, err := h.svc.ListPuzzles(c.Context(), c.Locals("account_id").(string))
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}
	return c.JSON(fiber.Map{"puzzles": list})
}

func (h *Handler) StartPuzzle(c *fiber.Ctx) error {
	st, err := h.svc.StartPuzzleDuel(c.Context(), c.Locals("account_id").(string), c.Params("id"))
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	}
	return c.JSON(fiber.Map{"duel": st})
}

func (h *Handler) GetBossRaid(c *fiber.Ctx) error {
	st, err := h.svc.GetBossRaidStatus(c.Context(), c.Locals("account_id").(string))
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}
	return c.JSON(fiber.Map{"raid": st})
}

func (h *Handler) AttackBossRaid(c *fiber.Ctx) error {
	res, err := h.svc.AttackBossRaid(c.Context(), c.Locals("account_id").(string))
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	}
	return c.JSON(fiber.Map{"result": res})
}

func (h *Handler) StartRaidDuel(c *fiber.Ctx) error {
	st, err := h.svc.StartRaidDuel(c.Context(), c.Locals("account_id").(string))
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	}
	return c.JSON(fiber.Map{"duel": st})
}
