-- A lesson belongs to an ordered, titled section. An empty module preserves the flat legacy syllabus.
ALTER TABLE p_course_lesson ADD COLUMN module varchar(120) NOT NULL DEFAULT '';
-- Empty questions means a legacy single question. Never expose this JSON on student endpoints.
ALTER TABLE p_course_checkpoint
  ADD COLUMN questions jsonb NOT NULL DEFAULT '[]'::jsonb CHECK (jsonb_typeof(questions)='array' AND jsonb_array_length(questions) <= 30),
  ADD COLUMN threshold int NOT NULL DEFAULT 100 CHECK (threshold BETWEEN 1 AND 100);
ALTER TABLE p_checkpoint_attempt ADD COLUMN score int NOT NULL DEFAULT 0 CHECK (score BETWEEN 0 AND 100);
UPDATE p_checkpoint_attempt SET score=100 WHERE passed_on>0;
ALTER TABLE p_course_lesson DROP CONSTRAINT p_course_lesson_kind_check,
 ADD CONSTRAINT p_course_lesson_kind_check CHECK (kind IN ('','read','file','video','lab','quiz'));
