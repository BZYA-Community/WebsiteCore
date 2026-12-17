package jinzhu

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"reflect"
	"strings"
	"time"

	"github.com/BZYA-Community/WebsiteCore/internal/authz"
	"github.com/BZYA-Community/WebsiteCore/internal/conf"
	"github.com/BZYA-Community/WebsiteCore/internal/core"
	"github.com/BZYA-Community/WebsiteCore/internal/core/ms"
	"github.com/BZYA-Community/WebsiteCore/internal/dao/jinzhu/dbr"
	"github.com/BZYA-Community/WebsiteCore/internal/moderation"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// AdoptAIReviewPolicy is idempotent. Other memberships and the underlying
// identities stay available to the existing permission service.
func (s *reviewSrv) AdoptAIReviewPolicy() error {
	return AdoptAIReviewPolicy(s.db)
}

func AdoptAIReviewPolicy(db *gorm.DB) error {
	if !conf.AIModerationEnabled() {
		return nil
	}
	return db.Transaction(func(tx *gorm.DB) error {
		if err := reviewPolicyLock(tx); err != nil {
			return err
		}
		otherGrants := tx.Model(&dbr.IdentityGroupPermission{}).Select("group_id").Where("permission <> ?", authz.ContentReview)
		pureReviewGrants := tx.Model(&dbr.IdentityGroupPermission{}).Select("group_id").
			Where("permission = ? AND group_id NOT IN (?)", authz.ContentReview, otherGrants)
		groups := tx.Model(&dbr.IdentityGroup{}).Select("id").Where("key = ? OR (NOT builtin AND id IN (?))", "reviewer", pureReviewGrants)
		var memberships []dbr.UserIdentityGroup
		if err := tx.Where("group_id IN (?)", groups).Find(&memberships).Error; err != nil {
			return err
		}
		for _, membership := range memberships {
			if err := identityLog(tx, 0, "ai_review_remove", membership.GroupID, membership.UserID, membership, nil); err != nil {
				return err
			}
		}
		if err := tx.Where("group_id IN (?)", groups).Delete(&dbr.UserIdentityGroup{}).Error; err != nil {
			return err
		}
		var tasks []*ms.ReviewTask
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("state = ? AND assignee_id > 0", ms.ReviewPending).Find(&tasks).Error; err != nil {
			return err
		}
		now := time.Now().Unix()
		for _, task := range tasks {
			if err := reviewEvent(tx, task, "ai_unassigned", 0, task.AssigneeID, 0, "Automatic moderation enabled", now); err != nil {
				return err
			}
			task.AssigneeID, task.PreviousAssigneeID, task.AssignedOn, task.DeadlineOn, task.ModifiedOn = 0, 0, 0, 0, now
			task.AILeaseToken, task.AIRetryOn, task.AIAttempts = "", 0, 0
			if err := tx.Save(task).Error; err != nil {
				return err
			}
		}
		return nil
	})
}

func (s *reviewSrv) ClaimAIReview(ctx context.Context, lease time.Duration) (*core.AIReviewJob, error) {
	if !conf.AIModerationEnabled() || lease < time.Second {
		return nil, authz.ErrDenied
	}
	var job *core.AIReviewJob
	err := columnTransaction(s.db.WithContext(ctx), func(tx *gorm.DB) error {
		if err := reviewPolicyLock(tx); err != nil {
			return err
		}
		now := time.Now()
		var task ms.ReviewTask
		claim := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("state = ? AND ai_retry_on <= ?", ms.ReviewPending, now.Unix()).
			Order("ai_retry_on, id").Limit(1).Find(&task)
		if claim.Error != nil || claim.RowsAffected == 0 {
			return claim.Error
		}
		subject, err := loadReviewSubject(tx, task.Kind, task.TargetID)
		if errors.Is(err, gorm.ErrRecordNotFound) || (err == nil && !subject.Pending) {
			if task.Kind == ms.ReviewColumn {
				if err := tx.Model(&ms.ColumnSubmission{}).Where("id = ? AND audit_status = ?", task.TargetID, ms.PostAuditPending).
					Update("audit_status", ms.ColumnWithdrawn).Error; err != nil {
					return err
				}
			}
			return cancelReviewTask(tx, &task, now.Unix())
		}
		if err != nil {
			return err
		}
		if task.Snapshot != subject.Snapshot {
			return enqueueReviewWithPickerTx(tx, task.Kind, task.TargetID, conf.ReviewDeadline(), pickReviewAssignee)
		}
		input, err := loadAIReviewInput(tx, &task, subject)
		if err != nil {
			return err
		}
		var token [16]byte
		if _, err := rand.Read(token[:]); err != nil {
			return err
		}
		task.AILeaseToken, task.AIRetryOn = hex.EncodeToString(token[:]), now.Add(lease).Unix()
		task.AIAttempts = min(task.AIAttempts+1, 1000)
		if err := tx.Save(&task).Error; err != nil {
			return err
		}
		job = &core.AIReviewJob{TaskID: task.ID, Revision: task.Revision, Lease: task.AILeaseToken, Attempts: task.AIAttempts, Input: input}
		return nil
	})
	return job, err
}

