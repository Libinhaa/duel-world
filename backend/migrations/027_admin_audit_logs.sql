-- Global server audit logs integrated with the secret-key Admin Panel
CREATE TABLE IF NOT EXISTS admin_audit_logs (
    id          BIGSERIAL PRIMARY KEY,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    category    VARCHAR(32) NOT NULL DEFAULT 'api',
    method      VARCHAR(12) NOT NULL,
    path        TEXT        NOT NULL,
    status_code INT         NOT NULL,
    account_id  TEXT        NOT NULL DEFAULT '',
    ip_address  VARCHAR(64) NOT NULL DEFAULT '',
    duration_ms INT         NOT NULL DEFAULT 0,
    summary     TEXT        NOT NULL DEFAULT ''
);

CREATE INDEX IF NOT EXISTS idx_admin_audit_logs_created ON admin_audit_logs (created_at DESC);
CREATE INDEX IF NOT EXISTS idx_admin_audit_logs_category ON admin_audit_logs (category, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_admin_audit_logs_account ON admin_audit_logs (account_id, created_at DESC) WHERE account_id <> '';
