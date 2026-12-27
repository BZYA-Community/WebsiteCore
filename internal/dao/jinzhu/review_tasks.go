package jinzhu

import (
	"errors"
	"math/rand/v2"
	"time"

	"github.com/BZYA-Community/WebsiteCore/internal/application/columnindex"
	"github.com/BZYA-Community/WebsiteCore/internal/authz"
	"github.com/BZYA-Community/WebsiteCore/internal/conf"
	"github.com/BZYA-Community/WebsiteCore/internal/core"
	"github.com/BZYA-Community/WebsiteCore/internal/core/ms"
	"github.com/BZYA-Community/WebsiteCore/internal/dao/jinzhu/dbr"
	"github.com/BZYA-Community/WebsiteCore/internal/moderation"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type reviewSrv struct {
	db    *gorm.DB
	index *columnindex.Index
}

func newReviewService(db *gorm.DB, index *columnindex.Index) core.ReviewService {
	return &reviewSrv{db: db, index: index}
}

func validReviewKind(kind string) bool {
	switch kind {
	case ms.ReviewPost, ms.ReviewComment, ms.ReviewReply, ms.ReviewCourseQuestion,
		ms.ReviewCourseAnswer, ms.ReviewNickname, ms.ReviewAvatar, ms.ReviewAbout, ms.ReviewColumn, ms.ReviewColumnComment:
		return true
	}
	return false
}

func reviewPolicyLock(tx *gorm.DB) error {
	var group dbr.IdentityGroup
	return tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("key = ?", "guest").First(&group).Error
}

func reviewEvent(tx *gorm.DB, task *ms.ReviewTask, event string, actorID, fromID, toID int64, reason string, now int64) error {
	return tx.Create(&ms.ReviewTaskEvent{
		TaskID: task.ID, Revision: task.Revision, Event: event,
		ActorID: actorID, FromAssigneeID: fromID, ToAssigneeID: toID, Reason: reason, CreatedOn: now,
	}).Error
}

type reviewAssigneePicker func(*gorm.DB, *ms.ReviewTask) (int64, error)

// enqueueReviewTx must be called after the whole content has been written in
// the same transaction. The caller locks reviewPolicyLock before content rows.
// A failed assignment/log write then rolls back the complete submission.
func enqueueReviewTx(tx *gorm.DB, kind string, targetID int64, deadline time.Duration) error {
	return enqueueReviewPolicyTx(tx, kind, targetID, deadline, pickReviewAssignee, true)
}

func enqueueReviewWithPickerTx(tx *gorm.DB, kind string, targetID int64, deadline time.Duration, pick reviewAssigneePicker) error {
	return enqueueReviewPolicyTx(tx, kind, targetID, deadline, pick, false)
}

func enqueueReviewPolicyTx(tx *gorm.DB, kind string, targetID int64, deadline time.Duration, pick reviewAssigneePicker, screen bool) error {
	if !validReviewKind(kind) || targetID <= 0 || deadline <= 0 {
		return authz.ErrInvalid
	}
	subject, err := loadReviewSubject(tx, kind, targetID)
	if err != nil {
		return err
	}
	var task ms.ReviewTask
	err = tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("kind = ? AND target_id = ?", kind, targetID).First(&task).Error
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return err
	}
	now := time.Now().Unix()
	if !subject.Pending {
		if task.ID > 0 && task.State == ms.ReviewPending {
			return cancelReviewTask(tx, &task, now)
		}
		return nil
	}
	required, err := publicationNeedsAI(tx, subject)
	if err != nil {
		return err
	}
	// Preserve a routed revision during reconciliation. Only a replacement
	// must go through automated review again.
	if task.ID > 0 && task.State == ms.ReviewPending && task.Snapshot == subject.Snapshot && task.HandoffReason != "" {
		return nil
	}
	discussion := false
	switch kind {
	case ms.ReviewPost, ms.ReviewComment, ms.ReviewReply, ms.ReviewColumnComment, ms.ReviewCourseQuestion, ms.ReviewCourseAnswer:
		discussion = !required && (conf.DiscussionAIRequired() || task.AIDiscussion)
	}
	required = required || discussion
	// A configuration change must never turn an outstanding AI review into a
	// manual approval. The flag survives retries and content replacement.
	required = required || task.AIRequired
	if screen && (required || conf.AIModerationEnabled()) {
		input, err := loadAIReviewInput(tx, &ms.ReviewTask{Kind: kind, TargetID: targetID, AuthorID: subject.AuthorID, AIRequired: required, AIDiscussion: discussion}, subject)
		if err != nil {
			return err
		}
		if input.HasForbiddenText() {
			return moderation.ErrForbiddenWord
		}
	}
	if task.ID > 0 && task.State == ms.ReviewPending && task.Snapshot == subject.Snapshot && task.AIRequired == required {
		return nil
	}
	if task.ID == 0 {
		task = ms.ReviewTask{
			Kind: kind, TargetID: targetID, AuthorID: subject.AuthorID, Revision: 1, AIRequired: required, AIDiscussion: discussion,
			State: ms.ReviewPending, Snapshot: subject.Snapshot, CreatedOn: now, ModifiedOn: now,
		}
		if err := tx.Create(&task).Error; err != nil {
			return err
		}
	} else {
		if err := reviewEvent(tx, &task, "superseded", subject.AuthorID, task.AssigneeID, 0, "", now); err != nil {
			return err
		}
		task.Revision++
		task.AIRequired = required
		task.AIDiscussion, task.HandoffReason, task.AIModel = discussion, "", ""
		task.State, task.Snapshot = ms.ReviewPending, subject.Snapshot
		task.AssigneeID, task.PreviousAssigneeID, task.AssignedOn, task.DeadlineOn, task.CompletedOn = 0, 0, 0, 0, 0
		task.AILeaseToken, task.AIRetryOn, task.AIAttempts = "", 0, 0
		task.ModifiedOn = now
		if err := tx.Save(&task).Error; err != nil {
			return err
		}
	}
	if err := reviewEvent(tx, &task, "submitted", subject.AuthorID, 0, 0, "", now); err != nil {
		return err
	}
	return assignReviewTask(tx, &task, deadline, now, pick)
}

