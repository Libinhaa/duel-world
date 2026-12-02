-- =============================================
-- 010_guild_chat.sql — Guild real-time chat
-- =============================================
CREATE TABLE guild_chat_messages (
    id         UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    guild_id   UUID NOT NULL REFERENCES guilds(id) ON DELETE CASCADE,
    account_id UUID NOT NULL REFERENCES accounts(id) ON DELETE CASCADE,
    username   VARCHAR(32) NOT NULL,
    message    VARCHAR(500) NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_guild_chat_guild ON guild_chat_messages(guild_id, created_at DESC);
