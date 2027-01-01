package monetization

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/jackc/pgx/v5"
	"io"
	"log"
	"math"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"
)

var gatewayHTTPClient = &http.Client{Timeout: 15 * time.Second}

// ==================== ENV HELPERS ====================

func mpAccessToken() string {
	return strings.TrimSpace(os.Getenv("MP_ACCESS_TOKEN"))
}

func mpWebhookURL() string {
	if u := strings.TrimSpace(os.Getenv("MP_WEBHOOK_URL")); u != "" {
		return u
	}
	base := strings.TrimRight(strings.TrimSpace(os.Getenv("PUBLIC_BASE_URL")), "/")
	if base != "" {
		return base + "/api/v1/webhooks/mercadopago"
	}
	return ""
}

func paypalClientID() string {
	return strings.TrimSpace(os.Getenv("PAYPAL_CLIENT_ID"))
}

func paypalClientSecret() string {
	return strings.TrimSpace(os.Getenv("PAYPAL_CLIENT_SECRET"))
}

var paypalBaseURL = func() string {
	if strings.EqualFold(strings.TrimSpace(os.Getenv("PAYPAL_ENV")), "live") {
		return "https://api-m.paypal.com"
	}
	return "https://api-m.sandbox.paypal.com"
}

func paypalReturnURLs() (string, string) {
	base := strings.TrimRight(strings.TrimSpace(os.Getenv("PUBLIC_BASE_URL")), "/")
	if base == "" {
		base = "https://duelworld-api.onrender.com"
	}
	return base + "/?paypal=success", base + "/?paypal=cancel"
}

// ==================== SHARED IDEMPOTENT FULFILLMENT ====================

// fulfillRealMoneyOrder atomically confirms payment and delivers all SC bundles in an order exactly once.
func (s *Service) fulfillRealMoneyOrder(ctx context.Context, orderID, provider, payRef string) (*StoreOrder, int, error) {
	tx, err := s.db.Begin(ctx)
	if err != nil {
		return nil, 0, err
	}
	defer tx.Rollback(ctx)

	var accountID, orderNum, status, currency, existingRef string
	err = tx.QueryRow(ctx, `
		SELECT account_id::text, order_number, status, currency, payment_ref
		FROM store_orders
		WHERE id = $1::uuid FOR UPDATE`, orderID,
	).Scan(&accountID, &orderNum, &status, &currency, &existingRef)
	if err != nil {
		return nil, 0, fmt.Errorf("order not found")
	}
	if status == "delivered" {
		// Idempotent no-op for duplicate webhook deliveries
		var bal int
		_ = tx.QueryRow(ctx, `SELECT soul_crystals FROM account_wallets WHERE account_id = $1::uuid`, accountID).Scan(&bal)
		_ = tx.Rollback(ctx)
		o, lerr := s.loadOrderFull(ctx, accountID, orderID)
		return o, bal, lerr
	}
	if status == "cancelled" {
		return nil, 0, fmt.Errorf("order %s was cancelled", orderNum)
	}
	if currency == "SC" {
		return nil, 0, fmt.Errorf("SC orders are settled via /pay")
	}
	if payRef == "" {
		payRef = existingRef
	}

	if err := s.logOrderEvent(ctx, tx, orderID, "payment_confirmed",
		fmt.Sprintf("Payment confirmed via %s (%s).", strings.ToUpper(provider), payRef)); err != nil {
		return nil, 0, err
	}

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

	totalSCGranted := 0
	totalVIPDays := 0
	for _, x := range items {
		b := findBundleByCode(x.code)
		if b == nil {
			return nil, 0, fmt.Errorf("bundle %s no longer in catalog", x.code)
		}
		grant := (b.SoulCrystals + b.BonusSC) * x.qty
		vipDays := b.VIPDays * x.qty
		totalSCGranted += grant
		totalVIPDays += vipDays
		summary := fmt.Sprintf("+%d SC delivered (%dx %s)", grant, x.qty, b.Name)
		if vipDays > 0 {
			summary = fmt.Sprintf("👑 +%dd VIP + %d SC delivered (%dx %s)", vipDays, grant, x.qty, b.Name)
		}
		if _, err := tx.Exec(ctx, `
			UPDATE store_order_items SET delivered = TRUE, delivery_summary = $1 WHERE id = $2::uuid`,
			summary, x.id); err != nil {
			return nil, 0, err
		}
	}

	var bal int
	if totalSCGranted > 0 {
		if err := tx.QueryRow(ctx, `
			UPDATE account_wallets SET soul_crystals = soul_crystals + $1, updated_at = NOW()
			WHERE account_id = $2::uuid RETURNING soul_crystals`, totalSCGranted, accountID,
		).Scan(&bal); err != nil {
			return nil, 0, err
		}
		if _, err := tx.Exec(ctx, `
			INSERT INTO soul_crystal_transactions (account_id, amount, balance_after, reason, stripe_payment_id)
			VALUES ($1::uuid, $2, $3, $4, $5)`, accountID, totalSCGranted, bal, "order_"+orderNum, payRef); err != nil {
			return nil, 0, err
		}
	} else {
		_ = tx.QueryRow(ctx, `SELECT soul_crystals FROM account_wallets WHERE account_id = $1::uuid`, accountID).Scan(&bal)
	}

	if totalVIPDays > 0 {
		if err := s.grantVIPDaysTx(ctx, tx, accountID, totalVIPDays); err != nil {
			return nil, 0, err
		}
	}

	if _, err := tx.Exec(ctx, `
		UPDATE store_orders
		SET status = 'delivered', provider = CASE WHEN $1 <> '' THEN $1 ELSE provider END,
		    payment_ref = $2, paid_at = NOW(), delivered_at = NOW(), updated_at = NOW()
		WHERE id = $3::uuid`, provider, payRef, orderID); err != nil {
		return nil, 0, err
	}
	deliveredMsg := fmt.Sprintf("Delivered +%d Soul Crystals to your wallet.", totalSCGranted)
	if totalVIPDays > 0 {
		deliveredMsg = fmt.Sprintf("Activated +%d VIP day(s) and delivered +%d bonus Soul Crystals.", totalVIPDays, totalSCGranted)
	}
	if err := s.logOrderEvent(ctx, tx, orderID, "delivered", deliveredMsg); err != nil {
		return nil, 0, err
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, 0, err
	}
	o, err := s.loadOrderFull(ctx, accountID, orderID)
	return o, bal, err
}