func pickReviewAssignee(tx *gorm.DB, task *ms.ReviewTask) (int64, error) {
	if conf.AIModerationEnabled() {
		return 0, nil
	}
	var ids []int64
	if err := dbr.EligibleReviewers(tx).Where("id <> ? AND id <> ?", task.AuthorID, task.PreviousAssigneeID).
		Order("random()").Limit(1).Pluck("id", &ids).Error; err != nil {
		return 0, err
	}
	if len(ids) == 0 {
		return 0, nil
	}
	return ids[0], nil
}

func assignReviewTask(tx *gorm.DB, task *ms.ReviewTask, deadline time.Duration, now int64, pick reviewAssigneePicker) error {
	if task.AIRequired {
		return nil
	}
	assignee, err := pick(tx, task)
	if err != nil || assignee == 0 {
		return err
	}
	task.AssigneeID = assignee
	task.AssignedOn, task.DeadlineOn, task.ModifiedOn = now, now+int64(deadline/time.Second), now
	if err := tx.Save(task).Error; err != nil {
		return err
	}
	return reviewEvent(tx, task, "assigned", 0, task.PreviousAssigneeID, task.AssigneeID, "", now)
}

func cancelReviewTask(tx *gorm.DB, task *ms.ReviewTask, now int64) error {
	task.State, task.CompletedOn, task.ModifiedOn = ms.ReviewCancelled, now, now
	task.AILeaseToken, task.AIRetryOn = "", 0
	if err := tx.Save(task).Error; err != nil {
		return err
	}
	return reviewEvent(tx, task, "cancelled", 0, task.AssigneeID, 0, "Content is no longer pending", now)
}

func cancelTargetReviewsTx(tx *gorm.DB, kind string, ids []int64) error {
	if len(ids) == 0 {
		return nil
	}
	var tasks []*ms.ReviewTask
	if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("kind = ? AND target_id IN ? AND state = ?", kind, ids, ms.ReviewPending).Find(&tasks).Error; err != nil {
		return err
	}
	for _, task := range tasks {
		if err := cancelReviewTask(tx, task, time.Now().Unix()); err != nil {
			return err
		}
	}
	return nil
}

