ALTER TABLE p_course_checkpoint DROP COLUMN threshold, DROP COLUMN questions;
ALTER TABLE p_course_lesson DROP COLUMN module;
ALTER TABLE p_checkpoint_attempt DROP COLUMN score;
UPDATE p_course_lesson SET kind='read' WHERE kind='quiz';
ALTER TABLE p_course_lesson DROP CONSTRAINT p_course_lesson_kind_check,
 ADD CONSTRAINT p_course_lesson_kind_check CHECK (kind IN ('','read','file','video','lab'));
