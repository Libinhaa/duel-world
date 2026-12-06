-- =============================================
-- 019_duelist_kingdom_saga.sql
-- Scope Expedition / Idle Farm Mode exclusively to the 5-Act Duelist Kingdom Saga
-- (authentic Version 1.0 Duelist Kingdom locations, rivals & archetypes, Lv. 1 -> Lv. 45).
-- =============================================

-- Act I (Tier 1, Lv. 1+)
UPDATE farm_zones SET
    slug = 'dk-act-1-woods',
    name = 'Whispering Woods & Meadows',
    story_arc = 'Duelist Kingdom — Act I',
    tier = 1,
    unlock_level = 1,
    unlock_rank = NULL,
    base_speed = 1.00,
    drop_pool_min_rarity = 'Common',
    is_active = TRUE
WHERE id = 1;

-- Act II (Tier 2, Lv. 8+)
UPDATE farm_zones SET
    slug = 'dk-act-2-coast',
    name = 'Great Coast & Harpie Peaks',
    story_arc = 'Duelist Kingdom — Act II',
    tier = 2,
    unlock_level = 8,
    unlock_rank = NULL,
    base_speed = 1.35,
    drop_pool_min_rarity = 'Rare',
    is_active = TRUE
WHERE id = 2;

-- Act III (Tier 3, Lv. 18+)
UPDATE farm_zones SET
    slug = 'dk-act-3-catacombs',
    name = 'Valley of Shadows & Labyrinth',
    story_arc = 'Duelist Kingdom — Act III',
    tier = 3,
    unlock_level = 18,
    unlock_rank = NULL,
    base_speed = 1.75,
    drop_pool_min_rarity = 'Super Rare',
    is_active = TRUE
WHERE id = 3;

-- Act IV (Tier 4, Lv. 30+)
UPDATE farm_zones SET
    slug = 'dk-act-4-courtyard',
    name = 'Castle Ramparts & Finals Ring',
    story_arc = 'Duelist Kingdom — Act IV',
    tier = 4,
    unlock_level = 30,
    unlock_rank = NULL,
    base_speed = 2.25,
    drop_pool_min_rarity = 'Ultra Rare',
    is_active = TRUE
WHERE id = 4;

-- Act V (Tier 5, Lv. 45+)
UPDATE farm_zones SET
    slug = 'dk-act-5-sanctum',
    name = 'Pegasus''s Castle Sanctum',
    story_arc = 'Duelist Kingdom — Finale',
    tier = 5,
    unlock_level = 45,
    unlock_rank = NULL,
    base_speed = 3.00,
    drop_pool_min_rarity = 'Secret Rare',
    is_active = TRUE
WHERE id = 5;

-- Deactivate any unexpected extra zones beyond the 5 Duelist Kingdom Acts
UPDATE farm_zones SET is_active = FALSE WHERE id > 5;

-- Update all 15 Sub-Zones to authentic Duelist Kingdom Saga encounters
UPDATE farm_subzones SET slug = 'dk-ss-deck',        name = 'S.S. Duelist Deck',       npc_name = 'Mokuba Kaiba',        archetype_focus = 'Beast',         rotation_week = 0 WHERE id = 1;
UPDATE farm_subzones SET slug = 'dk-insect-woods',   name = 'Whispering Insect Woods', npc_name = 'Weevil Underwood',    archetype_focus = 'Insect',        rotation_week = 1 WHERE id = 2;
UPDATE farm_subzones SET slug = 'dk-dino-meadows',   name = 'Rocky Dino Meadows',      npc_name = 'Rex Raptor',          archetype_focus = 'Dinosaur',      rotation_week = 2 WHERE id = 3;

UPDATE farm_subzones SET slug = 'dk-umi-coast',      name = 'Umi Ocean Shore',         npc_name = 'Mako Tsunami',        archetype_focus = 'Fish',          rotation_week = 0 WHERE id = 4;
UPDATE farm_subzones SET slug = 'dk-harpie-peak',    name = 'Harpie''s Hunting Peak',  npc_name = 'Mai Valentine',       archetype_focus = 'Harpie',        rotation_week = 1 WHERE id = 5;
UPDATE farm_subzones SET slug = 'dk-starchip-camp',  name = 'Star Chip Campfire',      npc_name = 'Joey Wheeler',        archetype_focus = 'Warrior',       rotation_week = 2 WHERE id = 6;

UPDATE farm_subzones SET slug = 'dk-zombie-crypt',   name = 'Haunted Wasteland Crypt', npc_name = 'Bonz',                archetype_focus = 'Zombie',        rotation_week = 0 WHERE id = 7;
UPDATE farm_subzones SET slug = 'dk-dark-illusions', name = 'Arena of Dark Illusions', npc_name = 'PaniK',               archetype_focus = 'Fiend',         rotation_week = 1 WHERE id = 8;
UPDATE farm_subzones SET slug = 'dk-labyrinth-wall', name = 'Underground Labyrinth',   npc_name = 'Paradox Brothers',    archetype_focus = 'Thunder',       rotation_week = 2 WHERE id = 9;

UPDATE farm_subzones SET slug = 'dk-castle-tower',   name = 'Castle Watchtower',       npc_name = 'Seto Kaiba',          archetype_focus = 'Blue-Eyes',     rotation_week = 0 WHERE id = 10;
UPDATE farm_subzones SET slug = 'dk-machine-arena',  name = 'Semi-Final Colosseum',    npc_name = 'Bandit Keith',        archetype_focus = 'Machine',       rotation_week = 1 WHERE id = 11;
UPDATE farm_subzones SET slug = 'dk-finals-ring',    name = 'Duelist Finals Ring',     npc_name = 'Yami Yugi',           archetype_focus = 'Dark Magician', rotation_week = 2 WHERE id = 12;

UPDATE farm_subzones SET slug = 'dk-toon-gallery',   name = 'Toon World Gallery',      npc_name = 'Maximillion Pegasus', archetype_focus = 'Toon',          rotation_week = 0 WHERE id = 13;
UPDATE farm_subzones SET slug = 'dk-eye-throne',     name = 'Millennium Eye Throne',   npc_name = 'Maximillion Pegasus', archetype_focus = 'Relinquished',  rotation_week = 1 WHERE id = 14;
UPDATE farm_subzones SET slug = 'dk-shadow-sanctum', name = 'Shadow Game Sanctum',     npc_name = 'Yami Bakura',         archetype_focus = 'Fiend',         rotation_week = 2 WHERE id = 15;
