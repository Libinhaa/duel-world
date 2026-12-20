package db

import (
	"context"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

func NewPostgres(dsn string) (*pgxpool.Pool, error) {
	cfg, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		return nil, err
	}
	// Serverless-friendly pool defaults (allows Neon / Supabase free-tier DBs to scale to zero when idle)
	cfg.MaxConns = 25
	cfg.MinConns = 0
	cfg.MaxConnIdleTime = 4 * time.Minute
	cfg.MaxConnLifetime = 30 * time.Minute
	cfg.MaxConnLifetimeJitter = 2 * time.Minute

	// Compatibility with PgBouncer / Neon "-pooler" / Supabase ":6543" transaction poolers
	dsnLower := strings.ToLower(dsn)
	if strings.Contains(dsnLower, "-pooler") || strings.Contains(dsnLower, "pgbouncer=true") || strings.Contains(dsnLower, ":6543") {
		cfg.ConnConfig.DefaultQueryExecMode = pgx.QueryExecModeSimpleProtocol
	}

	pool, err := pgxpool.NewWithConfig(context.Background(), cfg)
	if err != nil {
		return nil, err
	}
	// Allow up to 20s with retry so scale-to-zero Postgres (e.g. Neon cold start) wakes up cleanly
	var pingErr error
	for attempt := 0; attempt < 2; attempt++ {
		pingCtx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		pingErr = pool.Ping(pingCtx)
		cancel()
		if pingErr == nil {
			return pool, nil
		}
		time.Sleep(1500 * time.Millisecond)
	}
	pool.Close()
	return nil, pingErr
}
