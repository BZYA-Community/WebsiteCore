package jinzhu

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"time"

	"github.com/BZYA-Community/WebsiteCore/internal/authz"
	"github.com/BZYA-Community/WebsiteCore/internal/core"
	"github.com/BZYA-Community/WebsiteCore/internal/core/ms"
	"github.com/BZYA-Community/WebsiteCore/internal/dao/jinzhu/dbr"
	"gorm.io/gorm"
)

// Fetch one cross-kind page. Apply visibility and the AI/manual boundary
// before counting and paging, so an AI backlog cannot bury a human task.
func (s *communitySrv) ManualReviews(ctx context.Context, actor *ms.User, query core.ManualReviewQuery) (*core.ManualReviewPage, error) {
	filter, page := query.Filter, query.Page
	detail := query.TaskID > 0
	if query.TaskID < 0 || query.Revision < 0 || (detail && (filter != "" || page > 1)) || (!detail && query.Revision != 0) || page < 0 || page > 10000 {
		return nil, authz.ErrInvalid
	}
	const limit = 20
	out := &core.ManualReviewPage{Items: []*core.ManualReviewItem{}}
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		u, err := freshReviewActor(tx, actor)
		if err != nil {
			return err
		}
		q := reviewTaskScope(tx.Model(&ms.ReviewTask{}), u)
		// A deep link is checked against the same actor and assignment as the inbox.
		// Only audit observers may inspect automated or closed tasks from the log.
		order := "assigned_on, id"
		if filter == "history" {
			if !u.HasPermission(authz.AuditViewAll) {
				return authz.ErrDenied
			}
			order = "modified_on DESC, id DESC"
		} else if !detail || !u.HasPermission(authz.AuditViewAll) {
			q = q.Where("state=? AND NOT ai_required", ms.ReviewPending)
		}
		if detail {
			q = q.Where("id=?", query.TaskID)
			if query.Revision > 0 {
				q = q.Where("revision=?", query.Revision)
			}
		}
		switch filter {
		case "", "history":
		case "handoff":
			q = q.Where("handoff_reason<>''")
		case "profile":
			q = q.Where("kind IN ?", []string{ms.ReviewNickname, ms.ReviewAvatar, ms.ReviewAbout})
		case "discussion":
			q = q.Where("kind IN ?", []string{ms.ReviewComment, ms.ReviewReply, ms.ReviewColumnComment, ms.ReviewCourseQuestion, ms.ReviewCourseAnswer})
		case "publication":
			q = q.Where("kind IN ?", []string{ms.ReviewPost, ms.ReviewColumn})
		default:
			return authz.ErrInvalid
		}
		if err := q.Count(&out.Total).Error; err != nil {
			return err
		}
		var tasks []*ms.ReviewTask
		if err := q.Order(order).Offset(max(0, page-1) * limit).Limit(limit).Find(&tasks).Error; err != nil {
			return err
		}
		if len(tasks) == 0 {
			return nil
		}
		ids := make([]int64, 0, len(tasks))
		for _, t := range tasks {
			ids = append(ids, t.AuthorID)
		}
		people, err := getUsersByIDs(tx, ids)
		if err != nil {
			return err
		}
		authors := map[int64]*ms.UserFormated{}
		for _, p := range people {
			authors[p.ID] = p.Format()
		}
		for _, task := range tasks {
			row, err := manualReviewRow(tx, u, task, detail)
			if errors.Is(err, gorm.ErrRecordNotFound) {
				continue
			}
			if err != nil {
				return err
			}
			if u.HasPermission(authz.AuditViewAll) {
				row.Model = task.AIModel
				row.Attempts = task.AIAttempts
			}
			row.Author = authors[task.AuthorID]
			if row.Author == nil {
				row.Author = ms.GhostUserFormated
			}
			out.Items = append(out.Items, row)
		}
		return nil
	}, &sql.TxOptions{ReadOnly: true, Isolation: sql.LevelRepeatableRead})
	return out, err
}

