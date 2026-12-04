package account

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v2"
)

func TestValidateUsername(t *testing.T) {
	u, err := ValidateUsername("  Seto_Kaiba-99  ")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if u != "Seto_Kaiba-99" {
		t.Fatalf("got %q, want Seto_Kaiba-99", u)
	}

	bad := []string{"", "ab", "this_username_is_way_too_long_12345", "bad name", "<script>alert(1)</script>"}
	for _, b := range bad {
		if _, err := ValidateUsername(b); err == nil {
			t.Fatalf("expected username %q to fail validation", b)
		}
	}
}

func TestUpdateMeHandlerValidation(t *testing.T) {
	h := NewHandler(NewService(nil, nil))
	app := fiber.New()
	app.Use(func(c *fiber.Ctx) error {
		c.Locals("account_id", "acct-1")
		return c.Next()
	})
	app.Put("/me", h.UpdateMe)

	req := httptest.NewRequest(http.MethodPut, "/me", bytes.NewBufferString(`{"username":"<bad>"}`))
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req)
	if err != nil || resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("expected 400 for invalid username, got %v (err=%v)", resp, err)
	}
}
