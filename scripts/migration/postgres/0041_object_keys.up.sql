-- Convert only direct links below an explicitly trusted storage base. WebsiteCore
-- passes the bases as a PostgreSQL session setting. Without it this is a no-op.
CREATE TABLE IF NOT EXISTS p_objectkey_migration_log (
    table_name text NOT NULL, row_id bigint NOT NULL, column_name text NOT NULL,
    original_value text NOT NULL, converted_value text NOT NULL,
    PRIMARY KEY (table_name, row_id, column_name)
);
CREATE TABLE IF NOT EXISTS p_objectkey_migration_unmatched (
    table_name text NOT NULL, row_id bigint NOT NULL, column_name text NOT NULL,
    value text NOT NULL, PRIMARY KEY (table_name, row_id, column_name, value)
);

CREATE FUNCTION pg_temp.object_storage_key(value text) RETURNS text
LANGUAGE SQL STABLE STRICT AS $$
    SELECT substr(value, length(base) + 1)
    FROM jsonb_array_elements_text(COALESCE(NULLIF(current_setting('websitecore.object_url_bases', true), ''), '[]')::jsonb) AS a(base)
    WHERE starts_with(value, base)
      AND substr(value, length(base) + 1) ~ '^(public/(avatar|image|video)|image|attachment)/[A-Za-z0-9_./-]+$'
      AND substr(value, length(base) + 1) !~ '(^|/)([.]|[.][.]|)(/|$)'
    ORDER BY length(base) DESC LIMIT 1
$$;

CREATE FUNCTION pg_temp.object_storage_media(value jsonb) RETURNS jsonb
LANGUAGE SQL STABLE STRICT AS $$
    SELECT CASE WHEN jsonb_typeof(value) <> 'array' THEN value ELSE
        COALESCE((SELECT jsonb_agg(
            CASE WHEN item->>'type' IN ('3','4','5','7','8')
                 AND pg_temp.object_storage_key(item->>'content') IS NOT NULL
                 THEN jsonb_set(item, '{content}', to_jsonb(pg_temp.object_storage_key(item->>'content')))
                 ELSE item END ORDER BY ordinal)
        FROM jsonb_array_elements(value) WITH ORDINALITY j(item, ordinal)), '[]'::jsonb) END
$$;

WITH candidates AS MATERIALIZED (
    SELECT t.id, t.avatar AS old, pg_temp.object_storage_key(t.avatar) AS new
    FROM p_user t WHERE t.avatar IS NOT NULL
), logged AS (
    INSERT INTO p_objectkey_migration_log
    SELECT 'p_user', id, 'avatar', old::text, new::text FROM candidates
    WHERE new IS NOT NULL AND new IS DISTINCT FROM old
    ON CONFLICT DO NOTHING
    RETURNING row_id
)
UPDATE p_user t SET avatar = candidates.new
FROM candidates JOIN logged ON logged.row_id = candidates.id
WHERE t.id = candidates.id AND t.avatar IS NOT DISTINCT FROM candidates.old;

INSERT INTO p_objectkey_migration_unmatched
SELECT 'p_user', t.id, 'avatar', t.avatar FROM p_user t
WHERE EXISTS (SELECT 1 FROM jsonb_array_elements_text(COALESCE(NULLIF(current_setting('websitecore.object_url_bases', true), ''), '[]')::jsonb) AS b(base)
              WHERE starts_with(t.avatar, base))
ON CONFLICT DO NOTHING;

WITH candidates AS MATERIALIZED (
    SELECT t.id, t.pending_avatar AS old, pg_temp.object_storage_key(t.pending_avatar) AS new
    FROM p_user t WHERE t.pending_avatar IS NOT NULL
), logged AS (
    INSERT INTO p_objectkey_migration_log
    SELECT 'p_user', id, 'pending_avatar', old::text, new::text FROM candidates
    WHERE new IS NOT NULL AND new IS DISTINCT FROM old
    ON CONFLICT DO NOTHING
    RETURNING row_id
)
UPDATE p_user t SET pending_avatar = candidates.new
FROM candidates JOIN logged ON logged.row_id = candidates.id
WHERE t.id = candidates.id AND t.pending_avatar IS NOT DISTINCT FROM candidates.old;

