package web

import (
	"github.com/BZYA-Community/WebsiteCore/internal/core"
	"github.com/BZYA-Community/WebsiteCore/internal/core/ms"
	"github.com/BZYA-Community/WebsiteCore/internal/model/joint"
	"github.com/BZYA-Community/WebsiteCore/pkg/xerror"
	"github.com/gin-gonic/gin"
)

type IdentityReq struct {
	BaseInfo `json:"-" binding:"-"`
}
type IdentityResp struct {
	IdentityOwner            bool             `json:"identity_owner,omitempty"`
	CanManageBadges          bool             `json:"can_manage_badges,omitempty"`
	OAuthPhonePending        bool             `json:"oauth_phone_pending,omitempty"`
	NeedsContactVerification bool             `json:"needs_contact_verification,omitempty"`
	Operations               bool             `json:"operations"`
	User                     *ms.UserFormated `json:"user,omitempty"`
	Permissions              []string         `json:"permissions"`
}
type IdentityGroupsResp struct {
	Groups []*ms.IdentityGroup `json:"groups"`
}
type ManagedAccessReq struct {
	BaseInfo `form:"-" binding:"-"`
	UserID   int64 `form:"user_id" binding:"required,gt=0"`
}
type (
	ManagedAccessResp  = core.ManagedAccess
	IdentityPermission struct {
		Key  string `json:"key"`
		Name string `json:"name"`
	}
)

type IdentityPermissionsResp struct {
	Permissions []IdentityPermission `json:"permissions"`
}

type SaveGroupBadgeReq struct {
	BaseInfo `json:"-" binding:"-"`
	ID       int64          `json:"id" binding:"required,gt=0"`
	Operator bool           `json:"operator"`
	Mode     string         `json:"mode" binding:"required,oneof=custom auto hidden"`
	Badge    *ms.GroupBadge `json:"badge"`
	Expected *ms.GroupBadge `json:"expected"`
}

type GroupBadgeChangeReq struct {
	Mode     string         `json:"mode" binding:"required,oneof=custom auto hidden"`
	Badge    *ms.GroupBadge `json:"badge"`
	Expected *ms.GroupBadge `json:"expected"`
}

type SaveIdentityGroupReq struct {
	BaseInfo    `json:"-" binding:"-"`
	ID          int64                `json:"id" binding:"min=0"`
	Key         string               `json:"key" binding:"required,max=64"`
	Name        string               `json:"name" binding:"required,max=100"`
	Description string               `json:"description" binding:"max=500"`
	Permissions []string             `json:"permissions" binding:"max=100"`
	BadgeChange *GroupBadgeChangeReq `json:"badge_change"`
}

type DeleteIdentityGroupReq struct {
	BaseInfo `form:"-" binding:"-"`
	ID       int64 `form:"id" binding:"required,min=1"`
}

type SetUserIdentityReq struct {
	BaseInfo       `json:"-" binding:"-"`
	UserID         int64   `json:"user_id" binding:"min=0"`
	UserIDs        []int64 `json:"user_ids" binding:"max=100,dive,min=1"`
	GroupIDs       []int64 `json:"group_ids" binding:"max=100,dive,min=1"`
	ExpectedPolicy string  `json:"expected_policy" binding:"omitempty,len=64,hexadecimal"`
}

func (r *SetUserIdentityReq) Bind(c *gin.Context) error {
	if err := bindAny(c, r); err != nil {
		return err
	}
	if (r.UserID > 0) == (len(r.UserIDs) > 0) {
		return xerror.InvalidParams.WithDetails("请指定单个用户或 1–100 个批量用户")
	}
	if r.ExpectedPolicy != "" && (r.UserID <= 0 || r.GroupIDs == nil) {
		return xerror.InvalidParams
	}
	return nil
}

type IdentityLogsReq struct {
	BaseInfo `form:"-" binding:"-"`
	Page     int `form:"-" binding:"-"`
	PageSize int `form:"-" binding:"-"`
}

func (r *IdentityLogsReq) SetPageInfo(page, pageSize int) { r.Page, r.PageSize = page, pageSize }

type IdentityLogsResp joint.PageResp
