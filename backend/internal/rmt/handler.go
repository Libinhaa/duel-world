package rmt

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
	limit, _ := strconv.Atoi(c.Query("limit", "24"))
	listings, err := h.svc.ListRMTListings(c.Context(), limit)
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}
	return c.JSON(fiber.Map{"listings": listings})
}

func (h *Handler) CreateListing(c *fiber.Ctx) error {
	var req CreateRMTListingRequest
	if err := c.BodyParser(&req); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "invalid request body")
	}
	l, err := h.svc.CreateRMTListing(c.Context(), c.Locals("account_id").(string), req)
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	}
	return c.Status(fiber.StatusCreated).JSON(fiber.Map{"listing": l})
}

func (h *Handler) BuyListing(c *fiber.Ctx) error {
	order, err := h.svc.BuyRMTListing(c.Context(), c.Locals("account_id").(string), c.Params("id"))
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	}
	return c.JSON(fiber.Map{"order": order})
}

func (h *Handler) GetWallet(c *fiber.Ctx) error {
	w, err := h.svc.GetWallet(c.Context(), c.Locals("account_id").(string))
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}
	return c.JSON(w)
}

func (h *Handler) RequestPayout(c *fiber.Ctx) error {
	var req PayoutRequest
	if err := c.BodyParser(&req); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "invalid request body")
	}
	id, err := h.svc.RequestPayout(c.Context(), c.Locals("account_id").(string), req.AmountUSDCents)
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	}
	return c.JSON(fiber.Map{"payout_id": id, "status": "processing"})
}

func (h *Handler) CancelListing(c *fiber.Ctx) error {
	if err := h.svc.CancelRMTListing(c.Context(), c.Locals("account_id").(string), c.Params("id")); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	}
	return c.JSON(fiber.Map{"status": "cancelled"})
}

func (h *Handler) VerifyKYC(c *fiber.Ctx) error {
	if err := h.svc.VerifyKYC(c.Context(), c.Locals("account_id").(string)); err != nil {
		return fiber.NewError(fiber.StatusForbidden, err.Error())
	}
	return c.JSON(fiber.Map{"kyc_verified": true})
}
