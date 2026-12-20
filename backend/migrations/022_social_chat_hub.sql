-- Migration 022: Social Phase 2 (Real-Time Multi-Channel Chat Hub + Card Links)

CREATE TABLE IF NOT EXISTS chat_messages (
  id                UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  channel           TEXT NOT NULL CHECK (channel IN ('global', 'trade', 'guild', 'dm')),
  lang              TEXT NOT NULL DEFAULT 'all',
  guild_id          UUID NULL REFERENCES guilds(id) ON DELETE CASCADE,
  recipient_id      UUID NULL REFERENCES accounts(id) ON DELETE CASCADE,
  sender_id         UUID NOT NULL REFERENCES accounts(id) ON DELETE CASCADE,
  sender_name       TEXT NOT NULL,
  sender_duelist_id BIGINT NOT NULL DEFAULT 0,
  sender_guild_tag  TEXT NOT NULL DEFAULT '',
  message           TEXT NOT NULL,
  card_id           BIGINT NULL REFERENCES cards(id) ON DELETE SET NULL,
  card_name         TEXT NOT NULL DEFAULT '',
  card_image        TEXT NOT NULL DEFAULT '',
  created_at        TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_chat_messages_channel_time
  ON chat_messages (channel, created_at DESC);

CREATE INDEX IF NOT EXISTS idx_chat_messages_guild_time
  ON chat_messages (guild_id, created_at DESC)
  WHERE channel = 'guild';

CREATE INDEX IF NOT EXISTS idx_chat_messages_dm_time
  ON chat_messages (LEAST(sender_id, recipient_id), GREATEST(sender_id, recipient_id), created_at DESC)
  WHERE channel = 'dm';
