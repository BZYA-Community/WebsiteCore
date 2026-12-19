package jinzhu

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"reflect"
	"strings"
	"unicode/utf8"

	"github.com/BZYA-Community/WebsiteCore/internal/authz"
	"github.com/BZYA-Community/WebsiteCore/internal/core"
	"github.com/BZYA-Community/WebsiteCore/internal/core/ms"
	"github.com/BZYA-Community/WebsiteCore/internal/dao/jinzhu/dbr"
	"gorm.io/gorm"
)

func requireQuizFiles(tx *gorm.DB, uid, lessonID int64) error {
	var missing int64
	err := tx.Raw(communitySQL(tx, `SELECT count(*) FROM $.course_lesson_attachment r
   LEFT JOIN $.attachment a ON a.id=r.attachment_id AND a.is_del=0 AND a.verified
   LEFT JOIN $.course_video_open o ON o.reference_id=r.id AND o.attachment_id=r.attachment_id AND o.user_id=?
   WHERE r.lesson_id=? AND (a.id IS NULL OR (a.mime_type NOT LIKE 'video/%' AND o.reference_id IS NULL))`), uid, lessonID).Scan(&missing).Error
	if err != nil {
		return err
	}
	if missing != 0 {
		return authz.ErrDenied
	}
	return nil
}

func forAuthor(q *courseCheckpoint) *core.EditionQuiz {
	if q == nil {
		return nil
	}
	out := &core.EditionQuiz{Revision: q.Revision, Questions: q.bank(), Threshold: q.Threshold}
	if q.LessonID == nil {
		out.Points = &q.Points
		out.Bonus = &q.Bonus
		out.Certificate = q.Certificate
	}
	return out
}

// The caller holds the same course lock as all lesson and assessment mutations.
// Include authored fields only, never changing view counts or signed media URLs.
func readEdition(tx *gorm.DB, actor *ms.User, id int64) (*core.CourseEdition, error) {
	c, err := lockManagedCourse(tx, actor, id)
	if err != nil {
		return nil, err
	}
	lessons := []*ms.CourseLesson{}
	if err := tx.Where("course_id=? AND is_del=0", id).Order("sort ASC,id ASC").Find(&lessons).Error; err != nil {
		return nil, err
	}
	if err := courseLessonAttachments(tx, lessons); err != nil {
		return nil, err
	}
	var quizzes []*courseCheckpoint
	if err := tx.Where("course_id=?", id).Find(&quizzes).Error; err != nil {
		return nil, err
	}
	out := &core.CourseEdition{ID: id, CompletionCertificate: c.CompletionCertificate, GroupID: c.GroupID, TeacherID: c.TeacherID, Title: c.Title, Intro: c.Intro, TeacherIntro: c.TeacherIntro, Cover: c.Cover, Lessons: []core.EditionLesson{}}
	byLesson := map[int64]*courseCheckpoint{}
	for _, q := range quizzes {
		if q.LessonID == nil {
			out.Final = forAuthor(q)
			out.CompletionCertificate = ""
		} else {
			byLesson[*q.LessonID] = q
		}
	}
	for _, l := range lessons {
		out.Lessons = append(out.Lessons, core.EditionLesson{ID: l.ID, Title: l.Title, Module: l.Module, Kind: l.Kind, Minutes: l.Minutes, Intro: l.Intro, Attachments: l.Attachments, Quiz: forAuthor(byLesson[l.ID])})
	}
	data, err := json.Marshal(out)
	if err != nil {
		return nil, err
	}
	digest := sha256.Sum256(data)
	out.Version = hex.EncodeToString(digest[:])
	return out, nil
}

func (s *communitySrv) CourseEdition(ctx context.Context, actor *ms.User, id int64) (out *core.CourseEdition, err error) {
	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var e error
		out, e = readEdition(tx, actor, id)
		return e
	})
	return
}

func editionQuiz(ctx context.Context, tx *gorm.DB, actor *ms.User, courseID, lessonID int64, prev, next *core.EditionQuiz, remove map[int64]bool, materialChanged bool) error {
	if next == nil {
		if prev == nil {
			return nil
		}
		if !remove[lessonID] {
			return authz.ErrInvalid
		}
		delete(remove, lessonID)
		var q courseCheckpoint
		if err := tx.Where("course_id=? AND COALESCE(lesson_id,0)=? AND revision=?", courseID, lessonID, prev.Revision).First(&q).Error; err != nil {
			return err
		}
		if err := tx.Delete(&q).Error; err != nil {
			return err
		}
		if lessonID > 0 {
			if err := tx.Model(&ms.CourseLesson{}).Where("id=?", lessonID).Update("learning_revision", gorm.Expr("learning_revision+1")).Error; err != nil {
				return err
			}
		}
		return dbr.AppendOperationLog(tx, actor.ID, "delete", "course_checkpoint", q.ID, q.public(), nil)
	}
	if reflect.DeepEqual(prev, next) && !materialChanged {
		return nil
	}
	if len(next.Questions) == 0 || next.Threshold <= 0 {
		return authz.ErrInvalid
	}
	in := core.CheckpointInput{CourseID: courseID, LessonID: lessonID, Revision: next.Revision, Questions: next.Questions, Threshold: next.Threshold, Points: next.Points, Bonus: next.Bonus, Certificate: next.Certificate}
	_, err := (&communitySrv{db: tx}).SaveCheckpoint(ctx, actor, in)
	return err
}

func editedMaterials(a, b core.EditionLesson) bool {
	if a.Kind != b.Kind || a.Intro != b.Intro || len(a.Attachments) != len(b.Attachments) {
		return true
	}
	refs := map[int64]bool{}
	for _, ref := range a.Attachments {
		refs[ref.AttachmentID] = true
	}
	for _, ref := range b.Attachments {
		if ref == nil || !refs[ref.AttachmentID] {
			return true
		}
	}
	return false
}

