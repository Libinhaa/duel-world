-- Migration 030: Seasonal Battle Pass reward claim tracking (Free & Premium tracks)
CREATE TABLE IF NOT EXISTS duel_pass_claims (
    account_id  UUID NOT NULL REFERENCES accounts(id) ON DELETE CASCADE,
    season      INT  NOT NULL,
    level       INT  NOT NULL CHECK (level BETWEEN 1 AND 30),
    track       TEXT NOT NULL CHECK (track IN ('free', 'premium')),
    claimed_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (account_id, season, level, track)
);
