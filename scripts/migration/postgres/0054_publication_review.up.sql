ALTER TABLE p_project
    ADD COLUMN kind VARCHAR(16) NOT NULL DEFAULT 'project' CHECK (kind IN ('project','paper')),
    ALTER COLUMN title TYPE VARCHAR(120);
ALTER TABLE p_review_task ADD COLUMN ai_required BOOLEAN NOT NULL DEFAULT FALSE;
ALTER TABLE p_column ADD COLUMN tags JSONB NOT NULL DEFAULT '[]';
ALTER TABLE p_column_submission ADD COLUMN tags JSONB NOT NULL DEFAULT '[]';
CREATE INDEX idx_review_publication_lease ON p_review_task (ai_retry_on, id)
    WHERE state = 'pending' AND ai_required;