// ReconcileReviewTasks is safe with multiple server instances. The existing
// policy row lock serializes assignment with membership/status changes.
// ponytail: a single bounded-frequency sweep; shard only if measured queue size requires it.
func (s *reviewSrv) ReconcileReviewTasks(deadline time.Duration) error {
	if deadline < time.Second {
		return authz.ErrInvalid
	}
	return s.db.Transaction(func(tx *gorm.DB) error {
		if err := reviewPolicyLock(tx); err != nil {
			return err
		}
		var tasks []*ms.ReviewTask
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("state = ? AND NOT ai_required", ms.ReviewPending).Order("id").Find(&tasks).Error; err != nil {
			return err
		}
		if len(tasks) == 0 {
			return nil
		}
		var reviewerIDs []int64
		if err := dbr.EligibleReviewers(tx).Pluck("id", &reviewerIDs).Error; err != nil {
			return err
		}
		eligible := make(map[int64]bool, len(reviewerIDs))
		for _, id := range reviewerIDs {
			eligible[id] = true
		}
		pickFromPool := func(_ *gorm.DB, task *ms.ReviewTask) (int64, error) {
			var assignee int64
			var count int
			for _, id := range reviewerIDs {
				if id == task.AuthorID || id == task.PreviousAssigneeID {
					continue
				}
				// Reservoir sampling gives each eligible reviewer the same chance.
				count++
				if rand.IntN(count) == 0 {
					assignee = id
				}
			}
			return assignee, nil
		}
		now := time.Now().Unix()
		for _, task := range tasks {
			subject, err := loadReviewSubject(tx, task.Kind, task.TargetID)
			if errors.Is(err, gorm.ErrRecordNotFound) || (err == nil && !subject.Pending) {
				if task.Kind == ms.ReviewColumn {
					if err := tx.Model(&ms.ColumnSubmission{}).Where("id=?", task.TargetID).Update("audit_status", ms.ColumnWithdrawn).Error; err != nil {
						return err
					}
				}
				if err := cancelReviewTask(tx, task, now); err != nil {
					return err
				}
				continue
			}
			if err != nil {
				return err
			}
			if subject.Snapshot != task.Snapshot {
				// A replacement must get a new revision through the submission transaction.
				if err := enqueueReviewWithPickerTx(tx, task.Kind, task.TargetID, deadline, pickFromPool); err != nil {
					return err
				}
				continue
			}
			if task.AssigneeID != 0 {
				event := ""
				switch {
				case !eligible[task.AssigneeID] || task.AssigneeID == task.AuthorID:
					event = "ineligible"
				case task.DeadlineOn <= now:
					event = "timeout"
				}
				if event == "" {
					continue
				}
				if err := reviewEvent(tx, task, event, 0, task.AssigneeID, 0, "", now); err != nil {
					return err
				}
				task.PreviousAssigneeID = task.AssigneeID
				task.AssigneeID, task.AssignedOn, task.DeadlineOn, task.ModifiedOn = 0, 0, 0, now
				if err := tx.Save(task).Error; err != nil {
					return err
				}
			}
			if err := assignReviewTask(tx, task, deadline, now, pickFromPool); err != nil {
				return err
			}
		}
		return nil
	})
}

func freshReviewActor(db *gorm.DB, actor *ms.User) (*ms.User, error) {
	if actor == nil || actor.Model == nil || actor.ID <= 0 {
		return nil, authz.ErrDenied
	}
	user, err := (&ms.User{Model: &ms.Model{ID: actor.ID}}).Get(db)
	if err != nil {
		return nil, err
	}
	if !user.HasPermission(authz.ContentReview) && !user.HasPermission(authz.AuditViewAll) {
		return nil, authz.ErrDenied
	}
	return user, nil
}

func reviewTaskScope(db *gorm.DB, actor *ms.User) *gorm.DB {
	if actor.HasPermission(authz.AuditViewAll) {
		return db
	}
	return db.Where("assignee_id = ?", actor.ID)
}

