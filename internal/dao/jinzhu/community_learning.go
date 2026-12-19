package jinzhu

import (
	"context"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/BZYA-Community/WebsiteCore/internal/application/community"
	"github.com/BZYA-Community/WebsiteCore/internal/authz"
	"github.com/BZYA-Community/WebsiteCore/internal/core"
	"github.com/BZYA-Community/WebsiteCore/internal/core/ms"
	"github.com/BZYA-Community/WebsiteCore/internal/dao/jinzhu/dbr"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type courseCheckpoint struct {
	Questions   []core.ExamQuestion `json:"-" gorm:"serializer:json;type:jsonb"`
	Threshold   int
	ID          int64
	CourseID    int64
	LessonID    *int64
	ManagerID   int64
	Revision    int
	Question    string
	Choices     []string `gorm:"serializer:json;type:jsonb"`
	Solution    int      `json:"-"`
	Points      int
	Bonus       int
	Certificate string
}
type checkpointAttempt struct {
	Score        int
	CheckpointID int64 `gorm:"primaryKey"`
	UserID       int64 `gorm:"primaryKey"`
	Revision     int
	Attempts     int
	WindowStart  int64
	PassedOn     int64
}

func (c *courseCheckpoint) public() *core.Checkpoint {
	row := &core.Checkpoint{ID: c.ID, CourseID: c.CourseID, Revision: c.Revision, Question: c.Question, Choices: c.Choices, Points: c.Points, Bonus: c.Bonus, Certificate: c.Certificate}
	row.Threshold = c.Threshold
	if c.ID != 0 {
		for _, item := range c.bank() {
			row.Questions = append(row.Questions, item.ExamPrompt)
		}
	}
	if c.LessonID != nil {
		row.LessonID = *c.LessonID
	}
	return row
}

func (s *communitySrv) CourseChecks(ctx context.Context, actor *ms.User, id int64) (*core.CourseChecks, error) {
	db := s.db.WithContext(ctx)
	uid, err := communityViewer(db, actor, authz.CourseView)
	if err != nil {
		return nil, err
	}
	if id <= 0 {
		return nil, authz.ErrInvalid
	}
	if err := db.Select("id").Where("id=? AND is_del=0", id).First(&ms.Course{}).Error; err != nil {
		return nil, err
	}
	return checksFor(db, uid, id)
}

func checksFor(db *gorm.DB, uid, id int64) (*core.CourseChecks, error) {
	out := &core.CourseChecks{Items: []*core.Checkpoint{}}
	if err := db.Model(&ms.CourseLesson{}).Where("course_id=? AND is_del=0", id).Count(&out.Lessons).Error; err != nil {
		return nil, err
	}
	const query = `SELECT c.id,c.course_id,COALESCE(c.lesson_id,0) AS lesson_id, c.revision,c.question,c.choices,c.threshold,
    (SELECT jsonb_agg(jsonb_build_object('question',q->'question','choices',q->'choices') ORDER BY n)
       FROM jsonb_array_elements(c.questions) WITH ORDINALITY AS bank(q,n)) AS questions,
     NOT EXISTS(SELECT 1 FROM $.course_lesson_attachment r JOIN $.attachment f ON f.id=r.attachment_id
     LEFT JOIN $.course_video_open o ON o.reference_id=r.id AND o.attachment_id=f.id AND o.user_id=?
     WHERE r.lesson_id=c.lesson_id AND f.mime_type NOT LIKE 'video/%' AND o.reference_id IS NULL) AS files_opened,
     CASE WHEN a.passed_on>0 THEN a.score ELSE 0 END AS score,
     CASE WHEN a.passed_on>0 THEN (SELECT jsonb_agg(q->>'explanation' ORDER BY n)
       FROM jsonb_array_elements(c.questions) WITH ORDINALITY AS bank(q,n)) END AS explanations,
     c.points,c.bonus,c.certificate,COALESCE(a.passed_on,0) AS passed_on
 FROM $.course_checkpoint c LEFT JOIN $.course_lesson l ON l.id=c.lesson_id AND l.course_id=c.course_id AND l.is_del=0
 LEFT JOIN $.checkpoint_attempt a ON a.user_id=? AND a.checkpoint_id=c.id AND a.revision=c.revision
 WHERE c.course_id=? AND (c.lesson_id IS NULL OR l.id IS NOT NULL)
 ORDER BY l.sort NULLS LAST,l.id`
	if err := db.Raw(communitySQL(db, query), uid, uid, id).Scan(&out.Items).Error; err != nil {
		return nil, err
	}
	for _, v := range out.Items {
		if len(v.Questions) == 0 {
			v.Questions = []core.ExamPrompt{{Question: v.Question, Choices: v.Choices}}
		}
		if v.LessonID != 0 && v.PassedOn > 0 {
			out.Passed++
		}
	}
	states, err := resourceStates(db, uid, id, 0)
	if err != nil {
		return nil, err
	}
	out.Resources = states
	for _, state := range states {
		if state.CompletedOn > 0 {
			out.Passed++
		}
	}
	if err := db.Raw(communitySQL(db, `SELECT completion_certificate FROM $.course WHERE id=? AND is_del=0 AND NOT EXISTS (SELECT 1 FROM $.course_checkpoint WHERE course_id=? AND lesson_id IS NULL)`), id, id).Scan(&out.CompletionCertificate).Error; err != nil {
		return nil, err
	}
	// A revised/new lesson must be passed before the final is valid again.
	if out.Passed != out.Lessons || out.Lessons == 0 {
		for _, v := range out.Items {
			if v.LessonID == 0 {
				v.PassedOn = 0
				v.Score = 0
				v.Explanations = nil
			}
		}
	}
	return out, nil
}

func (c *courseCheckpoint) bank() []core.ExamQuestion {
	if len(c.Questions) > 0 {
		return c.Questions
	}
	return []core.ExamQuestion{{ExamPrompt: core.ExamPrompt{Question: c.Question, Choices: c.Choices}, Solution: c.Solution}}
}

func checkpointDefinition(in core.CheckpointInput) (*courseCheckpoint, error) {
	if in.CourseID <= 0 || in.LessonID < 0 || in.Revision < 0 || len(in.Questions) > 30 || in.Threshold < 0 || in.Threshold > 100 {
		return nil, authz.ErrInvalid
	}
	q := &courseCheckpoint{CourseID: in.CourseID, Revision: in.Revision + 1, Points: community.LessonReward, Certificate: strings.TrimSpace(in.Certificate), Threshold: in.Threshold}
	if q.Threshold == 0 {
		q.Threshold = 100
	}
	questions := in.Questions
	if len(questions) == 0 {
		questions = []core.ExamQuestion{{ExamPrompt: core.ExamPrompt{Question: in.Question, Choices: in.Choices}, Solution: in.Solution}}
	}
	for _, item := range questions {
		item.Question = strings.TrimSpace(item.Question)
		item.Explanation = strings.TrimSpace(item.Explanation)
		if item.Question == "" || utf8.RuneCountInString(item.Question) > 600 || utf8.RuneCountInString(item.Explanation) > 1200 || len(item.Choices) < 2 || len(item.Choices) > 6 || item.Solution <= 0 || item.Solution > len(item.Choices) {
			return nil, authz.ErrInvalid
		}
		seen := map[string]bool{}
		choices := make([]string, 0, len(item.Choices))
		for _, choice := range item.Choices {
			choice = strings.TrimSpace(choice)
			key := strings.ToLower(choice)
			if choice == "" || utf8.RuneCountInString(choice) > 240 || seen[key] {
				return nil, authz.ErrInvalid
			}
			seen[key] = true
			choices = append(choices, choice)
		}
		item.Choices = choices
		q.Questions = append(q.Questions, item)
	}
	first := q.Questions[0]
	q.Question, q.Choices, q.Solution = first.Question, first.Choices, first.Solution
	if in.LessonID != 0 {
		if in.Points != nil || in.Bonus != nil || q.Certificate != "" {
			return nil, authz.ErrInvalid
		}
		q.LessonID = &in.LessonID
	} else {
		q.Points, q.Bonus = community.QuizReward, community.CourseReward
		if in.Points != nil {
			q.Points = *in.Points
		}
		if in.Bonus != nil {
			q.Bonus = *in.Bonus
		}
		if q.Points < 0 || q.Points > 60 || q.Bonus < 0 || q.Bonus > 100 || utf8.RuneCountInString(q.Certificate) > 120 {
			return nil, authz.ErrInvalid
		}
	}
	return q, nil
}

func (s *communitySrv) SaveCheckpoint(ctx context.Context, actor *ms.User, in core.CheckpointInput) (*core.Checkpoint, error) {
	next, err := checkpointDefinition(in)
	if err != nil {
		return nil, err
	}
	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if _, err := lockManagedCourse(tx, actor, in.CourseID); err != nil {
			return err
		}
		if in.LessonID > 0 {
			if err := tx.Select("id").Where("id=? AND course_id=? AND is_del=0", in.LessonID, in.CourseID).First(&ms.CourseLesson{}).Error; err != nil {
				return err
			}
		}
		var prev courseCheckpoint
		row := tx.Where("course_id=? AND COALESCE(lesson_id,0)=?", in.CourseID, in.LessonID).Limit(1).Find(&prev)
		if row.Error != nil {
			return row.Error
		}
		if prev.Revision != in.Revision || (len(prev.Questions) > 1 && len(in.Questions) == 0) {
			return authz.ErrInvalid
		}
		next.ID, next.ManagerID = prev.ID, actor.ID
		if err := tx.Save(next).Error; err != nil {
			return err
		}
		return dbr.AppendOperationLog(tx, actor.ID, "save", "course_checkpoint", next.ID, prev.public(), next.public())
	})
	return next.public(), err
}

