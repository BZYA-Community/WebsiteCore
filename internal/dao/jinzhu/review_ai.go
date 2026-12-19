package jinzhu

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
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
	"github.com/BZYA-Community/WebsiteCore/internal/textcontent"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// AdoptAIReviewPolicy is idempotent. Other memberships and the underlying
// identities stay available to the existing permission service.
func (s *reviewSrv) AdoptAIReviewPolicy() error {
	return AdoptAIReviewPolicy(s.db)
}

func publicationNeedsAI(tx *gorm.DB, subject *reviewSubject) (bool, error) {
	if !conf.PublicationAIRequired() {
		return false, nil
	}
	if subject.ColumnSubmission != nil {
		return subject.Column.Kind == ms.ColumnArticle, nil
	}
	if subject.Post == nil {
		return false, nil
	}
	var count int64
	err := tx.Model(&dbr.Project{}).Where("post_id = ? AND is_del = 0", subject.Post.ID).Count(&count).Error
	return count != 0, err
}

// The model is not an authorization authority. An author can lose permissions
// while a submitted work waits in the queue or during a remote inference call.
func projectPublisherAllowed(tx *gorm.DB, authorID int64) (bool, error) {
	author, err := authorStub(authorID).Get(tx)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return author.HasPermission(authz.PostCreate) && author.HasPermission(authz.ContentUpload), nil
}

// Callers hold the same identity-policy lock as group, status and review writes.
// Preserve the author's document privately, clear the lease and require a new
// submission. Restoring a permission later must not publish an abandoned draft.
func cancelRevokedProjectTx(tx *gorm.DB, task *ms.ReviewTask) (bool, error) {
	if task.Kind != ms.ReviewPost || task.AIDiscussion || (!task.AIRequired && task.HandoffReason == "") || task.State != ms.ReviewPending {
		return false, nil
	}
	ok, err := projectPublisherAllowed(tx, task.AuthorID)
	if err != nil || ok {
		return false, err
	}
	now := time.Now().Unix()
	if err := tx.Model(&ms.Post{}).
		Where("id=? AND user_id=? AND audit_status=? AND is_del=0", task.TargetID, task.AuthorID, ms.PostAuditPending).
		Updates(map[string]any{"visibility": ms.PostVisitPrivate, "audit_status": ms.PostAuditRejected, "is_top": 0, "modified_on": now}).Error; err != nil {
		return false, err
	}
	return true, cancelReviewTask(tx, task, now)
}

func cancelRevokedPublicationsTx(tx *gorm.DB, userID int64) error {
	if err := cancelRevokedColumnSubmissionsForTx(tx, userID); err != nil {
		return err
	}
	if !tx.Migrator().HasTable(&ms.ReviewTask{}) {
		return nil
	}
	var tasks []*ms.ReviewTask
	query := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("kind=? AND state=? AND (ai_required OR handoff_reason<>'') AND NOT ai_discussion", ms.ReviewPost, ms.ReviewPending)
	if userID > 0 {
		query = query.Where("author_id=?", userID)
	}
	if err := query.Order("id").Find(&tasks).Error; err != nil {
		return err
	}
	for _, task := range tasks {
		if _, err := cancelRevokedProjectTx(tx, task); err != nil {
			return err
		}
	}
	return nil
}

