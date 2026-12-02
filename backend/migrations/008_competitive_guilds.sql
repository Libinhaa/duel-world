-- =============================================
-- 008_competitive_guilds.sql — PvP Seasons & Guilds
-- =============================================
CREATE TABLE ranked_seasons (
    season_number INT PRIMARY KEY,
    name          VARCHAR(128) NOT NULL,
    started_at    TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    ends_at       TIMESTAMPTZ NOT NULL DEFAULT (NOW() + INTERVAL '90 days'),
    is_active     BOOLEAN NOT NULL DEFAULT TRUE
);

INSERT INTO ranked_seasons (season_number, name, is_active)
VALUES (1, 'Season 1: Duelist Kingdom', TRUE)
ON CONFLICT (season_number) DO NOTHING;

CREATE TABLE guilds (
    id                UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    name              VARCHAR(64) UNIQUE NOT NULL,
    tag               VARCHAR(8)  UNIQUE NOT NULL,
    leader_id         UUID NOT NULL REFERENCES accounts(id),
    guild_rank_points BIGINT NOT NULL DEFAULT 0,
    vault_dp          BIGINT NOT NULL DEFAULT 0,
    max_members       INT NOT NULL DEFAULT 30,
    created_at        TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE guild_members (
    guild_id   UUID NOT NULL REFERENCES guilds(id) ON DELETE CASCADE,
    account_id UUID UNIQUE NOT NULL REFERENCES accounts(id) ON DELETE CASCADE,
    role       VARCHAR(16) NOT NULL DEFAULT 'member', -- leader, officer, member
    joined_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (guild_id, account_id)
);

CREATE TABLE guild_war_battles (
    id          UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    guild_id    UUID NOT NULL REFERENCES guilds(id) ON DELETE CASCADE,
    account_id  UUID NOT NULL REFERENCES accounts(id) ON DELETE CASCADE,
    won         BOOLEAN NOT NULL,
    points_earned INT NOT NULL DEFAULT 0,
    battled_at  TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_guilds_rank       ON guilds(guild_rank_points DESC);
CREATE INDEX idx_guild_members_acc ON guild_members(account_id);
CREATE INDEX idx_guild_war_guild   ON guild_war_battles(guild_id, battled_at DESC);