// ==================== MERCADO PAGO PIX ADAPTER ====================

type mpPixResult struct {
	PaymentID    string
	QRCode       string
	QRCodeBase64 string
}

func createMercadoPagoPix(ctx context.Context, orderID, orderNum, payerEmail string, totalCents int64) (*mpPixResult, error) {
	token := mpAccessToken()
	if token == "" {
		return nil, fmt.Errorf("MP_ACCESS_TOKEN not configured")
	}
	// Only force a @testuser.com email when MP_TEST_PAYER_EMAIL is explicitly configured
	// or the token uses the legacy TEST- prefix. Never override real emails on APP_USR- live tokens.
	if testEmail := strings.TrimSpace(os.Getenv("MP_TEST_PAYER_EMAIL")); testEmail != "" {
		payerEmail = testEmail
	} else if strings.HasPrefix(token, "TEST-") && !strings.HasSuffix(strings.ToLower(payerEmail), "@testuser.com") {
		payerEmail = "test_user_123456@testuser.com"
	} else if payerEmail == "" {
		payerEmail = "player@duelworld.local"
	}
	expTime := time.Now().UTC().Add(30 * time.Minute).Format("2006-01-02T15:04:05.000-07:00")
	payload := map[string]interface{}{
		"transaction_amount": float64(totalCents) / 100.0,
		"description":        fmt.Sprintf("Duel World Order %s", orderNum),
		"payment_method_id":  "pix",
		"external_reference": orderID,
		"date_of_expiration": expTime,
		"payer": map[string]string{
			"email": payerEmail,
		},
	}
	if wh := mpWebhookURL(); wh != "" {
		payload["notification_url"] = wh
	}
	body, err := json.Marshal(payload)
	if err != nil {
		return nil, err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, "https://api.mercadopago.com/v1/payments", bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Idempotency-Key", "dw-pix-"+orderID)

	resp, err := gatewayHTTPClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("mercado pago error (%d): %s", resp.StatusCode, string(raw))
	}

	var parsed struct {
		ID                 int64 `json:"id"`
		PointOfInteraction struct {
			TransactionData struct {
				QRCode       string `json:"qr_code"`
				QRCodeBase64 string `json:"qr_code_base64"`
			} `json:"transaction_data"`
		} `json:"point_of_interaction"`
	}
	if err := json.Unmarshal(raw, &parsed); err != nil {
		return nil, err
	}
	return &mpPixResult{
		PaymentID:    strconv.FormatInt(parsed.ID, 10),
		QRCode:       parsed.PointOfInteraction.TransactionData.QRCode,
		QRCodeBase64: parsed.PointOfInteraction.TransactionData.QRCodeBase64,
	}, nil
}

