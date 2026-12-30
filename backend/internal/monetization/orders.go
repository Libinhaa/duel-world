package monetization

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"log"
	"os"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

type OrderItemRequest struct {
	ItemType string `json:"item_type"` // "sc_item" | "sc_bundle"
	ItemCode string `json:"item_code"`
	Quantity int    `json:"quantity"`
}

type CreateOrderRequest struct {
	Items         []OrderItemRequest `json:"items"`
	Currency      string             `json:"currency"`       // "SC" | "BRL" | "USD"
	PaymentMethod string             `json:"payment_method"` // "wallet_sc" | "pix" | "card" | "paypal"
	Notes         string             `json:"notes"`
}

type PayOrderRequest struct {
	PaymentMethod string `json:"payment_method"` // optional override for awaiting real-money orders
}

type StoreOrderItem struct {
	ID              string `json:"id"`
	OrderID         string `json:"order_id"`
	ItemType        string `json:"item_type"`
	ItemCode        string `json:"item_code"`
	ItemName        string `json:"item_name"`
	Quantity        int    `json:"quantity"`
	UnitPriceCents  int64  `json:"unit_price_cents"`
	UnitCostSC      int    `json:"unit_cost_sc"`
	Delivered       bool   `json:"delivered"`
	DeliverySummary string `json:"delivery_summary"`
}

type StoreOrderEvent struct {
	ID        string    `json:"id"`
	OrderID   string    `json:"order_id"`
	EventType string    `json:"event_type"`
	Message   string    `json:"message"`
	CreatedAt time.Time `json:"created_at"`
}

type StoreOrder struct {
	ID            string            `json:"id"`
	OrderNumber   string            `json:"order_number"`
	AccountID     string            `json:"account_id"`
	Status        string            `json:"status"`
	Currency          string            `json:"currency"`
	PaymentMethod     string            `json:"payment_method"`
	Provider          string            `json:"provider,omitempty"`
	TotalCents        int64             `json:"total_cents"`
	TotalSC           int               `json:"total_sc"`
	PaymentRef        string            `json:"payment_ref"`
	ExternalPaymentID string            `json:"external_payment_id,omitempty"`
	PixCode           string            `json:"pix_code,omitempty"`
	PixQRBase64       string            `json:"pix_qr_base64,omitempty"`
	ApproveURL        string            `json:"approve_url,omitempty"`
	Notes             string            `json:"notes,omitempty"`
	CreatedAt     time.Time         `json:"created_at"`
	PaidAt        *time.Time        `json:"paid_at,omitempty"`
	DeliveredAt   *time.Time        `json:"delivered_at,omitempty"`
	UpdatedAt     time.Time         `json:"updated_at"`
	Items         []StoreOrderItem  `json:"items"`
	Events        []StoreOrderEvent `json:"events"`
	CanSandboxPay bool              `json:"can_sandbox_pay"`
}

func findStoreItemByCode(code string) *StoreItem {
	for i := range CatalogItems {
		if CatalogItems[i].Code == code {
			return &CatalogItems[i]
		}
	}
	return nil
}

func generateOrderNumber() string {
	b := make([]byte, 3)
	_, _ = rand.Read(b)
	return fmt.Sprintf("DW-%s-%s", time.Now().UTC().Format("20060102"), strings.ToUpper(hex.EncodeToString(b)))
}

func buildPixCode(orderNum string, totalCents int64) string {
	amt := fmt.Sprintf("%.2f", float64(totalCents)/100.0)
	return fmt.Sprintf("00020126580014BR.GOV.BCB.PIX0136duelworld-sandbox@pix.local520400005303986540%d%s5802BR5910DUEL WORLD6009SAO PAULO62070503%s6304ABCD",
		len(amt), amt, strings.ReplaceAll(orderNum, "-", "")[:minInt(10, len(strings.ReplaceAll(orderNum, "-", "")))])
}

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func isSandboxEnv() bool {
	// Sandbox confirmation grants SC without payment: never allowed in production and requires explicit opt-in.
	return os.Getenv("SERVER_ENV") != "production" &&
		strings.EqualFold(strings.TrimSpace(os.Getenv("ALLOW_SANDBOX_PAYMENTS")), "true")
}

