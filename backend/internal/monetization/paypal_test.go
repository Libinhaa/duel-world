package monetization

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestSandboxNeverInProduction(t *testing.T) {
	t.Setenv("SERVER_ENV", "production")
	t.Setenv("ALLOW_SANDBOX_PAYMENTS", "true")
	if isSandboxEnv() {
		t.Fatal("sandbox must be disabled in production")
	}
	t.Setenv("SERVER_ENV", "development")
	t.Setenv("ALLOW_SANDBOX_PAYMENTS", "")
	if isSandboxEnv() {
		t.Fatal("sandbox must require explicit ALLOW_SANDBOX_PAYMENTS=true")
	}
	t.Setenv("ALLOW_SANDBOX_PAYMENTS", "true")
	if !isSandboxEnv() {
		t.Fatal("sandbox must be enabled when SERVER_ENV!=production and ALLOW_SANDBOX_PAYMENTS=true")
	}
}

func TestVerifyPayPalPayment(t *testing.T) {
	t.Setenv("PAYPAL_CLIENT_ID", "id")
	t.Setenv("PAYPAL_CLIENT_SECRET", "secret")

	cases := []struct {
		name, status, custom, value string
		ok                          bool
	}{
		{"approved is captured", "APPROVED", "order-1", "0.49", true},
		{"already completed", "COMPLETED", "order-1", "0.49", true},
		{"not paid", "CREATED", "order-1", "0.49", false},
		{"wrong amount", "COMPLETED", "order-1", "0.01", false},
		{"other order", "APPROVED", "order-2", "0.49", false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			status := tc.status
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				switch {
				case r.URL.Path == "/v1/oauth2/token":
					fmt.Fprint(w, `{"access_token":"t"}`)
					return
				case r.Method == http.MethodPost:
					status = "COMPLETED"
				}
				amt := fmt.Sprintf(`{"currency_code":"USD","value":%q}`, tc.value)
				caps := ""
				if status == "COMPLETED" {
					caps = `{"id":"cap","status":"COMPLETED","amount":` + amt + `}`
				}
				fmt.Fprintf(w, `{"status":%q,"purchase_units":[{"custom_id":%q,"amount":%s,"payments":{"captures":[%s]}}]}`,
					status, tc.custom, amt, caps)
			}))
			defer srv.Close()
			old := paypalBaseURL
			paypalBaseURL = func() string { return srv.URL }
			defer func() { paypalBaseURL = old }()

			_, err := verifyPayPalPayment(context.Background(), "PP1", "order-1", "USD", 49)
			if (err == nil) != tc.ok {
				t.Fatalf("ok=%v, err=%v", tc.ok, err)
			}
		})
	}
}

func TestPaidInFull(t *testing.T) {
	if !paidInFull("BRL", 250, "BRL", 250) {
		t.Fatal("exact payment must pass")
	}
	if paidInFull("BRL", 1, "BRL", 250) || paidInFull("USD", 250, "BRL", 250) {
		t.Fatal("underpayment or wrong currency must fail")
	}
}
