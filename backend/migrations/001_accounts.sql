-- =============================================
-- 001_accounts.sql — Account system
-- =============================================
CREATE EXTENSION IF NOT EXISTS "uuid-ossp";

CREATE TABLE accounts (
    id                  UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    duelist_id          BIGSERIAL UNIQUE NOT NULL,
    username            VARCHAR(32) UNIQUE NOT NULL,
    email               VARCHAR(255) UNIQUE NOT NULL,
    email_verified      BOOLEAN NOT NULL DEFAULT FALSE,
    password_hash       VARCHAR(255),
    oauth_provider      VARCHAR(32),
    oauth_id            VARCHAR(255),
    phone_number        VARCHAR(32) UNIQUE,
    device_fingerprint  VARCHAR(255),
    ip_address          INET,
    is_banned           BOOLEAN NOT NULL DEFAULT FALSE,
    ban_reason          TEXT,
    is_alt              BOOLEAN NOT NULL DEFAULT FALSE,
    main_account_id     UUID REFERENCES accounts(id),
    username_changed_at TIMESTAMPTZ,
    created_at          TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at          TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE account_wallets (
    account_id      UUID PRIMARY KEY REFERENCES accounts(id) ON DELETE CASCADE,
    duel_points     BIGINT NOT NULL DEFAULT 0,
    soul_crystals   BIGINT NOT NULL DEFAULT 0,
    card_dust       BIGINT NOT NULL DEFAULT 0,
    card_fragments  BIGINT NOT NULL DEFAULT 0,
    shadow_essence  BIGINT NOT NULL DEFAULT 0,
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE account_progression (
    account_id      UUID PRIMARY KEY REFERENCES accounts(id) ON DELETE CASCADE,
    duelist_level   INT NOT NULL DEFAULT 1,
    duelist_xp      BIGINT NOT NULL DEFAULT 0,
    rank_tier       VARCHAR(32) NOT NULL DEFAULT 'Rookie',
    rank_division   INT NOT NULL DEFAULT 5,
    rank_points     INT NOT NULL DEFAULT 0,
    peak_rank_tier  VARCHAR(32) NOT NULL DEFAULT 'Rookie',
    total_wins      BIGINT NOT NULL DEFAULT 0,
    total_losses    BIGINT NOT NULL DEFAULT 0,
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_accounts_email       ON accounts(email);
CREATE INDEX idx_accounts_fingerprint ON accounts(device_fingerprint);
CREATE INDEX idx_accounts_main        ON accounts(main_account_id);
