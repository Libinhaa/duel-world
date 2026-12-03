-- =============================================
-- 014_vip_autofarm.sql — VIP Auto-Farm Tiers & Perks
-- =============================================

CREATE TABLE IF NOT EXISTS player_vip (
    account_id           UUID PRIMARY KEY REFERENCES accounts(id) ON DELETE CASCADE,
    vip_level            INT NOT NULL DEFAULT 0,
    vip_points           INT NOT NULL DEFAULT 0,
    autofarm_enabled     BOOLEAN NOT NULL DEFAULT FALSE,
    auto_collect         BOOLEAN NOT NULL DEFAULT FALSE,
    last_daily_vip_claim TIMESTAMPTZ,
    updated_at           TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
