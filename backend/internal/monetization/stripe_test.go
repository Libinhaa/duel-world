package monetization

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"testing"
	"time"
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
