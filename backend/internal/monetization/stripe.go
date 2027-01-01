package monetization

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"math"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

type CheckoutRequest struct {
	BundleCode    string `json:"bundle_code"`    // starter_pack, duelist_pack, champion_pack, kings_hoard
	Currency      string `json:"currency"`       // "BRL" | "USD"
	PaymentMethod string `json:"payment_method"` // "pix" | "card"
}

func findBundleByCode(code string) *SCBundle {
	if code == DirectVIPBundle.Code {
		return &DirectVIPBundle
	}
	for i := range CatalogBundles {
		if CatalogBundles[i].Code == code {
			return &CatalogBundles[i]
		}
	}
	return nil
}

type stripeWebhookEvent struct {
	ID   string `json:"id"`
	Type string `json:"type"`
	Data struct {
		Object struct {
			ID       string            `json:"id"`
			Metadata map[string]string `json:"metadata"`
		} `json:"object"`
	} `json:"data"`
}

func parseStripeEvent(body []byte) (*stripeWebhookEvent, error) {
	var evt stripeWebhookEvent
	if err := json.Unmarshal(body, &evt); err != nil || evt.ID == "" || evt.Type == "" {
		return nil, fmt.Errorf("invalid Stripe event payload")
	}
	return &evt, nil
}

// CreateStripeCheckout prepares a Stripe Checkout session (or sandbox credit strictly in non-production).
func (h *Handler) CreateStripeCheckout(c *fiber.Ctx) error {
	var req CheckoutRequest
	if err := c.BodyParser(&req); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "invalid request body")
	}
	bundle := findBundleByCode(req.BundleCode)
	if bundle == nil {
		return fiber.NewError(fiber.StatusBadRequest, fmt.Sprintf("unknown bundle %q", req.BundleCode))
	}

	accountID := c.Locals("account_id").(string)
	totalSC := bundle.SoulCrystals + bundle.BonusSC

	if os.Getenv("STRIPE_SECRET_KEY") == "" {
		if os.Getenv("SERVER_ENV") == "production" {
			return fiber.NewError(fiber.StatusServiceUnavailable, "Stripe payments are not configured in production")
		}
		tx, err := h.svc.db.Begin(c.Context())
		if err != nil {
			return fiber.NewError(fiber.StatusInternalServerError, "failed to start checkout transaction")
		}
		defer tx.Rollback(c.Context())

		var bal int
		if err := tx.QueryRow(c.Context(), `
			UPDATE account_wallets SET soul_crystals = soul_crystals + $1, updated_at = NOW()
			WHERE account_id = $2 RETURNING soul_crystals`, totalSC, accountID,
		).Scan(&bal); err != nil {
			return fiber.NewError(fiber.StatusInternalServerError, "failed to credit sandbox crystals")
		}
		payID := "cs_sandbox_" + uuid.New().String()[:10]
		if _, err := tx.Exec(c.Context(), `
			INSERT INTO soul_crystal_transactions (account_id, amount, balance_after, reason, stripe_payment_id)
			VALUES ($1, $2, $3, $4, $5)`, accountID, totalSC, bal, "bundle_"+bundle.Code, payID); err != nil {
			return fiber.NewError(fiber.StatusInternalServerError, "failed to record transaction")
		}
		if err := tx.Commit(c.Context()); err != nil {
			return fiber.NewError(fiber.StatusInternalServerError, "checkout commit failed")
		}
		return c.JSON(fiber.Map{
			"mode":          "sandbox",
			"bundle":        bundle.Name,
			"credited_sc":   totalSC,
			"soul_crystals": bal,
			"session_id":    payID,
		})
	}

	currency := strings.ToUpper(strings.TrimSpace(req.Currency))
	if currency != "BRL" {
		currency = "USD"
	}
	method := strings.ToLower(strings.TrimSpace(req.PaymentMethod))
	if method == "" {
		if currency == "BRL" {
			method = "pix"
		} else {
			method = "card"
		}
	}
	priceCents := bundle.PriceUSDCents
	provider := "stripe_intl"
	if currency == "BRL" {
		priceCents = bundle.PriceBRLCents
		provider = "br_pix_card"
	}
	return c.JSON(fiber.Map{
		"mode":            "checkout_ready",
		"provider":        provider,
		"bundle":          bundle.Name,
		"currency":        currency,
		"payment_method":  method,
		"price_cents":     priceCents,
		"price_usd_cents": bundle.PriceUSDCents,
		"price_brl_cents": bundle.PriceBRLCents,
		"message":         fmt.Sprintf("%s checkout ready (%s / %s).", bundle.Name, currency, strings.ToUpper(method)),
	})
}