func (s *Service) applyStoreItemTx(ctx context.Context, tx pgx.Tx, accountID string, item *StoreItem) (string, error) {
	effectMsg := item.Description
	switch item.Code {
	case "offline_extender_24h":
		tag, err := tx.Exec(ctx, `UPDATE player_farm_sessions SET offline_cap_hours = GREATEST(offline_cap_hours, 24) WHERE account_id = $1 AND is_active = TRUE`, accountID)
		if err != nil {
			return "", err
		}
		if tag.RowsAffected() == 0 {
			return "", fmt.Errorf("deploy to an active farm zone before extending offline cap")
		}
		effectMsg = "Offline farm cap extended to 24h!"
	case "offline_extender_48h":
		tag, err := tx.Exec(ctx, `UPDATE player_farm_sessions SET offline_cap_hours = GREATEST(offline_cap_hours, 48) WHERE account_id = $1 AND is_active = TRUE`, accountID)
		if err != nil {
			return "", err
		}
		if tag.RowsAffected() == 0 {
			return "", fmt.Errorf("deploy to an active farm zone before extending offline cap")
		}
		effectMsg = "Millennium Clock activated: offline farm cap extended to 48h!"
	case "farm_speed_2x_1h":
		tag, err := tx.Exec(ctx, `UPDATE player_farm_sessions SET speed_multiplier = 2.0, boost_expires_at = GREATEST(NOW(), COALESCE(boost_expires_at, NOW())) + INTERVAL '1 hour' WHERE account_id = $1 AND is_active = TRUE`, accountID)
		if err != nil {
			return "", err
		}
		if tag.RowsAffected() == 0 {
			return "", fmt.Errorf("deploy to an active farm zone before activating 2x Farm Speed")
		}
		effectMsg = "2x Farm Speed active (+1 hour)!"
	case "farm_speed_2x_6h":
		tag, err := tx.Exec(ctx, `UPDATE player_farm_sessions SET speed_multiplier = 2.0, boost_expires_at = GREATEST(NOW(), COALESCE(boost_expires_at, NOW())) + INTERVAL '6 hours' WHERE account_id = $1 AND is_active = TRUE`, accountID)
		if err != nil {
			return "", err
		}
		if tag.RowsAffected() == 0 {
			return "", fmt.Errorf("deploy to an active farm zone before activating 2x Farm Speed")
		}
		effectMsg = "Hyper 2x Farm Speed active (+6 hours)!"
	case "instant_collect_2h":
		var vipLvl int
		_ = tx.QueryRow(ctx, `
			SELECT CASE WHEN vip_expires_at IS NOT NULL AND vip_expires_at <= NOW() THEN 0 ELSE vip_level END
			FROM player_vip WHERE account_id = $1`, accountID).Scan(&vipLvl)
		mult := 1.0 + float64(vipLvl)*0.25
		dpGain := int64(360.0 * mult)
		dustGain := int64(30.0 * mult)
		essGain := int64(2.0 * mult)
		xpGain := int64(60.0 * mult)
		if _, err := tx.Exec(ctx, `
			UPDATE account_wallets SET duel_points = duel_points + $1, card_dust = card_dust + $2, shadow_essence = shadow_essence + $3, updated_at = NOW()
			WHERE account_id = $4`, dpGain, dustGain, essGain, accountID); err != nil {
			return "", err
		}
		if _, err := tx.Exec(ctx, `
			UPDATE account_progression SET duelist_xp = duelist_xp + $1, updated_at = NOW()
			WHERE account_id = $2`, xpGain, accountID); err != nil {
			return "", err
		}
		effectMsg = fmt.Sprintf("Time Warp (2h): +%d DP, +%d Dust, +%d Ess., +%d XP!", dpGain, dustGain, essGain, xpGain)
	case "xp_booster_24h":
		if _, err := tx.Exec(ctx, `UPDATE account_progression SET xp_boost_expires_at = GREATEST(NOW(), COALESCE(xp_boost_expires_at, NOW())) + INTERVAL '24 hours', updated_at = NOW() WHERE account_id = $1`, accountID); err != nil {
			return "", err
		}
		effectMsg = "+50% Duelist XP Booster active (+24 hours)!"
	case "bundle_duelist_chest":
		if _, err := tx.Exec(ctx, `
			UPDATE account_wallets SET duel_points = duel_points + 3000, card_dust = card_dust + 350, shadow_essence = shadow_essence + 10, updated_at = NOW()
			WHERE account_id = $1`, accountID); err != nil {
			return "", err
		}
		effectMsg = "+3,000 DP, +350 Dust & +10 Shadow Essence!"
	case "bundle_dp_2500":
		if _, err := tx.Exec(ctx, `UPDATE account_wallets SET duel_points = duel_points + 2500, updated_at = NOW() WHERE account_id = $1`, accountID); err != nil {
			return "", err
		}
		effectMsg = "+2,500 Duel Points!"
	case "bundle_dust_500":
		if _, err := tx.Exec(ctx, `UPDATE account_wallets SET card_dust = card_dust + 500, updated_at = NOW() WHERE account_id = $1`, accountID); err != nil {
			return "", err
		}
		effectMsg = "+500 Card Dust!"
	case "bundle_essence_15":
		if _, err := tx.Exec(ctx, `UPDATE account_wallets SET shadow_essence = shadow_essence + 15, updated_at = NOW() WHERE account_id = $1`, accountID); err != nil {
			return "", err
		}
		effectMsg = "+15 Shadow Essence!"
	case "card_pack_standard", "card_pack_triple", "card_pack_foil":
		pullCount := 5
		foilLvl := 0
		label := "Standard Pack"
		if item.Code == "card_pack_triple" {
			pullCount = 15
			label = "Triple Pack Combo"
		} else if item.Code == "card_pack_foil" {
			pullCount = 3
			foilLvl = 1
			label = "Premium Foil Pack"
		}
		rows, err := tx.Query(ctx, `SELECT id FROM cards WHERE is_in_pool = TRUE ORDER BY RANDOM() LIMIT $1`, pullCount)
		if err != nil {
			return "", err
		}
		var pulledIDs []int64
		for rows.Next() {
			var cid int64
			if err := rows.Scan(&cid); err == nil {
				pulledIDs = append(pulledIDs, cid)
			}
		}
		rows.Close()
		for _, cid := range pulledIDs {
			tag, err := tx.Exec(ctx, `UPDATE player_cards SET quantity = quantity + 1 WHERE account_id = $1 AND card_id = $2 AND foil_level = $3 AND is_tradeable = TRUE`, accountID, cid, foilLvl)
			if err != nil {
				return "", err
			}
			if tag.RowsAffected() == 0 {
				if _, err := tx.Exec(ctx, `INSERT INTO player_cards (account_id, card_id, quantity, foil_level, is_tradeable) VALUES ($1, $2, 1, $3, TRUE)`, accountID, cid, foilLvl); err != nil {
					return "", err
				}
			}
		}
		if foilLvl > 0 {
			effectMsg = fmt.Sprintf("%s: +%d Foil Lv.1 cards added!", label, len(pulledIDs))
		} else {
			effectMsg = fmt.Sprintf("%s: +%d Season 1 cards added!", label, len(pulledIDs))
		}
	}
	return effectMsg, nil
}

