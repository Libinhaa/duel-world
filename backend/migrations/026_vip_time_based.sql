-- Time-based VIP subscription expiry (supports 7/30/90 day passes while remaining backward compatible)
ALTER TABLE IF EXISTS player_vip
    ADD COLUMN IF NOT EXISTS vip_expires_at TIMESTAMPTZ NULL;
