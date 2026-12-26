-- Completion of a resource lesson is distinct from a graded attempt.
ALTER TABLE p_course_lesson ADD COLUMN learning_revision integer NOT NULL DEFAULT 1;
CREATE TABLE p_lesson_completion (
  lesson_id bigint NOT NULL REFERENCES p_course_lesson(id) ON DELETE CASCADE,
  user_id bigint NOT NULL REFERENCES p_user(id) ON DELETE CASCADE,
  revision integer NOT NULL CHECK (revision > 0),
  completed_on bigint NOT NULL,
  PRIMARY KEY(lesson_id,user_id)
);
CREATE INDEX idx_lesson_completion_reader ON p_lesson_completion(user_id);
