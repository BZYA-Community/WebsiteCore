-- Missing classifications stay unclassified. Do not expose pending revisions.
ALTER TABLE p_project ADD COLUMN subject smallint NOT NULL DEFAULT 0 CHECK(subject BETWEEN 0 AND 6);
ALTER TABLE p_column ADD COLUMN category varchar(16) NOT NULL DEFAULT '' CHECK(category IN ('','note','project','guide','news','essay'));
ALTER TABLE p_column_submission ADD COLUMN category varchar(16) NOT NULL DEFAULT '' CHECK(category IN ('','note','project','guide','news','essay'));
