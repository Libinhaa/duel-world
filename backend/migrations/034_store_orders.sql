-- 034_store_orders.sql: Full e-commerce order lifecycle (cart -> order -> payment -> confirmation -> delivery)

CREATE TABLE IF NOT EXISTS store_orders (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    order_number TEXT UNIQUE NOT NULL,
    account_id UUID NOT NULL REFERENCES accounts(id) ON DELETE CASCADE,
    status TEXT NOT NULL DEFAULT 'pending', -- pending | awaiting_payment | paid | delivered | cancelled | failed
    currency TEXT NOT NULL,                 -- SC | BRL | USD
    payment_method TEXT NOT NULL DEFAULT 'wallet_sc', -- wallet_sc | pix | card | paypal
    total_cents BIGINT NOT NULL DEFAULT 0,
    total_sc INT NOT NULL DEFAULT 0,
    payment_ref TEXT NOT NULL DEFAULT '',
    pix_code TEXT NOT NULL DEFAULT '',
    notes TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    paid_at TIMESTAMPTZ,
    delivered_at TIMESTAMPTZ,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS store_order_items (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    order_id UUID NOT NULL REFERENCES store_orders(id) ON DELETE CASCADE,
    item_type TEXT NOT NULL, -- sc_item | sc_bundle
    item_code TEXT NOT NULL,
    item_name TEXT NOT NULL,
    quantity INT NOT NULL CHECK (quantity > 0 AND quantity <= 20),
    unit_price_cents BIGINT NOT NULL DEFAULT 0,
    unit_cost_sc INT NOT NULL DEFAULT 0,
    delivered BOOLEAN NOT NULL DEFAULT FALSE,
    delivery_summary TEXT NOT NULL DEFAULT ''
);

CREATE TABLE IF NOT EXISTS store_order_events (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    order_id UUID NOT NULL REFERENCES store_orders(id) ON DELETE CASCADE,
    event_type TEXT NOT NULL, -- created | payment_initiated | payment_confirmed | delivered | cancelled
    message TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_store_orders_account_created ON store_orders (account_id, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_store_order_items_order ON store_order_items (order_id);
CREATE INDEX IF NOT EXISTS idx_store_order_events_order ON store_order_events (order_id, created_at ASC);
