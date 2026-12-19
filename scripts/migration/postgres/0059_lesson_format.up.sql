-- Empty kind lets older lessons keep their attachment-derived display.
ALTER TABLE p_course_lesson ADD COLUMN kind varchar(8) NOT NULL DEFAULT '' CHECK (kind IN ('', 'read', 'file', 'video', 'lab')),
    ADD COLUMN minutes integer NOT NULL DEFAULT 0 CHECK (minutes BETWEEN 0 AND 1440);