// verifyStripeSignature verifies Stripe's "t=...,v1=..." HMAC-SHA256 signature header with a 5-minute replay window.
func verifyStripeSignature(payload []byte, sigHeader, secret string) bool {
	if sigHeader == "" || secret == "" {
		return false
	}
	var timestamp string
	var sigs []string
	for _, part := range strings.Split(sigHeader, ",") {
		kv := strings.SplitN(strings.TrimSpace(part), "=", 2)
		if len(kv) != 2 {
			continue
		}
		switch kv[0] {
		case "t":
			timestamp = kv[1]
		case "v1":
			sigs = append(sigs, kv[1])
		}
	}
	ts, err := strconv.ParseInt(timestamp, 10, 64)
	if err != nil || len(sigs) == 0 {
		return false
	}
	if math.Abs(float64(time.Now().Unix()-ts)) > 300 {
		return false
	}
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(timestamp))
	mac.Write([]byte("."))
	mac.Write(payload)
	expected := hex.EncodeToString(mac.Sum(nil))
	for _, s := range sigs {
		if hmac.Equal([]byte(s), []byte(expected)) {
			return true
		}
	}
	return false
}

// StripeWebhook verifies Stripe-Signature, deduplicates events atomically via stripe_webhook_events,
// and fulfills supported checkout.session.completed Soul Crystal bundle events.
func (h *Handler) StripeWebhook(c *fiber.Ctx) error {
	secret := os.Getenv("STRIPE_WEBHOOK_SECRET")
	if secret == "" {
		return fiber.NewError(fiber.StatusServiceUnavailable, "stripe webhook secret not configured")
	}
	body := c.Body()
	if !verifyStripeSignature(body, c.Get("Stripe-Signature"), secret) {
		return fiber.NewError(fiber.StatusUnauthorized, "invalid Stripe-Signature")
	}
	evt, err := parseStripeEvent(body)
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	}

	tx, err := h.svc.db.Begin(c.Context())
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, "failed to start webhook transaction")
	}
	defer tx.Rollback(c.Context())

	tag, err := tx.Exec(c.Context(), `
		INSERT INTO stripe_webhook_events (event_id, event_type)
		VALUES ($1, $2) ON CONFLICT (event_id) DO NOTHING`, evt.ID, evt.Type)
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, "failed to record webhook event")
	}
	if tag.RowsAffected() == 0 {
		return c.JSON(fiber.Map{"received": true, "duplicate": true})
	}

	fulfilled := false
	if evt.Type == "checkout.session.completed" {
		accountID := evt.Data.Object.Metadata["account_id"]
		bundleCode := evt.Data.Object.Metadata["bundle_code"]
		if bundle := findBundleByCode(bundleCode); bundle != nil && accountID != "" {
			totalSC := bundle.SoulCrystals + bundle.BonusSC
			var bal int
			if err := tx.QueryRow(c.Context(), `
				UPDATE account_wallets SET soul_crystals = soul_crystals + $1, updated_at = NOW()
				WHERE account_id = $2 RETURNING soul_crystals`, totalSC, accountID,
			).Scan(&bal); err != nil {
				return fiber.NewError(fiber.StatusInternalServerError, "failed to credit Soul Crystals")
			}
			payRef := evt.Data.Object.ID
			if payRef == "" {
				payRef = evt.ID
			}
			if _, err := tx.Exec(c.Context(), `
				INSERT INTO soul_crystal_transactions (account_id, amount, balance_after, reason, stripe_payment_id)
				VALUES ($1, $2, $3, $4, $5)`, accountID, totalSC, bal, "bundle_"+bundle.Code, payRef); err != nil {
				return fiber.NewError(fiber.StatusInternalServerError, "failed to record Soul Crystal transaction")
			}
			if bundle.VIPDays > 0 {
				if err := h.svc.grantVIPDaysTx(c.Context(), tx, accountID, bundle.VIPDays); err != nil {
					return fiber.NewError(fiber.StatusInternalServerError, "failed to grant VIP days")
				}
			}
			fulfilled = true
		}
	}

	if err := tx.Commit(c.Context()); err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, "failed to commit webhook transaction")
	}
	return c.JSON(fiber.Map{"received": true, "event_id": evt.ID, "type": evt.Type, "fulfilled": fulfilled})
}
