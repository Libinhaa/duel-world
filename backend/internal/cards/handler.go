package cards

import (
	"strconv"

	"github.com/gofiber/fiber/v2"
)

type Handler struct { svc *Service }
func NewHandler(svc *Service) *Handler { return &Handler{svc: svc} }

func (h *Handler) ListCards(c *fiber.Ctx) error {
	limit, _ := strconv.Atoi(c.Query("limit", "24"))
	offset, _ := strconv.Atoi(c.Query("offset", "0"))
	if limit <= 0 {
		limit = 24
	}
	if limit > 100 {
		limit = 100
	}
	if offset < 0 {
		offset = 0
	}
	cards, total, err := h.svc.ListCards(c.Context(),
		c.Query("archetype"), c.Query("attribute"), c.Query("type"), c.Query("edition"), limit, offset)
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}
	return c.JSON(fiber.Map{"data": cards, "total": total, "limit": limit, "offset": offset})
}

func (h *Handler) GetCard(c *fiber.Ctx) error {
	id, err := strconv.ParseInt(c.Params("id"), 10, 64)
	if err != nil { return fiber.NewError(fiber.StatusBadRequest, "invalid card id") }
	card, err := h.svc.GetCard(c.Context(), id)
	if err != nil { return fiber.NewError(fiber.StatusNotFound, "card not found") }
	return c.JSON(card)
}

func (h *Handler) ListArchetypes(c *fiber.Ctx) error {
	rows, err := h.svc.db.Query(c.Context(),
		`SELECT DISTINCT archetype FROM cards WHERE archetype!='' ORDER BY archetype`)
	if err != nil { return fiber.NewError(fiber.StatusInternalServerError, err.Error()) }
	defer rows.Close()
	var archetypes []string
	for rows.Next() {
		var a string; rows.Scan(&a); archetypes = append(archetypes, a)
	}
	return c.JSON(fiber.Map{"archetypes": archetypes})
}

func (h *Handler) ListMyCards(c *fiber.Ctx) error {
	cards, err := h.svc.GetPlayerCards(c.Context(), c.Locals("account_id").(string))
	if err != nil { return fiber.NewError(fiber.StatusInternalServerError, err.Error()) }
	return c.JSON(fiber.Map{"data": cards})
}

func (h *Handler) ListDecks(c *fiber.Ctx) error {
	decks, err := h.svc.ListDecks(c.Context(), c.Locals("account_id").(string))
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}
	return c.JSON(fiber.Map{"decks": decks})
}

func (h *Handler) SaveDeck(c *fiber.Ctx) error {
	var req SaveDeckRequest
	if err := c.BodyParser(&req); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "invalid request body")
	}
	deck, err := h.svc.SaveDeck(c.Context(), c.Locals("account_id").(string), "", req)
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	}
	return c.Status(fiber.StatusCreated).JSON(fiber.Map{"deck": deck})
}

func (h *Handler) UpdateDeck(c *fiber.Ctx) error {
	var req SaveDeckRequest
	if err := c.BodyParser(&req); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "invalid request body")
	}
	deck, err := h.svc.SaveDeck(c.Context(), c.Locals("account_id").(string), c.Params("id"), req)
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	}
	return c.JSON(fiber.Map{"deck": deck})
}

func (h *Handler) OpenPack(c *fiber.Ctx) error {
	var req OpenPackRequest
	_ = c.BodyParser(&req)
	packsOpened := req.Count
	if packsOpened <= 0 {
		packsOpened = 1
	}
	pulled, err := h.svc.OpenBoosterPack(c.Context(), c.Locals("account_id").(string), req)
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	}
	return c.JSON(fiber.Map{
		"cards":        pulled,
		"count":        len(pulled),
		"packs_opened": packsOpened,
		"edition_code": req.EditionCode,
	})
}

func (h *Handler) DisenchantCard(c *fiber.Ctx) error {
	var req DisenchantRequest
	if err := c.BodyParser(&req); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "invalid request body")
	}
	dust, rarity, err := h.svc.DisenchantCard(c.Context(), c.Locals("account_id").(string), req.CardID, req.Quantity)
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	}
	return c.JSON(fiber.Map{"dust_awarded": dust, "rarity": rarity})
}

func (h *Handler) CraftCard(c *fiber.Ctx) error {
	var req CraftRequest
	if err := c.BodyParser(&req); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "invalid request body")
	}
	card, cost, err := h.svc.CraftCard(c.Context(), c.Locals("account_id").(string), req.CardID)
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	}
	return c.JSON(fiber.Map{"card": card, "craft_cost": cost})
}

func (h *Handler) ListStarterDecks(c *fiber.Ctx) error {
	decks, canClaim, err := h.svc.ListStarterDecks(c.Context(), c.Locals("account_id").(string))
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}
	return c.JSON(fiber.Map{"starter_decks": decks, "can_claim": canClaim})
}

func (h *Handler) ClaimStarterDeck(c *fiber.Ctx) error {
	var req struct {
		Code string `json:"code"`
	}
	_ = c.BodyParser(&req)
	deck, err := h.svc.ClaimStarterDeckByCode(c.Context(), c.Locals("account_id").(string), req.Code)
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	}
	return c.Status(fiber.StatusCreated).JSON(fiber.Map{"deck": deck})
}

func (h *Handler) GetSeasonRules(c *fiber.Ctx) error {
	activeSeason := h.svc.GetActiveSeason(c.Context())
	return c.JSON(fiber.Map{
		"active_season": activeSeason,
		"active_rules":  FindSeasonRuleset(activeSeason),
		"seasons":       SeasonRulesCatalog,
	})
}

func (h *Handler) DeleteDeck(c *fiber.Ctx) error {
	if err := h.svc.DeleteDeck(c.Context(), c.Locals("account_id").(string), c.Params("id")); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	}
	return c.JSON(fiber.Map{"status": "deleted"})
}

func (h *Handler) ActivateDeck(c *fiber.Ctx) error {
	if err := h.svc.ActivateDeck(c.Context(), c.Locals("account_id").(string), c.Params("id")); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	}
	return c.JSON(fiber.Map{"status": "activated"})
}