type mpCheckoutResult struct {
	PreferenceID string
	ApproveURL   string
}

// createMercadoPagoCheckoutPro creates a hosted Mercado Pago Checkout Pro preference for BRL card payments
// (zero card data touches our server; confirmation arrives via the existing /api/v1/webhooks/mercadopago webhook).
func createMercadoPagoCheckoutPro(ctx context.Context, orderID, orderNum, payerEmail string, totalCents int64) (*mpCheckoutResult, error) {
	token := mpAccessToken()
	if token == "" {
		return nil, fmt.Errorf("MP_ACCESS_TOKEN not configured")
	}
	base := strings.TrimRight(strings.TrimSpace(os.Getenv("PUBLIC_BASE_URL")), "/")
	if base == "" {
		base = "https://duelworld-api.onrender.com"
	}
	if payerEmail == "" {
		payerEmail = "player@duelworld.local"
	}
	payload := map[string]interface{}{
		"items": []map[string]interface{}{
			{
				"id":          orderID,
				"title":       fmt.Sprintf("Duel World Order %s", orderNum),
				"quantity":    1,
				"currency_id": "BRL",
				"unit_price":  float64(totalCents) / 100.0,
			},
		},
		"payer": map[string]string{
			"email": payerEmail,
		},
		"external_reference": orderID,
		"back_urls": map[string]string{
			"success": base + "/?payment=success",
			"failure": base + "/?payment=failure",
			"pending": base + "/?payment=pending",
		},
		"auto_return": "approved",
		"payment_methods": map[string]interface{}{
			"excluded_payment_types": []map[string]string{
				{"id": "ticket"},
			},
		},
	}
	if wh := mpWebhookURL(); wh != "" {
		payload["notification_url"] = wh
	}
	body, err := json.Marshal(payload)
	if err != nil {
		return nil, err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, "https://api.mercadopago.com/checkout/preferences", bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")

	resp, err := gatewayHTTPClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("mercado pago checkout error (%d): %s", resp.StatusCode, string(raw))
	}

	var parsed struct {
		ID               string `json:"id"`
		InitPoint        string `json:"init_point"`
		SandboxInitPoint string `json:"sandbox_init_point"`
	}
	if err := json.Unmarshal(raw, &parsed); err != nil {
		return nil, err
	}
	approve := parsed.InitPoint
	if approve == "" {
		approve = parsed.SandboxInitPoint
	}
	if approve == "" {
		return nil, fmt.Errorf("mercado pago checkout returned empty init_point")
	}
	return &mpCheckoutResult{
		PreferenceID: parsed.ID,
		ApproveURL:   approve,
	}, nil
}

func fetchMercadoPagoPayment(ctx context.Context, paymentID string) (status string, externalRef string, currency string, cents int64, err error) {
	token := mpAccessToken()
	if token == "" {
		return "", "", "", 0, fmt.Errorf("MP_ACCESS_TOKEN not configured")
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "https://api.mercadopago.com/v1/payments/"+url.PathEscape(paymentID), nil)
	if err != nil {
		return "", "", "", 0, err
	}
	req.Header.Set("Authorization", "Bearer "+token)

	resp, err := gatewayHTTPClient.Do(req)
	if err != nil {
		return "", "", "", 0, err
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return "", "", "", 0, fmt.Errorf("mercado pago verify error (%d): %s", resp.StatusCode, string(raw))
	}
	var parsed struct {
		Status            string  `json:"status"`
		ExternalReference string  `json:"external_reference"`
		Currency          string  `json:"currency_id"`
		Amount            float64 `json:"transaction_amount"`
	}
	if err := json.Unmarshal(raw, &parsed); err != nil {
		return "", "", "", 0, err
	}
	return parsed.Status, parsed.ExternalReference, parsed.Currency, int64(math.Round(parsed.Amount * 100)), nil
}

