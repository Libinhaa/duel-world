package market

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

func (h *Handler) ListListings(c *fiber.Ctx) error {
	cardID, _ := strconv.ParseInt(c.Query("card_id", "0"), 10, 64)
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

	listings, err := h.svc.ListListings(c.Context(), cardID, c.Query("archetype"), c.Query("search"), c.Query("mode"), c.Query("currency"), limit, offset)
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}
	return c.JSON(fiber.Map{"listings": listings, "limit": limit, "offset": offset})
}

func (h *Handler) GetListing(c *fiber.Ctx) error {
	l, err := h.svc.GetListing(c.Context(), c.Params("id"))
	if err != nil {
		return fiber.NewError(fiber.StatusNotFound, "listing not found")
	}
	return c.JSON(l)
}

func (h *Handler) CreateListing(c *fiber.Ctx) error {
	var req CreateListingRequest
	if err := c.BodyParser(&req); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "invalid request body")
	}
	l, err := h.svc.CreateListing(c.Context(), c.Locals("account_id").(string), req)
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	}
	return c.Status(fiber.StatusCreated).JSON(fiber.Map{"listing": l})
}

func (h *Handler) CancelListing(c *fiber.Ctx) error {
	if err := h.svc.CancelListing(c.Context(), c.Locals("account_id").(string), c.Params("id")); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	}
	return c.JSON(fiber.Map{"status": "cancelled"})
}

func (h *Handler) BuyListing(c *fiber.Ctx) error {
	if err := h.svc.BuyListing(c.Context(), c.Locals("account_id").(string), c.Params("id")); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	}
	return c.JSON(fiber.Map{"status": "purchased"})
}

func (h *Handler) GetPriceHistory(c *fiber.Ctx) error {
	cardID, err := strconv.ParseInt(c.Params("cardId"), 10, 64)
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "invalid card id")
	}
	history, err := h.svc.GetPriceHistory(c.Context(), cardID)
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}
	return c.JSON(fiber.Map{"card_id": cardID, "history": history})
}
