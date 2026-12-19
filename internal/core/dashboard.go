package core

import (
	"context"

	"github.com/BZYA-Community/WebsiteCore/internal/core/ms"
)

type DashboardActivity struct {
	Kind      string `json:"kind"`
	ID        int64  `json:"id"`
	CommentID int64  `json:"comment_id"`
	Reply     bool   `json:"reply"`
	Title     string `json:"title"`
	Content   string `json:"content"`
	CreatedOn int64  `json:"created_on"`
	Total     int64  `json:"-"`
}
type CourseResume struct {
	ID          int64  `json:"id"`
	Title       string `json:"title"`
	Passed      int64  `json:"passed"`
	Lessons     int64  `json:"lessons"`
	HasFinal    bool   `json:"has_final"`
	NextID      int64  `json:"next_id"`
	NextTitle   string `json:"next_title"`
	Certificate string `json:"certificate"`
	AwardedOn   int64  `json:"awarded_on"`
}
type OwnPost struct {
	ID          int64  `json:"id"`
	Title       string `json:"title"`
	CreatedOn   int64  `json:"created_on"`
	AuditStatus int    `json:"audit_status"`
	Reason      string `json:"reason,omitempty"`
	Total       int64  `json:"-"`
}
type Dashboard struct {
	OwnPosts  []*OwnPost           `gorm:"-" json:"own_posts"`
	OwnTotal  int64                `json:"own_total"`
	Projects  int64                `json:"projects"`
	Articles  int64                `json:"articles"`
	Published int64                `json:"published"`
	Saved     int64                `json:"saved"`
	Following int64                `json:"following"`
	Comments  int64                `json:"comments"`
	Activity  []*DashboardActivity `gorm:"-" json:"activity"`
	Courses   []*CourseResume      `gorm:"-" json:"courses"`
}
type CommunityUpdates struct {
	Whispers     int64            `json:"whispers"`
	Reviews      map[string]int64 `json:"reviews"`
	MyReports    int64            `json:"my_reports"`
	Pending      int64            `json:"pending"`
	DecisionID   int64            `json:"decision_id"`
	Decision     string           `json:"decision"`
	DecisionKind string           `json:"decision_kind"`
	QueueVersion string           `json:"queue_version"`
}

type DashboardService interface {
	CommunityUpdates(context.Context, *ms.User) (*CommunityUpdates, error)
	MyDashboard(context.Context, *ms.User, int) (*Dashboard, error)
}
