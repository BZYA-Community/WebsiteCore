-- Never serialize these storage columns with generic user records.
ALTER TABLE p_user ADD COLUMN profile_about text NOT NULL DEFAULT '',
    ADD COLUMN pending_about text NOT NULL DEFAULT '',
    ADD COLUMN profile_visibility text NOT NULL DEFAULT '';
ALTER TABLE p_review_task DROP CONSTRAINT p_review_task_kind_check;
ALTER TABLE p_review_task ADD CONSTRAINT p_review_task_kind_check CHECK (kind IN ('post','comment','reply','course_question','course_answer','nickname','avatar','column','column_comment','about'));
