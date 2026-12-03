-- =============================================
-- 013_pve_progression.sql — PvE Campaign Mastery, Millennium Tower, Boss Raids & Duel Puzzles
-- =============================================

CREATE TABLE IF NOT EXISTS player_subzone_progress (
    account_id          UUID NOT NULL REFERENCES accounts(id) ON DELETE CASCADE,
    subzone_id          INT NOT NULL REFERENCES farm_subzones(id) ON DELETE CASCADE,
    difficulty          VARCHAR(16) NOT NULL DEFAULT 'normal', -- normal | hard | shadow
    stars               INT NOT NULL DEFAULT 0,
    best_turns          INT NOT NULL DEFAULT 99,
    wins                INT NOT NULL DEFAULT 0,
    first_clear_claimed BOOLEAN NOT NULL DEFAULT FALSE,
    pity_counter        INT NOT NULL DEFAULT 0,
    updated_at          TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (account_id, subzone_id, difficulty)
);

CREATE TABLE IF NOT EXISTS pve_tower_runs (
    account_id           UUID NOT NULL REFERENCES accounts(id) ON DELETE CASCADE,
    season               INT NOT NULL DEFAULT 1,
    current_floor        INT NOT NULL DEFAULT 1,
    best_floor           INT NOT NULL DEFAULT 0,
    current_lp           INT NOT NULL DEFAULT 8000,
    active_blessing      VARCHAR(32) NOT NULL DEFAULT '',
    blessing_floors_left INT NOT NULL DEFAULT 0,
    pending_sanctuary    BOOLEAN NOT NULL DEFAULT FALSE,
    updated_at           TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (account_id, season)
);

CREATE TABLE IF NOT EXISTS pve_boss_raids (
    id           UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    slug         VARCHAR(64) UNIQUE NOT NULL,
    name         VARCHAR(128) NOT NULL,
    title        VARCHAR(128) NOT NULL,
    max_lp       BIGINT NOT NULL DEFAULT 25000,
    passive_skill TEXT NOT NULL,
    active_until TIMESTAMPTZ NOT NULL DEFAULT NOW() + INTERVAL '7 days'
);

CREATE TABLE IF NOT EXISTS pve_boss_attempts (
    id             UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    raid_id        UUID NOT NULL REFERENCES pve_boss_raids(id) ON DELETE CASCADE,
    account_id     UUID NOT NULL REFERENCES accounts(id) ON DELETE CASCADE,
    damage_dealt   INT NOT NULL DEFAULT 0,
    turns_survived INT NOT NULL DEFAULT 0,
    created_at     TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS pve_boss_chest_claims (
    raid_id    UUID NOT NULL REFERENCES pve_boss_raids(id) ON DELETE CASCADE,
    account_id UUID NOT NULL REFERENCES accounts(id) ON DELETE CASCADE,
    tier       INT NOT NULL,
    claimed_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (raid_id, account_id, tier)
);

CREATE TABLE IF NOT EXISTS player_puzzle_clears (
    account_id UUID NOT NULL REFERENCES accounts(id) ON DELETE CASCADE,
    puzzle_id  VARCHAR(64) NOT NULL,
    cleared_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (account_id, puzzle_id)
);

CREATE INDEX IF NOT EXISTS idx_boss_attempts_raid ON pve_boss_attempts(raid_id, account_id, created_at);

INSERT INTO pve_boss_raids (slug, name, title, max_lp, passive_skill, active_until)
VALUES (
    'yami-marik-shadow-raid',
    'Yami Marik',
    'Shadow Game Overlord',
    25000,
    'Shadow Game: Deals 400 burn damage at the end of every turn. Enrages at 50% HP (+400 Boss ATK).',
    NOW() + INTERVAL '30 days'
)
ON CONFLICT (slug) DO NOTHING;