INSERT INTO p_objectkey_migration_unmatched
SELECT 'p_user', t.id, 'pending_avatar', t.pending_avatar FROM p_user t
WHERE EXISTS (SELECT 1 FROM jsonb_array_elements_text(COALESCE(NULLIF(current_setting('websitecore.object_url_bases', true), ''), '[]')::jsonb) AS b(base)
              WHERE starts_with(t.pending_avatar, base))
ON CONFLICT DO NOTHING;

WITH candidates AS MATERIALIZED (
    SELECT t.id, t.cover AS old, pg_temp.object_storage_key(t.cover) AS new
    FROM p_course t WHERE t.cover IS NOT NULL
), logged AS (
    INSERT INTO p_objectkey_migration_log
    SELECT 'p_course', id, 'cover', old::text, new::text FROM candidates
    WHERE new IS NOT NULL AND new IS DISTINCT FROM old
    ON CONFLICT DO NOTHING
    RETURNING row_id
)
UPDATE p_course t SET cover = candidates.new
FROM candidates JOIN logged ON logged.row_id = candidates.id
WHERE t.id = candidates.id AND t.cover IS NOT DISTINCT FROM candidates.old;

INSERT INTO p_objectkey_migration_unmatched
SELECT 'p_course', t.id, 'cover', t.cover FROM p_course t
WHERE EXISTS (SELECT 1 FROM jsonb_array_elements_text(COALESCE(NULLIF(current_setting('websitecore.object_url_bases', true), ''), '[]')::jsonb) AS b(base)
              WHERE starts_with(t.cover, base))
ON CONFLICT DO NOTHING;

WITH candidates AS MATERIALIZED (
    SELECT t.id, t.video_url AS old, pg_temp.object_storage_key(t.video_url) AS new
    FROM p_course t WHERE t.video_url IS NOT NULL
), logged AS (
    INSERT INTO p_objectkey_migration_log
    SELECT 'p_course', id, 'video_url', old::text, new::text FROM candidates
    WHERE new IS NOT NULL AND new IS DISTINCT FROM old
    ON CONFLICT DO NOTHING
    RETURNING row_id
)
UPDATE p_course t SET video_url = candidates.new
FROM candidates JOIN logged ON logged.row_id = candidates.id
WHERE t.id = candidates.id AND t.video_url IS NOT DISTINCT FROM candidates.old;

INSERT INTO p_objectkey_migration_unmatched
SELECT 'p_course', t.id, 'video_url', t.video_url FROM p_course t
WHERE EXISTS (SELECT 1 FROM jsonb_array_elements_text(COALESCE(NULLIF(current_setting('websitecore.object_url_bases', true), ''), '[]')::jsonb) AS b(base)
              WHERE starts_with(t.video_url, base))
ON CONFLICT DO NOTHING;

WITH candidates AS MATERIALIZED (
    SELECT t.id, t.content AS old, pg_temp.object_storage_key(t.content) AS new
    FROM p_attachment t WHERE t.content IS NOT NULL
), logged AS (
    INSERT INTO p_objectkey_migration_log
    SELECT 'p_attachment', id, 'content', old::text, new::text FROM candidates
    WHERE new IS NOT NULL AND new IS DISTINCT FROM old
    ON CONFLICT DO NOTHING
    RETURNING row_id
)
UPDATE p_attachment t SET content = candidates.new
FROM candidates JOIN logged ON logged.row_id = candidates.id
WHERE t.id = candidates.id AND t.content IS NOT DISTINCT FROM candidates.old;

INSERT INTO p_objectkey_migration_unmatched
SELECT 'p_attachment', t.id, 'content', t.content FROM p_attachment t
WHERE EXISTS (SELECT 1 FROM jsonb_array_elements_text(COALESCE(NULLIF(current_setting('websitecore.object_url_bases', true), ''), '[]')::jsonb) AS b(base)
              WHERE starts_with(t.content, base))
ON CONFLICT DO NOTHING;

