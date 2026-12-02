package monetization

import "github.com/gofiber/fiber/v2"

type Handler struct {
	svc *Service
}

func NewHandler(svc *Service) *Handler {
	return &Handler{svc: svc}
}

func (h *Handler) GetCatalog(c *fiber.Ctx) error {
	return c.JSON(fiber.Map{
		"pay_to_fast_items": CatalogItems,
		"sc_bundles":        CatalogBundles,
		"duel_pass_tiers": []fiber.Map{
			{"tier": "gold", "price_usd_cents": 999, "bonus_sc": 500},
			{"tier": "shadow", "price_usd_cents": 1999, "bonus_sc": 1000},
		},
	})
}

func (h *Handler) ClaimDailyBonus(c *fiber.Ctx) error {
	bonus, bal, err := h.svc.ClaimDailyBonus(c.Context(), c.Locals("account_id").(string))
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	}
	return c.JSON(fiber.Map{"claimed_sc": bonus, "soul_crystals": bal})
}

func (h *Handler) SpendSC(c *fiber.Ctx) error {
	var req SpendSCRequest
	if err := c.BodyParser(&req); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "invalid request body")
	}
	bal, effect, err := h.svc.SpendSC(c.Context(), c.Locals("account_id").(string), req.ItemCode)
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	}
	return c.JSON(fiber.Map{"soul_crystals": bal, "effect": effect})
}

func (h *Handler) GetDuelPass(c *fiber.Ctx) error {
	st, err := h.svc.GetDuelPass(c.Context(), c.Locals("account_id").(string))
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}
	return c.JSON(st)
}

func (h *Handler) SubscribeDuelPass(c *fiber.Ctx) error {
	var req SubscribePassRequest
	if err := c.BodyParser(&req); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "invalid request body")
	}
	st, bal, err := h.svc.SubscribeDuelPass(c.Context(), c.Locals("account_id").(string), req.Tier)
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	}
	return c.JSON(fiber.Map{"duel_pass": st, "soul_crystals": bal})
}