func (s *Service) logOrderEvent(ctx context.Context, tx pgx.Tx, orderID, eventType, message string) error {
	_, err := tx.Exec(ctx, `
		INSERT INTO store_order_events (order_id, event_type, message)
		VALUES ($1, $2, $3)`, orderID, eventType, message)
	return err
}

func (s *Service) loadOrderFull(ctx context.Context, accountID, orderID string) (*StoreOrder, error) {
	var o StoreOrder
	err := s.db.QueryRow(ctx, `
		SELECT id::text, order_number, account_id::text, status, currency, payment_method, provider,
		       total_cents, total_sc, payment_ref, external_payment_id, pix_code, pix_qr_base64, approve_url, notes,
		       created_at, paid_at, delivered_at, updated_at
		FROM store_orders
		WHERE id = $1::uuid AND account_id = $2::uuid`, orderID, accountID,
	).Scan(&o.ID, &o.OrderNumber, &o.AccountID, &o.Status, &o.Currency, &o.PaymentMethod, &o.Provider,
		&o.TotalCents, &o.TotalSC, &o.PaymentRef, &o.ExternalPaymentID, &o.PixCode, &o.PixQRBase64, &o.ApproveURL, &o.Notes,
		&o.CreatedAt, &o.PaidAt, &o.DeliveredAt, &o.UpdatedAt)
	if err != nil {
		return nil, fmt.Errorf("order not found")
	}

	itemRows, err := s.db.Query(ctx, `
		SELECT id::text, order_id::text, item_type, item_code, item_name,
		       quantity, unit_price_cents, unit_cost_sc, delivered, delivery_summary
		FROM store_order_items WHERE order_id = $1::uuid ORDER BY id ASC`, o.ID)
	if err == nil {
		for itemRows.Next() {
			var it StoreOrderItem
			if itemRows.Scan(&it.ID, &it.OrderID, &it.ItemType, &it.ItemCode, &it.ItemName,
				&it.Quantity, &it.UnitPriceCents, &it.UnitCostSC, &it.Delivered, &it.DeliverySummary) == nil {
				o.Items = append(o.Items, it)
			}
		}
		itemRows.Close()
	}

	evtRows, err := s.db.Query(ctx, `
		SELECT id::text, order_id::text, event_type, message, created_at
		FROM store_order_events WHERE order_id = $1::uuid ORDER BY created_at ASC`, o.ID)
	if err == nil {
		for evtRows.Next() {
			var ev StoreOrderEvent
			if evtRows.Scan(&ev.ID, &ev.OrderID, &ev.EventType, &ev.Message, &ev.CreatedAt) == nil {
				o.Events = append(o.Events, ev)
			}
		}
		evtRows.Close()
	}

	o.CanSandboxPay = isSandboxEnv() && o.Currency != "SC" && (o.Status == "awaiting_payment" || o.Status == "pending")
	return &o, nil
}