func (s *communitySrv) AnswerCheckpoint(ctx context.Context, actor *ms.User, in core.Answer) (*core.Grade, error) {
	if in.CourseID <= 0 || in.CheckpointID <= 0 || in.Revision <= 0 || len(in.Answers) > 30 {
		return nil, authz.ErrInvalid
	}
	grade := &core.Grade{}
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		user, err := lockCommunityActor(tx, actor, authz.CommunityInteract)
		if err != nil {
			return err
		}
		if !user.HasPermission(authz.CourseView) {
			return authz.ErrDenied
		}
		var course ms.Course
		if err := tx.Clauses(clause.Locking{Strength: "SHARE"}).Where("id=? AND is_del=0", in.CourseID).First(&course).Error; err != nil {
			return err
		}
		if err := requireEnrollment(tx, user.ID, course.ID); err != nil {
			return err
		}
		var q courseCheckpoint
		if err := tx.Where("id=? AND course_id=?", in.CheckpointID, course.ID).First(&q).Error; err != nil {
			return err
		}
		if user.ID == course.TeacherID || user.ID == q.ManagerID {
			return authz.ErrDenied
		}
		bank := q.bank()
		if len(in.Answers) == 0 {
			in.Answers = []int{in.Choice}
		}
		if q.Revision != in.Revision || len(in.Answers) != len(bank) || (in.Choice != 0 && in.Answers[0] != in.Choice) {
			return authz.ErrInvalid
		}
		correct := 0
		for i, choice := range in.Answers {
			if choice < 1 || choice > len(bank[i].Choices) {
				return authz.ErrInvalid
			}
			if choice == bank[i].Solution {
				correct++
			}
		}
		reveal := func() {
			for _, item := range bank {
				grade.Explanations = append(grade.Explanations, item.Explanation)
			}
		}
		if len(bank) == 0 {
			return authz.ErrInvalid
		}
		var lesson ms.CourseLesson
		if q.LessonID != nil {
			if err := tx.Where("id=? AND course_id=? AND is_del=0", *q.LessonID, in.CourseID).First(&lesson).Error; err != nil {
				return err
			}
		} else {
			checks, err := checksFor(tx, user.ID, course.ID)
			if err != nil {
				return err
			}
			if checks.Lessons == 0 || checks.Passed != checks.Lessons {
				return authz.ErrDenied
			}
		}
		now := time.Now().Unix()
		var a checkpointAttempt
		if err := tx.Where("checkpoint_id=? AND user_id=?", q.ID, user.ID).Limit(1).Find(&a).Error; err != nil {
			return err
		}
		if a.Revision != q.Revision {
			a = checkpointAttempt{CheckpointID: q.ID, UserID: user.ID, Revision: q.Revision, WindowStart: now}
		}
		if a.PassedOn > 0 {
			grade.Passed = true
			grade.Score = a.Score
			reveal()
			return nil
		}
		if q.LessonID != nil {
			if err := requireQuizFiles(tx, user.ID, *q.LessonID); err != nil {
				return err
			}
			if err := requirePlayback(tx, user.ID, *q.LessonID, in.Videos); err != nil {
				return err
			}
		} else if len(in.Videos) != 0 {
			return authz.ErrInvalid
		}
		const window = 600
		if a.WindowStart+window <= now {
			a.Attempts, a.WindowStart = 0, now
		}
		if a.Attempts >= 3 {
			grade.RetryAt = a.WindowStart + window
			return nil
		}
		a.Attempts++
		grade.Score = 100 * correct / len(bank)
		a.Score = grade.Score
		grade.Passed = grade.Score >= q.Threshold
		if grade.Passed {
			reveal()
		}
		if grade.Passed {
			a.PassedOn = now
		} else if a.Attempts >= 3 {
			grade.RetryAt = a.WindowStart + window
		}
		if err := tx.Clauses(clause.OnConflict{UpdateAll: true}).Create(&a).Error; err != nil {
			return err
		}
		if !grade.Passed {
			return nil
		}
		credit := func(reason string, source int64, title string, points int) error {
			r := communityReward{UserID: user.ID, Reason: reason, SourceID: source, CourseID: course.ID, Title: title, Amount: int64(points), CreatedOn: now}
			res := tx.Clauses(clause.OnConflict{DoNothing: true}).Create(&r)
			if res.Error != nil {
				return res.Error
			}
			if res.RowsAffected == 1 {
				grade.Awarded += points
			}
			return nil
		}
		if q.LessonID != nil {
			var count int64
			if err := tx.Model(&communityReward{}).Where("user_id=? AND course_id=? AND reason='lesson'", user.ID, course.ID).Count(&count).Error; err != nil {
				return err
			}
			if count >= community.LessonLimit {
				return nil
			}
			return credit("lesson", lesson.ID, lesson.Title, community.LessonReward)
		}
		if err := credit("quiz", course.ID, course.Title, q.Points); err != nil {
			return err
		}
		return credit("course", course.ID, course.Title, q.Bonus)
	})
	return grade, err
}