WITH candidates AS MATERIALIZED (
    SELECT t.id, t.content AS old, pg_temp.object_storage_key(t.content) AS new
    FROM p_post_content t WHERE t.content IS NOT NULL AND t.type IN (3,4,5,7,8)
), logged AS (
    INSERT INTO p_objectkey_migration_log
    SELECT 'p_post_content', id, 'content', old::text, new::text FROM candidates
    WHERE new IS NOT NULL AND new IS DISTINCT FROM old
    ON CONFLICT DO NOTHING
    RETURNING row_id
)
UPDATE p_post_content t SET content = candidates.new
FROM candidates JOIN logged ON logged.row_id = candidates.id
WHERE t.id = candidates.id AND t.content IS NOT DISTINCT FROM candidates.old;

INSERT INTO p_objectkey_migration_unmatched
SELECT 'p_post_content', t.id, 'content', t.content FROM p_post_content t
WHERE EXISTS (SELECT 1 FROM jsonb_array_elements_text(COALESCE(NULLIF(current_setting('websitecore.object_url_bases', true), ''), '[]')::jsonb) AS b(base)
              WHERE starts_with(t.content, base)) AND t.type IN (3,4,5,7,8)
ON CONFLICT DO NOTHING;

WITH candidates AS MATERIALIZED (
    SELECT t.id, t.content AS old, pg_temp.object_storage_key(t.content) AS new
    FROM p_comment_content t WHERE t.content IS NOT NULL AND t.type IN (3,4,5,7,8)
), logged AS (
    INSERT INTO p_objectkey_migration_log
    SELECT 'p_comment_content', id, 'content', old::text, new::text FROM candidates
    WHERE new IS NOT NULL AND new IS DISTINCT FROM old
    ON CONFLICT DO NOTHING
    RETURNING row_id
)
UPDATE p_comment_content t SET content = candidates.new
FROM candidates JOIN logged ON logged.row_id = candidates.id
WHERE t.id = candidates.id AND t.content IS NOT DISTINCT FROM candidates.old;

INSERT INTO p_objectkey_migration_unmatched
SELECT 'p_comment_content', t.id, 'content', t.content FROM p_comment_content t
WHERE EXISTS (SELECT 1 FROM jsonb_array_elements_text(COALESCE(NULLIF(current_setting('websitecore.object_url_bases', true), ''), '[]')::jsonb) AS b(base)
              WHERE starts_with(t.content, base)) AND t.type IN (3,4,5,7,8)
ON CONFLICT DO NOTHING;

WITH candidates AS MATERIALIZED (
    SELECT t.id, t.content AS old, pg_temp.object_storage_key(t.content) AS new
    FROM p_course_comment_content t WHERE t.content IS NOT NULL AND t.type IN (3,4,5,7,8)
), logged AS (
    INSERT INTO p_objectkey_migration_log
    SELECT 'p_course_comment_content', id, 'content', old::text, new::text FROM candidates
    WHERE new IS NOT NULL AND new IS DISTINCT FROM old
    ON CONFLICT DO NOTHING
    RETURNING row_id
)
UPDATE p_course_comment_content t SET content = candidates.new
FROM candidates JOIN logged ON logged.row_id = candidates.id
WHERE t.id = candidates.id AND t.content IS NOT DISTINCT FROM candidates.old;

INSERT INTO p_objectkey_migration_unmatched
SELECT 'p_course_comment_content', t.id, 'content', t.content FROM p_course_comment_content t
WHERE EXISTS (SELECT 1 FROM jsonb_array_elements_text(COALESCE(NULLIF(current_setting('websitecore.object_url_bases', true), ''), '[]')::jsonb) AS b(base)
              WHERE starts_with(t.content, base)) AND t.type IN (3,4,5,7,8)
ON CONFLICT DO NOTHING;

WITH candidates AS MATERIALIZED (
    SELECT t.id, t.cover AS old, pg_temp.object_storage_key(t.cover) AS new
    FROM p_column t WHERE t.cover IS NOT NULL
), logged AS (
    INSERT INTO p_objectkey_migration_log
    SELECT 'p_column', id, 'cover', old::text, new::text FROM candidates
    WHERE new IS NOT NULL AND new IS DISTINCT FROM old
    ON CONFLICT DO NOTHING
    RETURNING row_id
)
UPDATE p_column t SET cover = candidates.new
FROM candidates JOIN logged ON logged.row_id = candidates.id
WHERE t.id = candidates.id AND t.cover IS NOT DISTINCT FROM candidates.old;

