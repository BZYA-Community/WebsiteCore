-- Restore only rows still equal to the exact value written by 0041.

UPDATE p_user t SET avatar = l.original_value
FROM p_objectkey_migration_log l
WHERE l.table_name = 'p_user' AND l.column_name = 'avatar' AND l.row_id = t.id
  AND t.avatar::text = l.converted_value;

UPDATE p_user t SET pending_avatar = l.original_value
FROM p_objectkey_migration_log l
WHERE l.table_name = 'p_user' AND l.column_name = 'pending_avatar' AND l.row_id = t.id
  AND t.pending_avatar::text = l.converted_value;

UPDATE p_course t SET cover = l.original_value
FROM p_objectkey_migration_log l
WHERE l.table_name = 'p_course' AND l.column_name = 'cover' AND l.row_id = t.id
  AND t.cover::text = l.converted_value;

UPDATE p_course t SET video_url = l.original_value
FROM p_objectkey_migration_log l
WHERE l.table_name = 'p_course' AND l.column_name = 'video_url' AND l.row_id = t.id
  AND t.video_url::text = l.converted_value;

UPDATE p_attachment t SET content = l.original_value
FROM p_objectkey_migration_log l
WHERE l.table_name = 'p_attachment' AND l.column_name = 'content' AND l.row_id = t.id
  AND t.content::text = l.converted_value;

UPDATE p_post_content t SET content = l.original_value
FROM p_objectkey_migration_log l
WHERE l.table_name = 'p_post_content' AND l.column_name = 'content' AND l.row_id = t.id
  AND t.content::text = l.converted_value;

UPDATE p_comment_content t SET content = l.original_value
FROM p_objectkey_migration_log l
WHERE l.table_name = 'p_comment_content' AND l.column_name = 'content' AND l.row_id = t.id
  AND t.content::text = l.converted_value;

UPDATE p_course_comment_content t SET content = l.original_value
FROM p_objectkey_migration_log l
WHERE l.table_name = 'p_course_comment_content' AND l.column_name = 'content' AND l.row_id = t.id
  AND t.content::text = l.converted_value;

UPDATE p_column t SET cover = l.original_value
FROM p_objectkey_migration_log l
WHERE l.table_name = 'p_column' AND l.column_name = 'cover' AND l.row_id = t.id
  AND t.cover::text = l.converted_value;

UPDATE p_column t SET attachments = l.original_value::jsonb
FROM p_objectkey_migration_log l
WHERE l.table_name = 'p_column' AND l.column_name = 'attachments' AND l.row_id = t.id
  AND t.attachments::text = l.converted_value;

UPDATE p_column_submission t SET cover = l.original_value
FROM p_objectkey_migration_log l
WHERE l.table_name = 'p_column_submission' AND l.column_name = 'cover' AND l.row_id = t.id
  AND t.cover::text = l.converted_value;

UPDATE p_column_submission t SET attachments = l.original_value::jsonb
FROM p_objectkey_migration_log l
WHERE l.table_name = 'p_column_submission' AND l.column_name = 'attachments' AND l.row_id = t.id
  AND t.attachments::text = l.converted_value;

UPDATE p_project_image t SET url = l.original_value
FROM p_objectkey_migration_log l
WHERE l.table_name = 'p_project_image' AND l.column_name = 'url' AND l.row_id = t.id
  AND t.url::text = l.converted_value;

UPDATE p_review_task t SET snapshot = l.original_value
FROM p_objectkey_migration_log l
WHERE l.table_name = 'p_review_task' AND l.column_name = 'snapshot' AND l.row_id = t.id
  AND t.snapshot::text = l.converted_value;

UPDATE p_column_comment t SET contents = l.original_value::jsonb
FROM p_objectkey_migration_log l
WHERE l.table_name = 'p_column_comment' AND l.column_name = 'contents' AND l.row_id = t.id
  AND t.contents::text = l.converted_value;

DROP TABLE p_objectkey_migration_unmatched;
DROP TABLE p_objectkey_migration_log;
