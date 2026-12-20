-- Migration 024: Community Mini-Tournaments (4 or 8 players, DP prize pool)

CREATE TABLE IF NOT EXISTS tournaments (
  id            UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  name          TEXT NOT NULL,
  creator_id    UUID NOT NULL REFERENCES accounts(id) ON DELETE CASCADE,
  max_players   INT  NOT NULL CHECK (max_players IN (4, 8)),
  entry_fee_dp  BIGINT NOT NULL DEFAULT 0 CHECK (entry_fee_dp >= 0 AND entry_fee_dp <= 5000),
  prize_pool_dp BIGINT NOT NULL DEFAULT 0,
  status        TEXT NOT NULL CHECK (status IN ('open', 'completed', 'cancelled')) DEFAULT 'open',
  winner_id     UUID NULL REFERENCES accounts(id) ON DELETE SET NULL,
  winner_name   TEXT NOT NULL DEFAULT '',
  created_at    TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  completed_at  TIMESTAMPTZ NULL
);

CREATE TABLE IF NOT EXISTS tournament_participants (
  tournament_id UUID NOT NULL REFERENCES tournaments(id) ON DELETE CASCADE,
  account_id    UUID NOT NULL REFERENCES accounts(id) ON DELETE CASCADE,
  username      TEXT NOT NULL,
  deck_power    INT  NOT NULL DEFAULT 1500,
  joined_at     TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  PRIMARY KEY (tournament_id, account_id)
);

CREATE TABLE IF NOT EXISTS tournament_matches (
  id            UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  tournament_id UUID NOT NULL REFERENCES tournaments(id) ON DELETE CASCADE,
  round_num     INT  NOT NULL,
  match_order   INT  NOT NULL,
  player_a_id   UUID NOT NULL,
  player_a_name TEXT NOT NULL,
  player_b_id   UUID NOT NULL,
  player_b_name TEXT NOT NULL,
  winner_id     UUID NOT NULL,
  winner_name   TEXT NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_tournaments_status_time
  ON tournaments (status, created_at DESC);
