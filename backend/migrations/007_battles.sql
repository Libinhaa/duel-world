-- =============================================
-- 007_battles.sql — Auto-Duel logs
-- =============================================
CREATE TABLE duel_logs (
    id              UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    account_id      UUID NOT NULL REFERENCES accounts(id) ON DELETE CASCADE,
    opponent_name   VARCHAR(128) NOT NULL,
    zone_id         INT REFERENCES farm_zones(id),
    mode            VARCHAR(32) NOT NULL DEFAULT 'pve_farm', -- pve_farm, pvp_arena
    player_won      BOOLEAN NOT NULL,
    turns_played    INT NOT NULL,
    player_lp_left  INT NOT NULL,
    opponent_lp_left INT NOT NULL,
    xp_awarded      BIGINT NOT NULL DEFAULT 0,
    dp_awarded      BIGINT NOT NULL DEFAULT 0,
    replay_events   JSONB NOT NULL,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_duel_logs_account ON duel_logs(account_id, created_at DESC);
