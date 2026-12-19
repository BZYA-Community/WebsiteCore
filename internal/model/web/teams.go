package web

import (
	"context"

	"github.com/BZYA-Community/WebsiteCore/internal/core"
	"github.com/gin-gonic/gin"
)

type TeamReq struct {
	BaseInfo  `form:"-" json:"-" binding:"-"`
	Context   context.Context `form:"-" json:"-" binding:"-"`
	ProjectID int64           `form:"project_id"`
}
type DirectoryReq struct {
	BaseInfo `form:"-" json:"-" binding:"-"`
	Context  context.Context `form:"-" json:"-" binding:"-"`
	Topic    string          `form:"scope"`
	Query    string          `form:"q"`
}
type ChangeTeamReq struct {
	BaseInfo `form:"-" json:"-" binding:"-"`
	Context  context.Context `form:"-" json:"-" binding:"-"`
	core.TeamAction
}

func (r *TeamReq) Bind(c *gin.Context) error { r.Context = c.Request.Context(); return bindAny(c, r) }

func (r *DirectoryReq) Bind(c *gin.Context) error {
	r.Context = c.Request.Context()
	return bindAny(c, r)
}

func (r *ChangeTeamReq) Bind(c *gin.Context) error {
	r.Context = c.Request.Context()
	return bindAny(c, r)
}

type (
	TeamResp      = core.TeamOverview
	DirectoryResp = core.Directory
)
