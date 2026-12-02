-- =============================================
-- 004_market.sql — Market system
-- =============================================
CREATE TYPE listing_status AS ENUM ('active', 'sold', 'expired', 'cancelled');
CREATE TYPE listing_mode   AS ENUM ('buyout', 'auction');

CREATE TABLE market_listings (
    id              UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    seller_id       UUID NOT NULL REFERENCES accounts(id),
    card_id         BIGINT NOT NULL REFERENCES cards(id),
    quantity        INT NOT NULL DEFAULT 1,
    mode            listing_mode NOT NULL DEFAULT 'buyout',
    price_dp        BIGINT NOT NULL,
    price_usd_cents BIGINT,
    is_rmt          BOOLEAN NOT NULL DEFAULT FALSE,
    status          listing_status NOT NULL DEFAULT 'active',
    expires_at      TIMESTAMPTZ NOT NULL DEFAULT (NOW() + INTERVAL '7 days'),
    sold_at         TIMESTAMPTZ,
    buyer_id        UUID REFERENCES accounts(id),
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE market_auction_bids (
    id         UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    listing_id UUID NOT NULL REFERENCES market_listings(id) ON DELETE CASCADE,
    bidder_id  UUID NOT NULL REFERENCES accounts(id),
    bid_dp     BIGINT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE market_price_history (
    id            SERIAL PRIMARY KEY,
    card_id       BIGINT NOT NULL REFERENCES cards(id),
    sold_price_dp BIGINT NOT NULL,
    sold_at       TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE market_watchlist (
    account_id UUID NOT NULL REFERENCES accounts(id) ON DELETE CASCADE,
    listing_id UUID NOT NULL REFERENCES market_listings(id) ON DELETE CASCADE,
    added_at   TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (account_id, listing_id)
);

CREATE INDEX idx_listings_card   ON market_listings(card_id);
CREATE INDEX idx_listings_seller ON market_listings(seller_id);
CREATE INDEX idx_listings_status ON market_listings(status);
CREATE INDEX idx_price_hist_card ON market_price_history(card_id, sold_at DESC);
