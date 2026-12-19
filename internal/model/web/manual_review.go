package web

import (
	"context"

	"github.com/BZYA-Community/WebsiteCore/internal/core"
	"github.com/gin-gonic/gin"
)

type ManualReviewReq struct {
	BaseInfo `form:"-" json:"-" binding:"-"`
	Context  context.Context `form:"-" json:"-" binding:"-"`
	core.ManualReviewQuery
}

func (r *ManualReviewReq) Bind(c *gin.Context) error {
	r.Context = c.Request.Context()
	return bindAny(c, r)
}

type ManualReviewResp = core.ManualReviewPage
