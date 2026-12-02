-- =============================================
-- 006_monetization.sql — Soul Crystals & Duel Pass
-- =============================================
CREATE TABLE soul_crystal_transactions (
    id              UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    account_id      UUID NOT NULL REFERENCES accounts(id),
    amount          INT NOT NULL,
    balance_after   INT NOT NULL,
    reason          VARCHAR(128) NOT NULL,
    stripe_payment_id VARCHAR(255),
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE duel_pass_subscriptions (
    id                     UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    account_id             UUID NOT NULL REFERENCES accounts(id) ON DELETE CASCADE,
    tier                   VARCHAR(32) NOT NULL,
    season                 INT NOT NULL,
    stripe_subscription_id VARCHAR(255),
    activated_at           TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    expires_at             TIMESTAMPTZ NOT NULL,
    is_active              BOOLEAN NOT NULL DEFAULT TRUE
);

CREATE TABLE duel_pass_progress (
    account_id   UUID NOT NULL REFERENCES accounts(id) ON DELETE CASCADE,
    season       INT NOT NULL,
    xp           INT NOT NULL DEFAULT 0,
    tier_reached INT NOT NULL DEFAULT 0,
    PRIMARY KEY (account_id, season)
);

CREATE TABLE daily_quests (
    id         UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    account_id UUID NOT NULL REFERENCES accounts(id) ON DELETE CASCADE,
    quest_type VARCHAR(64) NOT NULL,
    target     INT NOT NULL DEFAULT 1,
    progress   INT NOT NULL DEFAULT 0,
    reward_dp  BIGINT NOT NULL DEFAULT 0,
    reward_sc  INT NOT NULL DEFAULT 0,
    completed  BOOLEAN NOT NULL DEFAULT FALSE,
    expires_at TIMESTAMPTZ NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_sc_tx_account ON soul_crystal_transactions(account_id);
CREATE INDEX idx_pass_account  ON duel_pass_subscriptions(account_id, season);
