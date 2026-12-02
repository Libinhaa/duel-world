-- =============================================
-- 005_trades.sql — Direct trade system
-- =============================================
CREATE TYPE trade_status AS ENUM ('pending','confirmed_a','confirmed_b','completed','cancelled','disputed');

CREATE TABLE trades (
    id                  UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    initiator_id        UUID NOT NULL REFERENCES accounts(id),
    receiver_id         UUID NOT NULL REFERENCES accounts(id),
    status              trade_status NOT NULL DEFAULT 'pending',
    initiator_confirmed BOOLEAN NOT NULL DEFAULT FALSE,
    receiver_confirmed  BOOLEAN NOT NULL DEFAULT FALSE,
    tax_dp              BIGINT NOT NULL DEFAULT 0,
    expires_at          TIMESTAMPTZ NOT NULL DEFAULT (NOW() + INTERVAL '24 hours'),
    completed_at        TIMESTAMPTZ,
    cancelled_at        TIMESTAMPTZ,
    cancel_reason       TEXT,
    created_at          TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE trade_items (
    id       UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    trade_id UUID   NOT NULL REFERENCES trades(id) ON DELETE CASCADE,
    owner_id UUID   NOT NULL REFERENCES accounts(id),
    card_id  BIGINT NOT NULL REFERENCES cards(id),
    quantity INT    NOT NULL DEFAULT 1
);

CREATE TABLE trade_log (
    id             UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    trade_id       UUID NOT NULL REFERENCES trades(id),
    initiator_id   UUID NOT NULL,
    receiver_id    UUID NOT NULL,
    items_given    JSONB NOT NULL,
    items_received JSONB NOT NULL,
    tax_paid       BIGINT NOT NULL DEFAULT 0,
    completed_at   TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_trades_initiator ON trades(initiator_id);
CREATE INDEX idx_trades_receiver  ON trades(receiver_id);
CREATE INDEX idx_trades_status    ON trades(status);
