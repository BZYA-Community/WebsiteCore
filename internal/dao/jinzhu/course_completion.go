package jinzhu

import (
	"time"

	"github.com/BZYA-Community/WebsiteCore/internal/authz"
	"github.com/BZYA-Community/WebsiteCore/internal/core"
	"gorm.io/gorm"
)

// Only current, ungraded lessons are eligible. Opening a signed file URL is a
// prerequisite, not a claim that the student read the document. The student's
// explicit confirmation is separate from any score, attempt or certificate.
func resourceStates(db *gorm.DB, uid, courseID, lessonID int64) ([]core.ResourceState, error) {
	const query = `SELECT l.id AS lesson_id, l.learning_revision AS revision,
       COALESCE(d.completed_on,0) AS completed_on,
       count(r.id) FILTER (WHERE a.mime_type NOT LIKE 'video/%' AND o.reference_id IS NULL) = 0 AS files_opened,
       l.kind NOT IN ('lab','quiz') AND
         (l.kind <> 'video' OR count(r.id) FILTER (WHERE a.mime_type LIKE 'video/%') > 0) AND
         (l.kind <> 'file' OR count(r.id) FILTER (WHERE a.mime_type NOT LIKE 'video/%') > 0) AND
         count(r.id) = count(a.id) AS available
      FROM $.course_lesson l
      LEFT JOIN $.lesson_completion d ON d.lesson_id=l.id AND d.revision=l.learning_revision AND d.user_id=@uid
      LEFT JOIN $.course_lesson_attachment r ON r.lesson_id=l.id
      LEFT JOIN $.attachment a ON a.id=r.attachment_id AND a.is_del=0 AND a.verified
      LEFT JOIN $.course_video_open o ON o.reference_id=r.id AND o.attachment_id=r.attachment_id AND o.user_id=@uid
      WHERE l.course_id=@course AND l.is_del=0 AND (CAST(@lesson AS bigint)=0 OR l.id=@lesson)
       AND NOT EXISTS (SELECT 1 FROM $.course_checkpoint p WHERE p.course_id=l.course_id AND p.lesson_id=l.id)
      GROUP BY l.id,d.completed_on ORDER BY l.sort,l.id`
	out := []core.ResourceState{}
	err := db.Raw(communitySQL(db, query), map[string]any{"uid": uid, "course": courseID, "lesson": lessonID}).Scan(&out).Error
	return out, err
}

// The caller holds the reader and course locks. An existing checkpoint must
// always go through AnswerCheckpoint, including after a teacher adds one.
func completeResource(tx *gorm.DB, uid int64, in core.LibraryAction) error {
	states, err := resourceStates(tx, uid, in.CourseID, in.LessonID)
	if err != nil {
		return err
	}
	if len(states) != 1 || states[0].Revision != in.Revision || !states[0].FilesOpened || !states[0].Available {
		return authz.ErrInvalid
	}
	if states[0].CompletedOn > 0 {
		return nil
	}
	if err := requirePlayback(tx, uid, in.LessonID, in.Videos); err != nil {
		return err
	}
	return tx.Exec(communitySQL(tx, `INSERT INTO $.lesson_completion(lesson_id,user_id,revision,completed_on)
       VALUES (?,?,?,?) ON CONFLICT (lesson_id,user_id) DO UPDATE SET
       revision=excluded.revision,completed_on=excluded.completed_on`),
		in.LessonID, uid, in.Revision, time.Now().Unix()).Error
}
