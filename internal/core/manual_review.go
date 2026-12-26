package core

import (
	"context"

	"github.com/BZYA-Community/WebsiteCore/internal/core/ms"
)

type ManualReviewQuery struct {
	Filter   string `form:"filter"`
	Page     int    `form:"page"`
	TaskID   int64  `form:"task_id"`
	Revision int64  `form:"revision"`
}

type ManualReviewItem struct {
	Model         string           `json:"model,omitempty"`
	Attempts      int              `json:"attempts,omitempty"`
	Outcome       string           `json:"outcome,omitempty"`
	Feedback      string           `json:"feedback,omitempty"`
	ReferenceKind string           `json:"reference_kind,omitempty"`
	ReferenceID   int64            `json:"reference_id,omitempty"`
	Unavailable   bool             `json:"unavailable,omitempty"`
	Task          *ms.ReviewTask   `json:"task"`
	Category      string           `json:"category"`
	Author        *ms.UserFormated `json:"author"`
	Title         string           `json:"title,omitempty"`
	Text          string           `json:"text"`
	Body          string           `json:"body,omitempty"`
	Images        []string         `json:"images"`
	// Attachment slot -> one-based index into validated Images.
	ImageSlots map[int64]int `json:"image_slots,omitempty"`
	Tags       []string      `json:"tags,omitempty"`
	OtherMedia bool          `json:"other_media,omitempty"`
	CanDecide  bool          `json:"can_decide"`
}

type ManualReviewPage struct {
	Items []*ManualReviewItem `json:"items"`
	Total int64               `json:"total"`
}
type ManualReviewService interface {
	ManualReviews(context.Context, *ms.User, ManualReviewQuery) (*ManualReviewPage, error)
}