// Transfer existing pending publications only. An article task references a
// submission, not the public column, and a project task references its post.
func adoptPublicationReviews(tx *gorm.DB) error {
	posts := tx.Model(&dbr.Project{}).Select("post_id").Where("post_id > 0 AND is_del = 0")
	articles := tx.Model(&ms.Column{}).Select("id").Where("kind = ? AND is_del = 0", ms.ColumnArticle)
	submissions := tx.Model(&ms.ColumnSubmission{}).Select("id").Where("column_id IN (?)", articles)
	var tasks []*ms.ReviewTask
	if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
		Where("state = ? AND NOT ai_required AND handoff_reason=''", ms.ReviewPending).
		Where("(kind = ? AND target_id IN (?)) OR (kind = ? AND target_id IN (?))", ms.ReviewPost, posts, ms.ReviewColumn, submissions).
		Order("id").Find(&tasks).Error; err != nil {
		return err
	}
	now := time.Now().Unix()
	for _, task := range tasks {
		if err := reviewEvent(tx, task, "ai_unassigned", 0, task.AssigneeID, 0, "Publication requires automatic moderation", now); err != nil {
			return err
		}
		task.AIRequired = true
		task.AIDiscussion = false
		task.AssigneeID, task.PreviousAssigneeID, task.AssignedOn, task.DeadlineOn, task.ModifiedOn = 0, 0, 0, 0, now
		task.AILeaseToken, task.AIRetryOn, task.AIAttempts = "", 0, 0
		if err := tx.Save(task).Error; err != nil {
			return err
		}
	}
	return nil
}