func (s *Service) CreateOrder(ctx context.Context, accountID string, req CreateOrderRequest) (*StoreOrder, error) {
	if len(req.Items) == 0 {
		return nil, fmt.Errorf("cart is empty")
	}
	if len(req.Items) > 20 {
		return nil, fmt.Errorf("too many distinct items in one order (max 20)")
	}

	// Determine order type (cannot mix wallet SC items and real-money bundles)
	hasSCItem := false
	hasBundle := false
	for _, it := range req.Items {
		if it.Quantity <= 0 || it.Quantity > 20 {
			return nil, fmt.Errorf("quantity for %s must be between 1 and 20", it.ItemCode)
		}
		switch strings.ToLower(strings.TrimSpace(it.ItemType)) {
		case "sc_item":
			hasSCItem = true
		case "sc_bundle":
			hasBundle = true
		default:
			return nil, fmt.Errorf("unsupported item_type %q", it.ItemType)
		}
	}
	if hasSCItem && hasBundle {
		return nil, fmt.Errorf("cannot mix Soul Crystal items and real-money bundles in the same order")
	}

	currency := strings.ToUpper(strings.TrimSpace(req.Currency))
	method := strings.ToLower(strings.TrimSpace(req.PaymentMethod))
	if hasSCItem {
		currency = "SC"
		method = "wallet_sc"
	} else {
		if currency != "BRL" {
			currency = "USD"
		}
		if method != "pix" && method != "card" && method != "paypal" {
			if currency == "BRL" {
				method = "pix"
			} else {
				method = "card"
			}
		}
	}

	var vipActive bool
	_ = s.db.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM player_vip WHERE account_id = $1 AND vip_expires_at > NOW())`, accountID).Scan(&vipActive)

	// Build normalized order lines using authoritative server catalog prices
	type normLine struct {
		itemType       string
		itemCode       string
		itemName       string
		qty            int
		unitPriceCents int64
		unitCostSC     int
	}
	lines := make([]normLine, 0, len(req.Items))
	var totalCents int64
	var totalSC int

	for _, it := range req.Items {
		t := strings.ToLower(strings.TrimSpace(it.ItemType))
		if t == "sc_item" {
			cat := findStoreItemByCode(it.ItemCode)
			if cat == nil {
				return nil, fmt.Errorf("unknown store item %q", it.ItemCode)
			}
			unitSC := cat.CostSC
			if cat.Category == "boosts" && vipActive {
				unitSC = (cat.CostSC * 80) / 100
				if unitSC < 1 {
					unitSC = 1
				}
			}
			lines = append(lines, normLine{
				itemType:   "sc_item",
				itemCode:   cat.Code,
				itemName:   cat.Name,
				qty:        it.Quantity,
				unitCostSC: unitSC,
			})
			totalSC += unitSC * it.Quantity
		} else {
			b := findBundleByCode(it.ItemCode)
			if b == nil {
				return nil, fmt.Errorf("unknown bundle %q", it.ItemCode)
			}
			unitCents := b.PriceUSDCents
			if currency == "BRL" {
				unitCents = b.PriceBRLCents
			}
			lines = append(lines, normLine{
				itemType:       "sc_bundle",
				itemCode:       b.Code,
				itemName:       b.Name,
				qty:            it.Quantity,
				unitPriceCents: unitCents,
			})
			totalCents += unitCents * int64(it.Quantity)
		}
	}

	tx, err := s.db.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	orderNum := generateOrderNumber()
	var orderID string
	err = tx.QueryRow(ctx, `
		INSERT INTO store_orders (order_number, account_id, status, currency, payment_method, total_cents, total_sc, notes)
		VALUES ($1, $2::uuid, 'pending', $3, $4, $5, $6, $7)
		RETURNING id::text`,
		orderNum, accountID, currency, method, totalCents, totalSC, strings.TrimSpace(req.Notes),
	).Scan(&orderID)
	if err != nil {
		return nil, err
	}

	for _, l := range lines {
		if _, err := tx.Exec(ctx, `
			INSERT INTO store_order_items (order_id, item_type, item_code, item_name, quantity, unit_price_cents, unit_cost_sc)
			VALUES ($1::uuid, $2, $3, $4, $5, $6, $7)`,
			orderID, l.itemType, l.itemCode, l.itemName, l.qty, l.unitPriceCents, l.unitCostSC,
		); err != nil {
			return nil, err
		}
	}

	if err := s.logOrderEvent(ctx, tx, orderID, "created", fmt.Sprintf("Order %s created (%d item line(s)).", orderNum, len(lines))); err != nil {
		return nil, err
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return s.loadOrderFull(ctx, accountID, orderID)
}

func (s *Service) ListOrders(ctx context.Context, accountID string) ([]StoreOrder, error) {
	rows, err := s.db.Query(ctx, `
		SELECT id::text FROM store_orders
		WHERE account_id = $1::uuid
		ORDER BY created_at DESC LIMIT 30`, accountID)
	if err != nil {
		return nil, err
	}
	var ids []string
	for rows.Next() {
		var id string
		if rows.Scan(&id) == nil {
			ids = append(ids, id)
		}
	}
	rows.Close()

	out := make([]StoreOrder, 0, len(ids))
	for _, id := range ids {
		if o, err := s.loadOrderFull(ctx, accountID, id); err == nil {
			out = append(out, *o)
		}
	}
	return out, nil
}

// PayOrder processes payment initiation: SC orders pay & deliver immediately in one transaction;
// BRL/USD orders transition to awaiting_payment with payment_ref (and Pix code for Pix).
func (s *Service) PayOrder(ctx context.Context, accountID, orderID, methodOverride string) (*StoreOrder, int, error) {
	tx, err := s.db.Begin(ctx)
	if err != nil {
		return nil, 0, err
	}
	defer tx.Rollback(ctx)

	var orderNum, status, currency, method string
	var totalCents int64
	var totalSC int
	err = tx.QueryRow(ctx, `
		SELECT order_number, status, currency, payment_method, total_cents, total_sc
		FROM store_orders
		WHERE id = $1::uuid AND account_id = $2::uuid FOR UPDATE`, orderID, accountID,
	).Scan(&orderNum, &status, &currency, &method, &totalCents, &totalSC)
	if err != nil {
		return nil, 0, fmt.Errorf("order not found")
	}
	if status == "delivered" || status == "paid" {
		return nil, 0, fmt.Errorf("order %s is already paid", orderNum)
	}
	if status == "cancelled" {
		return nil, 0, fmt.Errorf("order %s was cancelled", orderNum)
	}

	if currency == "SC" {
		var bal int
		if err := tx.QueryRow(ctx, `
			UPDATE account_wallets SET soul_crystals = soul_crystals - $1, updated_at = NOW()
			WHERE account_id = $2::uuid AND soul_crystals >= $1
			RETURNING soul_crystals`, totalSC, accountID,
		).Scan(&bal); err != nil {
			return nil, 0, fmt.Errorf("insufficient Soul Crystals (need %d SC)", totalSC)
		}
		if _, err := tx.Exec(ctx, `
			INSERT INTO soul_crystal_transactions (account_id, amount, balance_after, reason)
			VALUES ($1::uuid, $2, $3, $4)`, accountID, -totalSC, bal, "order_"+orderNum); err != nil {
			return nil, 0, err
		}

		payRef := "wallet_" + uuid.New().String()[:8]
		if err := s.logOrderEvent(ctx, tx, orderID, "payment_confirmed", fmt.Sprintf("Paid %d SC from wallet (%s).", totalSC, payRef)); err != nil {
			return nil, 0, err
		}

		// Deliver every item inside the same transaction
		itemRows, err := tx.Query(ctx, `
			SELECT id::text, item_code, quantity FROM store_order_items WHERE order_id = $1::uuid`, orderID)
		if err != nil {
			return nil, 0, err
		}
		type oi struct {
			id   string
			code string
			qty  int
		}
		var items []oi
		for itemRows.Next() {
			var x oi
			if itemRows.Scan(&x.id, &x.code, &x.qty) == nil {
				items = append(items, x)
			}
		}
		itemRows.Close()

		for _, x := range items {
			cat := findStoreItemByCode(x.code)
			if cat == nil {
				return nil, 0, fmt.Errorf("item %s no longer in catalog", x.code)
			}
			var summaries []string
			for q := 0; q < x.qty; q++ {
				msg, err := s.applyStoreItemTx(ctx, tx, accountID, cat)
				if err != nil {
					return nil, 0, err
				}
				summaries = append(summaries, msg)
			}
			summary := summaries[0]
			if x.qty > 1 {
				summary = fmt.Sprintf("%dx %s (%s)", x.qty, cat.Name, summaries[0])
			}
			if _, err := tx.Exec(ctx, `
				UPDATE store_order_items SET delivered = TRUE, delivery_summary = $1 WHERE id = $2::uuid`,
				summary, x.id); err != nil {
				return nil, 0, err
			}
		}

		if _, err := tx.Exec(ctx, `
			UPDATE store_orders
			SET status = 'delivered', payment_ref = $1, paid_at = NOW(), delivered_at = NOW(), updated_at = NOW()
			WHERE id = $2::uuid`, payRef, orderID); err != nil {
			return nil, 0, err
		}
		if err := s.logOrderEvent(ctx, tx, orderID, "delivered", "All items delivered to your account."); err != nil {
			return nil, 0, err
		}
		if err := tx.Commit(ctx); err != nil {
			return nil, 0, err
		}
		o, err := s.loadOrderFull(ctx, accountID, orderID)
		return o, bal, err
	}

	// Real-money BRL / USD order -> Mercado Pago Pix / PayPal Orders v2 (or sandbox fallback)
	m := strings.ToLower(strings.TrimSpace(methodOverride))
	if m == "pix" || m == "card" || m == "paypal" {
		method = m
	}
	provider := "sandbox"
	payRef := fmt.Sprintf("pay_%s_%s", method, uuid.New().String()[:10])
	extPayID := ""
	pixCode := ""
	pixQR := ""
	approveURL := ""

	if currency == "BRL" && method == "pix" {
		if mpAccessToken() != "" {
			var payerEmail string
			_ = tx.QueryRow(ctx, `SELECT email FROM accounts WHERE id = $1::uuid`, accountID).Scan(&payerEmail)
			mpRes, mpErr := createMercadoPagoPix(ctx, orderID, orderNum, payerEmail, totalCents)
			if mpErr != nil {
				if isSandboxEnv() {
					log.Printf("[payments] Mercado Pago Pix failed (%v); falling back to sandbox Pix outside production", mpErr)
					provider = "sandbox"
					pixCode = buildPixCode(orderNum, totalCents)
					_ = s.logOrderEvent(ctx, tx, orderID, "payment_warning", fmt.Sprintf("Mercado Pago returned error; using Sandbox Pix fallback so testing can proceed (%v).", mpErr))
				} else {
					return nil, 0, fmt.Errorf("failed to create Mercado Pago Pix: %w", mpErr)
				}
			} else {
				provider = "mercadopago"
				extPayID = mpRes.PaymentID
				payRef = "mp_" + mpRes.PaymentID
				pixCode = mpRes.QRCode
				pixQR = mpRes.QRCodeBase64
			}
		} else {
			pixCode = buildPixCode(orderNum, totalCents)
		}
	} else if currency == "BRL" && method == "card" {
		if mpAccessToken() != "" {
			var payerEmail string
			_ = tx.QueryRow(ctx, `SELECT email FROM accounts WHERE id = $1::uuid`, accountID).Scan(&payerEmail)
			mpRes, mpErr := createMercadoPagoCheckoutPro(ctx, orderID, orderNum, payerEmail, totalCents)
			if mpErr != nil {
				if isSandboxEnv() {
					log.Printf("[payments] Mercado Pago Checkout Pro failed (%v); falling back to sandbox outside production", mpErr)
					provider = "sandbox"
					_ = s.logOrderEvent(ctx, tx, orderID, "payment_warning", fmt.Sprintf("Mercado Pago card checkout returned error; using Sandbox fallback (%v).", mpErr))
				} else {
					return nil, 0, fmt.Errorf("failed to create Mercado Pago card checkout: %w", mpErr)
				}
			} else {
				provider = "mercadopago"
				extPayID = mpRes.PreferenceID
				payRef = "mp_pref_" + mpRes.PreferenceID
				approveURL = mpRes.ApproveURL
			}
		}
	} else if method == "paypal" || (currency == "USD" && paypalClientID() != "" && paypalClientSecret() != "") {
		if paypalClientID() != "" && paypalClientSecret() != "" {
			ppRes, ppErr := createPayPalOrder(ctx, orderID, orderNum, currency, totalCents)
			if ppErr != nil {
				if isSandboxEnv() {
					log.Printf("[payments] PayPal failed (%v); falling back to sandbox outside production", ppErr)
					provider = "sandbox"
					_ = s.logOrderEvent(ctx, tx, orderID, "payment_warning", fmt.Sprintf("PayPal returned error; using Sandbox fallback (%v).", ppErr))
				} else {
					return nil, 0, fmt.Errorf("failed to create PayPal order: %w", ppErr)
				}
			} else {
				provider = "paypal"
				extPayID = ppRes.OrderID
				payRef = "pp_" + ppRes.OrderID
				approveURL = ppRes.ApproveURL
			}
		}
	}

	if _, err := tx.Exec(ctx, `
		UPDATE store_orders
		SET status = 'awaiting_payment', payment_method = $1, provider = $2,
		    payment_ref = $3, external_payment_id = $4, pix_code = $5, pix_qr_base64 = $6,
		    approve_url = $7, updated_at = NOW()
		WHERE id = $8::uuid`, method, provider, payRef, extPayID, pixCode, pixQR, approveURL, orderID); err != nil {
		return nil, 0, err
	}
	if err := s.logOrderEvent(ctx, tx, orderID, "payment_initiated",
		fmt.Sprintf("Payment initiated via %s / %s (%s). Awaiting confirmation.", strings.ToUpper(provider), strings.ToUpper(method), payRef)); err != nil {
		return nil, 0, err
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, 0, err
	}
	o, err := s.loadOrderFull(ctx, accountID, orderID)
	return o, -1, err
}

// ConfirmOrderPayment confirms a real-money order (sandbox/non-production) and delivers SC bundles atomically.
func (s *Service) ConfirmOrderPayment(ctx context.Context, accountID, orderID string) (*StoreOrder, int, error) {
	if !isSandboxEnv() {
		return nil, 0, fmt.Errorf("payment confirmation in production requires gateway webhook verification")
	}
	var owner string
	if err := s.db.QueryRow(ctx, `SELECT account_id::text FROM store_orders WHERE id = $1::uuid`, orderID).Scan(&owner); err != nil || owner != accountID {
		return nil, 0, fmt.Errorf("order not found")
	}
	return s.fulfillRealMoneyOrder(ctx, orderID, "sandbox", "sbx_"+uuid.New().String()[:10])
}

func (s *Service) CancelOrder(ctx context.Context, accountID, orderID string) (*StoreOrder, error) {
	tx, err := s.db.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	var status string
	if err := tx.QueryRow(ctx, `
		SELECT status FROM store_orders WHERE id = $1::uuid AND account_id = $2::uuid FOR UPDATE`,
		orderID, accountID,
	).Scan(&status); err != nil {
		return nil, fmt.Errorf("order not found")
	}
	if status != "pending" && status != "awaiting_payment" {
		return nil, fmt.Errorf("only pending or awaiting_payment orders can be cancelled")
	}
	if _, err := tx.Exec(ctx, `
		UPDATE store_orders SET status = 'cancelled', updated_at = NOW() WHERE id = $1::uuid`, orderID); err != nil {
		return nil, err
	}
	if err := s.logOrderEvent(ctx, tx, orderID, "cancelled", "Order cancelled by player."); err != nil {
		return nil, err
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return s.loadOrderFull(ctx, accountID, orderID)
}

// HTTP Handlers
func (h *Handler) CreateOrder(c *fiber.Ctx) error {
	var req CreateOrderRequest
	if err := c.BodyParser(&req); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "invalid request body")
	}
	o, err := h.svc.CreateOrder(c.Context(), c.Locals("account_id").(string), req)
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	}
	return c.Status(fiber.StatusCreated).JSON(fiber.Map{"order": o})
}

func (h *Handler) ListOrders(c *fiber.Ctx) error {
	orders, err := h.svc.ListOrders(c.Context(), c.Locals("account_id").(string))
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}
	return c.JSON(fiber.Map{"orders": orders})
}

func (h *Handler) GetOrder(c *fiber.Ctx) error {
	o, err := h.svc.loadOrderFull(c.Context(), c.Locals("account_id").(string), c.Params("id"))
	if err != nil {
		return fiber.NewError(fiber.StatusNotFound, err.Error())
	}
	// Safety net: if a real-money Mercado Pago order (Pix OR Checkout Pro card) is still awaiting_payment,
	// verify directly against Mercado Pago API so paid orders deliver even if a webhook was missed.
	if o != nil && o.Status == "awaiting_payment" && o.Provider == "mercadopago" {
		if strings.HasPrefix(o.PaymentRef, "mp_pref_") || strings.HasPrefix(o.ExternalPaymentID, "pref_") {
			if payID, paidCurrency, paidCents, serr := searchMercadoPagoApprovedPaymentByRef(c.Context(), o.ID); serr == nil && payID != "" {
				if paidInFull(paidCurrency, paidCents, o.Currency, o.TotalCents) {
					if updated, _, ferr := h.svc.fulfillRealMoneyOrder(c.Context(), o.ID, "mercadopago", "mp_"+payID); ferr == nil && updated != nil {
						o = updated
					}
				}
			}
		} else if o.ExternalPaymentID != "" {
			if status, _, paidCurrency, paidCents, verr := fetchMercadoPagoPayment(c.Context(), o.ExternalPaymentID); verr == nil && status == "approved" {
				if paidInFull(paidCurrency, paidCents, o.Currency, o.TotalCents) {
					if updated, _, ferr := h.svc.fulfillRealMoneyOrder(c.Context(), o.ID, "mercadopago", "mp_"+o.ExternalPaymentID); ferr == nil && updated != nil {
						o = updated
					}
				}
			}
		}
	}
	return c.JSON(fiber.Map{"order": o})
}

func (h *Handler) PayOrder(c *fiber.Ctx) error {
	var req PayOrderRequest
	_ = c.BodyParser(&req)
	o, bal, err := h.svc.PayOrder(c.Context(), c.Locals("account_id").(string), c.Params("id"), req.PaymentMethod)
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	}
	resp := fiber.Map{"order": o}
	if bal >= 0 {
		resp["soul_crystals"] = bal
	}
	return c.JSON(resp)
}

func (h *Handler) ConfirmOrderPayment(c *fiber.Ctx) error {
	o, bal, err := h.svc.ConfirmOrderPayment(c.Context(), c.Locals("account_id").(string), c.Params("id"))
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	}
	return c.JSON(fiber.Map{"order": o, "soul_crystals": bal})
}

func (h *Handler) CancelOrder(c *fiber.Ctx) error {
	o, err := h.svc.CancelOrder(c.Context(), c.Locals("account_id").(string), c.Params("id"))
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	}
	return c.JSON(fiber.Map{"order": o})
}
