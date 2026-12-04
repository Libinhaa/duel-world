package monetization

import (
	"bytes"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gofiber/fiber/v2"
)

func TestVerifyStripeSignature(t *testing.T) {
	secret := "whsec_test_secret_1234567890"
	payload := []byte(`{"id":"evt_123","type":"checkout.session.completed"}`)
	ts := time.Now().Unix()

	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(fmt.Sprintf("%d.%s", ts, string(payload))))
	sig := hex.EncodeToString(mac.Sum(nil))
	header := fmt.Sprintf("t=%d,v1=%s", ts, sig)

	if !verifyStripeSignature(payload, header, secret) {
		t.Fatal("expected valid Stripe signature to pass")
	}
	if verifyStripeSignature(payload, header, "wrong_secret") {
		t.Fatal("expected wrong secret to fail")
	}
	if verifyStripeSignature(payload, "t=1000,v1="+sig, secret) {
		t.Fatal("expected expired timestamp to fail")
	}
	if verifyStripeSignature(payload, "", secret) {
		t.Fatal("expected missing header to fail")
	}
}

func TestParseStripeEventAndBundleLookup(t *testing.T) {
	payload := []byte(`{"id":"evt_999","type":"checkout.session.completed","data":{"object":{"id":"cs_live_1","metadata":{"account_id":"acct-1","bundle_code":"duelist_pack"}}}}`)
	evt, err := parseStripeEvent(payload)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if evt.ID != "evt_999" || evt.Data.Object.Metadata["bundle_code"] != "duelist_pack" {
		t.Fatalf("unexpected parsed event: %+v", evt)
	}
	b := findBundleByCode(evt.Data.Object.Metadata["bundle_code"])
	if b == nil || b.SoulCrystals+b.BonusSC != 550 {
		t.Fatalf("expected duelist_pack (550 SC), got %+v", b)
	}
	if findBundleByCode("nonexistent") != nil {
		t.Fatal("expected nil for unknown bundle")
	}
	if _, err := parseStripeEvent([]byte(`{"id":""}`)); err == nil {
		t.Fatal("expected error for missing event id/type")
	}
}

func TestStripeWebhookGuards(t *testing.T) {
	h := NewHandler(NewService(nil))
	app := fiber.New()
	app.Post("/stripe/webhook", h.StripeWebhook)

	// Missing secret -> 503
	t.Setenv("STRIPE_WEBHOOK_SECRET", "")
	req := httptest.NewRequest(http.MethodPost, "/stripe/webhook", bytes.NewBufferString(`{}`))
	resp, err := app.Test(req)
	if err != nil || resp.StatusCode != http.StatusServiceUnavailable {
		t.Fatalf("expected 503 without webhook secret, got %v (err=%v)", resp, err)
	}

	// Bad signature -> 401
	t.Setenv("STRIPE_WEBHOOK_SECRET", "whsec_live_test")
	req2 := httptest.NewRequest(http.MethodPost, "/stripe/webhook", bytes.NewBufferString(`{"id":"evt_1","type":"checkout.session.completed"}`))
	req2.Header.Set("Stripe-Signature", "t=123,v1=deadbeef")
	resp2, err := app.Test(req2)
	if err != nil || resp2.StatusCode != http.StatusUnauthorized {
		t.Fatalf("expected 401 on invalid signature, got %v (err=%v)", resp2, err)
	}
}
