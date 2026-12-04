-- Track Ranked PvP win streaks for streak bonus RP
ALTER TABLE account_progression
    ADD COLUMN IF NOT EXISTS pvp_win_streak INT NOT NULL DEFAULT 0,
    ADD COLUMN IF NOT EXISTS pvp_best_streak INT NOT NULL DEFAULT 0;
