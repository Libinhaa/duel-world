-- =============================================
-- 002_cards.sql — Card system (YGOProDeck)
-- =============================================
CREATE TABLE cards (
    id                BIGINT PRIMARY KEY,
    name              VARCHAR(255) NOT NULL,
    card_type         VARCHAR(64)  NOT NULL,
    description       TEXT,
    atk               INT,
    def               INT,
    level             INT,
    race              VARCHAR(64),
    attribute         VARCHAR(16),
    archetype         VARCHAR(128),
    ban_status        VARCHAR(32)  NOT NULL DEFAULT 'Unlimited',
    image_url         TEXT,
    image_url_small   TEXT,
    image_url_art     TEXT,
    is_in_pool        BOOLEAN NOT NULL DEFAULT FALSE,
    season_added      INT,
    created_at        TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    synced_at         TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE card_set_membership (
    card_id    BIGINT NOT NULL REFERENCES cards(id),
    set_name   VARCHAR(255) NOT NULL,
    set_code   VARCHAR(64),
    set_rarity VARCHAR(64),
    PRIMARY KEY (card_id, set_name)
);

CREATE TABLE card_sync_log (
    id            SERIAL PRIMARY KEY,
    db_version    VARCHAR(64),
    cards_added   INT NOT NULL DEFAULT 0,
    cards_updated INT NOT NULL DEFAULT 0,
    synced_at     TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE player_cards (
    id                UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    account_id        UUID NOT NULL REFERENCES accounts(id) ON DELETE CASCADE,
    card_id           BIGINT NOT NULL REFERENCES cards(id),
    quantity          INT NOT NULL DEFAULT 1,
    foil_level        INT NOT NULL DEFAULT 0,
    card_xp           INT NOT NULL DEFAULT 0,
    is_tradeable      BOOLEAN NOT NULL DEFAULT TRUE,
    trade_locked_until TIMESTAMPTZ,
    obtained_at       TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE player_decks (
    id         UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    account_id UUID NOT NULL REFERENCES accounts(id) ON DELETE CASCADE,
    name       VARCHAR(64) NOT NULL,
    slot       INT NOT NULL DEFAULT 1 CHECK (slot BETWEEN 1 AND 6),
    strategy   VARCHAR(32) NOT NULL DEFAULT 'Balanced',
    is_active  BOOLEAN NOT NULL DEFAULT FALSE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE(account_id, slot)
);

CREATE TABLE deck_cards (
    deck_id  UUID   NOT NULL REFERENCES player_decks(id) ON DELETE CASCADE,
    card_id  BIGINT NOT NULL REFERENCES cards(id),
    zone     VARCHAR(16) NOT NULL DEFAULT 'main',
    quantity INT NOT NULL DEFAULT 1,
    position INT NOT NULL DEFAULT 0,
    PRIMARY KEY (deck_id, card_id, zone)
);

CREATE INDEX idx_player_cards_account ON player_cards(account_id);
CREATE INDEX idx_player_cards_card    ON player_cards(card_id);
CREATE INDEX idx_cards_archetype      ON cards(archetype);
CREATE INDEX idx_cards_pool           ON cards(is_in_pool);
