DROP INDEX IF EXISTS idx_reward_lesson_cap;
ALTER TABLE p_community_reward DROP COLUMN IF EXISTS course_id;
DROP TABLE IF EXISTS p_checkpoint_attempt;
DROP TABLE IF EXISTS p_course_checkpoint;
DROP TABLE IF EXISTS p_course_video_open;
DROP TABLE IF EXISTS p_course_library;
DROP TABLE IF EXISTS p_program_member;
DROP TABLE IF EXISTS p_community_program;