func (s *reviewSrv) ListReviewTasks(actor *ms.User, kind, state string, offset, limit int) ([]*ms.ReviewTask, int64, error) {
	actor, err := freshReviewActor(s.db, actor)
	if err != nil {
		return nil, 0, err
	}
	if (kind != "" && !validReviewKind(kind)) || (state != "" && state != ms.ReviewPending && state != ms.ReviewCompleted && state != ms.ReviewCancelled) {
		return nil, 0, authz.ErrInvalid
	}
	db := reviewTaskScope(s.db.Model(&ms.ReviewTask{}), actor)
	if kind != "" {
		db = db.Where("kind = ?", kind)
	}
	if state != "" {
		db = db.Where("state = ?", state)
	}
	var total int64
	if err := db.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	if offset < 0 || limit < 1 || limit > 100 {
		return nil, 0, authz.ErrInvalid
	}
	tasks := []*ms.ReviewTask{}
	err = db.Order("id DESC").Offset(offset).Limit(limit).Find(&tasks).Error
	return tasks, total, err
}

func (s *reviewSrv) AssignedPostIDs(viewer *ms.User, ids []int64) (map[int64]bool, error) {
	actor, err := freshReviewActor(s.db, viewer)
	if err != nil {
		return nil, err
	}
	var assigned []int64
	err = s.db.Model(&ms.ReviewTask{}).
		Where("kind = ? AND assignee_id = ? AND target_id IN ?", ms.ReviewPost, actor.ID, ids).
		Pluck("target_id", &assigned).Error
	if err != nil {
		return nil, err
	}
	result := make(map[int64]bool, len(assigned))
	for _, id := range assigned {
		result[id] = true
	}
	return result, nil
}

func (s *reviewSrv) ReviewTaskForTarget(actor *ms.User, kind string, targetID int64) (*ms.ReviewTask, error) {
	actor, err := freshReviewActor(s.db, actor)
	if err != nil {
		return nil, err
	}
	var task ms.ReviewTask
	err = reviewTaskScope(s.db, actor).Where("kind = ? AND target_id = ?", kind, targetID).First(&task).Error
	return &task, err
}

func (s *reviewSrv) ReviewTasksForTargets(actor *ms.User, targets []core.ReviewTarget) (map[core.ReviewTarget]*ms.ReviewTask, error) {
	if len(targets) == 0 {
		return nil, nil
	}
	actor, err := freshReviewActor(s.db, actor)
	if err != nil {
		return nil, err
	}
	pairs := make([][]any, 0, len(targets))
	for _, target := range targets {
		pairs = append(pairs, []any{target.Kind, target.ID})
	}
	var tasks []*ms.ReviewTask
	if err := reviewTaskScope(s.db, actor).Where("(kind, target_id) IN ?", pairs).Find(&tasks).Error; err != nil {
		return nil, err
	}
	byTarget := make(map[core.ReviewTarget]*ms.ReviewTask, len(tasks))
	for _, task := range tasks {
		byTarget[core.ReviewTarget{Kind: task.Kind, ID: task.TargetID}] = task
	}
	for _, target := range targets {
		if byTarget[target] == nil {
			return nil, gorm.ErrRecordNotFound
		}
	}
	return byTarget, nil
}

func (s *reviewSrv) ListReviewTaskEvents(actor *ms.User, taskID int64) ([]*ms.ReviewTaskEvent, error) {
	actor, err := freshReviewActor(s.db, actor)
	if err != nil {
		return nil, err
	}
	var task ms.ReviewTask
	if err := reviewTaskScope(s.db, actor).Where("id = ?", taskID).First(&task).Error; err != nil {
		return nil, err
	}
	events := []*ms.ReviewTaskEvent{}
	err = s.db.Where("task_id = ?", taskID).Order("id ASC").Find(&events).Error
	return events, err
}

func (s *reviewSrv) ReviewerTimeoutStatistics(actor *ms.User) ([]*ms.ReviewerStatistics, error) {
	actor, err := freshReviewActor(s.db, actor)
	if err != nil {
		return nil, err
	}
	db := s.db.Model(&ms.ReviewTaskEvent{}).Where("event = ?", "timeout")
	if !actor.HasPermission(authz.AuditViewAll) {
		db = db.Where("from_assignee_id = ?", actor.ID)
	}
	stats := []*ms.ReviewerStatistics{}
	err = db.Select("from_assignee_id AS user_id, COUNT(*) AS timeout_count").Group("from_assignee_id").Order("from_assignee_id").Scan(&stats).Error
	return stats, err
}