func (s *reviewSrv) FinishAIReview(ctx context.Context, job *core.AIReviewJob, verdict moderation.Verdict) (*core.ReviewDecision, error) {
	if !conf.AIModerationEnabled() || job == nil || job.Lease == "" {
		return nil, authz.ErrDenied
	}
	var result *core.ReviewDecision
	err := columnTransaction(s.db.WithContext(ctx), func(tx *gorm.DB) error {
		if err := reviewPolicyLock(tx); err != nil {
			return err
		}
		var task ms.ReviewTask
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("id = ?", job.TaskID).Take(&task).Error; err != nil {
			return err
		}
		if task.State != ms.ReviewPending || task.Revision != job.Revision || task.AILeaseToken != job.Lease {
			return core.ErrReviewStale
		}
		now := time.Now()
		if verdict.Action != "approve" && verdict.Action != "reject" {
			delay := (15 * time.Second) * (1 << min(max(task.AIAttempts-1, 0), 6))
			task.AILeaseToken, task.AIRetryOn = "", now.Add(delay).Unix()
			return tx.Save(&task).Error
		}
		subject, err := loadReviewSubject(tx, task.Kind, task.TargetID)
		if errors.Is(err, gorm.ErrRecordNotFound) || (err == nil && (!subject.Pending || task.Snapshot != subject.Snapshot)) {
			return core.ErrReviewStale
		}
		if err != nil {
			return err
		}
		current, err := loadAIReviewInput(tx, &task, subject)
		if err != nil {
			return err
		}
		if !reflect.DeepEqual(job.Input, current) {
			return core.ErrReviewStale
		}
		result, err = finishReviewDecisionTx(tx, &task, subject, verdict.Action, verdict.Reason, now.Unix(), 0, false)
		return err
	})
	if err == nil && result != nil && result.Task.Kind == ms.ReviewColumn {
		syncColumnIndex(s.index, result.ParentID)
	}
	return result, err
}

type aiReviewContent struct {
	Type    ms.PostContentT
	Content string
}

