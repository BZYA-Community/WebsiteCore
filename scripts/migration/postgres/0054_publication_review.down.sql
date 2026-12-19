-- Refuse a lossy rollback or an implicit transfer to manual reviewers.
DO $$
BEGIN
    IF EXISTS (SELECT 1 FROM p_review_task WHERE ai_required AND state = 'pending')
       OR EXISTS (SELECT 1 FROM p_project WHERE kind = 'paper' OR length(title) > 30)
       OR EXISTS (SELECT 1 FROM p_column WHERE tags <> '[]'::jsonb)
       OR EXISTS (SELECT 1 FROM p_column_submission WHERE tags <> '[]'::jsonb) THEN
        RAISE EXCEPTION 'Resolve pending AI reviews and archive papers/long titles before rollback';
    END IF;
END $$;
DROP INDEX idx_review_publication_lease;
ALTER TABLE p_column DROP COLUMN tags;
ALTER TABLE p_column_submission DROP COLUMN tags;
ALTER TABLE p_review_task DROP COLUMN ai_required;
ALTER TABLE p_project DROP COLUMN kind, ALTER COLUMN title TYPE VARCHAR(30);