// searchMercadoPagoApprovedPaymentByRef finds an approved payment on Mercado Pago Checkout Pro matching external_reference (order ID).
func searchMercadoPagoApprovedPaymentByRef(ctx context.Context, externalRef string) (paymentID string, currency string, cents int64, err error) {
	token := mpAccessToken()
	if token == "" {
		return "", "", 0, fmt.Errorf("MP_ACCESS_TOKEN not configured")
	}
	if strings.TrimSpace(externalRef) == "" {
		return "", "", 0, nil
	}
	endpoint := "https://api.mercadopago.com/v1/payments/search?external_reference=" + url.QueryEscape(externalRef) + "&status=approved&sort=date_created&criteria=desc&limit=1"
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return "", "", 0, err
	}
	req.Header.Set("Authorization", "Bearer "+token)

	resp, err := gatewayHTTPClient.Do(req)
	if err != nil {
		return "", "", 0, err
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return "", "", 0, fmt.Errorf("mercado pago search error (%d)", resp.StatusCode)
	}
	var parsed struct {
		Results []struct {
			ID                interface{} `json:"id"`
			Status            string      `json:"status"`
			ExternalReference string      `json:"external_reference"`
			Currency          string      `json:"currency_id"`
			Amount            float64     `json:"transaction_amount"`
		} `json:"results"`
	}
	if err := json.Unmarshal(raw, &parsed); err != nil {
		return "", "", 0, err
	}
	for _, r := range parsed.Results {
		if r.Status != "approved" || r.ExternalReference != externalRef {
			continue
		}
		var pid string
		switch v := r.ID.(type) {
		case string:
			pid = v
		case float64:
			pid = strconv.FormatInt(int64(v), 10)
		}
		if pid != "" {
			return pid, r.Currency, int64(math.Round(r.Amount * 100)), nil
		}
	}
	return "", "", 0, nil
}

// paidInFull reports whether a payment covers the order total in the order's currency.
func paidInFull(paidCurrency string, paidCents int64, currency string, totalCents int64) bool {
	return paidCurrency == currency && paidCents >= totalCents
}

// MercadoPagoWebhook receives payment notifications and verifies status via Mercado Pago API before delivering.
func (h *Handler) MercadoPagoWebhook(c *fiber.Ctx) error {
	var body struct {
		Type   string `json:"type"`
		Action string `json:"action"`
		Data   struct {
			ID interface{} `json:"id"`
		} `json:"data"`
	}
	_ = c.BodyParser(&body)

	paymentID := ""
	switch v := body.Data.ID.(type) {
	case string:
		paymentID = v
	case float64:
		paymentID = strconv.FormatInt(int64(v), 10)
	}
	if paymentID == "" {
		paymentID = c.Query("data.id", c.Query("id"))
	}
	if paymentID == "" {
		return c.Status(fiber.StatusOK).JSON(fiber.Map{"ignored": true, "reason": "no payment id"})
	}

	status, externalRef, paidCurrency, paidCents, err := fetchMercadoPagoPayment(c.Context(), paymentID)
	if err != nil {
		log.Printf("[payments] Mercado Pago verify failed for payment %s: %v", paymentID, err)
		return c.Status(fiber.StatusBadGateway).JSON(fiber.Map{"error": "payment verification failed"})
	}
	if status != "approved" {
		return c.Status(fiber.StatusOK).JSON(fiber.Map{"status": status, "delivered": false})
	}
	if externalRef == "" {
		// Fallback lookup by external_payment_id
		_ = h.svc.db.QueryRow(c.Context(),
			`SELECT id::text FROM store_orders WHERE external_payment_id = $1 LIMIT 1`, paymentID).Scan(&externalRef)
	}
	if externalRef == "" {
		return c.Status(fiber.StatusOK).JSON(fiber.Map{"ignored": true, "reason": "order not matched"})
	}

	var currency string
	var totalCents int64
	if err := h.svc.db.QueryRow(c.Context(),
		`SELECT currency, total_cents FROM store_orders WHERE id::text = $1`, externalRef,
	).Scan(&currency, &totalCents); err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, "order lookup failed")
	}
	if !paidInFull(paidCurrency, paidCents, currency, totalCents) {
		log.Printf("[payments] Mercado Pago payment %s does not match order %s: paid %d %s, expected %d %s",
			paymentID, externalRef, paidCents, paidCurrency, totalCents, currency)
		return c.JSON(fiber.Map{"delivered": false, "reason": "amount mismatch"})
	}

	order, _, err := h.svc.fulfillRealMoneyOrder(c.Context(), externalRef, "mercadopago", "mp_"+paymentID)
	if err != nil {
		return c.Status(fiber.StatusOK).JSON(fiber.Map{"warning": err.Error()})
	}
	return c.Status(fiber.StatusOK).JSON(fiber.Map{"delivered": true, "order_number": order.OrderNumber})
}