func loadAIReviewInput(tx *gorm.DB, task *ms.ReviewTask, subject *reviewSubject) (moderation.Input, error) {
	input := moderation.Input{Kind: task.Kind}
	var content []aiReviewContent
	loadContents := func(model any, key string) error {
		return tx.Model(model).Where(key+" = ? AND is_del = 0", task.TargetID).Order("sort, id").Find(&content).Error
	}
	addColumnItems := func(items []*ms.ColumnContent) {
		for _, item := range items {
			if item != nil {
				content = append(content, aiReviewContent{Type: item.Type, Content: item.Content})
			}
		}
	}
	var err error
	switch task.Kind {
	case ms.ReviewPost:
		err = loadContents(&ms.PostContent{}, "post_id")
		input.Texts = append(input.Texts, reviewTags(subject.Post.Tags)...)
		if err == nil {
			for _, part := range content {
				if part.Type == ms.ContentTypeLink && strings.HasPrefix(part.Content, "project:") {
					err = loadProjectReviewContent(tx, task, &input, &content)
					break
				}
			}
		}
	case ms.ReviewComment:
		err = loadContents(&ms.CommentContent{}, "comment_id")
	case ms.ReviewReply:
		content = append(content, aiReviewContent{Type: ms.ContentTypeText, Content: subject.Reply.Content})
	case ms.ReviewCourseQuestion:
		err = loadContents(&ms.CourseCommentContent{}, "comment_id")
	case ms.ReviewCourseAnswer:
		content = append(content, aiReviewContent{Type: ms.ContentTypeText, Content: subject.Answer.Content})
	case ms.ReviewNickname:
		input.Texts = append(input.Texts, subject.Snapshot)
	case ms.ReviewAvatar:
		content = append(content, aiReviewContent{Type: ms.ContentTypeImage, Content: subject.Snapshot})
	case ms.ReviewColumn:
		article := subject.ColumnSubmission
		input.Texts = append(input.Texts, article.Title, article.Summary)
		content = append(content, aiReviewContent{Type: ms.ContentTypeMarkdown, Content: article.Body})
		if article.Cover != "" {
			content = append(content, aiReviewContent{Type: ms.ContentTypeImage, Content: article.Cover})
		}
		addColumnItems(article.Attachments)
	case ms.ReviewColumnComment:
		content = append(content, aiReviewContent{Type: ms.ContentTypeText, Content: subject.ColumnComment.Content})
		addColumnItems(subject.ColumnComment.Contents)
	}
	if err != nil {
		return input, err
	}
	var imageKeys []string
	seen := make(map[string]bool)
	for _, part := range content {
		switch part.Type {
		case ms.ContentTypeText, ms.ContentTypeTitle, ms.ContentTypeLink, ms.ContentTypeMarkdown:
			input.Texts = append(input.Texts, part.Content)
			if part.Type == ms.ContentTypeMarkdown && containsEmbeddedReviewMedia(part.Content) {
				input.UnsupportedMedia = true
			}
		case ms.ContentTypePanel:
			panel, err := ms.ParsePanel(part.Content)
			if err != nil {
				return input, err
			}
			input.Texts = append(input.Texts, panel.Words()...)
		case ms.ContentTypeImage:
			if !seen[part.Content] {
				seen[part.Content] = true
				imageKeys = append(imageKeys, part.Content)
			}
		default:
			input.UnsupportedMedia = true
		}
	}
	if len(imageKeys) > moderation.MaxImages {
		input.UnsupportedMedia = true
		return input, nil
	}
	if len(imageKeys) > 0 {
		var allowed []string
		if err := tx.Model(&ms.Attachment{}).Where("is_del = 0 AND type = ? AND content IN ? AND (user_id = ? OR purpose = ?)",
			ms.AttachmentTypeImage, imageKeys, task.AuthorID, dbr.AttachmentPurposeImageHost).Pluck("content", &allowed).Error; err != nil {
			return input, err
		}
		approvedKeys := make(map[string]bool, len(allowed))
		for _, key := range allowed {
			approvedKeys[key] = true
		}
		for _, key := range imageKeys {
			if !approvedKeys[key] || !(strings.HasPrefix(key, "public/image/") || strings.HasPrefix(key, "public/avatar/")) {
				input.UnsupportedMedia = true
				continue
			}
			input.Images = append(input.Images, key)
		}
	}
	return input, nil
}

func containsEmbeddedReviewMedia(markdown string) bool {
	text := strings.ToLower(markdown)
	for _, markup := range []string{"![", "<img", "<picture", "<video", "<audio", "<iframe", "<object", "<embed", "<svg"} {
		if strings.Contains(text, markup) {
			return true
		}
	}
	return false
}

func loadProjectReviewContent(tx *gorm.DB, task *ms.ReviewTask, input *moderation.Input, content *[]aiReviewContent) error {
	var project dbr.Project
	query := tx.Where("post_id = ? AND is_del = 0", task.TargetID).Limit(1).Find(&project)
	if query.Error != nil || query.RowsAffected == 0 {
		return query.Error
	}
	input.Kind = "project"
	input.Texts = append(input.Texts, project.Title, project.Intro, project.URL)
	var tags, images []string
	if err := tx.Model(&dbr.ProjectTag{}).Where("project_id = ? AND is_del = 0", project.ID).Order("id").Pluck("name", &tags).Error; err != nil {
		return err
	}
	if err := tx.Model(&dbr.ProjectImage{}).Where("project_id = ? AND is_del = 0", project.ID).Order("sort, id").Pluck("url", &images).Error; err != nil {
		return err
	}
	input.Texts = append(input.Texts, tags...)
	for _, image := range images {
		*content = append(*content, aiReviewContent{Type: ms.ContentTypeImage, Content: image})
	}
	return nil
}
