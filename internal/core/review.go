package core

import (
	"context"
	"errors"
	"time"

	"github.com/BZYA-Community/WebsiteCore/internal/core/ms"
	"github.com/BZYA-Community/WebsiteCore/internal/moderation"
)

var ErrReviewStale = errors.New("review task changed; refresh before deciding")

// ReviewDecision contains committed changes for cache/search/notification work.
// Database status, counters, task history and the audit log commit together.
type ReviewDecision struct {
	Task      *ms.ReviewTask
	OldStatus int
	NewStatus int
	ParentID  int64
	OldValue  string
	NewValue  string
}

type ProfileSubmission struct {
	Pending  bool
	Previous string
}

// ReviewTarget identifies a review subject. IDs can overlap across kinds.
type ReviewTarget struct {
	Kind string
	ID   int64
}

type AIReviewJob struct {
	TaskID   int64
	Revision int64
	Lease    string
	Attempts int
	Input    moderation.Input
}

type ReviewService interface {
	CreatePostWithContents(post *ms.Post, contents []*ms.PostContent) (*ms.Post, error)
	CreateCommentWithContents(comment *ms.Comment, contents []*ms.CommentContent) (*ms.Comment, error)
	CreateCourseQuestionWithContents(question *ms.CourseComment, contents []*ms.CourseCommentContent) (*ms.CourseComment, error)
	SubmitProfileReview(user *ms.User, kind, value string) (*ProfileSubmission, error)
	SetPostVisibilityForReview(actor *ms.User, postID int64, visibility ms.PostVisibleT) (*ms.Post, error)
	ReconcileReviewTasks(deadline time.Duration) error
	AdoptAIReviewPolicy() error
	ClaimAIReview(ctx context.Context, lease time.Duration) (*AIReviewJob, error)
	FinishAIReview(ctx context.Context, job *AIReviewJob, verdict moderation.Verdict) (*ReviewDecision, error)
	ListReviewTasks(actor *ms.User, kind, state string, offset, limit int) ([]*ms.ReviewTask, int64, error)
	// AssignedPostIDs returns just the subset assigned to the current reviewer.
	AssignedPostIDs(viewer *ms.User, ids []int64) (map[int64]bool, error)
	ReviewTaskForTarget(actor *ms.User, kind string, targetID int64) (*ms.ReviewTask, error)
	// ReviewTasksForTargets returns a task for each target or an error if any are outside the actor's scope or missing.
	ReviewTasksForTargets(actor *ms.User, targets []ReviewTarget) (map[ReviewTarget]*ms.ReviewTask, error)
	DecideReview(actor *ms.User, taskID, revision int64, action, reason string) (*ReviewDecision, error)
	ListReviewTaskEvents(actor *ms.User, taskID int64) ([]*ms.ReviewTaskEvent, error)
	ReviewerTimeoutStatistics(actor *ms.User) ([]*ms.ReviewerStatistics, error)
}
