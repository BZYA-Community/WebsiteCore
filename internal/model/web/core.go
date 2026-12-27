// Copyright 2022 ROC. All rights reserved.
// Use of this source code is governed by a MIT style
// license that can be found in the LICENSE file.

package web

import (
	"github.com/BZYA-Community/WebsiteCore/internal/core/cs"
	"github.com/BZYA-Community/WebsiteCore/internal/core/ms"
	"github.com/BZYA-Community/WebsiteCore/internal/model/joint"
	"github.com/BZYA-Community/WebsiteCore/internal/transport/httpx"
	"github.com/BZYA-Community/WebsiteCore/pkg/convert"
	"github.com/BZYA-Community/WebsiteCore/pkg/xerror"
	"github.com/gin-gonic/gin"
)

type MessageStyle = cs.MessageStyle

type ChangeAvatarReq struct {
	BaseInfo `json:"-" binding:"-"`
	Avatar   string `json:"avatar" form:"avatar" binding:"required"`
}

// ChangeAvatarResp 头像变更结果: Pending=true 表示已提交待审核(旧头像继续生效)
type ChangeAvatarResp struct {
	Pending bool `json:"pending"`
}

type SyncSearchIndexReq struct {
	BaseInfo `json:"-" binding:"-"`
}

type UserInfoReq struct {
	BaseInfo `json:"-" binding:"-"`
	Username string `json:"username" form:"username" binding:"required"`
}

type UserInfoResp struct {
	Email              string             `json:"email"`
	ContactVerified    bool               `json:"contact_verified"`
	PhoneVerified      bool               `json:"phone_verified"`
	OAuthPhoneRequired bool               `json:"oauth_phone_required"`
	HasPassword        bool               `json:"has_password"`
	IsOperator         bool               `json:"is_operator"`
	IdentityGroups     []ms.IdentityGroup `json:"identity_groups"`
	Permissions        []string           `json:"permissions"`
	Id                 int64              `json:"id"`
	Nickname           string             `json:"nickname"`
	Username           string             `json:"username"`
	Status             int                `json:"status"`
	Avatar             string             `json:"avatar"`
	Phone              string             `json:"phone"`
	IsAdmin            bool               `json:"is_admin"`
	Roles              []string           `json:"roles"`
	Identity           string             `json:"identity"`
	CreatedOn          int64              `json:"created_on"`
	Follows            int64              `json:"follows"`
	Followings         int64              `json:"followings"`
	TweetsCount        int                `json:"tweets_count"`
}

type GetMessagesReq struct {
	BaseInfo `form:"-" json:"-" binding:"-"`
	joint.BasePageInfo
	Style MessageStyle `form:"style" binding:"required"`
}

type GetMessagesResp struct {
	joint.CachePageResp
}

func (r *GetMessagesResp) Render(c *gin.Context) {
	c.Header("Cache-Control", "private, no-store")
	r.CachePageResp.Render(c)
}

type ReadMessageReq struct {
	SimpleInfo `json:"-" binding:"-"`
	ID         int64 `json:"id" binding:"required"`
}

type ReadAllMessageReq struct {
	SimpleInfo `json:"-" binding:"-"`
}

type (
	GetCollectionsReq  BasePageReq
	GetCollectionsResp joint.PageResp
)

type (
	GetStarsReq  BasePageReq
	GetStarsResp joint.PageResp
)

type UserPhoneBindReq struct {
	BaseInfo `json:"-" binding:"-"`
	Phone    string `json:"phone" form:"phone" binding:"required"`
	Captcha  string `json:"captcha" form:"captcha" binding:"required"`
}

type ChangePasswordReq struct {
	BaseInfo    `json:"-" binding:"-"`
	Password    string `json:"password" form:"password" binding:"required"`
	OldPassword string `json:"old_password" form:"old_password" binding:"required"`
}

type ChangeNicknameReq struct {
	BaseInfo `json:"-" binding:"-"`
	Nickname string `json:"nickname" form:"nickname" binding:"required"`
}

type SuggestUsersReq struct {
	Keyword string
}

type SuggestUsersResp struct {
	Suggests []string `json:"suggest"`
}

type SuggestTagsReq struct {
	Keyword string
}

type SuggestTagsResp struct {
	Suggests []string `json:"suggest"`
}

type TweetStarStatusReq struct {
	SimpleInfo `json:"-" binding:"-"`
	TweetId    int64 `form:"id"`
}

type TweetStarStatusResp struct {
	Status bool `json:"status"`
}

type TweetCollectionStatusReq struct {
	SimpleInfo `json:"-" binding:"-"`
	TweetId    int64 `form:"id"`
}

type TweetCollectionStatusResp struct {
	Status bool `json:"status"`
}

func (r *UserInfoReq) Bind(c *gin.Context) error {
	user, authenticated := httpx.UserFrom(c)
	if !authenticated || user == nil {
		return xerror.UnauthorizedAuthNotExist
	}
	r.User = user
	username, exist := httpx.UserNameFrom(c)
	if !exist {
		return xerror.UnauthorizedAuthNotExist
	}
	r.Username = username
	return nil
}

func (r *GetCollectionsReq) Bind(c *gin.Context) error {
	return (*BasePageReq)(r).Bind(c)
}

func (r *GetStarsReq) Bind(c *gin.Context) error {
	return (*BasePageReq)(r).Bind(c)
}

func (r *SuggestTagsReq) Bind(c *gin.Context) error {
	r.Keyword = c.Query("k")
	return nil
}

func (r *SuggestUsersReq) Bind(c *gin.Context) error {
	r.Keyword = c.Query("k")
	return nil
}

func (r *TweetCollectionStatusReq) Bind(c *gin.Context) error {
	userId, exist := httpx.UserIdFrom(c)
	if !exist {
		return xerror.UnauthorizedAuthNotExist
	}
	r.SimpleInfo = SimpleInfo{
		Uid: userId,
	}
	r.TweetId = convert.StrTo(c.Query("id")).MustInt64()
	return nil
}

func (r *TweetStarStatusReq) Bind(c *gin.Context) error {
	UserId, exist := httpx.UserIdFrom(c)
	if !exist {
		return xerror.UnauthorizedAuthNotExist
	}
	r.SimpleInfo = SimpleInfo{
		Uid: UserId,
	}
	r.TweetId = convert.StrTo(c.Query("id")).MustInt64()
	return nil
}
