package account

import "github.com/gofiber/fiber/v2"

type Handler struct{ svc *Service }
func NewHandler(svc *Service) *Handler { return &Handler{svc: svc} }

func (h *Handler) GetMe(c *fiber.Ctx) error {
	acc, err := h.svc.GetMe(c.Context(), c.Locals("account_id").(string))
	if err != nil { return fiber.NewError(fiber.StatusNotFound, "not found") }
	return c.JSON(acc)
}
type updateMeRequest struct {
	Username string `json:"username"`
}

func (h *Handler) UpdateMe(c *fiber.Ctx) error {
	var req updateMeRequest
	if err := c.BodyParser(&req); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "invalid request body")
	}
	acc, err := h.svc.UpdateUsername(c.Context(), c.Locals("account_id").(string), req.Username)
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	}
	return c.JSON(acc)
}
func (h *Handler) GetProgression(c *fiber.Ctx) error {
	var lvl int; var xp int64; var rank string
	h.svc.db.QueryRow(c.Context(),
		`SELECT duelist_level,duelist_xp,rank_tier FROM account_progression WHERE account_id=$1`,
		c.Locals("account_id").(string),
	).Scan(&lvl,&xp,&rank)
	return c.JSON(fiber.Map{"duelist_level":lvl,"duelist_xp":xp,"rank_tier":rank})
}
func (h *Handler) GetWallet(c *fiber.Ctx) error {
	var dp,sc,dust,frags,ess int64
	h.svc.db.QueryRow(c.Context(),
		`SELECT duel_points,soul_crystals,card_dust,card_fragments,shadow_essence FROM account_wallets WHERE account_id=$1`,
		c.Locals("account_id").(string),
	).Scan(&dp,&sc,&dust,&frags,&ess)
	return c.JSON(fiber.Map{"duel_points":dp,"soul_crystals":sc,"card_dust":dust,"card_fragments":frags,"shadow_essence":ess})
}
