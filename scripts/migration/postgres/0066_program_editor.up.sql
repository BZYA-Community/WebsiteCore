ALTER TABLE p_community_program
 ADD COLUMN mode varchar(12) NOT NULL DEFAULT '' CHECK (mode IN ('','online','onsite','hybrid')),
 ADD COLUMN summary varchar(240) NOT NULL DEFAULT '',
 ADD COLUMN organizer varchar(120) NOT NULL DEFAULT '',
 ADD COLUMN audience varchar(200) NOT NULL DEFAULT '',
 ADD COLUMN cover varchar(255) NOT NULL DEFAULT '',
 ADD COLUMN images jsonb NOT NULL DEFAULT '[]'::jsonb CHECK (jsonb_typeof(images)='array' AND jsonb_array_length(images)<=20),
 ADD COLUMN agenda jsonb NOT NULL DEFAULT '[]'::jsonb CHECK (jsonb_typeof(agenda)='array' AND jsonb_array_length(agenda)<=40),
 ADD COLUMN more_url varchar(1024) NOT NULL DEFAULT '',
 ADD COLUMN capacity int NOT NULL DEFAULT 0 CHECK (capacity BETWEEN 0 AND 100000),
 ADD COLUMN opens_on bigint NOT NULL DEFAULT 0 CHECK (opens_on>=0),
 ADD COLUMN closes_on bigint NOT NULL DEFAULT 0 CHECK (closes_on>=0);
