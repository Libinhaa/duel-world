-- 036_single_active_session.sql: Enforce single active login session per account

ALTER TABLE accounts
  ADD COLUMN IF NOT EXISTS active_session_id TEXT NOT NULL DEFAULT '';
