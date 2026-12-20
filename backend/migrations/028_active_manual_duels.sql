-- Migration 028: Persistent Active Manual & Auto-Duels (survives server restarts/deploys)
CREATE TABLE IF NOT EXISTS active_manual_duels (
    duel_id     UUID PRIMARY KEY,
    account_id  UUID NOT NULL REFERENCES accounts(id) ON DELETE CASCADE,
    auto_mode   BOOLEAN NOT NULL DEFAULT FALSE,
    state_json  JSONB NOT NULL,
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_active_manual_duels_account
    ON active_manual_duels (account_id, updated_at DESC);
