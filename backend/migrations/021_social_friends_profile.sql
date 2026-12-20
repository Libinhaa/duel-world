-- Migration 021: Social Phase 1 (Friends, Presence, Public Profile & Friendly Challenges)

ALTER TABLE accounts
  ADD COLUMN IF NOT EXISTS last_seen_at TIMESTAMPTZ NOT NULL DEFAULT NOW();

CREATE TABLE IF NOT EXISTS friendships (
  id           UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  requester_id UUID NOT NULL REFERENCES accounts(id) ON DELETE CASCADE,
  addressee_id UUID NOT NULL REFERENCES accounts(id) ON DELETE CASCADE,
  status       TEXT NOT NULL CHECK (status IN ('pending', 'accepted', 'blocked')) DEFAULT 'pending',
  created_at   TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  updated_at   TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  CHECK (requester_id <> addressee_id)
);

CREATE UNIQUE INDEX IF NOT EXISTS idx_friendships_pair
  ON friendships (LEAST(requester_id, addressee_id), GREATEST(requester_id, addressee_id));

CREATE INDEX IF NOT EXISTS idx_friendships_addressee_status
  ON friendships (addressee_id, status);

CREATE INDEX IF NOT EXISTS idx_friendships_requester_status
  ON friendships (requester_id, status);

CREATE TABLE IF NOT EXISTS friendly_challenges (
  id            UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  challenger_id UUID NOT NULL REFERENCES accounts(id) ON DELETE CASCADE,
  opponent_id   UUID NOT NULL REFERENCES accounts(id) ON DELETE CASCADE,
  status        TEXT NOT NULL CHECK (status IN ('pending', 'accepted', 'declined', 'expired')) DEFAULT 'pending',
  created_at    TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  expires_at    TIMESTAMPTZ NOT NULL DEFAULT (NOW() + INTERVAL '5 minutes'),
  CHECK (challenger_id <> opponent_id)
);

CREATE INDEX IF NOT EXISTS idx_friendly_challenges_opponent
  ON friendly_challenges (opponent_id, status, expires_at);

CREATE INDEX IF NOT EXISTS idx_friendly_challenges_challenger
  ON friendly_challenges (challenger_id, status, expires_at);
