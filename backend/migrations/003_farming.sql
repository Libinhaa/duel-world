-- =============================================
-- 003_farming.sql — Farming zones & sessions
-- =============================================
CREATE TABLE farm_zones (
    id                    SERIAL PRIMARY KEY,
    slug                  VARCHAR(64) UNIQUE NOT NULL,
    name                  VARCHAR(128) NOT NULL,
    story_arc             VARCHAR(128) NOT NULL,
    tier                  INT NOT NULL,
    unlock_level          INT NOT NULL DEFAULT 1,
    unlock_rank           VARCHAR(32),
    base_speed            NUMERIC(4,2) NOT NULL DEFAULT 1.0,
    drop_pool_min_rarity  VARCHAR(32) NOT NULL DEFAULT 'Normal',
    is_active             BOOLEAN NOT NULL DEFAULT TRUE
);

CREATE TABLE farm_subzones (
    id              SERIAL PRIMARY KEY,
    zone_id         INT NOT NULL REFERENCES farm_zones(id),
    slug            VARCHAR(64) UNIQUE NOT NULL,
    name            VARCHAR(128) NOT NULL,
    npc_name        VARCHAR(128) NOT NULL,
    archetype_focus VARCHAR(128),
    rotation_week   INT NOT NULL DEFAULT 0
);

CREATE TABLE player_farm_sessions (
    id               UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    account_id       UUID NOT NULL REFERENCES accounts(id) ON DELETE CASCADE,
    zone_id          INT NOT NULL REFERENCES farm_zones(id),
    subzone_id       INT REFERENCES farm_subzones(id),
    started_at       TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    last_collected   TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    offline_cap_hours INT NOT NULL DEFAULT 12,
    speed_multiplier  NUMERIC(4,2) NOT NULL DEFAULT 1.0,
    boost_expires_at  TIMESTAMPTZ,
    is_active        BOOLEAN NOT NULL DEFAULT TRUE
);

CREATE TABLE player_stamina (
    account_id   UUID PRIMARY KEY REFERENCES accounts(id) ON DELETE CASCADE,
    current      INT NOT NULL DEFAULT 100,
    max_stamina  INT NOT NULL DEFAULT 100,
    regen_rate   INT NOT NULL DEFAULT 1,
    last_updated TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Seed zones
INSERT INTO farm_zones (slug, name, story_arc, tier, unlock_level, unlock_rank, base_speed, drop_pool_min_rarity) VALUES
    ('duelist-kingdom',    'Duelist Kingdom',    'DM Season 1',      1,   1, NULL,             1.0, 'Normal'),
    ('battle-city',        'Battle City',        'DM Season 2',      2,  10, NULL,             1.5, 'Rare'),
    ('grand-championship', 'Grand Championship', 'DM Season 4',      3,  25, NULL,             2.0, 'Super Rare'),
    ('shadow-realm',       'Shadow Realm',       'DM Season 5',      4,  50, NULL,             3.0, 'Ultra Rare'),
    ('pharaohs-tomb',      'Pharaoh''s Tomb',    'Dawn of the Duel', 5, 100, 'King of Games',  5.0, 'Secret Rare');

-- Seed sub-zones
INSERT INTO farm_subzones (zone_id, slug, name, npc_name, archetype_focus, rotation_week) VALUES
    (1, 'pegasus-castle',   'Pegasus''s Castle',   'Pegasus',           'Toon',        0),
    (1, 'mai-beach',        'Mai''s Beach Duel',   'Mai Valentine',     'Harpie',      1),
    (1, 'weevil-forest',    'Weevil''s Forest',    'Weevil Underwood',  'Insect',      2),
    (2, 'marik-arena',      'Marik''s Arena',      'Marik Ishtar',      'God Cards',   0),
    (2, 'kaiba-rooftop',    'Kaiba''s Rooftop',    'Seto Kaiba',        'Blue-Eyes',   1),
    (2, 'bakura-alley',     'Bakura''s Alley',     'Yami Bakura',       'Occult',      2),
    (3, 'zigfried-stage',   'Zigfried''s Stage',   'Zigfried',          'Valkyrie',    0),
    (3, 'leon-garden',      'Leon''s Garden',      'Leon',              'Fairy',       1),
    (3, 'kc-exhibition',    'KC Exhibition Hall',  'KC Guard',          'Machine',     2),
    (4, 'thief-bakura',     'Thief King''s Lair',  'Thief King Bakura', 'Undead',      0),
    (4, 'yami-marik',       'Yami Marik''s Mind',  'Yami Marik',        'Fiend',       1),
    (4, 'zorc-domain',      'Zorc''s Domain',      'Zorc',              'Void',        2),
    (5, 'atem-chamber',     'Atem''s Chamber',     'Atem',              'God Cards',   0),
    (5, 'mahad-sanctum',    'Mahad''s Sanctum',    'Mahad',             'Spellcaster', 1),
    (5, 'kisara-hall',      'Kisara''s Hall',      'Kisara',            'Dragon',      2);
