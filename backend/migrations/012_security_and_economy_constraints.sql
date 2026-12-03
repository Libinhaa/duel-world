-- =============================================
-- 012_security_and_economy_constraints.sql
-- Idempotency indexes, Duel Pass claims, Stripe webhook deduplication, and monthly KYC tracking
-- =============================================

-- Deduplicate Stripe payment IDs to guarantee webhook idempotency
CREATE UNIQUE INDEX IF NOT EXISTS uq_sc_tx_stripe_payment_id
    ON soul_crystal_transactions(stripe_payment_id)
    WHERE stripe_payment_id IS NOT NULL;

CREATE UNIQUE INDEX IF NOT EXISTS uq_rmt_orders_pi_id
    ON rmt_orders(stripe_payment_intent_id)
    WHERE stripe_payment_intent_id IS NOT NULL;

-- Track processed Stripe webhook event IDs
CREATE TABLE IF NOT EXISTS stripe_webhook_events (
    event_id     VARCHAR(255) PRIMARY KEY,
    event_type   VARCHAR(128) NOT NULL,
    processed_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Prevent duplicate Duel Pass tier reward claims
CREATE TABLE IF NOT EXISTS duel_pass_claims (
    account_id UUID NOT NULL REFERENCES accounts(id) ON DELETE CASCADE,
    season     INT NOT NULL,
    tier_level INT NOT NULL,
    claimed_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (account_id, season, tier_level)
);

-- Track which calendar month (YYYY-MM) monthly_sales_usd_cents belongs to
ALTER TABLE rmt_wallets
    ADD COLUMN IF NOT EXISTS monthly_sales_month VARCHAR(7) NOT NULL DEFAULT TO_CHAR(NOW() AT TIME ZONE 'UTC', 'YYYY-MM');

-- Track active XP booster expiry on account_progression
ALTER TABLE account_progression
    ADD COLUMN IF NOT EXISTS xp_boost_expires_at TIMESTAMPTZ;
