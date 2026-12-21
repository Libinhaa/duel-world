-- Migration 038: Vote & Ganhe (TopIdle / IdleHub), Creator Referral (?ref=) & Promo Coupons
ALTER TABLE accounts
    ADD COLUMN IF NOT EXISTS referred_by VARCHAR(64);

CREATE INDEX IF NOT EXISTS idx_accounts_referred_by ON accounts(referred_by)
    WHERE referred_by IS NOT NULL;

CREATE TABLE IF NOT EXISTS vote_logs (
    id               UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    account_id       UUID NOT NULL REFERENCES accounts(id) ON DELETE CASCADE,
    platform         VARCHAR(32) NOT NULL CHECK (platform IN ('topidle', 'idlehub')),
    external_vote_id VARCHAR(128) NOT NULL,
    reward_dp        BIGINT NOT NULL DEFAULT 0,
    buff_hours       INT NOT NULL DEFAULT 12,
    combo_bonus      BOOLEAN NOT NULL DEFAULT FALSE,
    created_at       TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (platform, external_vote_id)
);

CREATE INDEX IF NOT EXISTS idx_vote_logs_acct_plat ON vote_logs(account_id, platform, created_at DESC);

CREATE TABLE IF NOT EXISTS redeem_codes (
    code           VARCHAR(48) PRIMARY KEY,
    creator_ref    VARCHAR(64),
    reward_dp      BIGINT NOT NULL DEFAULT 0,
    reward_sc      INT NOT NULL DEFAULT 0,
    reward_dust    INT NOT NULL DEFAULT 0,
    max_uses       INT NOT NULL DEFAULT 0, -- 0 = unlimited
    uses_count     INT NOT NULL DEFAULT 0,
    expires_at     TIMESTAMPTZ,
    is_active      BOOLEAN NOT NULL DEFAULT TRUE,
    created_at     TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS redeem_code_claims (
    code       VARCHAR(48) NOT NULL REFERENCES redeem_codes(code) ON DELETE CASCADE,
    account_id UUID NOT NULL REFERENCES accounts(id) ON DELETE CASCADE,
    claimed_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (code, account_id)
);

-- Seed starter launch coupons (safe idempotent)
INSERT INTO redeem_codes (code, creator_ref, reward_dp, reward_sc, reward_dust, max_uses, is_active) VALUES
    ('LAUNCH2026', 'launch', 500, 30, 100, 0, TRUE),
    ('DUELWORLD',  'official', 300, 20, 60, 0, TRUE)
ON CONFLICT (code) DO NOTHING;
