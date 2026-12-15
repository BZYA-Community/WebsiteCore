DROP INDEX IF EXISTS idx_review_task_ai_pending;

ALTER TABLE p_review_task
    DROP COLUMN IF EXISTS ai_lease_token,
    DROP COLUMN IF EXISTS ai_retry_on,
    DROP COLUMN IF EXISTS ai_attempts;