INSERT INTO p_objectkey_migration_unmatched
SELECT 'p_column', t.id, 'cover', t.cover FROM p_column t
WHERE EXISTS (SELECT 1 FROM jsonb_array_elements_text(COALESCE(NULLIF(current_setting('websitecore.object_url_bases', true), ''), '[]')::jsonb) AS b(base)
              WHERE starts_with(t.cover, base))
ON CONFLICT DO NOTHING;

WITH candidates AS MATERIALIZED (
    SELECT t.id, t.attachments AS old, pg_temp.object_storage_media(t.attachments) AS new
    FROM p_column t WHERE t.attachments IS NOT NULL
), logged AS (
    INSERT INTO p_objectkey_migration_log
    SELECT 'p_column', id, 'attachments', old::text, new::text FROM candidates
    WHERE new IS NOT NULL AND new IS DISTINCT FROM old
    ON CONFLICT DO NOTHING
    RETURNING row_id
)
UPDATE p_column t SET attachments = candidates.new
FROM candidates JOIN logged ON logged.row_id = candidates.id
WHERE t.id = candidates.id AND t.attachments IS NOT DISTINCT FROM candidates.old;

INSERT INTO p_objectkey_migration_unmatched
SELECT 'p_column', t.id, 'attachments', item->>'content' FROM p_column t
CROSS JOIN LATERAL jsonb_array_elements(CASE WHEN jsonb_typeof(t.attachments) = 'array' THEN t.attachments ELSE '[]'::jsonb END) WITH ORDINALITY j(item, ordinal)
WHERE item->>'type' IN ('3','4','5','7','8') AND EXISTS (
    SELECT 1 FROM jsonb_array_elements_text(COALESCE(NULLIF(current_setting('websitecore.object_url_bases', true), ''), '[]')::jsonb) AS b(base)
    WHERE starts_with(item->>'content', base))
ON CONFLICT DO NOTHING;

WITH candidates AS MATERIALIZED (
    SELECT t.id, t.cover AS old, pg_temp.object_storage_key(t.cover) AS new
    FROM p_column_submission t WHERE t.cover IS NOT NULL
), logged AS (
    INSERT INTO p_objectkey_migration_log
    SELECT 'p_column_submission', id, 'cover', old::text, new::text FROM candidates
    WHERE new IS NOT NULL AND new IS DISTINCT FROM old
    ON CONFLICT DO NOTHING
    RETURNING row_id
)
UPDATE p_column_submission t SET cover = candidates.new
FROM candidates JOIN logged ON logged.row_id = candidates.id
WHERE t.id = candidates.id AND t.cover IS NOT DISTINCT FROM candidates.old;

INSERT INTO p_objectkey_migration_unmatched
SELECT 'p_column_submission', t.id, 'cover', t.cover FROM p_column_submission t
WHERE EXISTS (SELECT 1 FROM jsonb_array_elements_text(COALESCE(NULLIF(current_setting('websitecore.object_url_bases', true), ''), '[]')::jsonb) AS b(base)
              WHERE starts_with(t.cover, base))
ON CONFLICT DO NOTHING;

WITH candidates AS MATERIALIZED (
    SELECT t.id, t.attachments AS old, pg_temp.object_storage_media(t.attachments) AS new
    FROM p_column_submission t WHERE t.attachments IS NOT NULL
), logged AS (
    INSERT INTO p_objectkey_migration_log
    SELECT 'p_column_submission', id, 'attachments', old::text, new::text FROM candidates
    WHERE new IS NOT NULL AND new IS DISTINCT FROM old
    ON CONFLICT DO NOTHING
    RETURNING row_id
)
UPDATE p_column_submission t SET attachments = candidates.new
FROM candidates JOIN logged ON logged.row_id = candidates.id
WHERE t.id = candidates.id AND t.attachments IS NOT DISTINCT FROM candidates.old;

INSERT INTO p_objectkey_migration_unmatched
SELECT 'p_column_submission', t.id, 'attachments', item->>'content' FROM p_column_submission t
CROSS JOIN LATERAL jsonb_array_elements(CASE WHEN jsonb_typeof(t.attachments) = 'array' THEN t.attachments ELSE '[]'::jsonb END) WITH ORDINALITY j(item, ordinal)
WHERE item->>'type' IN ('3','4','5','7','8') AND EXISTS (
    SELECT 1 FROM jsonb_array_elements_text(COALESCE(NULLIF(current_setting('websitecore.object_url_bases', true), ''), '[]')::jsonb) AS b(base)
    WHERE starts_with(item->>'content', base))
