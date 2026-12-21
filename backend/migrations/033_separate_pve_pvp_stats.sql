-- Migration 033: Separate PvE wins/losses from Ranked/Overall PvP wins/losses
ALTER TABLE IF EXISTS account_progression
    ADD COLUMN IF NOT EXISTS pve_wins   BIGINT NOT NULL DEFAULT 0,
    ADD COLUMN IF NOT EXISTS pve_losses BIGINT NOT NULL DEFAULT 0;

-- Backfill PvE counts from duel_logs
UPDATE account_progression ap
SET pve_wins = COALESCE((
        SELECT COUNT(*) FROM duel_logs dl
        WHERE dl.account_id = ap.account_id AND dl.mode LIKE 'pve%' AND dl.player_won = TRUE
    ), 0),
    pve_losses = COALESCE((
        SELECT COUNT(*) FROM duel_logs dl
        WHERE dl.account_id = ap.account_id AND dl.mode LIKE 'pve%' AND dl.player_won = FALSE
    ), 0),
    -- Reset Ranked/Overall PvP counters strictly to real PvP duels
    total_wins = COALESCE((
        SELECT COUNT(*) FROM duel_logs dl
        WHERE dl.account_id = ap.account_id AND dl.mode IN ('pvp_ranked', 'ranked', 'pvp_casual', 'casual', 'pvp') AND dl.player_won = TRUE
    ), 0),
    total_losses = COALESCE((
        SELECT COUNT(*) FROM duel_logs dl
        WHERE dl.account_id = ap.account_id AND dl.mode IN ('pvp_ranked', 'ranked', 'pvp_casual', 'casual', 'pvp') AND dl.player_won = FALSE
    ), 0);
