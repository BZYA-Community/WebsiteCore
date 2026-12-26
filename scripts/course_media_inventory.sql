-- Run as a read-only role on the isolated catalog copy (PostgreSQL, schema >= 0032).
-- One SELECT. No object keys, temporary URLs, student rows, names or bucket calls.
-- The inventory validates database references only. It cannot verify object bytes.
WITH files AS (
    SELECT id, purpose, mime_type,
           CASE
             WHEN NOT verified OR is_del <> 0 OR file_size <= 0 OR content = '' OR mime_type = ''
                 OR content LIKE 'attachment/course/staging/%' THEN false
             WHEN purpose = 'course_resource' THEN file_size <= 2147483648
             WHEN purpose = 'course_attachment' THEN file_size <= 52428800
             ELSE false
           END AS usable
    FROM p_attachment
    WHERE purpose IN ('course_resource','course_attachment')
),
catalog AS (
    SELECT c.id AS course_id, c.video_url <> '' AS has_course_video, l.id AS lesson_id,
           l.sort AS lesson_sort, r.attachment_id,
           coalesce(f.usable AND f.purpose = 'course_' || r.kind, false) AS usable,
           f.mime_type LIKE 'video/%' AS is_video
    FROM p_course c
    LEFT JOIN p_course_lesson l ON l.course_id = c.id AND l.is_del = 0
    LEFT JOIN p_course_lesson_attachment r ON r.lesson_id = l.id
    LEFT JOIN files f ON f.id = r.attachment_id
    WHERE c.is_del = 0
),
inventory AS (
    SELECT 'course' AS scope, course_id, has_course_video, lesson_id, lesson_sort,
           count(*) FILTER (WHERE usable AND is_video) AS videos,
           count(*) FILTER (WHERE usable AND NOT is_video) AS files,
           count(*) FILTER (WHERE attachment_id IS NOT NULL AND NOT usable) AS invalid_refs
    FROM catalog
    GROUP BY course_id, has_course_video, lesson_id, lesson_sort
    UNION ALL
    SELECT 'unlinked', NULL, NULL, NULL, NULL,
           count(*) FILTER (WHERE mime_type LIKE 'video/%'),
           count(*) FILTER (WHERE mime_type NOT LIKE 'video/%'), 0
    FROM files f
    WHERE f.usable AND NOT EXISTS (SELECT 1 FROM catalog x WHERE x.attachment_id = f.id)
)
SELECT * FROM inventory
ORDER BY course_id NULLS LAST, lesson_sort, lesson_id;
