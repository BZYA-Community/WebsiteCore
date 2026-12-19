package web

import (
	"context"

	"github.com/BZYA-Community/WebsiteCore/internal/core"
	"github.com/gin-gonic/gin"
)

type ReportReq struct {
	BaseInfo `json:"-" form:"-" binding:"-"`
	Context  context.Context `json:"-" form:"-" binding:"-"`
	core.ReportInput
}

func (r *ReportReq) Bind(c *gin.Context) error {
	r.Context = c.Request.Context()
	return bindAny(c, r)
}

type ReportsReq struct {
	BaseInfo `json:"-" form:"-" binding:"-"`
	Context  context.Context `json:"-" form:"-" binding:"-"`
	Closed   bool            `form:"closed"`
	Offset   int             `form:"offset"`
}

func (r *ReportsReq) Bind(c *gin.Context) error {
	r.Context = c.Request.Context()
	return bindAny(c, r)
}

type (
	ReportsResp = core.ReportPage
	ReportResp  = core.ReportResult
)