// ==================== PAYPAL ORDERS V2 ADAPTER ====================

func getPayPalAccessToken(ctx context.Context) (string, error) {
	cid, sec := paypalClientID(), paypalClientSecret()
	if cid == "" || sec == "" {
		return "", fmt.Errorf("PAYPAL_CLIENT_ID / PAYPAL_CLIENT_SECRET not configured")
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, paypalBaseURL()+"/v1/oauth2/token", strings.NewReader("grant_type=client_credentials"))
	if err != nil {
		return "", err
	}
	auth := base64.StdEncoding.EncodeToString([]byte(cid + ":" + sec))
	req.Header.Set("Authorization", "Basic "+auth)
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	resp, err := gatewayHTTPClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return "", fmt.Errorf("paypal oauth error (%d): %s", resp.StatusCode, string(raw))
	}
	var parsed struct {
		AccessToken string `json:"access_token"`
	}
	if err := json.Unmarshal(raw, &parsed); err != nil || parsed.AccessToken == "" {
		return "", fmt.Errorf("paypal oauth returned empty token")
	}
	return parsed.AccessToken, nil
}

type paypalOrderResult struct {
	OrderID    string
	ApproveURL string
}

func createPayPalOrder(ctx context.Context, orderID, orderNum, currency string, totalCents int64) (*paypalOrderResult, error) {
	token, err := getPayPalAccessToken(ctx)
	if err != nil {
		return nil, err
	}
	returnURL, cancelURL := paypalReturnURLs()
	val := fmt.Sprintf("%.2f", float64(totalCents)/100.0)
	payload := map[string]interface{}{
		"intent": "CAPTURE",
		"purchase_units": []map[string]interface{}{
			{
				"reference_id": orderID,
				"custom_id":    orderID,
				"description":  fmt.Sprintf("Duel World Order %s", orderNum),
				"amount": map[string]string{
					"currency_code": currency,
					"value":         val,
				},
			},
		},
		"application_context": map[string]string{
			"brand_name":          "Duel World",
			"shipping_preference": "NO_SHIPPING",
			"user_action":         "PAY_NOW",
			"return_url":          returnURL,
			"cancel_url":          cancelURL,
		},
	}
	body, err := json.Marshal(payload)
	if err != nil {
		return nil, err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, paypalBaseURL()+"/v2/checkout/orders", bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("PayPal-Request-Id", "dw-pp-"+orderID)

	resp, err := gatewayHTTPClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("paypal create order error (%d): %s", resp.StatusCode, string(raw))
	}

	var parsed struct {
		ID    string `json:"id"`
		Links []struct {
			Href string `json:"href"`
			Rel  string `json:"rel"`
		} `json:"links"`
	}
	if err := json.Unmarshal(raw, &parsed); err != nil || parsed.ID == "" {
		return nil, fmt.Errorf("invalid paypal order response")
	}
	approve := ""
	for _, l := range parsed.Links {
		if l.Rel == "approve" {
			approve = l.Href
			break
		}
	}
	return &paypalOrderResult{OrderID: parsed.ID, ApproveURL: approve}, nil
}

// paypalCall performs an authenticated PayPal API request and decodes the order it returns.
func paypalCall(ctx context.Context, method, path, requestID string) (*paypalOrder, error) {
	token, err := getPayPalAccessToken(ctx)
	if err != nil {
		return nil, err
	}
	req, err := http.NewRequestWithContext(ctx, method, paypalBaseURL()+path, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")
	if requestID != "" {
		req.Header.Set("PayPal-Request-Id", requestID)
	}
	resp, err := gatewayHTTPClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("paypal api error (%d)", resp.StatusCode)
	}
	var o paypalOrder
	if err := json.NewDecoder(resp.Body).Decode(&o); err != nil {
		return nil, err
	}
	return &o, nil
}

type paypalAmount struct {
	Currency string `json:"currency_code"`
	Value    string `json:"value"`
}

type paypalOrder struct {
	Status        string `json:"status"`
	PurchaseUnits []struct {
		CustomID string       `json:"custom_id"`
		Amount   paypalAmount `json:"amount"`
		Payments struct {
			Captures []struct {
				ID     string       `json:"id"`
				Status string       `json:"status"`
				Amount paypalAmount `json:"amount"`
			} `json:"captures"`
		} `json:"payments"`
	} `json:"purchase_units"`
}

