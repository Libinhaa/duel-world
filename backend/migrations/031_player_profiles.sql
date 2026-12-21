-- Migration 031: Player Profile Customization (Avatar, Frame, Title, Bio, Favorite Card)
ALTER TABLE IF EXISTS accounts
    ADD COLUMN IF NOT EXISTS avatar_id        TEXT NOT NULL DEFAULT 'yami',
    ADD COLUMN IF NOT EXISTS frame_id         TEXT NOT NULL DEFAULT 'gold',
    ADD COLUMN IF NOT EXISTS title            TEXT NOT NULL DEFAULT 'Novice Duelist',
    ADD COLUMN IF NOT EXISTS bio              TEXT NOT NULL DEFAULT '',
    ADD COLUMN IF NOT EXISTS favorite_card_id BIGINT NULL REFERENCES cards(id) ON DELETE SET NULL;
