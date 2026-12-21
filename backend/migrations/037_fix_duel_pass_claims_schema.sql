-- Migration 037: Fix duel_pass_claims schema mismatch between 012 (tier_level) and 030 (level, track)
DO $$
BEGIN
    IF EXISTS (
        SELECT 1
        FROM information_schema.columns
        WHERE table_schema = 'public'
          AND table_name = 'duel_pass_claims'
          AND column_name = 'tier_level'
    ) AND NOT EXISTS (
        SELECT 1
        FROM information_schema.columns
        WHERE table_schema = 'public'
          AND table_name = 'duel_pass_claims'
          AND column_name = 'level'
    ) THEN
        ALTER TABLE duel_pass_claims RENAME COLUMN tier_level TO level;
    END IF;

    IF NOT EXISTS (
        SELECT 1
        FROM information_schema.columns
        WHERE table_schema = 'public'
          AND table_name = 'duel_pass_claims'
          AND column_name = 'level'
    ) THEN
        ALTER TABLE duel_pass_claims ADD COLUMN level INT NOT NULL DEFAULT 1;
    END IF;

    IF NOT EXISTS (
        SELECT 1
        FROM information_schema.columns
        WHERE table_schema = 'public'
          AND table_name = 'duel_pass_claims'
          AND column_name = 'track'
    ) THEN
        ALTER TABLE duel_pass_claims ADD COLUMN track TEXT NOT NULL DEFAULT 'free';
    END IF;

    -- Ensure primary key covers (account_id, season, level, track) so Free & Premium can both be claimed
    ALTER TABLE duel_pass_claims DROP CONSTRAINT IF EXISTS duel_pass_claims_pkey;
    ALTER TABLE duel_pass_claims ADD CONSTRAINT duel_pass_claims_pkey PRIMARY KEY (account_id, season, level, track);

    -- Enforce valid ranges safely
    ALTER TABLE duel_pass_claims DROP CONSTRAINT IF EXISTS duel_pass_claims_level_check;
    ALTER TABLE duel_pass_claims ADD CONSTRAINT duel_pass_claims_level_check CHECK (level BETWEEN 1 AND 30);

    ALTER TABLE duel_pass_claims DROP CONSTRAINT IF EXISTS duel_pass_claims_track_check;
    ALTER TABLE duel_pass_claims ADD CONSTRAINT duel_pass_claims_track_check CHECK (track IN ('free', 'premium'));
END $$;