// matches checks that PayPal's own record refers to our order with the expected price.
func (o *paypalOrder) matches(orderID, currency string, totalCents int64) bool {
	if len(o.PurchaseUnits) != 1 {
		return false
	}
	u := o.PurchaseUnits[0]
	return u.CustomID == orderID && u.Amount.Currency == currency &&
		u.Amount.Value == fmt.Sprintf("%d.%02d", totalCents/100, totalCents%100)
}

// completedCapture returns the ID of a completed capture for the full amount, or "".
func (o *paypalOrder) completedCapture() string {
	if len(o.PurchaseUnits) != 1 {
		return ""
	}
	u := o.PurchaseUnits[0]
	for _, c := range u.Payments.Captures {
		if c.Status == "COMPLETED" && c.Amount == u.Amount {
			return c.ID
		}
	}
	return ""
}

// verifyPayPalPayment asks PayPal for the order, captures it if the buyer approved it,
// and returns the capture ID only when the money was actually collected.
func verifyPayPalPayment(ctx context.Context, ppOrderID, orderID, currency string, totalCents int64) (string, error) {
	path := "/v2/checkout/orders/" + url.PathEscape(ppOrderID)
	o, err := paypalCall(ctx, http.MethodGet, path, "")
	if err != nil {
		return "", err
	}
	if !o.matches(orderID, currency, totalCents) {
		return "", fmt.Errorf("paypal order does not match store order")
	}
	if o.Status == "APPROVED" {
		if _, err := paypalCall(ctx, http.MethodPost, path+"/capture", "dw-cap-"+orderID); err != nil {
			return "", err
		}
		if o, err = paypalCall(ctx, http.MethodGet, path, ""); err != nil {
			return "", err
		}
	}
	id := o.completedCapture()
	if o.Status != "COMPLETED" || id == "" {
		return "", fmt.Errorf("paypal payment not completed")
	}
	return id, nil
}

// PayPalWebhook treats the request body only as a hint: the PayPal order ID must belong to
// a stored PayPal order, and payment status and amount are read back from the PayPal API.
func (h *Handler) PayPalWebhook(c *fiber.Ctx) error {
	var evt struct {
		EventType string `json:"event_type"`
		Resource  struct {
			ID                string `json:"id"`
			SupplementaryData struct {
				RelatedIDs struct {
					OrderID string `json:"order_id"`
				} `json:"related_ids"`
			} `json:"supplementary_data"`
		} `json:"resource"`
	}
	if err := json.Unmarshal(c.Body(), &evt); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "invalid paypal webhook payload")
	}
	var ppOrderID string
	switch evt.EventType {
	case "CHECKOUT.ORDER.APPROVED":
		ppOrderID = evt.Resource.ID
	case "PAYMENT.CAPTURE.COMPLETED":
		ppOrderID = evt.Resource.SupplementaryData.RelatedIDs.OrderID
	default:
		return c.JSON(fiber.Map{"ignored": true})
	}
	if ppOrderID == "" {
		return c.JSON(fiber.Map{"ignored": true, "reason": "no order id"})
	}

	var orderID, currency, status string
	var totalCents int64
	err := h.svc.db.QueryRow(c.Context(), `
		SELECT id::text, currency, status, total_cents FROM store_orders
		WHERE external_payment_id = $1 AND provider = 'paypal' LIMIT 1`, ppOrderID,
	).Scan(&orderID, &currency, &status, &totalCents)
	if errors.Is(err, pgx.ErrNoRows) {
		return c.JSON(fiber.Map{"ignored": true, "reason": "order not matched"})
	}
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, "order lookup failed")
	}
	if status != "awaiting_payment" {
		return c.JSON(fiber.Map{"ignored": true, "status": status})
	}

	captureID, err := verifyPayPalPayment(c.Context(), ppOrderID, orderID, currency, totalCents)
	if err != nil {
		// Non-2xx makes PayPal retry the notification later.
		log.Printf("[payments] PayPal verification failed for order %s: %v", orderID, err)
		return fiber.NewError(fiber.StatusBadGateway, "paypal verification failed")
	}
	order, _, err := h.svc.fulfillRealMoneyOrder(c.Context(), orderID, "paypal", "pp_"+captureID)
	if err != nil {
		log.Printf("[payments] PayPal delivery failed for order %s: %v", orderID, err)
		return fiber.NewError(fiber.StatusInternalServerError, "delivery failed")
	}
	return c.JSON(fiber.Map{"delivered": true, "order_number": order.OrderNumber})
}
