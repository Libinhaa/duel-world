package config

import (
	"strings"
	"testing"
)

func TestLoadConfigAndBuildDSN(t *testing.T) {
	t.Setenv("JWT_SECRET", "unit-test-secret-key")
	t.Setenv("PORT", "9090")
	t.Setenv("SERVER_ENV", "production")
	t.Setenv("CORS_ORIGINS", "https://duelworld-api-production.up.railway.app")
	t.Setenv("DATABASE_URL", "")
	t.Setenv("DB_USER", "pguser")
	t.Setenv("DB_PASSWORD", "pgpass")
	t.Setenv("DB_HOST", "db.internal")
	t.Setenv("DB_PORT", "5433")
	t.Setenv("DB_NAME", "dw_prod")
	t.Setenv("DB_SSL_MODE", "require")

	cfg := Load()
	if cfg.Port != "9090" {
		t.Fatalf("expected port 9090, got %s", cfg.Port)
	}
	if cfg.Environment != "production" {
		t.Fatalf("expected production env, got %s", cfg.Environment)
	}
	if cfg.CORSOrigins != "https://duelworld-api-production.up.railway.app" {
		t.Fatalf("unexpected CORSOrigins: %s", cfg.CORSOrigins)
	}
	wantDSN := "postgres://pguser:pgpass@db.internal:5433/dw_prod?sslmode=require"
	if cfg.DatabaseURL != wantDSN {
		t.Fatalf("got DSN %q, want %q", cfg.DatabaseURL, wantDSN)
	}

	// Verify DATABASE_URL takes precedence
	t.Setenv("DATABASE_URL", "postgres://railway:secret@host:5432/railway")
	cfg2 := Load()
	if !strings.HasPrefix(cfg2.DatabaseURL, "postgres://railway:") {
		t.Fatalf("expected DATABASE_URL override, got %q", cfg2.DatabaseURL)
	}
}

func TestMustEnvPanicsWhenMissing(t *testing.T) {
	t.Setenv("JWT_SECRET", "")
	defer func() {
		if r := recover(); r == nil {
			t.Fatal("expected Load() to panic when JWT_SECRET is empty")
		}
	}()
	Load()
}
