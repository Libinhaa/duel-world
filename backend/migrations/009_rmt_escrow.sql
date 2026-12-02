-- =============================================
-- 009_rmt_escrow.sql — Official RMT Marketplace & Payouts
-- =============================================
CREATE TABLE rmt_wallets (
    account_id              UUID PRIMARY KEY REFERENCES accounts(id) ON DELETE CASCADE,
    available_usd_cents     BIGINT NOT NULL DEFAULT 0,
    pending_usd_cents       BIGINT NOT NULL DEFAULT 0,
    monthly_sales_usd_cents BIGINT NOT NULL DEFAULT 0,
    kyc_verified            BOOLEAN NOT NULL DEFAULT FALSE,
    stripe_connect_id       VARCHAR(255),
    updated_at              TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE rmt_orders (
    id                       UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    listing_id               UUID NOT NULL REFERENCES market_listings(id),
    seller_id                UUID NOT NULL REFERENCES accounts(id),
    buyer_id                 UUID NOT NULL REFERENCES accounts(id),
    gross_usd_cents          BIGINT NOT NULL,
    platform_fee_cents       BIGINT NOT NULL,
    seller_net_cents         BIGINT NOT NULL,
    stripe_payment_intent_id VARCHAR(255),
    status                   VARCHAR(32) NOT NULL DEFAULT 'completed', -- escrowed, completed, refunded
    created_at               TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE rmt_payouts (
    id                 UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    account_id         UUID NOT NULL REFERENCES accounts(id),
    amount_usd_cents   BIGINT NOT NULL,
    stripe_transfer_id VARCHAR(255),
    status             VARCHAR(32) NOT NULL DEFAULT 'processing', -- processing, paid, failed
    created_at         TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_rmt_orders_seller ON rmt_orders(seller_id, created_at DESC);
CREATE INDEX idx_rmt_orders_buyer  ON rmt_orders(buyer_id, created_at DESC);
CREATE INDEX idx_rmt_payouts_acc   ON rmt_payouts(account_id, created_at DESC);
