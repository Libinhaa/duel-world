-- =============================================
-- 017_player_driven_economy.sql
-- Consolidate Millennium Shards (card_fragments) into Card Dust (card_dust)
-- at a generous 2:1 migration rate so the game uses 4 crisp gameplay currencies
-- (DP, SC, Card Dust, Shadow Essence) + Official RMT USD.
-- =============================================

UPDATE account_wallets
SET card_dust      = card_dust + (card_fragments * 2),
    card_fragments = 0,
    updated_at     = NOW()
WHERE card_fragments > 0;

CREATE INDEX IF NOT EXISTS idx_csm_set_rarity ON card_set_membership(set_name, set_rarity);
CREATE INDEX IF NOT EXISTS idx_csm_card_id    ON card_set_membership(card_id);
