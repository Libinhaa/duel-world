-- =============================================
-- 018_multicurrency_market_trade.sql
-- Retire legacy in-game RMT/USD listings and upgrade Player Market & Direct Escrow Trade
-- to support all 4 core in-game currencies (dp, sc, dust, essence) with deflationary tax fees.
-- =============================================

-- 1. Cancel any active legacy RMT listings and return escrowed cards to sellers
WITH retired AS (
    UPDATE market_listings
    SET status = 'cancelled'
    WHERE is_rmt = TRUE AND status = 'active'
    RETURNING seller_id, card_id, quantity
)
INSERT INTO player_cards (account_id, card_id, quantity, is_tradeable)
SELECT seller_id, card_id, quantity, TRUE
FROM retired;

-- 2. Upgrade market_listings, market_auction_bids, market_price_history to multi-currency
ALTER TABLE market_listings
    ADD COLUMN IF NOT EXISTS currency VARCHAR(16) NOT NULL DEFAULT 'dp'
        CHECK (currency IN ('dp', 'sc', 'dust', 'essence'));

ALTER TABLE market_listings
    ADD COLUMN IF NOT EXISTS price_amount BIGINT NOT NULL DEFAULT 0;

UPDATE market_listings SET price_amount = price_dp WHERE price_amount = 0 AND price_dp > 0;

ALTER TABLE market_price_history
    ADD COLUMN IF NOT EXISTS currency VARCHAR(16) NOT NULL DEFAULT 'dp';

CREATE INDEX IF NOT EXISTS idx_listings_currency ON market_listings(currency, status);

-- 3. Upgrade Direct Escrow Trades to support multi-currency offers, requests & tax sinks
ALTER TABLE trades
    ADD COLUMN IF NOT EXISTS offered_dp      BIGINT NOT NULL DEFAULT 0 CHECK (offered_dp >= 0),
    ADD COLUMN IF NOT EXISTS offered_sc      BIGINT NOT NULL DEFAULT 0 CHECK (offered_sc >= 0),
    ADD COLUMN IF NOT EXISTS offered_dust    BIGINT NOT NULL DEFAULT 0 CHECK (offered_dust >= 0),
    ADD COLUMN IF NOT EXISTS offered_essence BIGINT NOT NULL DEFAULT 0 CHECK (offered_essence >= 0),
    ADD COLUMN IF NOT EXISTS requested_dp      BIGINT NOT NULL DEFAULT 0 CHECK (requested_dp >= 0),
    ADD COLUMN IF NOT EXISTS requested_sc      BIGINT NOT NULL DEFAULT 0 CHECK (requested_sc >= 0),
    ADD COLUMN IF NOT EXISTS requested_dust    BIGINT NOT NULL DEFAULT 0 CHECK (requested_dust >= 0),
    ADD COLUMN IF NOT EXISTS requested_essence BIGINT NOT NULL DEFAULT 0 CHECK (requested_essence >= 0),
    ADD COLUMN IF NOT EXISTS tax_sc          BIGINT NOT NULL DEFAULT 0 CHECK (tax_sc >= 0),
    ADD COLUMN IF NOT EXISTS tax_dust        BIGINT NOT NULL DEFAULT 0 CHECK (tax_dust >= 0),
    ADD COLUMN IF NOT EXISTS tax_essence     BIGINT NOT NULL DEFAULT 0 CHECK (tax_essence >= 0);
