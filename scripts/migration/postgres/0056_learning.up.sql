-- Calendar entries are curated by content managers. Joining is not evidence of attendance.
CREATE TABLE p_community_program (
  id BIGSERIAL PRIMARY KEY,
  title VARCHAR(120) NOT NULL,
  category VARCHAR(40) NOT NULL,
  location VARCHAR(160) NOT NULL,
  description TEXT NOT NULL,
  starts_on BIGINT NOT NULL,
  ends_on BIGINT NOT NULL CHECK (ends_on > starts_on),
  points INT NOT NULL CHECK (points BETWEEN 0 AND 150),
  revision INT NOT NULL DEFAULT 1,
  manager_id BIGINT NOT NULL REFERENCES p_user(id)
);
CREATE INDEX idx_community_calendar ON p_community_program(starts_on, id);
CREATE TABLE p_program_member (
  program_id BIGINT NOT NULL REFERENCES p_community_program(id),
  user_id BIGINT NOT NULL REFERENCES p_user(id),
  joined_on BIGINT NOT NULL,
  attended_on BIGINT NOT NULL DEFAULT 0,
  confirmed_by BIGINT REFERENCES p_user(id),
  PRIMARY KEY (program_id, user_id),
  CHECK (confirmed_by IS NULL OR confirmed_by <> user_id)
);
CREATE INDEX idx_community_agenda ON p_program_member(user_id, program_id);

-- NULL lesson_id is the single course final. Removing a lesson also removes
-- its checkpoint/attempts, never a learner's historical awards.
-- A visit affects resume order only. It cannot create credit or a certificate.
CREATE TABLE p_course_library (
  user_id BIGINT NOT NULL REFERENCES p_user(id) ON DELETE CASCADE,
  course_id BIGINT NOT NULL REFERENCES p_course(id) ON DELETE CASCADE,
  saved BOOLEAN NOT NULL DEFAULT FALSE,
  opened_on BIGINT NOT NULL DEFAULT 0,
  last_lesson_id BIGINT REFERENCES p_course_lesson(id) ON DELETE SET NULL,
  PRIMARY KEY(user_id,course_id)
);
CREATE INDEX idx_course_library_resume ON p_course_library(user_id,opened_on DESC) WHERE opened_on>0;

-- First signed playback per viewer and lesson reference. Do not persist signed
-- URLs, viewing histories, device IDs or per-second telemetry.
CREATE TABLE p_course_video_open (
  reference_id BIGINT NOT NULL REFERENCES p_course_lesson_attachment(id) ON DELETE CASCADE,
  user_id BIGINT NOT NULL REFERENCES p_user(id) ON DELETE CASCADE,
  attachment_id BIGINT NOT NULL REFERENCES p_attachment(id) ON DELETE CASCADE,
  opened_ms BIGINT NOT NULL,
  PRIMARY KEY(reference_id,user_id)
);
CREATE INDEX idx_course_video_viewer ON p_course_video_open(user_id);

CREATE TABLE p_course_checkpoint (
  id BIGSERIAL PRIMARY KEY,
  course_id BIGINT NOT NULL REFERENCES p_course(id) ON DELETE CASCADE,
  lesson_id BIGINT REFERENCES p_course_lesson(id) ON DELETE CASCADE,
  manager_id BIGINT NOT NULL REFERENCES p_user(id),
  revision INT NOT NULL DEFAULT 1,
  question VARCHAR(600) NOT NULL,
  choices JSONB NOT NULL CHECK (jsonb_typeof(choices) = 'array' AND jsonb_array_length(choices) BETWEEN 2 AND 6),
  solution INT NOT NULL CHECK (solution BETWEEN 1 AND jsonb_array_length(choices)),
  points INT NOT NULL CHECK (points BETWEEN 0 AND 60),
  bonus INT NOT NULL CHECK (bonus BETWEEN 0 AND 100),
  certificate VARCHAR(120) NOT NULL DEFAULT '',
  UNIQUE(course_id, lesson_id)
);
CREATE UNIQUE INDEX idx_course_final ON p_course_checkpoint(course_id) WHERE lesson_id IS NULL;
CREATE TABLE p_checkpoint_attempt (
  checkpoint_id BIGINT NOT NULL REFERENCES p_course_checkpoint(id) ON DELETE CASCADE,
  user_id BIGINT NOT NULL REFERENCES p_user(id),
  revision INT NOT NULL,
  attempts INT NOT NULL CHECK (attempts >= 0),
  window_start BIGINT NOT NULL,
  passed_on BIGINT NOT NULL DEFAULT 0,
  PRIMARY KEY(checkpoint_id, user_id)
);
ALTER TABLE p_community_reward ADD COLUMN course_id BIGINT NOT NULL DEFAULT 0;
CREATE INDEX idx_reward_lesson_cap ON p_community_reward(user_id,course_id) WHERE reason='lesson';
