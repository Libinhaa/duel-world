-- Migration 032: Profile Banners & 3-Card Showcase
ALTER TABLE IF EXISTS accounts
    ADD COLUMN IF NOT EXISTS banner_id      TEXT  NOT NULL DEFAULT 'kingdom',
    ADD COLUMN IF NOT EXISTS showcase_cards JSONB NOT NULL DEFAULT '[]'::jsonb;
