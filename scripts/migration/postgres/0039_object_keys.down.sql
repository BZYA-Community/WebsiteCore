-- 回滚 0039: 用迁移日志把对象键还原为原始直链 (#227)
--
-- 只还原本次迁移实际改过的行, 依据 p_objectkey_migration_log 记录的
-- (table_name, row_id, column_name, original_value)。没有日志记录的行不动,
-- 因此重跑 up/down 不会误伤迁移之后的新数据。
--
-- 注意: 转换日志表本身保留(不 DROP), 便于反复核对与再次回滚。

BEGIN;

-- 1. p_user.avatar
UPDATE p_user t
SET avatar = l.original_value
FROM p_objectkey_migration_log l
WHERE l.table_name = 'p_user' AND l.column_name = 'avatar' AND l.row_id = t.id
  AND t.avatar = l.converted_value;

-- 2. p_user.pending_avatar
UPDATE p_user t
SET pending_avatar = l.original_value
FROM p_objectkey_migration_log l
WHERE l.table_name = 'p_user' AND l.column_name = 'pending_avatar' AND l.row_id = t.id
  AND t.pending_avatar = l.converted_value;

-- 3. p_course.cover
UPDATE p_course t
SET cover = l.original_value
FROM p_objectkey_migration_log l
WHERE l.table_name = 'p_course' AND l.column_name = 'cover' AND l.row_id = t.id
  AND t.cover = l.converted_value;

-- 4. p_course.video_url
UPDATE p_course t
SET video_url = l.original_value
FROM p_objectkey_migration_log l
WHERE l.table_name = 'p_course' AND l.column_name = 'video_url' AND l.row_id = t.id
  AND t.video_url = l.converted_value;

-- 5. p_attachment.content
UPDATE p_attachment t
SET content = l.original_value
FROM p_objectkey_migration_log l
WHERE l.table_name = 'p_attachment' AND l.column_name = 'content' AND l.row_id = t.id
  AND t.content = l.converted_value;

-- 6. p_post_content.content
UPDATE p_post_content t
SET content = l.original_value
FROM p_objectkey_migration_log l
WHERE l.table_name = 'p_post_content' AND l.column_name = 'content' AND l.row_id = t.id
  AND t.content = l.converted_value;

-- 7. p_column.cover
UPDATE p_column t
SET cover = l.original_value
FROM p_objectkey_migration_log l
WHERE l.table_name = 'p_column' AND l.column_name = 'cover' AND l.row_id = t.id
  AND t.cover = l.converted_value;

-- 8. p_project_image.url
UPDATE p_project_image t
SET url = l.original_value
FROM p_objectkey_migration_log l
WHERE l.table_name = 'p_project_image' AND l.column_name = 'url' AND l.row_id = t.id
  AND t.url = l.converted_value;

-- 9/10. 专栏与投稿快照的 jsonb 附件数组: 逐元素按日志还原
UPDATE p_column c
SET attachments = (
    SELECT jsonb_agg(
        CASE
            WHEN (elem->>'content') = l.converted_value THEN jsonb_set(elem, '{content}', to_jsonb(l.original_value))
            ELSE elem
        END
        ORDER BY ord
    )
    FROM jsonb_array_elements(c.attachments) WITH ORDINALITY AS t(elem, ord)
    LEFT JOIN p_objectkey_migration_log l
        ON l.table_name = 'p_column' AND l.column_name = 'attachments'
       AND l.row_id = c.id AND (elem->>'content') = l.converted_value
)
WHERE jsonb_typeof(c.attachments) = 'array'
  AND EXISTS (
    SELECT 1 FROM p_objectkey_migration_log l
    WHERE l.table_name = 'p_column' AND l.column_name = 'attachments' AND l.row_id = c.id
  );

UPDATE p_column_submission s
SET attachments = (
    SELECT jsonb_agg(
        CASE
            WHEN (elem->>'content') = l.converted_value THEN jsonb_set(elem, '{content}', to_jsonb(l.original_value))
            ELSE elem
        END
        ORDER BY ord
    )
    FROM jsonb_array_elements(s.attachments) WITH ORDINALITY AS t(elem, ord)
    LEFT JOIN p_objectkey_migration_log l
        ON l.table_name = 'p_column_submission' AND l.column_name = 'attachments'
       AND l.row_id = s.id AND (elem->>'content') = l.converted_value
)
WHERE jsonb_typeof(s.attachments) = 'array'
  AND EXISTS (
    SELECT 1 FROM p_objectkey_migration_log l
    WHERE l.table_name = 'p_column_submission' AND l.column_name = 'attachments' AND l.row_id = s.id
  );

-- 11. p_column_submission.cover
UPDATE p_column_submission t
SET cover = l.original_value
FROM p_objectkey_migration_log l
WHERE l.table_name = 'p_column_submission' AND l.column_name = 'cover' AND l.row_id = t.id
  AND t.cover = l.converted_value;

COMMIT;

-- 说明: p_review_task.snapshot 是审核时的历史值副本, 用于「与提交时比对」,
-- 不参与资源展示。up 迁移把它转成键后仍可读, 且 down 无法精确还原域名
-- (原始域名属部署配置, 不应写死在迁移里)。如需连该列一起回滚, 用:
--   UPDATE p_review_task SET snapshot = '<你的OSS域名>/' || snapshot
--   WHERE snapshot ~ '^(public/avatar/default|public/image|image|attachment)/';
-- 域名取 conf 的 AliOSS.Domain / LocalOSS.Domain。