func (s *communitySrv) PublishEdition(ctx context.Context, actor *ms.User, in core.CourseEdition) (*core.PublishedEdition, error) {
	in.CompletionCertificate = strings.TrimSpace(in.CompletionCertificate)
	if utf8.RuneCountInString(in.CompletionCertificate) > 120 || (in.CompletionCertificate != "" && (in.Final != nil || len(in.Lessons) == 0)) {
		return nil, authz.ErrInvalid
	}
	if in.ID < 0 || len(in.Lessons) > 500 || in.Lessons == nil || (len(in.Lessons) == 0 && in.Final != nil) || len(in.Removed) > 500 || len(in.RemoveQuizzes) > 501 {
		return nil, authz.ErrInvalid
	}
	result := &core.PublishedEdition{}
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		mgr := &courseManageSrv{db: tx}
		c := &ms.Course{Model: &ms.Model{ID: in.ID}, Title: in.Title, Intro: in.Intro, GroupID: in.GroupID, TeacherID: in.TeacherID, TeacherIntro: in.TeacherIntro, Cover: in.Cover}
		prior := &core.CourseEdition{}
		if in.ID > 0 {
			var err error
			prior, err = readEdition(tx, actor, in.ID)
			if err != nil {
				return err
			}
			if prior.Version != in.Version {
				return core.ErrEditionChanged
			}
			if c.Cover == "" {
				c.Cover = prior.Cover
			}
			if err := mgr.UpdateCourse(actor, c); err != nil {
				return err
			}
		} else {
			if in.Version != "" {
				return authz.ErrInvalid
			}
			if _, err := mgr.CreateCourse(actor, c); err != nil {
				return err
			}
		}
		result.ID = c.ID
		if prior.CompletionCertificate != in.CompletionCertificate || in.Final != nil || (prior.Final != nil && in.Final == nil) {
			if err := tx.Exec(communitySQL(tx, `UPDATE $.course SET completion_certificate=? WHERE id=?`), in.CompletionCertificate, c.ID).Error; err != nil {
				return err
			}
		}
		existing := map[int64]core.EditionLesson{}
		for _, l := range prior.Lessons {
			existing[l.ID] = l
		}
		remove := map[int64]bool{}
		for _, id := range in.RemoveQuizzes {
			if id < 0 || remove[id] {
				return authz.ErrInvalid
			}
			remove[id] = true
		}
		for i, row := range in.Lessons {
			prev, ok := existing[row.ID]
			if (row.ID != 0 && !ok) || row.Attachments == nil {
				return authz.ErrInvalid
			}
			delete(existing, row.ID)
			lesson := &ms.CourseLesson{Model: &ms.Model{ID: row.ID}, CourseID: c.ID, Sort: i + 1, Kind: row.Kind, Module: strings.TrimSpace(row.Module), Intro: row.Intro, Minutes: row.Minutes, Title: row.Title, Attachments: []*ms.CourseLessonAttachment{}}
			for _, ref := range row.Attachments {
				if ref == nil {
					return authz.ErrInvalid
				}
				lesson.Attachments = append(lesson.Attachments, &ms.CourseLessonAttachment{AttachmentID: ref.AttachmentID, Name: ref.Name, Kind: ref.Kind})
			}
			changed := editedMaterials(prev, row)
			if !ok || changed || prev.Module != lesson.Module || prev.Title != lesson.Title || prev.Minutes != lesson.Minutes || i >= len(prior.Lessons) || prior.Lessons[i].ID != row.ID || !sameMaterialOrder(prev, row) {
				if _, err := mgr.SaveCourseLesson(actor, lesson); err != nil {
					return err
				}
			}
			hasVideo, hasFile := false, false
			for _, ref := range lesson.Attachments {
				if strings.HasPrefix(ref.MimeType, "video/") {
					hasVideo = true
				} else {
					hasFile = true
				}
			}
			if ok && !changed {
				for _, ref := range prev.Attachments {
					if strings.HasPrefix(ref.MimeType, "video/") {
						hasVideo = true
					} else {
						hasFile = true
					}
				}
			}
			if (lesson.Kind == "quiz" && row.Quiz == nil) || (lesson.Kind == "video" && !hasVideo) || (lesson.Kind == "file" && !hasFile) || (lesson.Kind == "lab" && row.Quiz == nil && (!ok || prev.Kind != "lab" || prev.Quiz != nil)) {
				return authz.ErrInvalid
			}
			if err := editionQuiz(ctx, tx, actor, c.ID, lesson.ID, prev.Quiz, row.Quiz, remove, changed); err != nil {
				return err
			}
		}
		// An omitted lesson/quiz never authorizes its deletion.
		for _, id := range in.Removed {
			if _, ok := existing[id]; !ok {
				return authz.ErrInvalid
			}
			if err := mgr.DeleteCourseLesson(actor, id); err != nil {
				return err
			}
			delete(existing, id)
		}
		if len(existing) != 0 {
			return authz.ErrInvalid
		}
		if err := editionQuiz(ctx, tx, actor, c.ID, 0, prior.Final, in.Final, remove, false); err != nil {
			return err
		}
		if len(remove) != 0 {
			return authz.ErrInvalid
		}
		return nil
	})
	return result, err
}

func sameMaterialOrder(a, b core.EditionLesson) bool {
	if len(a.Attachments) != len(b.Attachments) {
		return false
	}
	for i, ref := range a.Attachments {
		other := b.Attachments[i]
		if ref.AttachmentID != other.AttachmentID || ref.Kind != other.Kind || ref.Name != other.Name {
			return false
		}
	}
	return true
}
