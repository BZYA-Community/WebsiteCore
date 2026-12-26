package web

import (
	"context"

	"github.com/BZYA-Community/WebsiteCore/internal/core"
	"github.com/gin-gonic/gin"
)

type (
	LabelListResp  = core.LabelList
	LabelResp      = core.ManagedLabel
	RewardListResp = core.RewardList
	RewardResp     = core.RewardItem
	OrderResp      = core.RewardOrder
	MaterialsResp  = core.MaterialLibrary
)

type SaveLabelReq struct {
	BaseInfo `json:"-" form:"-" binding:"-"`
	Context  context.Context `json:"-" form:"-" binding:"-"`
	core.ManagedLabel
}

func (r *SaveLabelReq) Bind(c *gin.Context) error {
	r.Context = c.Request.Context()
	return bindAny(c, r)
}

type SaveRewardReq struct {
	BaseInfo `json:"-" form:"-" binding:"-"`
	Context  context.Context `json:"-" form:"-" binding:"-"`
	core.RewardItem
}

func (r *SaveRewardReq) Bind(c *gin.Context) error {
	r.Context = c.Request.Context()
	return bindAny(c, r)
}

type ClaimReq struct {
	BaseInfo `json:"-" form:"-" binding:"-"`
	Context  context.Context `json:"-" form:"-" binding:"-"`
	core.RewardClaim
}

func (r *ClaimReq) Bind(c *gin.Context) error {
	r.Context = c.Request.Context()
	return bindAny(c, r)
}

type SettleReq struct {
	BaseInfo `json:"-" form:"-" binding:"-"`
	Context  context.Context `json:"-" form:"-" binding:"-"`
	ID       int64           `json:"id" binding:"required,gt=0"`
	State    string          `json:"state" binding:"required,oneof=fulfilled cancelled"`
}

func (r *SettleReq) Bind(c *gin.Context) error {
	r.Context = c.Request.Context()
	return bindAny(c, r)
}

type MaterialsReq struct {
	BaseInfo `json:"-" form:"-" binding:"-"`
	Context  context.Context `json:"-" form:"-" binding:"-"`
	Offset   int             `form:"offset" binding:"min=0,max=10000"`
	Search   string          `form:"q" binding:"max=100"`
}

func (r *MaterialsReq) Bind(c *gin.Context) error {
	r.Context = c.Request.Context()
	return bindAny(c, r)
}
