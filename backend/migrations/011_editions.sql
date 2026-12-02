-- =============================================
-- 011_editions.sql — Official Yu-Gi-Oh! Chronological Editions
-- =============================================
CREATE TABLE editions (
    code           VARCHAR(16) PRIMARY KEY,
    set_name       VARCHAR(255) NOT NULL,
    era            VARCHAR(64)  NOT NULL,
    season         INT          NOT NULL,
    release_order  INT          NOT NULL,
    farm_zone_tier INT          NOT NULL DEFAULT 1,
    pack_cost_dp   BIGINT       NOT NULL DEFAULT 200,
    pack_cost_sc   INT          NOT NULL DEFAULT 50,
    is_unlocked    BOOLEAN      NOT NULL DEFAULT FALSE,
    accent_color   VARCHAR(32)  NOT NULL DEFAULT '#f5b935',
    headline_cards TEXT         NOT NULL DEFAULT '',
    description    TEXT         NOT NULL DEFAULT ''
);

INSERT INTO editions (code, set_name, era, season, release_order, farm_zone_tier, pack_cost_dp, pack_cost_sc, is_unlocked, accent_color, headline_cards, description) VALUES
  -- SEASON 1: DUEL MONSTERS ERA (UNLOCKED AT LAUNCH)
  ('LOB', 'Legend of Blue Eyes White Dragon', 'Duel Monsters', 1, 1, 1, 200, 50, TRUE,  '#38bdf8', 'Blue-Eyes White Dragon, Dark Magician, Exodia the Forbidden One, Pot of Greed', 'The legendary first TCG booster set — iconic dragons, spellcasters, and Exodia.'),
  ('MRD', 'Metal Raiders',                    'Duel Monsters', 1, 2, 1, 200, 50, TRUE,  '#94a3b8', 'Summoned Skull, Mirror Force, Solemn Judgment, Gate Guardian, Change of Heart', 'Introduces classic Traps, Counter Traps, and powerhouse tribute monsters.'),
  ('SRL', 'Spell Ruler',                      'Duel Monsters', 1, 3, 2, 220, 55, TRUE,  '#22c55e', 'Relinquished, Blue-Eyes Toon Dragon, Mystical Space Typhoon, Snatch Steal', 'Ritual Summoning, Pegasus Toons, and game-defining Quick-Play Spells.'),
  ('PSV', 'Pharaoh''s Servant',               'Duel Monsters', 1, 4, 2, 240, 60, TRUE,  '#f5b935', 'Jinzo, Thousand-Eyes Restrict, Call of the Haunted, Imperial Order', 'Battle City staples featuring Jinzo and lethal graveyard revival.'),
  ('LON', 'Labyrinth of Nightmare',           'Duel Monsters', 1, 5, 3, 260, 65, TRUE,  '#a855f7', 'Dark Necrofear, Destiny Board, Torrential Tribute, Gemini Elf', 'Bakura''s occult fiends, board wipes, and Spirit Message win conditions.'),
  ('IOC', 'Invasion of Chaos',                'Duel Monsters', 1, 6, 4, 300, 75, TRUE,  '#ef4444', 'Black Luster Soldier - Envoy, Chaos Emperor Dragon, Dark Magician of Chaos', 'The ultimate Duel Monsters expansion — Light & Dark Chaos supremacy.'),

  -- FUTURE SEASONS (LOCKED ROADMAP)
  ('TLM',  'The Lost Millennium',   'GX Era',     2, 7,  2, 250, 60, FALSE, '#f97316', 'Elemental HERO Flame Wingman, Ancient Gear Golem', 'Season 2 — Fusion-focused GX era featuring Elemental HEROes & Ancient Gears.'),
  ('CRV',  'Cybernetic Revolution', 'GX Era',     2, 8,  3, 260, 65, FALSE, '#06b6d4', 'Cyber Dragon, Cyber End Dragon, Power Bond', 'Season 2 — High-voltage Cyber Dragon OTK Fusion strategies.'),
  ('TDGS', 'The Duelist Genesis',   '5D''s Era',  3, 9,  3, 280, 70, FALSE, '#60a5fa', 'Stardust Dragon, Red Dragon Archfiend, Emergency Teleport', 'Season 3 — Synchro Summoning arrives with Tuners and Signer Dragons.'),
  ('GENF', 'Generation Force',      'ZEXAL Era',  4, 10, 4, 300, 75, FALSE, '#eab308', 'Number 17: Leviathan Dragon, Leviair the Sea Dragon', 'Season 4 — Xyz Summoning & Rank overlay mechanics.'),
  ('DUEA', 'Duelist Alliance',      'ARC-V Era',  5, 11, 4, 320, 80, FALSE, '#ec4899', 'El Shaddoll Construct, Dante, Traveler of the Burning Abyss', 'Season 5 — Pendulum era & legendary meta archetypes.'),
  ('COTD', 'Code of the Duelist',   'VRAINS Era', 6, 12, 5, 350, 85, FALSE, '#14b8a6', 'Firewall Dragon, Decode Talker, Trickstar Lycoris', 'Season 6 — Link Summoning & Extra Monster Zone mastery.')
ON CONFLICT (code) DO NOTHING;

CREATE INDEX IF NOT EXISTS idx_csm_set_name ON card_set_membership(set_name);
CREATE INDEX IF NOT EXISTS idx_editions_season ON editions(season, release_order);