ON CONFLICT DO NOTHING;

WITH candidates AS MATERIALIZED (
    SELECT t.id, t.url AS old, pg_temp.object_storage_key(t.url) AS new
    FROM p_project_image t WHERE t.url IS NOT NULL
), logged AS (
    INSERT INTO p_objectkey_migration_log
    SELECT 'p_project_image', id, 'url', old::text, new::text FROM candidates
    WHERE new IS NOT NULL AND new IS DISTINCT FROM old
    ON CONFLICT DO NOTHING
    RETURNING row_id
)
UPDATE p_project_image t SET url = candidates.new
FROM candidates JOIN logged ON logged.row_id = candidates.id
WHERE t.id = candidates.id AND t.url IS NOT DISTINCT FROM candidates.old;

INSERT INTO p_objectkey_migration_unmatched
SELECT 'p_project_image', t.id, 'url', t.url FROM p_project_image t
WHERE EXISTS (SELECT 1 FROM jsonb_array_elements_text(COALESCE(NULLIF(current_setting('websitecore.object_url_bases', true), ''), '[]')::jsonb) AS b(base)
              WHERE starts_with(t.url, base))
ON CONFLICT DO NOTHING;

WITH candidates AS MATERIALIZED (
    SELECT t.id, t.snapshot AS old, pg_temp.object_storage_key(t.snapshot) AS new
    FROM p_review_task t WHERE t.snapshot IS NOT NULL AND t.kind = 'avatar'
), logged AS (
    INSERT INTO p_objectkey_migration_log
    SELECT 'p_review_task', id, 'snapshot', old::text, new::text FROM candidates
    WHERE new IS NOT NULL AND new IS DISTINCT FROM old
    ON CONFLICT DO NOTHING
    RETURNING row_id
)
UPDATE p_review_task t SET snapshot = candidates.new
FROM candidates JOIN logged ON logged.row_id = candidates.id
WHERE t.id = candidates.id AND t.snapshot IS NOT DISTINCT FROM candidates.old;

INSERT INTO p_objectkey_migration_unmatched
SELECT 'p_review_task', t.id, 'snapshot', t.snapshot FROM p_review_task t
WHERE EXISTS (SELECT 1 FROM jsonb_array_elements_text(COALESCE(NULLIF(current_setting('websitecore.object_url_bases', true), ''), '[]')::jsonb) AS b(base)
              WHERE starts_with(t.snapshot, base)) AND t.kind = 'avatar'
ON CONFLICT DO NOTHING;

WITH candidates AS MATERIALIZED (
    SELECT t.id, t.contents AS old, pg_temp.object_storage_media(t.contents) AS new
    FROM p_column_comment t WHERE t.contents IS NOT NULL
), logged AS (
    INSERT INTO p_objectkey_migration_log
    SELECT 'p_column_comment', id, 'contents', old::text, new::text FROM candidates
    WHERE new IS NOT NULL AND new IS DISTINCT FROM old
    ON CONFLICT DO NOTHING
    RETURNING row_id
)
UPDATE p_column_comment t SET contents = candidates.new
FROM candidates JOIN logged ON logged.row_id = candidates.id
WHERE t.id = candidates.id AND t.contents IS NOT DISTINCT FROM candidates.old;

INSERT INTO p_objectkey_migration_unmatched
SELECT 'p_column_comment', t.id, 'contents', item->>'content' FROM p_column_comment t
CROSS JOIN LATERAL jsonb_array_elements(CASE WHEN jsonb_typeof(t.contents) = 'array' THEN t.contents ELSE '[]'::jsonb END) WITH ORDINALITY j(item, ordinal)
WHERE item->>'type' IN ('3','4','5','7','8') AND EXISTS (
    SELECT 1 FROM jsonb_array_elements_text(COALESCE(NULLIF(current_setting('websitecore.object_url_bases', true), ''), '[]')::jsonb) AS b(base)
    WHERE starts_with(item->>'content', base))
ON CONFLICT DO NOTHING;

DROP FUNCTION pg_temp.object_storage_media(jsonb);
DROP FUNCTION pg_temp.object_storage_key(text);
