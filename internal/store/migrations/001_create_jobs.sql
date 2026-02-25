CREATE EXTENSION IF NOT EXISTS "pgcrypto";

CREATE TABLE jobs(
    id            UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    type          VARCHAR(100) NOT NULL,
    payload       JSONB NOT NULL,
    status        VARCHAR(20) NOT NULL DEFAULT 'pending',
    priority      INTEGER NOT NULL DEFAULT 0,
    attempt       INTEGER NOT NULL DEFAULT 0,
    max_retries   INTEGER NOT NULL DEFAULT 3,
    scheduled_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    created_at    TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at    TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    started_at    TIMESTAMPTZ,
    completed_at  TIMESTAMPTZ,
    result        JSONB,
    last_error    TEXT
);

CREATE INDEX idx_jobs_pending ON jobs(priority DESC, created_at ASC)
    WHERE status = 'pending';

CREATE TABLE dead_letter_jobs (
    id            UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    original_id   UUID NOT NULL,
    type          VARCHAR(100) NOT NULL,
    payload       JSONB NOT NULL,
    error_history JSONB NOT NULL,
    created_at    TIMESTAMPTZ NOT NULL DEFAULT NOW()
);