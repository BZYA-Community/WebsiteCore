package web

import (
	"errors"

	api "github.com/BZYA-Community/WebsiteCore/auto/api/v1"
	"github.com/BZYA-Community/WebsiteCore/internal/authz"
	"github.com/BZYA-Community/WebsiteCore/internal/conf"
	"github.com/BZYA-Community/WebsiteCore/internal/core"
	"github.com/BZYA-Community/WebsiteCore/internal/core/ms"
	"github.com/BZYA-Community/WebsiteCore/internal/model/joint"
	"github.com/BZYA-Community/WebsiteCore/internal/model/web"
	"github.com/BZYA-Community/WebsiteCore/internal/servants/base"
	"github.com/BZYA-Community/WebsiteCore/internal/servants/chain"
	"github.com/BZYA-Community/WebsiteCore/pkg/xerror"
	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
	"gorm.io/gorm"
)

type identitySrv struct {
	api.UnimplementedIdentityServant
	*base.DaoServant
}

func (s *identitySrv) Chain() gin.HandlersChain {
	return gin.HandlersChain{func(c *gin.Context) { c.Header("Cache-Control", "private, no-store"); c.Next() }, chain.JwtLoose()}
}

func (s *identitySrv) GetIdentity(req *web.IdentityReq) (*web.IdentityResp, error) {
	user := req.User
	if user == nil {
		user = &ms.User{Status: ms.UserStatusNormal}
		if err := s.Ds.LoadUserIdentities(user); err != nil {
			return nil, identityError(err)
		}
	}
	out := &web.IdentityResp{Operations: true, Permissions: user.PermissionList()}
	if req.User != nil && req.User.Model != nil && req.User.ID > 0 && publicAccountOpen(req.User) {
		out.User = req.User.Format()
		out.IdentityOwner = req.User.IsIdentityOwner()
		out.CanManageBadges = req.User.CanManageBadges()
		out.OAuthPhonePending = req.User.OAuthPhonePending()
		out.NeedsContactVerification = !req.User.IsOperator && !req.User.ContactVerified()
	}
	return out, nil
}

func identityError(err error) error {
	switch {
	case err == nil:
		return nil
	case errors.Is(err, authz.ErrDenied):
		return web.ErrNoPermission
	case errors.Is(err, authz.ErrInvalid):
		return xerror.InvalidParams
	case errors.Is(err, authz.ErrGroupInUse):
		return xerror.InvalidParams.WithDetails("身份组仍有成员，请先移除成员")
	case errors.Is(err, authz.ErrPolicyStale):
		return xerror.InvalidParams.WithDetails("权限组已更新，请重新查询并确认。")
	case errors.Is(err, gorm.ErrRecordNotFound):
		return xerror.InvalidParams.WithDetails("用户或身份组不存在")
	default:
		logrus.WithError(err).Error("identity operation failed")
		return xerror.ServerError
	}
}

func (s *adminSrv) ListIdentityGroups() (*web.IdentityGroupsResp, error) {
	groups, err := s.Ds.ListIdentityGroups()
	if err != nil {
		return nil, identityError(err)
	}
	return &web.IdentityGroupsResp{Groups: groups}, nil
}

func requestedBadge(mode string, badge *ms.GroupBadge) (*ms.GroupBadge, error) {
	var next *ms.GroupBadge
	switch mode {
	case "custom":
		if badge == nil || badge.Hidden {
			return nil, identityError(authz.ErrInvalid)
		}
		if err := requireVisibleName(badge.Label); err != nil {
			return nil, err
		}
		next = badge
	case "hidden":
		if badge == nil {
			return nil, identityError(authz.ErrInvalid)
		}
		next = &ms.GroupBadge{Priority: badge.Priority, Hidden: true}
	case "auto":
	default:
		return nil, identityError(authz.ErrInvalid)
	}
	return next, nil
}

func (s *adminSrv) SaveGroupBadge(req *web.SaveGroupBadgeReq) (*web.IdentityGroupsResp, error) {
	if !req.User.CanManageBadges() {
		return nil, web.ErrNoPermission
	}
	next, err := requestedBadge(req.Mode, req.Badge)
	if err != nil {
		return nil, err
	}
	group, err := s.Ds.SaveGroupBadge(req.User, req.ID, req.Operator, req.Expected, next)
	if err != nil {
		return nil, identityError(err)
	}
	return &web.IdentityGroupsResp{Groups: []*ms.IdentityGroup{group}}, nil
}

func (s *adminSrv) SaveIdentityGroup(req *web.SaveIdentityGroupReq) (*web.IdentityGroupsResp, error) {
	if err := requireVisibleName(req.Name); err != nil {
		return nil, err
	}
	if err := validateTextFormatting(req.Description); err != nil {
		return nil, err
	}
	var change *core.GroupBadgeChange
	if b := req.BadgeChange; b != nil {
		if !req.User.CanManageBadges() {
			return nil, web.ErrNoPermission
		}
		next, err := requestedBadge(b.Mode, b.Badge)
		if err != nil {
			return nil, err
		}
		change = &core.GroupBadgeChange{Expected: b.Expected, Next: next}
	}
	group, err := s.Ds.SaveIdentityGroup(req.User, &ms.IdentityGroup{
		ID: req.ID, Key: req.Key, Name: req.Name, Description: req.Description, Permissions: req.Permissions,
	}, change)
	if err != nil {
		return nil, identityError(err)
	}
	return &web.IdentityGroupsResp{Groups: []*ms.IdentityGroup{group}}, nil
}

func (s *adminSrv) DeleteIdentityGroup(req *web.DeleteIdentityGroupReq) error {
	return identityError(s.Ds.DeleteIdentityGroup(req.User, req.ID))
}

func (s *adminSrv) ListIdentityPermissions() (*web.IdentityPermissionsResp, error) {
	items := make([]web.IdentityPermission, 0)
	for _, key := range authz.All() {
		if key == authz.IdentityManage && conf.IdentityOwnerID() != 0 {
			continue
		}
		items = append(items, web.IdentityPermission{Key: key, Name: key})
	}
	return &web.IdentityPermissionsResp{Permissions: items}, nil
}

func (s *adminSrv) SetUserIdentityGroups(req *web.SetUserIdentityReq) error {
	if req.ExpectedPolicy != "" {
		return identityError(s.Ds.SetCheckedIdentityGroups(req.User, req.UserID, req.GroupIDs, req.ExpectedPolicy))
	}
	if len(req.UserIDs) > 0 {
		return identityError(s.Ds.SetUsersIdentityGroups(req.User, req.UserIDs, req.GroupIDs))
	}
	return identityError(s.Ds.SetUserIdentityGroups(req.User, req.UserID, req.GroupIDs))
}

func (s *adminSrv) ManagedAccess(req *web.ManagedAccessReq) (*web.ManagedAccessResp, error) {
	info, err := s.Ds.ManagedAccess(req.User, req.UserID)
	return info, identityError(err)
}

func (s *adminSrv) ListIdentityLogs(req *web.IdentityLogsReq) (*web.IdentityLogsResp, error) {
	rows, total, err := s.Ds.ListIdentityLogs((req.Page-1)*req.PageSize, req.PageSize)
	if err != nil {
		return nil, identityError(err)
	}
	return (*web.IdentityLogsResp)(joint.PageRespFrom(rows, req.Page, req.PageSize, total)), nil
}
