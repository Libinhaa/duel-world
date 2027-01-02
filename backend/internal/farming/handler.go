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
