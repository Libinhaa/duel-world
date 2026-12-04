package guild

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v2"
)

func TestValidateCreateGuildRequest(t *testing.T) {
	name, tag, err := ValidateCreateGuildRequest(CreateGuildRequest{Name: "  Blue-Eyes Syndicate  ", Tag: " bewd "})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if name != "Blue-Eyes Syndicate" || tag != "BEWD" {
		t.Fatalf("expected ('Blue-Eyes Syndicate', 'BEWD'), got (%q, %q)", name, tag)
	}

	if _, _, err := ValidateCreateGuildRequest(CreateGuildRequest{Name: "AB", Tag: "OK"}); err == nil {
		t.Fatal("expected error for short guild name")
	}
	if _, _, err := ValidateCreateGuildRequest(CreateGuildRequest{Name: "Valid Guild", Tag: "A"}); err == nil {
		t.Fatal("expected error for short guild tag")
	}
	if _, _, err := ValidateCreateGuildRequest(CreateGuildRequest{Name: "Valid Guild", Tag: "TOOLONGTAG"}); err == nil {
		t.Fatal("expected error for overly long guild tag")
	}
}

func TestGuildHandlerValidation(t *testing.T) {
	h := NewHandler(NewService(nil))
	app := fiber.New()
	app.Use(func(c *fiber.Ctx) error {
		c.Locals("account_id", "acct-1")
		return c.Next()
	})
	app.Post("/guilds", h.CreateGuild)
	app.Post("/guilds/vault/donate", h.DonateVault)

	req := httptest.NewRequest(http.MethodPost, "/guilds", bytes.NewBufferString(`{"name":"X","tag":"OK"}`))
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req)
	if err != nil || resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("expected 400 for short guild name, got %v (err=%v)", resp, err)
	}

	req2 := httptest.NewRequest(http.MethodPost, "/guilds/vault/donate", bytes.NewBufferString(`{"amount_dp":0}`))
	req2.Header.Set("Content-Type", "application/json")
	resp2, err := app.Test(req2)
	if err != nil || resp2.StatusCode != http.StatusBadRequest {
		t.Fatalf("expected 400 for non-positive donation, got %v (err=%v)", resp2, err)
	}
}
