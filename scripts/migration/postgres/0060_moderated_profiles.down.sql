-- Keep unrelated tasks and logs intact.
DELETE FROM p_review_task_event WHERE task_id IN (SELECT id FROM p_review_task WHERE kind='about');
DELETE FROM p_review_task WHERE kind='about';
ALTER TABLE p_review_task DROP CONSTRAINT p_review_task_kind_check;
ALTER TABLE p_review_task ADD CONSTRAINT p_review_task_kind_check CHECK (kind IN ('post','comment','reply','course_question','course_answer','nickname','avatar','column','column_comment'));
ALTER TABLE p_user DROP COLUMN profile_visibility, DROP COLUMN pending_about, DROP COLUMN profile_about;
