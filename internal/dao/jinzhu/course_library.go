package jinzhu

import (
	"context"
	"time"

	"github.com/BZYA-Community/WebsiteCore/internal/authz"
	"github.com/BZYA-Community/WebsiteCore/internal/core"
	"github.com/BZYA-Community/WebsiteCore/internal/core/ms"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// One query for the current catalog page. A deleted lesson or a stale
// assessment revision cannot count towards completion. Catalog-only viewers
// can see lesson counts and their own bookmarks without any lesson IDs.
func (s *communitySrv) CourseLibrary(actor *ms.User, ids []int64) (map[int64]*ms.CourseShelf, error) {
	out := make(map[int64]*ms.CourseShelf, len(ids))
	if len(ids) == 0 {
		return out, nil
	}
	uid, err := communityViewer(s.db, actor, authz.CourseCatalog)
	if err != nil {
		return nil, err
	}
	const q = `SELECT c.id AS course_id,
       coalesce(b.saved,false) AS saved,coalesce(b.enrolled_on,0)>0 AS started,
       count(l.id) AS lessons, count(*) FILTER(WHERE coalesce(a.passed_on,d.completed_on,0)>0) AS passed,
       max(l.id) FILTER(WHERE l.id=b.last_lesson_id) AS last_lesson_id,
       f.id IS NOT NULL AS has_final, coalesce(f.certificate,c.completion_certificate,'')<>'' AS certificate,
       count(l.id)>0 AND bool_and(coalesce(a.passed_on,d.completed_on,0)>0)
        AND (f.id IS NULL OR coalesce(t.passed_on,0)>0) AS completed
       FROM $.course c
       LEFT JOIN $.course_library b ON b.course_id=c.id AND b.user_id=@uid
       LEFT JOIN $.course_lesson l ON l.course_id=c.id AND l.is_del=0
       LEFT JOIN $.course_checkpoint p ON p.course_id=c.id AND p.lesson_id=l.id
       LEFT JOIN $.lesson_completion d ON p.id IS NULL AND d.lesson_id=l.id AND d.revision=l.learning_revision AND d.user_id=@uid
       LEFT JOIN $.checkpoint_attempt a ON a.checkpoint_id=p.id AND a.user_id=@uid AND a.revision=p.revision
       LEFT JOIN $.course_checkpoint f ON f.course_id=c.id AND f.lesson_id IS NULL
       LEFT JOIN $.checkpoint_attempt t ON t.checkpoint_id=f.id AND t.user_id=@uid AND t.revision=f.revision
       WHERE c.id IN @ids AND c.is_del=0
       GROUP BY c.id,b.saved,b.enrolled_on,f.id,f.certificate,t.passed_on`
	var rows []*ms.CourseShelf
	if err := s.db.Raw(communitySQL(s.db, q), map[string]any{"uid": uid, "ids": ids}).Scan(&rows).Error; err != nil {
		return nil, err
	}
	for _, item := range rows {
		if !item.Started || actor == nil || uid == 0 || !actor.HasPermission(authz.CourseView) {
			item.Started, item.Passed, item.LastLessonID, item.Completed = false, 0, 0, false
		}
		out[item.CourseID] = item
	}
	return out, nil
}

// Separate upserts prevent a background visit from undoing a user's save.
// Only the answer endpoint writes attempts, credentials or points.
func (s *communitySrv) ChangeLibrary(ctx context.Context, actor *ms.User, in core.LibraryAction) error {
	unit := in.Action == "open" || in.Action == "complete"
	if in.CourseID <= 0 || (!unit && in.Action != "enroll" && in.Action != "save" && in.Action != "unsave") ||
		(unit && in.LessonID <= 0) || (!unit && in.LessonID != 0) ||
		(in.Action != "complete" && (len(in.Videos) > 0 || in.Revision != 0)) ||
		(in.Action == "complete" && (in.Revision < 1 || len(in.Videos) > 100)) {
		return authz.ErrInvalid
	}
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		user, err := lockCommunityActor(tx, actor, authz.CourseCatalog)
		if err != nil {
			return err
		}
		if (unit || in.Action == "enroll") && (!user.HasPermission(authz.CourseView) || user.OAuthPhonePending()) {
			return authz.ErrDenied
		}
		if in.Action != "open" && in.Action != "enroll" && !user.HasPermission(authz.CommunityInteract) {
			return authz.ErrDenied
		}
		lock := clause.Locking{Strength: "SHARE"}
		if err := tx.Clauses(lock).Select("id").Where("id=? AND is_del=0", in.CourseID).First(&ms.Course{}).Error; err != nil {
			return err
		}
		if in.Action == "enroll" {
			return tx.Exec(communitySQL(tx, `INSERT INTO $.course_library AS shelf(user_id,course_id,enrolled_on) VALUES(?,?,?)
     ON CONFLICT(user_id,course_id) DO UPDATE SET enrolled_on=excluded.enrolled_on WHERE shelf.enrolled_on=0`),
				user.ID, in.CourseID, time.Now().Unix()).Error
		}
		if unit {
			if err := requireEnrollment(tx, user.ID, in.CourseID); err != nil {
				return err
			}
			if err := tx.Clauses(lock).Select("id").Where("id=? AND course_id=? AND is_del=0", in.LessonID, in.CourseID).First(&ms.CourseLesson{}).Error; err != nil {
				return err
			}
			if in.Action == "complete" {
				if err := completeResource(tx, user.ID, in); err != nil {
					return err
				}
			}
			return tx.Exec(communitySQL(tx, `UPDATE $.course_library SET last_lesson_id=?,opened_on=? WHERE user_id=? AND course_id=? AND enrolled_on>0`), in.LessonID, time.Now().Unix(), user.ID, in.CourseID).Error
		}
		return tx.Exec(communitySQL(tx, `INSERT INTO $.course_library(user_id,course_id,saved) VALUES(?,?,?)
            ON CONFLICT (user_id,course_id) DO UPDATE SET saved=excluded.saved`), user.ID, in.CourseID, in.Action == "save").Error
	})
}

func requireEnrollment(db *gorm.DB, uid, cid int64) error {
	var enrolled bool
	if err := db.Raw(communitySQL(db, `SELECT EXISTS(SELECT 1 FROM $.course_library WHERE user_id=? AND course_id=? AND enrolled_on>0)`), uid, cid).Scan(&enrolled).Error; err != nil {
		return err
	}
	if !enrolled {
		return authz.ErrDenied
	}
	return nil
}
