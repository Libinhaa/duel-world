-- Ensure pve_boss_attempts has dp_awarded column used by both Raid Duel and Quick Attack Raid
ALTER TABLE IF EXISTS pve_boss_attempts
    ADD COLUMN IF NOT EXISTS dp_awarded BIGINT NOT NULL DEFAULT 0;
