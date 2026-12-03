package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/golang-jwt/jwt/v4"
)

func TestJWTAuthMiddleware(t *testing.T) {
	const secret = "super-secret-test-key-at-least-32-chars"
	app := fiber.New()
	app.Get("/protected", JWTAuth(secret), func(c *fiber.Ctx) error {
		return c.SendString(c.Locals("account_id").(string))
	})

	// Missing Authorization header -> 401
	req := httptest.NewRequest(http.MethodGet, "/protected", nil)
	resp, err := app.Test(req)
	if err != nil || resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("expected 401 for missing token, got %d (err=%v)", resp.StatusCode, err)
	}

	// Valid HS256 token -> 200
	tok, err := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"account_id": "acct-123",
		"duelist_id": 42,
		"exp":        time.Now().Add(time.Hour).Unix(),
	}).SignedString([]byte(secret))
	if err != nil {
		t.Fatal(err)
	}
	req2 := httptest.NewRequest(http.MethodGet, "/protected", nil)
	req2.Header.Set("Authorization", "Bearer "+tok)
	resp2, err := app.Test(req2)
	if err != nil || resp2.StatusCode != http.StatusOK {
		t.Fatalf("expected 200 for valid token, got %d (err=%v)", resp2.StatusCode, err)
	}

	// Wrong secret -> 401
	badTok, _ := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"account_id": "acct-123",
		"exp":        time.Now().Add(time.Hour).Unix(),
	}).SignedString([]byte("different-secret"))
	req3 := httptest.NewRequest(http.MethodGet, "/protected", nil)
	req3.Header.Set("Authorization", "Bearer "+badTok)
	resp3, err := app.Test(req3)
	if err != nil || resp3.StatusCode != http.StatusUnauthorized {
		t.Fatalf("expected 401 for wrong secret, got %d (err=%v)", resp3.StatusCode, err)
	}
}
