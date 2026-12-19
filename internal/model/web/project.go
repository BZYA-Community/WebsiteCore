package web

import (
	"context"

	"github.com/BZYA-Community/WebsiteCore/internal/core"

	"github.com/BZYA-Community/WebsiteCore/internal/core/ms"
	"github.com/BZYA-Community/WebsiteCore/internal/model/joint"
	"github.com/gin-gonic/gin"
)

type ProjectListReq struct {
	BaseInfo `form:"-" binding:"-"`
	Keyword  string `form:"keyword"`
	Tag      string `form:"tag"`
	Followed bool   `form:"followed"`
	Page     int    `form:"-" binding:"-"`
	PageSize int    `form:"-" binding:"-"`
}

func (r *ProjectListReq) SetPageInfo(page, pageSize int) { r.Page, r.PageSize = page, pageSize }

type ProjectListResp joint.PageResp

type ProjectDetailReq struct {
	BaseInfo `form:"-" binding:"-"`
	ID       int64 `form:"id" binding:"required"`
}

type ProjectDetailResp struct {
	Project *ms.ProjectFormated `json:"project"`
}

type CreateProjectReq struct {
	Subject     int               `json:"subject" binding:"min=0,max=32767"`
	CreatorRole string            `json:"creator_role"`
	Invites     []core.WorkCredit `json:"invites" binding:"max=11"`
	BaseInfo    `json:"-" binding:"-"`
	Kind        string          `json:"kind" binding:"omitempty,oneof=project paper"`
	Title       string          `json:"title"`
	Intro       string          `json:"intro"`
	URL         string          `json:"url"`
	Images      []string        `json:"images" binding:"max=6"`
	Tags        []string        `json:"tags" binding:"max=8"`
	ClientIP    string          `json:"-" binding:"-"`
	Context     context.Context `json:"-" binding:"-"`
}

type CreateProjectResp ms.ProjectFormated

func (r *CreateProjectReq) Bind(c *gin.Context) error {
	r.ClientIP = c.ClientIP()
	r.Context = c.Request.Context()
	return bindAny(c, r)
}

type UpdateProjectReq struct {
	Subject  *int `json:"subject" binding:"omitempty,min=0,max=32767"`
	BaseInfo `json:"-" binding:"-"`
	Kind     string          `json:"kind" binding:"omitempty,oneof=project paper"`
	ID       int64           `json:"id" binding:"required,gt=0"`
	Title    string          `json:"title"`
	Intro    string          `json:"intro"`
	URL      string          `json:"url"`
	Images   []string        `json:"images" binding:"max=6"`
	Tags     []string        `json:"tags" binding:"max=8"`
	Context  context.Context `json:"-" binding:"-"`
}

type UpdateProjectResp ms.ProjectFormated

func (r *UpdateProjectReq) Bind(c *gin.Context) error {
	r.Context = c.Request.Context()
	return bindAny(c, r)
}

type ProjectFollowReq struct {
	SimpleInfo `json:"-" binding:"-"`
	ID         int64 `json:"id" binding:"required"`
}

type ProjectFollowResp struct {
	Status      bool  `json:"status"`
	FollowCount int64 `json:"follow_count"`
}
