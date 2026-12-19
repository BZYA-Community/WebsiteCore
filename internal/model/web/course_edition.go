package web

import (
	"context"

	"github.com/BZYA-Community/WebsiteCore/internal/core"
	"github.com/gin-gonic/gin"
)

type (
	CourseEditionResp    = core.CourseEdition
	PublishedEditionResp = core.PublishedEdition
	PublishEditionReq    struct {
		BaseInfo `json:"-" form:"-" binding:"-"`
		Context  context.Context `json:"-" form:"-" binding:"-"`
		core.CourseEdition
	}
)

func (r *PublishEditionReq) Bind(c *gin.Context) error {
	r.Context = c.Request.Context()
	return bindAny(c, r)
}
