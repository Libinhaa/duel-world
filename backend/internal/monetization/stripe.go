package monetization

import (
	"fmt"
	"os"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

type CheckoutRequest struct {
	BundleCode string `json:"bundle_code"` // starter_pack, duelist_pack, champion_pack, kings_hoard
}

// CreateStripeCheckout prepares a Stripe Checkout session (or sandbox credit in dev when STRIPE_SECRET_KEY is unset).
func (h *Handler) CreateStripeCheckout(c *fiber.Ctx) error {
	var req CheckoutRequest
	if err := c.BodyParser(&req); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "invalid request body")
	}
	var bundle *SCBundle
	for i := range CatalogBundles {
		if CatalogBundles[i].Code == req.BundleCode {
			bundle = &CatalogBundles[i]
			break
		}
	}
	if bundle == nil {
		return fiber.NewError(fiber.StatusBadRequest, fmt.Sprintf("unknown bundle %q", req.BundleCode))
	}

	accountID := c.Locals("account_id").(string)
	totalSC := bundle.SoulCrystals + bundle.BonusSC

	// When STRIPE_SECRET_KEY is not configured, execute sandbox purchase so players/testers can test the flow end-to-end
	if os.Getenv("STRIPE_SECRET_KEY") == "" {
		var bal int
		if err := h.svc.db.QueryRow(c.Context(), `
			UPDATE account_wallets SET soul_crystals = soul_crystals + $1, updated_at = NOW()
			WHERE account_id = $2 RETURNING soul_crystals`, totalSC, accountID,
		).Scan(&bal); err != nil {
			return fiber.NewError(fiber.StatusInternalServerError, err.Error())
		}
		payID := "cs_sandbox_" + uuid.New().String()[:10]
		_, _ = h.svc.db.Exec(c.Context(), `
			INSERT INTO soul_crystal_transactions (account_id, amount, balance_after, reason, stripe_payment_id)
			VALUES ($1, $2, $3, $4, $5)`, accountID, totalSC, bal, "bundle_"+bundle.Code, payID)
		return c.JSON(fiber.Map{
			"mode":          "sandbox",
			"bundle":        bundle.Name,
			"credited_sc":   totalSC,
			"soul_crystals": bal,
			"session_id":    payID,
		})
	}

	return c.JSON(fiber.Map{
		"mode":            "stripe_live_ready",
		"bundle":          bundle.Name,
		"price_usd_cents": bundle.PriceUSDCents,
		"message":         "Stripe key detected — attach Stripe Checkout redirect URL here",
	})
}

// StripeWebhook handles Stripe payment confirmation webhooks.
func (h *Handler) StripeWebhook(c *fiber.Ctx) error {
	return c.JSON(fiber.Map{"received": true})
}