func AdoptAIReviewPolicy(db *gorm.DB) error {
	if !conf.PublicationAIRequired() {
		return nil
	}
	return db.Transaction(func(tx *gorm.DB) error {
		if err := reviewPolicyLock(tx); err != nil {
			return err
		}
		if err := adoptPublicationReviews(tx); err != nil {
			return err
		}
		if !conf.AIModerationEnabled() {
			return nil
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
	if !conf.AIWorkerEnabled() || lease < time.Second {
		return nil, authz.ErrDenied
	}
	var job *core.AIReviewJob
	err := columnTransaction(s.db.WithContext(ctx), func(tx *gorm.DB) error {
		if err := reviewPolicyLock(tx); err != nil {
			return err
		}
		now := time.Now()
		var task ms.ReviewTask
		queue := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("state = ? AND ai_retry_on <= ?", ms.ReviewPending, now.Unix())
		if !conf.AIModerationEnabled() {
			queue = queue.Where("ai_required")
		}
		claim := queue.Order("ai_retry_on, id").Limit(1).Find(&task)
		if claim.Error != nil || claim.RowsAffected == 0 {
			return claim.Error
		}
		if revoked, err := cancelRevokedProjectTx(tx, &task); err != nil || revoked {
			return err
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
	if !conf.AIWorkerEnabled() || job == nil || job.Lease == "" {
		return nil, authz.ErrDenied
	}
	var result *core.ReviewDecision
	var revoked bool
	err := columnTransaction(s.db.WithContext(ctx), func(tx *gorm.DB) error {
		if err := reviewPolicyLock(tx); err != nil {
			return err
		}
		var task ms.ReviewTask
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("id = ?", job.TaskID).Take(&task).Error; err != nil {
			return err
		}
		if (!conf.AIModerationEnabled() && !task.AIRequired) || task.State != ms.ReviewPending || task.Revision != job.Revision || task.AILeaseToken != job.Lease {
			return core.ErrReviewStale
		}
		cancelled, err := cancelRevokedProjectTx(tx, &task)
		if err != nil || cancelled {
			revoked = cancelled
			return err
		}
		now := time.Now()
		handoff := !conf.AIModerationEnabled() && (verdict.Action == "uncertain" || (verdict.Action == "" && task.AIAttempts >= 3))
		if !handoff && verdict.Action != "approve" && verdict.Action != "reject" {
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
		task.AIModel = verdict.Model
		if handoff {
			reason := "AI 无法确定，请核对内容后处理。"
			if verdict.Action == "" {
				reason = "审核服务连续三次不可用，已转人工。"
			} else if verdict.Reason != "" {
				reason = verdict.Reason
			}
			task.AIRequired, task.AILeaseToken, task.AIRetryOn = false, "", 0
			task.HandoffReason, task.ModifiedOn = reason, now.Unix()
			if err := tx.Save(&task).Error; err != nil {
				return err
			}
			if err := reviewEvent(tx, &task, "ai_handoff", 0, 0, 0, reason, now.Unix()); err != nil {
				return err
			}
			return assignReviewTask(tx, &task, conf.ReviewDeadline(), now.Unix(), pickReviewAssignee)
		}
		result, err = finishReviewDecisionTx(tx, &task, subject, verdict.Action, verdict.Reason, now.Unix(), 0, false)
		return err
	})
	if err == nil && revoked {
		return nil, core.ErrReviewStale
	}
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
	return loadReviewInput(tx, task, subject, moderation.MaxImages)
}

// Humans can inspect a longer illustrated article than the AI provider can
// receive. Both paths enforce identical attachment ownership and object keys.
func loadReviewInput(tx *gorm.DB, task *ms.ReviewTask, subject *reviewSubject, imageLimit int) (moderation.Input, error) {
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
			// Only the database relation is authoritative. A preview link or a
			// user-entered tag can be missing or refer to a different work.
			err = loadProjectReviewContent(tx, task, &input, &content)
		}
	case ms.ReviewComment:
		err = loadContents(&ms.CommentContent{}, "comment_id")
	case ms.ReviewReply:
		content = append(content, aiReviewContent{Type: ms.ContentTypeText, Content: subject.Reply.Content})
	case ms.ReviewCourseQuestion:
		err = loadContents(&ms.CourseCommentContent{}, "comment_id")
	case ms.ReviewCourseAnswer:
		content = append(content, aiReviewContent{Type: ms.ContentTypeText, Content: subject.Answer.Content})
	case ms.ReviewAbout:
		var a core.About
		if err := json.Unmarshal([]byte(subject.Snapshot), &a); err != nil {
			return input, err
		}
		input.Texts = append(input.Texts, a.Status, a.Bio, a.Readme, a.Learning, a.Collaboration, a.Language, a.GitHub, a.Website, a.Other)
		input.Texts = append(input.Texts, a.Interests...)
		input.Texts = append(input.Texts, a.Skills...)
		if a.Cover != "" {
			content = append(content, aiReviewContent{Type: ms.ContentTypeImage, Content: a.Cover})
		}
	case ms.ReviewNickname:
		input.Texts = append(input.Texts, subject.Snapshot)
	case ms.ReviewAvatar:
		content = append(content, aiReviewContent{Type: ms.ContentTypeImage, Content: subject.Snapshot})
	case ms.ReviewColumn:
		article := subject.ColumnSubmission
		input.Texts = append(input.Texts, article.Title, article.Summary)
		input.Texts = append(input.Texts, article.Tags...)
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
			// Keep the original text (including captions) as AI evidence. The
			// attachments themselves go through the same ownership, size, format
			// and count validation irrespective of where they occur in the text.
			markup := part.Content
			if part.Type == ms.ContentTypeMarkdown && task.Kind == ms.ReviewColumn && subject.ColumnSubmission != nil {
				files := subject.ColumnSubmission.Attachments
				markup = textcontent.WithoutIllustrations(markup, func(slot int) bool {
					return slot <= len(files) && files[slot-1] != nil && files[slot-1].Type == ms.ContentTypeImage
				})
			}
			if part.Type == ms.ContentTypeMarkdown && containsEmbeddedReviewMedia(markup) {
				input.UnsupportedMedia = true
			}
		case ms.ContentTypeImage:
			if !seen[part.Content] {
				seen[part.Content] = true
				imageKeys = append(imageKeys, part.Content)
			}
		default:
			input.UnsupportedMedia = true
		}
	}
	if len(imageKeys) > imageLimit {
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
	if query.Error == nil && query.RowsAffected == 0 && !task.AIDiscussion && (task.AIRequired || task.HandoffReason != "") {
		return gorm.ErrRecordNotFound
	}
	if query.Error != nil || query.RowsAffected == 0 {
		return query.Error
	}
	input.Kind = project.Kind
	if containsEmbeddedReviewMedia(project.Intro) {
		input.UnsupportedMedia = true
	}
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
