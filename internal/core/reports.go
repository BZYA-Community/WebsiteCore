package core

import (
	"context"

	"github.com/BZYA-Community/WebsiteCore/internal/core/ms"
)

type ReportInput struct {
	ID         int64  `json:"id"`
	Kind       string `json:"kind"`
	TargetID   int64  `json:"target_id"`
	Category   string `json:"category"`
	Details    string `json:"details"`
	Action     string `json:"action"`
	Resolution string `json:"resolution"`
	Version    string `json:"version"`
}
type CommunityReport struct {
	ID            int64  `json:"id"`
	Kind          string `json:"kind"`
	TargetID      int64  `json:"target_id"`
	AuthorID      int64  `json:"author_id"`
	ReporterID    int64  `json:"-"`
	ReferenceID   int64  `gorm:"-" json:"reference_id,omitempty"`
	ReferenceKind string `gorm:"-" json:"reference_kind,omitempty"`
	Child         bool   `gorm:"-" json:"child,omitempty"`
	SubmittedByMe bool   `gorm:"-" json:"submitted_by_me,omitempty"`
	Category      string `json:"category"`
	Details       string `json:"details"`
	Excerpt       string `json:"excerpt"`
	Fingerprint   string `json:"-"`
	CreatedOn     int64  `json:"created_on"`
	State         string `json:"state"`
	Resolution    string `json:"resolution"`
	ReviewerID    int64  `json:"reviewer_id"`
	ResolvedOn    int64  `json:"resolved_on"`
}
type ReportPage struct {
	Items []*CommunityReport `json:"items"`
	Total int64              `json:"total"`
}
type ReportResult struct {
	State   string `json:"state"`
	Version string `json:"version,omitempty"`
	Excerpt string `json:"excerpt,omitempty"`
}
type ReportService interface {
	ReportContent(context.Context, *ms.User, ReportInput) (*ReportResult, error)
	Reports(context.Context, *ms.User, bool, int) (*ReportPage, error)
	ResolveReport(context.Context, *ms.User, ReportInput) (*ReportResult, error)
}
