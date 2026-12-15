// Copyright 2022 ROC. All rights reserved.
// Use of this source code is governed by a MIT style
// license that can be found in the LICENSE file.

package web

import (
	"context"

	"github.com/BZYA-Community/WebsiteCore/internal/conf"
	"github.com/BZYA-Community/WebsiteCore/internal/core"
	"github.com/BZYA-Community/WebsiteCore/internal/core/cs"
	"github.com/BZYA-Community/WebsiteCore/internal/core/ms"
	"github.com/BZYA-Community/WebsiteCore/internal/model/joint"
	"github.com/BZYA-Community/WebsiteCore/internal/transport/httpx"
	"github.com/BZYA-Community/WebsiteCore/pkg/app"
	"github.com/gin-gonic/gin"
)

const (
	TagTypeHot       = cs.TagTypeHot
	TagTypeNew       = cs.TagTypeNew
	TagTypeFollow    = cs.TagTypeFollow
	TagTypePin       = cs.TagTypePin
	TagTypeHotExtral = cs.TagTypeHotExtral
)

const (
	UserPostsStylePost      = "post"
	UserPostsStyleComment   = "comment"
	UserPostsStyleHighlight = "highlight"
	UserPostsStyleMedia     = "media"
	UserPostsStyleStar      = "star"

	StyleTweetsNewest    = "newest"
	StyleTweetsHots      = "hots"
	StyleTweetsFollowing = "following"
)

type TagType = cs.TagType

type CommentStyleType string

type TweetCommentsReq struct {
	BaseInfo   `form:"-" binding:"-"`
	SimpleInfo `form:"-" binding:"-"`
	TweetId    int64            `form:"id" binding:"required"`
	Style      CommentStyleType `form:"style"`
	Page       int              `form:"-" binding:"-"`
	PageSize   int              `form:"-" binding:"-"`
}

type TweetCommentsResp struct {
	joint.CachePageResp
}

type TimelineReq struct {
	BaseInfo   `form:"-"  binding:"-"`
	Query      string              `form:"query"`
	Visibility []core.PostVisibleT `form:"query"`
	Type       string              `form:"type"`
	Style      string              `form:"style"`
	Page       int                 `form:"-"  binding:"-"`
	PageSize   int                 `form:"-"  binding:"-"`
}

type TimelineResp struct {
	joint.CachePageResp
}

type GetUserTweetsReq struct {
	BaseInfo `form:"-" binding:"-"`
	Username string `form:"username" binding:"required"`
	Style    string `form:"style"`
	Page     int    `form:"-" binding:"-"`
	PageSize int    `form:"-" binding:"-"`
}

type GetUserTweetsResp struct {
	joint.CachePageResp
}

type GetUserProfileReq struct {
	BaseInfo       `form:"-" binding:"-"`
	Username       string          `form:"username" binding:"required"`
	RequestContext context.Context `form:"-" binding:"-"`
}

type GetUserProfileResp struct {
	ID           int64    `json:"id"`
	Nickname     string   `json:"nickname"`
	Username     string   `json:"username"`
	Status       int      `json:"status"`
	Avatar       string   `json:"avatar"`
	IsAdmin      bool     `json:"is_admin"`
	Roles        []string `json:"roles"`
	Identity     string   `json:"identity"`
	IsFollowing  bool     `json:"is_following"`
	CreatedOn    int64    `json:"created_on"`
	Follows      int64    `json:"follows"`
	Followings   int64    `json:"followings"`
	TweetsCount  int      `json:"tweets_count"`
	GitHubLinked bool     `json:"github_linked"`
}

type TopicListReq struct {
	SimpleInfo `form:"-"  binding:"-"`
	Type       TagType `json:"type" form:"type" binding:"required"`
	Num        int     `json:"num" form:"num" binding:"required"`
	ExtralNum  int     `json:"extral_num" form:"extral_num"`
}

// TopicListResp 主题返回值
// TODO: 优化内容定义
type TopicListResp struct {
	Topics       cs.TagList `json:"topics"`
	ExtralTopics cs.TagList `json:"extral_topics,omitempty"`
}

type TweetDetailReq struct {
	BaseInfo `form:"-"  binding:"-"`
	TweetId  int64 `form:"id"`
}

type TweetDetailResp ms.PostFormated

func (r *GetUserTweetsReq) SetPageInfo(page int, pageSize int) {
	r.Page, r.PageSize = page, pageSize
}

func (r *GetUserTweetsReq) Bind(c *gin.Context) error {
	c.Header("Cache-Control", "no-store")
	return bindAny(c, r)
}

func (r *GetUserProfileReq) Bind(c *gin.Context) error {
	c.Header("Cache-Control", "no-store")
	r.RequestContext = c.Request.Context()
	return bindAny(c, r)
}

func (r *TweetCommentsReq) SetPageInfo(page int, pageSize int) {
	r.Page, r.PageSize = page, pageSize
}

func (r *TimelineReq) Bind(c *gin.Context) error {
	user, _ := httpx.UserFrom(c)
	r.BaseInfo = BaseInfo{
		User: user,
	}
	r.Page, r.PageSize = app.GetPageInfo(c)
	r.Query, r.Style = c.Query("query"), c.Query("style")
	r.Type = string(core.SearchTypeDefault)
	if r.Query != "" && c.Query("type") == string(core.SearchTypeTag) {
		r.Type = string(core.SearchTypeTag)
	}
	return nil
}

func (s CommentStyleType) ToInnerValue() (res cs.StyleCommentType) {
	switch s {
	case "hots":
		res = cs.StyleCommentHots
	case "newest":
		res = cs.StyleCommentNewest
	case "default":
		fallthrough
	default:
		res = cs.StyleCommentDefault
	}
	return
}

func (s CommentStyleType) String() (res string) {
	switch s {
	case "default":
		res = conf.InfixCommentDefault
	case "hots":
		res = conf.InfixCommentHots
	case "newest":
		res = conf.InfixCommentNewest
	default:
		res = "_"
	}
	return
}
