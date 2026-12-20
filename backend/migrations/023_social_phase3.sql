-- Migration 023: Social Phase 3 (Activity Feed & Co-op Guild Raid Chests)

CREATE TABLE IF NOT EXISTS social_activity_feed (
  id         UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  account_id UUID NOT NULL REFERENCES accounts(id) ON DELETE CASCADE,
  username   TEXT NOT NULL,
  guild_id   UUID NULL REFERENCES guilds(id) ON DELETE SET NULL,
  event_type TEXT NOT NULL,
  summary    TEXT NOT NULL,
  card_id    BIGINT NULL REFERENCES cards(id) ON DELETE SET NULL,
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_social_feed_time
  ON social_activity_feed (created_at DESC);

CREATE INDEX IF NOT EXISTS idx_social_feed_guild_time
  ON social_activity_feed (guild_id, created_at DESC)
  WHERE guild_id IS NOT NULL;

CREATE TABLE IF NOT EXISTS guild_raid_chest_claims (
  raid_id    UUID NOT NULL,
  guild_id   UUID NOT NULL REFERENCES guilds(id) ON DELETE CASCADE,
  account_id UUID NOT NULL REFERENCES accounts(id) ON DELETE CASCADE,
  tier_dmg   INT  NOT NULL,
  claimed_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  PRIMARY KEY (raid_id, guild_id, account_id, tier_dmg)
);