func manualReviewRow(tx *gorm.DB, viewer *ms.User, t *ms.ReviewTask, detail bool) (*core.ManualReviewItem, error) {
	row := &core.ManualReviewItem{Task: t, Category: t.Kind, Images: []string{}}
	archived := t.State != ms.ReviewPending
	if archived {
		row.Unavailable = true
		if t.State != ms.ReviewCompleted {
			return row, nil
		}
		var e ms.ReviewTaskEvent
		if err := tx.Select("event", "reason").Where("task_id=? AND revision=? AND event IN ?", t.ID, t.Revision, []string{"approve", "reject"}).Order("id DESC").Limit(1).Find(&e).Error; err != nil {
			return nil, err
		}
		row.Outcome, row.Feedback = e.Event, e.Reason
		// A later profile edit is never evidence of an earlier review.
		if t.Kind == ms.ReviewNickname || t.Kind == ms.ReviewAvatar || t.Kind == ms.ReviewAbout {
			return row, nil
		}
	}
	// Reuse submission assembly, without invoking the AI provider, acquiring
	// write locks, or exposing pending account fields unrelated to the task.
	subject, err := readReviewSubject(tx, t.Kind, t.TargetID, false)
	if archived && errors.Is(err, gorm.ErrRecordNotFound) {
		return row, nil
	}
	if err != nil {
		return nil, err
	}
	if subject.AuthorID != t.AuthorID || subject.Snapshot != t.Snapshot || (!archived && !subject.Pending) {
		if archived {
			return row, nil
		}
		return nil, gorm.ErrRecordNotFound
	}
	const maxReviewImages = 64
	input, err := loadReviewInput(tx, t, subject, maxReviewImages)
	if err != nil {
		return nil, err
	}
	row.Unavailable = false
	row.Category, row.OtherMedia = input.Kind, input.UnsupportedMedia
	row.CanDecide = !archived && !t.AIRequired && viewer.ID != t.AuthorID && viewer.HasPermission(authz.ContentReview) && (viewer.IsOperator || (viewer.ID == t.AssigneeID && t.DeadlineOn > time.Now().Unix()))
	if detail {
		row.ReferenceID = subject.ParentID
		if t.Kind == ms.ReviewComment || t.Kind == ms.ReviewReply {
			var work struct {
				ID   int64
				Kind string
			}
			if err := tx.Model(&dbr.Project{}).Select("id", "kind").Where("post_id=? AND is_del=0", subject.ParentID).Limit(1).Find(&work).Error; err != nil {
				return nil, err
			}
			if work.ID > 0 {
				row.ReferenceKind = work.Kind
				row.ReferenceID = work.ID
			}
		}
	}
	if subject.ColumnSubmission != nil {
		article := subject.ColumnSubmission
		row.Title = article.Title
		row.Body = article.Body
		row.Tags = article.Tags
		if detail {
			// A cover, a withheld attachment or a video must not renumber the
			// remaining references. Expose indices into verified images only.
			verified := make(map[string]int, len(input.Images))
			for i, image := range input.Images {
				verified[image] = i + 1
			}
			row.ImageSlots = make(map[int64]int)
			for _, part := range article.Attachments {
				if part != nil && part.Type == ms.ContentTypeImage && part.Sort > 0 && verified[part.Content] > 0 {
					row.ImageSlots[part.Sort] = verified[part.Content]
				}
			}
			input.Texts = []string{article.Summary}
			for _, part := range article.Attachments {
				if part != nil && (part.Type == ms.ContentTypeText || part.Type == ms.ContentTypeTitle || part.Type == ms.ContentTypeLink || part.Type == ms.ContentTypeMarkdown) {
					input.Texts = append(input.Texts, part.Content)
				}
			}
		}
	}
	if subject.Post != nil && (input.Kind == "paper" || input.Kind == "project") {
		var project dbr.Project
		if err := tx.Select("id", "title", "intro").Where("post_id=? AND is_del=0", t.TargetID).First(&project).Error; err != nil {
			return nil, err
		}
		row.Title = project.Title
		if detail {
			row.ReferenceID = project.ID
			row.Body = project.Intro
		}
	}
	var parts []string
	seen := map[string]bool{"": true, row.Title: true, strings.TrimSpace(row.Body): true}
	for _, part := range input.Texts {
		part = strings.TrimSpace(part)
		if !seen[part] {
			parts = append(parts, part)
			seen[part] = true
		}
	}
	row.Text = strings.Join(parts, "\n")
	for _, image := range input.Images {
		row.Images = append(row.Images, dbr.ObjectURL(image))
	}
	if t.Kind == ms.ReviewAvatar && len(row.Images) == 0 {
		row.Images = []string{dbr.ObjectURL(t.Snapshot)}
	}
	return row, nil
}
