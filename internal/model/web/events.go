package web

import "github.com/BZYA-Community/WebsiteCore/internal/core/ms"

type EventsReq struct {
	BaseInfo `form:"-" binding:"-"`
	Past     bool `form:"past"`
	Page     int  `form:"-" binding:"-"`
	PageSize int  `form:"-" binding:"-"`
}

func (r *EventsReq) SetPageInfo(page, size int) { r.Page, r.PageSize = page, size }

type EventsResp struct {
	Items []*ms.Event `json:"items"`
	Total int64       `json:"total"`
}

type EventReq struct {
	BaseInfo `form:"-" binding:"-"`
	ID       int64 `form:"id" binding:"required,gt=0"`
}

type EventResp struct {
	Item *ms.Event `json:"item"`
}

type SignUpEventReq struct {
	BaseInfo `json:"-" binding:"-"`
	ID       int64 `json:"id" binding:"required,gt=0"`
	Join     bool  `json:"join"`
}

type SaveEventReq struct {
	BaseInfo    `json:"-" binding:"-"`
	ID          int64  `json:"id" binding:"gte=0"`
	Kind        string `json:"kind" binding:"required,oneof=hackathon contest talk meetup"`
	Title       string `json:"title" binding:"required"`
	Summary     string `json:"summary"`
	Body        string `json:"body"`
	Cover       string `json:"cover"`
	Location    string `json:"location"`
	URL         string `json:"url"`
	StartsOn    int64  `json:"starts_on" binding:"required,gt=0"`
	EndsOn      int64  `json:"ends_on" binding:"required,gt=0"`
	SignupUntil int64  `json:"signup_until" binding:"gte=0"`
	Capacity    int    `json:"capacity" binding:"gte=0,lte=100000"`
}

type EventActionReq struct {
	BaseInfo `json:"-" binding:"-"`
	ID       int64  `json:"id" binding:"required,gt=0"`
	Action   string `json:"action" binding:"required,oneof=cancel restore delete"`
}

type DigestsReq struct {
	BaseInfo `form:"-" binding:"-"`
	Page     int `form:"-" binding:"-"`
	PageSize int `form:"-" binding:"-"`
}

func (r *DigestsReq) SetPageInfo(page, size int) { r.Page, r.PageSize = page, size }

type DigestsResp struct {
	Items []*ms.Digest `json:"items"`
	Total int64        `json:"total"`
}

type DigestReq struct {
	BaseInfo `form:"-" binding:"-"`
	ID       int64 `form:"id" binding:"gte=0"`
}

type DigestResp struct {
	Digest *ms.Digest       `json:"digest"`
	Items  []*ms.DigestItem `json:"items"`
}

type SaveDigestReq struct {
	BaseInfo `json:"-" binding:"-"`
	ID       int64             `json:"id" binding:"required,gt=0"`
	Title    string            `json:"title"`
	Intro    string            `json:"intro"`
	Items    []DigestItemInput `json:"items" binding:"max=30,dive"`
	Publish  bool              `json:"publish"`
}

type DigestItemInput struct {
	Kind     string `json:"kind" binding:"required,oneof=post project column"`
	TargetID int64  `json:"target_id" binding:"required,gt=0"`
	Note     string `json:"note"`
}

type DraftDigestReq struct {
	BaseInfo `json:"-" binding:"-"`
}
