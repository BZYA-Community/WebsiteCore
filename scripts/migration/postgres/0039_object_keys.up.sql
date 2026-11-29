-- 私有 OSS 支持: 把历史 OSS 直链转换为对象键 (#227)
--
-- 目标: 新数据只存对象键, 读取时由 dbr.ObjectURL 按服务端配置展开; 不再持久化
-- 带域名的直链, 从而允许把 Bucket 切换为私有并按请求签发临时 URL。
--
-- 安全边界: 只转换「域名 + 已知对象键前缀」的记录。外链、以及其他路径一律不改,
-- 避免把用户引用的第三方图片误改成本站资源。已知前缀见 conf/服务实现:
--   public/avatar/default/  默认 identicon 头像
--   public/image/           公开图片(头像、课程封面等)
--   image/                  legacy 公开图片前缀
--   attachment/             community 附件与课程资源(私有)
--
-- 幂等: 已转换的记录不再匹配 ^https?:// , 重跑为空操作。
-- 回滚: 见 0039 的 down 文件; 逐行原始值记录在 p_objectkey_migration_log,
--       便于核对与精确回滚。
-- 逐行留痕: 记录转换前的完整直链, 支持回滚与人工核对。
CREATE TABLE IF NOT EXISTS p_objectkey_migration_log (
    id              BIGSERIAL PRIMARY KEY,
    table_name      TEXT   NOT NULL,
    row_id          BIGINT NOT NULL,
    column_name     TEXT   NOT NULL,
    original_value  TEXT   NOT NULL,
    converted_value TEXT   NOT NULL,
    converted_on    BIGINT NOT NULL DEFAULT 0
);

CREATE UNIQUE INDEX IF NOT EXISTS idx_objectkey_log_row
    ON p_objectkey_migration_log (table_name, row_id, column_name);

-- 无法识别但明显是本站在用的 URL(路径不像对象键前缀): 只记录, 不改写。
CREATE TABLE IF NOT EXISTS p_objectkey_migration_unmatched (
    id             BIGSERIAL PRIMARY KEY,
    table_name     TEXT   NOT NULL,
    row_id         BIGINT NOT NULL,
    column_name    TEXT   NOT NULL,
    value          TEXT   NOT NULL,
    recorded_on    BIGINT NOT NULL DEFAULT 0
);

-- 已知对象键前缀的正则(「域名/」之后的部分)。
-- 只保留匹配这些前缀的记录, 其余原样不动。

-- 1. 用户头像
INSERT INTO p_objectkey_migration_log (table_name, row_id, column_name, original_value, converted_value)
SELECT 'p_user', id, 'avatar', avatar, regexp_replace(avatar, '^https?://[^/]+/', '')
FROM p_user
WHERE avatar ~ '^https?://[^/]+/(public/avatar/default|public/image|image|attachment)/'
ON CONFLICT (table_name, row_id, column_name) DO NOTHING;

UPDATE p_user
SET avatar = regexp_replace(avatar, '^https?://[^/]+/', '')
WHERE avatar ~ '^https?://[^/]+/(public/avatar/default|public/image|image|attachment)/';

-- 2. 待审头像(审核通过后写入 avatar, 同一套键)
INSERT INTO p_objectkey_migration_log (table_name, row_id, column_name, original_value, converted_value)
SELECT 'p_user', id, 'pending_avatar', pending_avatar, regexp_replace(pending_avatar, '^https?://[^/]+/', '')
FROM p_user
WHERE pending_avatar ~ '^https?://[^/]+/(public/avatar/default|public/image|image|attachment)/'
ON CONFLICT (table_name, row_id, column_name) DO NOTHING;

UPDATE p_user
SET pending_avatar = regexp_replace(pending_avatar, '^https?://[^/]+/', '')
WHERE pending_avatar ~ '^https?://[^/]+/(public/avatar/default|public/image|image|attachment)/';

-- 3. 课程封面
INSERT INTO p_objectkey_migration_log (table_name, row_id, column_name, original_value, converted_value)
SELECT 'p_course', id, 'cover', cover, regexp_replace(cover, '^https?://[^/]+/', '')
FROM p_course
WHERE cover ~ '^https?://[^/]+/(public/avatar/default|public/image|image|attachment)/'
ON CONFLICT (table_name, row_id, column_name) DO NOTHING;

UPDATE p_course
SET cover = regexp_replace(cover, '^https?://[^/]+/', '')
WHERE cover ~ '^https?://[^/]+/(public/avatar/default|public/image|image|attachment)/';

-- 4. 课程视频(video_url 存对象键; CourseVideo 用 ObjectKey() 兼容两种形态)
INSERT INTO p_objectkey_migration_log (table_name, row_id, column_name, original_value, converted_value)
SELECT 'p_course', id, 'video_url', video_url, regexp_replace(video_url, '^https?://[^/]+/', '')
FROM p_course
WHERE video_url ~ '^https?://[^/]+/(public/avatar/default|public/image|image|attachment)/'
ON CONFLICT (table_name, row_id, column_name) DO NOTHING;

UPDATE p_course
SET video_url = regexp_replace(video_url, '^https?://[^/]+/', '')
WHERE video_url ~ '^https?://[^/]+/(public/avatar/default|public/image|image|attachment)/';

-- 5. 附件内容(community 上传 + 课程资源)
INSERT INTO p_objectkey_migration_log (table_name, row_id, column_name, original_value, converted_value)
SELECT 'p_attachment', id, 'content', content, regexp_replace(content, '^https?://[^/]+/', '')
FROM p_attachment
WHERE content ~ '^https?://[^/]+/(public/avatar/default|public/image|image|attachment)/'
ON CONFLICT (table_name, row_id, column_name) DO NOTHING;

UPDATE p_attachment
SET content = regexp_replace(content, '^https?://[^/]+/', '')
WHERE content ~ '^https?://[^/]+/(public/avatar/default|public/image|image|attachment)/';

-- 6. 帖子内容(仅媒体类型; 文本/链接/标题不改)
--    媒体类型常量见 dbr/post_content.go: 3=image 4=video 5=audio 7=attachment 8=charge_attachment
INSERT INTO p_objectkey_migration_log (table_name, row_id, column_name, original_value, converted_value)
SELECT 'p_post_content', id, 'content', content, regexp_replace(content, '^https?://[^/]+/', '')
FROM p_post_content
WHERE "type" IN (3, 4, 5, 7, 8)
  AND content ~ '^https?://[^/]+/(public/avatar/default|public/image|image|attachment)/'
ON CONFLICT (table_name, row_id, column_name) DO NOTHING;

UPDATE p_post_content
SET content = regexp_replace(content, '^https?://[^/]+/', '')
WHERE "type" IN (3, 4, 5, 7, 8)
  AND content ~ '^https?://[^/]+/(public/avatar/default|public/image|image|attachment)/';

-- 6b. 帖子评论内容(仅媒体类型; 写入路径同样经 persistMediaContents 归一化为键)
INSERT INTO p_objectkey_migration_log (table_name, row_id, column_name, original_value, converted_value)
SELECT 'p_comment_content', id, 'content', content, regexp_replace(content, '^https?://[^/]+/', '')
FROM p_comment_content
WHERE "type" IN (3, 4, 5, 7, 8)
  AND content ~ '^https?://[^/]+/(public/avatar/default|public/image|image|attachment)/'
ON CONFLICT (table_name, row_id, column_name) DO NOTHING;

UPDATE p_comment_content
SET content = regexp_replace(content, '^https?://[^/]+/', '')
WHERE "type" IN (3, 4, 5, 7, 8)
  AND content ~ '^https?://[^/]+/(public/avatar/default|public/image|image|attachment)/';

-- 6c. 课程评论/提问内容(同上)
INSERT INTO p_objectkey_migration_log (table_name, row_id, column_name, original_value, converted_value)
SELECT 'p_course_comment_content', id, 'content', content, regexp_replace(content, '^https?://[^/]+/', '')
FROM p_course_comment_content
WHERE "type" IN (3, 4, 5, 7, 8)
  AND content ~ '^https?://[^/]+/(public/avatar/default|public/image|image|attachment)/'
ON CONFLICT (table_name, row_id, column_name) DO NOTHING;

UPDATE p_course_comment_content
SET content = regexp_replace(content, '^https?://[^/]+/', '')
WHERE "type" IN (3, 4, 5, 7, 8)
  AND content ~ '^https?://[^/]+/(public/avatar/default|public/image|image|attachment)/';


-- 7. 专栏封面(仅登录作者上传的本站图片; 外链保留)
INSERT INTO p_objectkey_migration_log (table_name, row_id, column_name, original_value, converted_value)
SELECT 'p_column', id, 'cover', cover, regexp_replace(cover, '^https?://[^/]+/', '')
FROM p_column
WHERE cover ~ '^https?://[^/]+/(public/avatar/default|public/image|image|attachment)/'
ON CONFLICT (table_name, row_id, column_name) DO NOTHING;

UPDATE p_column
SET cover = regexp_replace(cover, '^https?://[^/]+/', '')
WHERE cover ~ '^https?://[^/]+/(public/avatar/default|public/image|image|attachment)/';

-- 8. 专栏附件(jsonb 数组, 逐个 content 处理)
--    日志按整列记录: original_value / converted_value 都是完整的数组文本,
--    down 因此可以直接整列还原, 不必逐元素匹配。
INSERT INTO p_objectkey_migration_log (table_name, row_id, column_name, original_value, converted_value)
SELECT 'p_column', c.id, 'attachments', c.attachments::text,
       (SELECT jsonb_agg(
                   CASE
                       WHEN (elem->>'content') ~ '^https?://[^/]+/(public/avatar/default|public/image|image|attachment)/'
                       THEN jsonb_set(elem, '{content}', to_jsonb(regexp_replace(elem->>'content', '^https?://[^/]+/', '')))
                       ELSE elem
                   END
                   ORDER BY ord
               )::text
        FROM jsonb_array_elements(c.attachments) WITH ORDINALITY AS t(elem, ord))
FROM p_column c
WHERE jsonb_typeof(c.attachments) = 'array'
  AND EXISTS (
    SELECT 1 FROM jsonb_array_elements(c.attachments) e
    WHERE (e->>'content') ~ '^https?://[^/]+/(public/avatar/default|public/image|image|attachment)/'
  )
ON CONFLICT (table_name, row_id, column_name) DO NOTHING;

UPDATE p_column c
SET attachments = (
    SELECT jsonb_agg(
        CASE
            WHEN (elem->>'content') ~ '^https?://[^/]+/(public/avatar/default|public/image|image|attachment)/'
            THEN jsonb_set(elem, '{content}', to_jsonb(regexp_replace(elem->>'content', '^https?://[^/]+/', '')))
            ELSE elem
        END
        ORDER BY ord
    )
    FROM jsonb_array_elements(c.attachments) WITH ORDINALITY AS t(elem, ord)
)
WHERE jsonb_typeof(c.attachments) = 'array'
  AND EXISTS (
    SELECT 1 FROM jsonb_array_elements(c.attachments) e
    WHERE (e->>'content') ~ '^https?://[^/]+/(public/avatar/default|public/image|image|attachment)/'
  );

-- 9. 专栏投稿快照(与 p_column 同口径, 审核中/已退回的记录也要转换)
INSERT INTO p_objectkey_migration_log (table_name, row_id, column_name, original_value, converted_value)
SELECT 'p_column_submission', s.id, 'attachments', s.attachments::text,
       (SELECT jsonb_agg(
                   CASE
                       WHEN (elem->>'content') ~ '^https?://[^/]+/(public/avatar/default|public/image|image|attachment)/'
                       THEN jsonb_set(elem, '{content}', to_jsonb(regexp_replace(elem->>'content', '^https?://[^/]+/', '')))
                       ELSE elem
                   END
                   ORDER BY ord
               )::text
        FROM jsonb_array_elements(s.attachments) WITH ORDINALITY AS t(elem, ord))
FROM p_column_submission s
WHERE jsonb_typeof(s.attachments) = 'array'
  AND EXISTS (
    SELECT 1 FROM jsonb_array_elements(s.attachments) e
    WHERE (e->>'content') ~ '^https?://[^/]+/(public/avatar/default|public/image|image|attachment)/'
  )
ON CONFLICT (table_name, row_id, column_name) DO NOTHING;

UPDATE p_column_submission s
SET attachments = (
    SELECT jsonb_agg(
        CASE
            WHEN (elem->>'content') ~ '^https?://[^/]+/(public/avatar/default|public/image|image|attachment)/'
            THEN jsonb_set(elem, '{content}', to_jsonb(regexp_replace(elem->>'content', '^https?://[^/]+/', '')))
            ELSE elem
        END
        ORDER BY ord
    )
    FROM jsonb_array_elements(s.attachments) WITH ORDINALITY AS t(elem, ord)
)
WHERE jsonb_typeof(s.attachments) = 'array'
  AND EXISTS (
    SELECT 1 FROM jsonb_array_elements(s.attachments) e
    WHERE (e->>'content') ~ '^https?://[^/]+/(public/avatar/default|public/image|image|attachment)/'
  );

UPDATE p_column_submission
SET cover = regexp_replace(cover, '^https?://[^/]+/', '')
WHERE cover ~ '^https?://[^/]+/(public/avatar/default|public/image|image|attachment)/';

-- 10. 项目图片: 允许外链, 只转换本站对象键路径的地址
INSERT INTO p_objectkey_migration_log (table_name, row_id, column_name, original_value, converted_value)
SELECT 'p_project_image', id, 'url', url, regexp_replace(url, '^https?://[^/]+/', '')
FROM p_project_image
WHERE url ~ '^https?://[^/]+/(public/avatar/default|public/image|image|attachment)/'
ON CONFLICT (table_name, row_id, column_name) DO NOTHING;

UPDATE p_project_image
SET url = regexp_replace(url, '^https?://[^/]+/', '')
WHERE url ~ '^https?://[^/]+/(public/avatar/default|public/image|image|attachment)/';

-- 11. 审核任务快照: 记录的是提交时的值, 用于历史比对, 转换后仍需可读
UPDATE p_review_task
SET snapshot = regexp_replace(snapshot, '^https?://[^/]+/(public/avatar/default|public/image|image|attachment)/', '')
WHERE snapshot ~ '^https?://[^/]+/(public/avatar/default|public/image|image|attachment)/';

-- 12. 专栏评论附件(jsonb 数组, 与专栏同口径)
--     此前遗漏: 新写入的评论 contents 已是对象键, 旧数据仍是直链,
--     不转换会导致同一列里两种形态并存。
INSERT INTO p_objectkey_migration_log (table_name, row_id, column_name, original_value, converted_value)
SELECT 'p_column_comment', c.id, 'contents', c.contents::text,
       (SELECT jsonb_agg(
                   CASE
                       WHEN (elem->>'content') ~ '^https?://[^/]+/(public/avatar/default|public/image|image|attachment)/'
                       THEN jsonb_set(elem, '{content}', to_jsonb(regexp_replace(elem->>'content', '^https?://[^/]+/', '')))
                       ELSE elem
                   END
                   ORDER BY ord
               )::text
        FROM jsonb_array_elements(c.contents) WITH ORDINALITY AS t(elem, ord))
FROM p_column_comment c
WHERE jsonb_typeof(c.contents) = 'array'
  AND EXISTS (
    SELECT 1 FROM jsonb_array_elements(c.contents) e
    WHERE (e->>'content') ~ '^https?://[^/]+/(public/avatar/default|public/image|image|attachment)/'
  )
ON CONFLICT (table_name, row_id, column_name) DO NOTHING;

UPDATE p_column_comment c
SET contents = (
    SELECT jsonb_agg(
        CASE
            WHEN (elem->>'content') ~ '^https?://[^/]+/(public/avatar/default|public/image|image|attachment)/'
            THEN jsonb_set(elem, '{content}', to_jsonb(regexp_replace(elem->>'content', '^https?://[^/]+/', '')))
            ELSE elem
        END
        ORDER BY ord
    )
    FROM jsonb_array_elements(c.contents) WITH ORDINALITY AS t(elem, ord)
)
WHERE jsonb_typeof(c.contents) = 'array'
  AND EXISTS (
    SELECT 1 FROM jsonb_array_elements(c.contents) e
    WHERE (e->>'content') ~ '^https?://[^/]+/(public/avatar/default|public/image|image|attachment)/'
  );

-- 13. 记录无法识别的本站在用 URL(路径不匹配已知前缀), 不改写, 供人工核对
INSERT INTO p_objectkey_migration_unmatched (table_name, row_id, column_name, value)
SELECT 'p_user', id, 'avatar', avatar FROM p_user
WHERE avatar ~ '^https?://[^/]+/' AND avatar !~ '^https?://[^/]+/(public/avatar/default|public/image|image|attachment)/'
UNION ALL
SELECT 'p_course', id, 'cover', cover FROM p_course
WHERE cover ~ '^https?://[^/]+/' AND cover !~ '^https?://[^/]+/(public/avatar/default|public/image|image|attachment)/'
UNION ALL
SELECT 'p_attachment', id, 'content', content FROM p_attachment
WHERE content ~ '^https?://[^/]+/' AND content !~ '^https?://[^/]+/(public/avatar/default|public/image|image|attachment)/';
