package web

import (
	"github.com/BZYA-Community/WebsiteCore/internal/core"
	"github.com/BZYA-Community/WebsiteCore/internal/core/ms"
)

type PanelStatesReq struct {
	BaseInfo `form:"-" binding:"-"`
	// IDs are post IDs separated by commas.
	IDs string `form:"ids" binding:"required,max=1200"`
}

type PanelStatesResp struct {
	Items []*core.PanelState `json:"items"`
}

type PanelPostsReq struct {
	BaseInfo `form:"-" binding:"-"`
	Kind     string `form:"kind" binding:"required,oneof=team question"`
	State    string `form:"state" binding:"omitempty,oneof=open closed"`
	Page     int    `form:"-" binding:"-"`
	PageSize int    `form:"-" binding:"-"`
}

func (r *PanelPostsReq) SetPageInfo(page, size int) { r.Page, r.PageSize = page, size }

type PanelPostsResp struct {
	Items  []*ms.PostFormated `json:"items"`
	States []*core.PanelState `json:"states"`
	Total  int64              `json:"total"`
}

type VotePanelReq struct {
	BaseInfo `json:"-" binding:"-"`
	ID       int64 `json:"id" binding:"required,gt=0"`
	Options  []int `json:"options" binding:"required,min=1,max=10"`
}

type AcceptAnswerReq struct {
	BaseInfo `json:"-" binding:"-"`
	ID       int64 `json:"id" binding:"required,gt=0"`
	// CommentID 0 takes the accepted answer back.
	CommentID int64 `json:"comment_id" binding:"gte=0"`
}

type ClosePanelReq struct {
	BaseInfo `json:"-" binding:"-"`
	ID       int64 `json:"id" binding:"required,gt=0"`
	Closed   bool  `json:"closed"`
}

type ApplyTeamReq struct {
	BaseInfo `json:"-" binding:"-"`
	ID       int64  `json:"id" binding:"required,gt=0"`
	Role     int    `json:"role" binding:"gte=0"`
	Note     string `json:"note" binding:"max=1200"`
}

type PanelActionReq struct {
	BaseInfo `json:"-" form:"-" binding:"-"`
	ID       int64 `json:"id" form:"id" binding:"required,gt=0"`
}

type DecideTeamReq struct {
	BaseInfo `json:"-" binding:"-"`
	ID       int64 `json:"id" binding:"required,gt=0"`
	Accept   bool  `json:"accept"`
}

type TeamApplicationsResp struct {
	Items []*ms.TeamApplication `json:"items"`
}

type ProjectTimelineReq struct {
	BaseInfo `form:"-" binding:"-"`
	ID       int64 `form:"id" binding:"required,gt=0"`
	Page     int   `form:"-" binding:"-"`
	PageSize int   `form:"-" binding:"-"`
}

func (r *ProjectTimelineReq) SetPageInfo(page, size int) { r.Page, r.PageSize = page, size }

type ProjectTimelineResp struct {
	Updates  []*ms.PostFormated   `json:"updates"`
	Releases []*ms.ProjectRelease `json:"releases"`
	Total    int64                `json:"total"`
}
