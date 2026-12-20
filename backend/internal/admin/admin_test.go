package admin

import (
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v2"
)

func TestRequireAdminKey(t *testing.T) {
	app := fiber.New()
	app.Get("/secret", RequireAdminKey(), func(c *fiber.Ctx) error {
		return c.SendString("ok")
	})

	// Fail closed when env var is missing
	t.Setenv("ADMIN_SECRET_KEY", "")
	req := httptest.NewRequest("GET", "/secret", nil)
	resp, err := app.Test(req)
	if err != nil || resp.StatusCode != fiber.StatusServiceUnavailable {
		t.Fatalf("expected 503 when ADMIN_SECRET_KEY unset, got %v (err=%v)", resp.StatusCode, err)
	}

	// Reject wrong key
	t.Setenv("ADMIN_SECRET_KEY", "super-secret-admin-key-1234")
	req = httptest.NewRequest("GET", "/secret", nil)
	req.Header.Set("X-Admin-Key", "wrong-key")
	resp, err = app.Test(req)
	if err != nil || resp.StatusCode != fiber.StatusUnauthorized {
		t.Fatalf("expected 401 on wrong key, got %v (err=%v)", resp.StatusCode, err)
	}

	// Allow exact key
	req = httptest.NewRequest("GET", "/secret", nil)
	req.Header.Set("X-Admin-Key", "super-secret-admin-key-1234")
	resp, err = app.Test(req)
	if err != nil || resp.StatusCode != fiber.StatusOK {
		t.Fatalf("expected 200 on valid key, got %v (err=%v)", resp.StatusCode, err)
	}
}
