package web

import (
	"context"

	"github.com/BZYA-Community/WebsiteCore/internal/core"
	"github.com/BZYA-Community/WebsiteCore/internal/core/ms"
	"github.com/gin-gonic/gin"
)

type CommunityFeedReq struct {
	BaseInfo `form:"-" json:"-" binding:"-"`
	Context  context.Context `form:"-" json:"-" binding:"-"`
	core.CommunityQuery
}

func (r *CommunityFeedReq) Bind(c *gin.Context) error {
	r.Context = c.Request.Context()
	return bindAny(c, r)
}

type (
	CommunityFeedResp  = core.CommunityFeed
	CommunityPersonReq struct {
		BaseInfo `form:"-" json:"-" binding:"-"`
		ID       int64 `form:"id" binding:"required,gt=0"`
	}
)

type CommunityPersonResp struct {
	Profile *core.CommunityProfile `json:"profile"`
	User    *ms.UserFormated       `json:"user"`
	CanChat bool                   `json:"can_chat"`
}
type CommunityFeedbackReq struct {
	BaseInfo `json:"-" form:"-" binding:"-"`
	Context  context.Context `json:"-" form:"-" binding:"-"`
	core.CommunityFeedback
}

func (r *CommunityFeedbackReq) Bind(c *gin.Context) error {
	r.Context = c.Request.Context()
	return bindAny(c, r)
}

type (
	CommunityFeedbackResp = core.CommunityCard
	MySubmissionsReq      struct {
		BaseInfo `json:"-" form:"-" binding:"-"`
		Context  context.Context `json:"-" form:"-" binding:"-"`
		Offset   int             `form:"offset"`
	}
)

func (r *MySubmissionsReq) Bind(c *gin.Context) error {
	r.Context = c.Request.Context()
	return bindAny(c, r)
}

type (
	MySubmissionsResp    = core.MySubmissions
	DashboardResp        = core.Dashboard
	CommunityUpdatesResp = core.CommunityUpdates
	CommunityWalletReq   struct {
		BaseInfo `json:"-" form:"-" binding:"-"`
		Context  context.Context `json:"-" form:"-" binding:"-"`
	}
)

func (r *CommunityWalletReq) Bind(c *gin.Context) error {
	r.Context = c.Request.Context()
	return bindAny(c, r)
}

type CommunityWalletActionReq struct {
	BaseInfo `json:"-" form:"-" binding:"-"`
	Context  context.Context `json:"-" form:"-" binding:"-"`
	Action   string          `json:"action" binding:"required,oneof=checkin freeze personalize unpersonalize"`
}

func (r *CommunityWalletActionReq) Bind(c *gin.Context) error {
	r.Context = c.Request.Context()
	return bindAny(c, r)
}

type CommunityWalletResp = core.CommunityPoints

type ProgramListReq struct {
	BaseInfo `json:"-" form:"-" binding:"-"`
	Context  context.Context `json:"-" form:"-" binding:"-"`
	core.ProgramRequest
}

func (r *ProgramListReq) Bind(c *gin.Context) error {
	r.Context = c.Request.Context()
	return bindAny(c, r)
}

type ProgramListResp = core.ProgramList

type LibraryReq struct {
	BaseInfo `json:"-" form:"-" binding:"-"`
	Context  context.Context `json:"-" form:"-" binding:"-"`
	core.LibraryAction
}

func (r *LibraryReq) Bind(c *gin.Context) error {
	r.Context = c.Request.Context()
	return bindAny(c, r)
}

type CourseChecksReq struct {
	BaseInfo `json:"-" form:"-" binding:"-"`
	Context  context.Context `json:"-" form:"-" binding:"-"`
	CourseID int64           `form:"course_id" binding:"required,gt=0"`
}

func (r *CourseChecksReq) Bind(c *gin.Context) error {
	r.Context = c.Request.Context()
	return bindAny(c, r)
}

type CourseChecksResp = core.CourseChecks

type SaveProgramReq struct {
	BaseInfo `json:"-" form:"-" binding:"-"`
	Context  context.Context `json:"-" form:"-" binding:"-"`
	core.Program
}

func (r *SaveProgramReq) Bind(c *gin.Context) error {
	r.Context = c.Request.Context()
	return bindAny(c, r)
}

type ProgramResp = core.Program

type RosterReq struct {
	BaseInfo  `json:"-" form:"-" binding:"-"`
	Context   context.Context `json:"-" form:"-" binding:"-"`
	ProgramID int64           `form:"program_id" binding:"required,gt=0"`
	Offset    int             `form:"offset"`
}

func (r *RosterReq) Bind(c *gin.Context) error {
	r.Context = c.Request.Context()
	return bindAny(c, r)
}

type RosterResp = core.ProgramRoster

type ParticipationReq struct {
	BaseInfo `json:"-" form:"-" binding:"-"`
	Context  context.Context `json:"-" form:"-" binding:"-"`
	core.Participation
}

func (r *ParticipationReq) Bind(c *gin.Context) error {
	r.Context = c.Request.Context()
	return bindAny(c, r)
}

type CheckpointReq struct {
	BaseInfo `json:"-" form:"-" binding:"-"`
	Context  context.Context `json:"-" form:"-" binding:"-"`
	core.CheckpointInput
}

func (r *CheckpointReq) Bind(c *gin.Context) error {
	r.Context = c.Request.Context()
	return bindAny(c, r)
}

type CheckpointResp = core.Checkpoint

type AnswerReq struct {
	BaseInfo `json:"-" form:"-" binding:"-"`
	Context  context.Context `json:"-" form:"-" binding:"-"`
	core.Answer
}

func (r *AnswerReq) Bind(c *gin.Context) error {
	r.Context = c.Request.Context()
	return bindAny(c, r)
}

type GradeResp = core.Grade
