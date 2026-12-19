-- A bookmark or a previous preview is not an enrollment. Retain every
-- existing bookmark and last lesson. Grandfather learners who already
-- completed a resource or attempted an assessment, including legacy clients.
ALTER TABLE p_course_library ADD COLUMN enrolled_on BIGINT NOT NULL DEFAULT 0;
INSERT INTO p_course_library (user_id, course_id, enrolled_on)
SELECT user_id,course_id,greatest(1,min(engaged_on)) FROM (
 SELECT d.user_id,l.course_id,d.completed_on AS engaged_on
 FROM p_lesson_completion d JOIN p_course_lesson l ON l.id=d.lesson_id
 UNION ALL
 SELECT a.user_id,k.course_id,greatest(a.window_start,a.passed_on)
 FROM p_checkpoint_attempt a JOIN p_course_checkpoint k ON k.id=a.checkpoint_id
) prior GROUP BY user_id,course_id
ON CONFLICT (user_id,course_id) DO UPDATE SET enrolled_on=excluded.enrolled_on;
CREATE INDEX idx_enrolled_courses ON p_course_library(user_id,enrolled_on DESC) WHERE enrolled_on>0;
