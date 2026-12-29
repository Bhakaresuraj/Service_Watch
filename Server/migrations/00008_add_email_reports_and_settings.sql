-- +goose Up

ALTER TABLE user_settings
    ADD COLUMN IF NOT EXISTS report_frequency VARCHAR(10) NOT NULL DEFAULT 'WEEKLY',
    ADD COLUMN IF NOT EXISTS ml_alerts_enabled BOOLEAN NOT NULL DEFAULT TRUE,
    ADD COLUMN IF NOT EXISTS last_report_sent_at TIMESTAMPTZ;

ALTER TABLE user_settings
    DROP CONSTRAINT IF EXISTS chk_report_frequency;

ALTER TABLE user_settings
    ADD CONSTRAINT chk_report_frequency
    CHECK (report_frequency IN ('OFF', 'DAILY', 'WEEKLY'));

CREATE TABLE IF NOT EXISTS email_reports (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    period VARCHAR(20) NOT NULL,           -- DAILY | WEEKLY | TEST
    status VARCHAR(20) NOT NULL,           -- SENT | FAILED
    service_count INTEGER NOT NULL DEFAULT 0,
    error_message TEXT,
    sent_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    CONSTRAINT chk_email_report_period
        CHECK (period IN ('DAILY', 'WEEKLY', 'TEST')),
    CONSTRAINT chk_email_report_status
        CHECK (status IN ('SENT', 'FAILED'))
);

CREATE INDEX IF NOT EXISTS idx_email_reports_user_id
ON email_reports(user_id);

CREATE INDEX IF NOT EXISTS idx_email_reports_sent_at
ON email_reports(sent_at DESC);

-- +goose Down

DROP TABLE IF EXISTS email_reports;
ALTER TABLE user_settings
    DROP CONSTRAINT IF EXISTS chk_report_frequency,
    DROP COLUMN IF EXISTS last_report_sent_at,
    DROP COLUMN IF EXISTS ml_alerts_enabled,
    DROP COLUMN IF EXISTS report_frequency;