package core

import (
	"context"

	"github.com/BZYA-Community/WebsiteCore/internal/core/ms"
)

// One feed identity per work, even when a project also has a discussion post.
type CommunityQuery struct {
	Tag      string `form:"tag"`
	Kind     string `form:"kind"`
	ID       int64  `form:"id"`
	AuthorID int64  `form:"author_id"`
	View     string `form:"view"`
	Offset   int    `form:"offset"`
	Limit    int    `form:"limit"`
}

type CommunityCard struct {
	Category   string           `json:"category,omitempty"`
	Subject    int              `json:"subject,omitempty"`
	LinkedURL  string           `json:"linked_url,omitempty"`
	ProjectURL string           `json:"project_url,omitempty"`
	ID         int64            `json:"id"`
	Kind       string           `json:"kind"`
	PostID     int64            `json:"post_id"`
	AuthorID   int64            `json:"author_id"`
	Author     *ms.UserFormated `gorm:"-" json:"author"`
	Title      string           `json:"title"`
	Summary    string           `json:"summary"`
	Tags       []string         `gorm:"serializer:json;type:jsonb" json:"tags"`
	Cover      string           `json:"cover"`
	CreatedOn  int64            `json:"created_on"`
	Likes      int64            `json:"likes"`
	Shares     int64            `json:"shares"`
	Comments   int64            `json:"comments"`
	Preference int              `json:"preference"`
	Saved      bool             `json:"saved"`
	Shared     bool             `json:"shared"`
	Following  bool             `json:"following"`
	Reason     string           `gorm:"-" json:"reason"`
}

type CommunityFeedback struct {
	Kind   string `json:"kind" binding:"required,oneof=post article project paper"`
	ID     int64  `json:"id" binding:"required,gt=0"`
	Action string `json:"action" binding:"required,oneof=like dislike neutral share save unsave"`
}

type CommunityFeed struct {
	Items        []*CommunityCard `json:"items"`
	HasMore      bool             `json:"has_more"`
	Personalized bool             `json:"personalized"`
}

type CommunityPoints struct {
	Balance      int64                `json:"balance"`
	Earned       int64                `json:"earned"`
	Record       int64                `json:"record"`
	Level        int                  `json:"level"`
	Thresholds   []int64              `json:"thresholds"`
	Streak       int                  `json:"streak"`
	Longest      int                  `json:"longest"`
	Checked      bool                 `json:"checked"`
	Freezes      int                  `json:"freezes"`
	Personalized bool                 `json:"personalized"`
	Activity     []CheckinDay         `json:"activity"`
	Entries      []CommunityPointLine `json:"entries"`
}
type CheckinDay struct {
	DayNo  int  `json:"day_no"`
	Frozen bool `json:"frozen"`
	Streak int  `json:"streak"`
}
type CommunityPointLine struct {
	Reason    string `json:"reason"`
	SourceID  int64  `json:"source_id"`
	Kind      string `json:"kind"`
	Title     string `json:"title"`
	Amount    int64  `json:"amount"`
	CreatedOn int64  `json:"created_on"`
}

type SubmissionSummary struct {
	PostID      int64  `json:"post_id,omitempty"`
	Manual      bool   `json:"manual,omitempty"`
	Feedback    string `json:"feedback,omitempty"`
	ID          int64  `json:"id"`
	Kind        string `json:"kind"`
	Title       string `json:"title"`
	AuditStatus int    `json:"audit_status"`
	UpdatedOn   int64  `json:"updated_on"`
	HasPublic   bool   `json:"has_public"`
}
type MySubmissions struct {
	Items   []SubmissionSummary `json:"items"`
	HasMore bool                `json:"has_more"`
}
type CommunityService interface {
	CommunityProfile(*ms.User, int64, bool) (*CommunityProfile, error)
	SetProfileVisibility(*ms.User, ProfileVisibility) error
	OperationsService
	DashboardService
	TeamService
	ManualReviewService
	MySubmissions(context.Context, *ms.User, int) (*MySubmissions, error)
	LearningService
	CommunityFeed(context.Context, *ms.User, CommunityQuery) (*CommunityFeed, error)
	SetCommunityFeedback(context.Context, *ms.User, CommunityFeedback) (*CommunityCard, error)
	CommunityWallet(context.Context, *ms.User, string) (*CommunityPoints, error)
}
