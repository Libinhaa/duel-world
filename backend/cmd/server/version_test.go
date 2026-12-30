package main

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v2"
)

func TestServeVersionLightAndFull(t *testing.T) {
	app := fiber.New()
	app.Get("/api/v1/version", serveVersion)

	respLight, err := app.Test(httptest.NewRequest(http.MethodGet, "/api/v1/version", nil))
	if err != nil || respLight.StatusCode != http.StatusOK {
		t.Fatalf("expected 200 on light /version, got %v (err=%v)", respLight, err)
	}
	rawLight, _ := io.ReadAll(respLight.Body)
	var light struct {
		Version      string           `json:"version"`
		TotalEntries int              `json:"total_entries"`
		Changelog    []changelogEntry `json:"changelog"`
	}
	if err := json.Unmarshal(rawLight, &light); err != nil {
		t.Fatalf("unmarshal light: %v", err)
	}
	if light.Version != appVersion || len(light.Changelog) != 15 || light.TotalEntries <= 15 {
		t.Fatalf("unexpected light payload: ver=%s len=%d total=%d", light.Version, len(light.Changelog), light.TotalEntries)
	}

	respFull, err := app.Test(httptest.NewRequest(http.MethodGet, "/api/v1/version?all=1", nil))
	if err != nil || respFull.StatusCode != http.StatusOK {
		t.Fatalf("expected 200 on full /version?all=1, got %v (err=%v)", respFull, err)
	}
	rawFull, _ := io.ReadAll(respFull.Body)
	var full struct {
		TotalEntries int              `json:"total_entries"`
		Changelog    []changelogEntry `json:"changelog"`
	}
	if err := json.Unmarshal(rawFull, &full); err != nil {
		t.Fatalf("unmarshal full: %v", err)
	}
	if len(full.Changelog) != full.TotalEntries {
		t.Fatalf("expected full changelog (%d) == total_entries (%d)", len(full.Changelog), full.TotalEntries)
	}
}
