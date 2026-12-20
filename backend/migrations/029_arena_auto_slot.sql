-- Migration 029: Allow parallel interactive duel + background Arena AUTO duel per account
ALTER TABLE IF EXISTS active_manual_duels
    ADD COLUMN IF NOT EXISTS slot TEXT NOT NULL DEFAULT 'interactive';

CREATE INDEX IF NOT EXISTS idx_active_manual_duels_account_slot
    ON active_manual_duels (account_id, slot, updated_at DESC);
