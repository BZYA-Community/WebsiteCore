ALTER TABLE p_review_task
    ADD COLUMN IF NOT EXISTS ai_lease_token text NOT NULL DEFAULT '',
    ADD COLUMN IF NOT EXISTS ai_retry_on bigint NOT NULL DEFAULT 0,
    ADD COLUMN IF NOT EXISTS ai_attempts integer NOT NULL DEFAULT 0;

CREATE INDEX IF NOT EXISTS idx_review_task_ai_pending
    ON p_review_task (ai_retry_on, id) WHERE state = 'pending';
