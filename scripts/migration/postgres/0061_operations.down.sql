-- Refuse to silently drop orders, grants, or any edits to the managed catalog.
DO $$ BEGIN
 IF EXISTS (SELECT 1 FROM p_reward_order) OR EXISTS(SELECT 1 FROM p_reward_item)
  OR EXISTS(SELECT 1 FROM p_managed_label WHERE revision>1 OR
       (id>16 AND scope<>'program') OR (scope='program' AND code<>name))
  OR EXISTS(SELECT 1 FROM p_identity_group_permission WHERE permission IN ('rewards.manage','taxonomy.manage','creator.verified'))
 THEN RAISE EXCEPTION 'Archive operations and reconcile custom grants before rollback'; END IF;
END $$;
ALTER TABLE p_project DROP CONSTRAINT p_project_subject_check,
 ADD CONSTRAINT p_project_subject_check CHECK(subject BETWEEN 0 AND 6);
ALTER TABLE p_column ADD CONSTRAINT p_column_category_check CHECK(category IN ('','note','project','guide','news','essay'));
ALTER TABLE p_column_submission ADD CONSTRAINT p_column_submission_category_check CHECK(category IN ('','note','project','guide','news','essay'));
DROP TABLE p_reward_order;
DROP TABLE p_reward_item;
DROP TABLE p_managed_label;
DROP SEQUENCE p_managed_subject_seq;
