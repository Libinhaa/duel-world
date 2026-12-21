-- 035_order_payment_gateways.sql: Add Mercado Pago Pix & PayPal Orders v2 metadata to store_orders

ALTER TABLE store_orders
  ADD COLUMN IF NOT EXISTS provider TEXT NOT NULL DEFAULT '',
  ADD COLUMN IF NOT EXISTS pix_qr_base64 TEXT NOT NULL DEFAULT '',
  ADD COLUMN IF NOT EXISTS approve_url TEXT NOT NULL DEFAULT '',
  ADD COLUMN IF NOT EXISTS external_payment_id TEXT NOT NULL DEFAULT '';

CREATE INDEX IF NOT EXISTS idx_store_orders_external_payment_id
  ON store_orders (external_payment_id) WHERE external_payment_id <> '';
