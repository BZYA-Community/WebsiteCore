// Copyright 2022 ROC. All rights reserved.
// Use of this source code is governed by a MIT style
// license that can be found in the LICENSE file.

package web

import (
	"context"
	"errors"
	"fmt"

	"github.com/BZYA-Community/WebsiteCore/internal/application/searchindex"
	"github.com/BZYA-Community/WebsiteCore/internal/conf"
	"github.com/BZYA-Community/WebsiteCore/internal/core"
	"github.com/BZYA-Community/WebsiteCore/internal/core/cs"
	"github.com/BZYA-Community/WebsiteCore/internal/core/ms"
	"github.com/BZYA-Community/WebsiteCore/internal/dao/cache"
	"github.com/BZYA-Community/WebsiteCore/internal/dao/jinzhu/dbr"
	"github.com/BZYA-Community/WebsiteCore/internal/githubnet"
	"github.com/BZYA-Community/WebsiteCore/internal/model/joint"
	"github.com/BZYA-Community/WebsiteCore/internal/model/web"
	"github.com/BZYA-Community/WebsiteCore/internal/servants/base"
	"github.com/BZYA-Community/WebsiteCore/internal/servants/chain"
	"github.com/BZYA-Community/WebsiteCore/pkg/xerror"
	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
	"gorm.io/gorm"
)

type looseSrv struct {
	*base.DaoServant
	ac                       core.AppCache
	githubProfiles           *publicGitHubProfiles
	userTweetsExpire         int64
	idxTweetsExpire          int64
	tweetCommentsExpire      int64
	prefixUserTweets         string
	prefixIdxTweetsNewest    string
	prefixIdxTweetsHots      string
	prefixIdxTweetsFollowing string
	prefixTweetComment       string
}

func (s *looseSrv) Chain() gin.HandlersChain {
	return gin.HandlersChain{chain.JwtLoose()}
}

func (s *looseSrv) ProjectList(req *web.ProjectListReq) (*web.ProjectListResp, error) {
	if !conf.ProjectsEnabled() {
		return nil, web.ErrProjectsDisabled
	}
	projects, total, err := s.Ds.ListProjects(req.User, req.Keyword, req.Tag, req.Followed, (req.Page-1)*req.PageSize, req.PageSize)
	if err != nil {
		logrus.Errorf("Ds.ListProjects err: %s", err)
		return nil, web.ErrGetProjectsFailed
	}
	return (*web.ProjectListResp)(joint.PageRespFrom(projects, req.Page, req.PageSize, total)), nil
}

func (s *looseSrv) ProjectDetail(req *web.ProjectDetailReq) (*web.ProjectDetailResp, error) {
	if !conf.ProjectsEnabled() {
		return nil, web.ErrProjectsDisabled
	}
	project, err := s.Ds.GetProject(req.User, req.ID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, web.ErrProjectNotExist
		}
		logrus.Errorf("Ds.GetProject err: %s", err)
		return nil, web.ErrGetProjectsFailed
	}
	return &web.ProjectDetailResp{Project: project}, nil
}

func (s *looseSrv) Timeline(req *web.TimelineReq) (*web.TimelineResp, error) {
	limit, offset := req.PageSize, (req.Page-1)*req.PageSize
	if req.Query == "" && req.Type == "search" {
		return s.getIndexTweets(req, limit, offset)
	}
	q := &core.QueryReq{
		Query: req.Query,
		Type:  core.SearchType(req.Type),
	}
	res, err := s.Ts.Search(req.User, q, offset, limit)
	if err != nil {
		logrus.Errorf("Ts.Search err: %s", err)
		return nil, web.ErrGetPostsFailed
	}
	// Defense in depth: never enrich or return search hits that are not
	// approved or that the viewer may not read, even if an index or adapter
	// returns a stale document.
	visible := make([]*ms.PostFormated, 0, len(res.Items))
	for _, post := range res.Items {
		if !searchindex.SearchResultAllowed(post) || !s.CanViewTweet(req.User, post) {
			continue
		}
		visible = append(visible, post)
	}
	if removed := len(res.Items) - len(visible); removed > 0 {
		res.Total -= int64(removed)
		if res.Total < 0 {
			res.Total = 0
		}
	}
	posts, err := s.Ds.RevampPosts(visible)
	if err != nil {
		logrus.Errorf("Ds.RevampPosts err: %s", err)
		return nil, web.ErrGetPostsFailed
	}
	userId := int64(-1)
	if req.User != nil {
		userId = req.User.ID
	}
	if err := s.PrepareTweets(userId, posts); err != nil {
		logrus.Errorf("timeline occurs error[2]: %s", err)
		return nil, web.ErrGetPostsFailed
	}
	resp := joint.PageRespFrom(posts, req.Page, req.PageSize, res.Total)
	return &web.TimelineResp{
		CachePageResp: joint.CachePageResp{
			Data: resp,
		},
	}, nil
}

func (s *looseSrv) getIndexTweets(req *web.TimelineReq, limit int, offset int) (res *web.TimelineResp, err error) {
	// 尝试直接从缓存中获取数据
	key, ok := "", false
	if res, key, ok = s.indexTweetsFromCache(req, limit, offset); ok {
		// logrus.Debugf("getIndexTweets from cache key:%s", key)
		return
	}
	var (
		posts []*ms.Post
		total int64
		xerr  error
	)
	switch req.Style {
	case web.StyleTweetsFollowing:
		if req.User != nil {
			posts, total, xerr = s.Ds.ListFollowingTweets(req.User.ID, limit, offset)
		} else {
			// return nil, web.ErrGetPostsNilUser
			// 宽松处理，前端退出登录后马上获取动态列表，可能错误走到这里
			posts, total, xerr = s.Ds.ListIndexNewestTweets(limit, offset)
		}
	case web.StyleTweetsNewest:
		posts, total, xerr = s.Ds.ListIndexNewestTweets(limit, offset)
	case web.StyleTweetsHots:
		posts, total, xerr = s.Ds.ListIndexHotsTweets(limit, offset)
	default:
		return nil, web.ErrGetPostsUnknowStyle
	}
	if xerr != nil {
		logrus.Errorf("getIndexTweets occurs error[1]: %s", xerr)
		return nil, web.ErrGetPostFailed
	}
	postsFormated, verr := s.Ds.MergePosts(posts)
	if verr != nil {
		logrus.Errorf("getIndexTweets in merge posts occurs error: %s", verr)
		return nil, web.ErrGetPostFailed
	}
	userId := int64(-1)
	if req.User != nil {
		userId = req.User.ID
	}
	if err := s.PrepareTweets(userId, postsFormated); err != nil {
		logrus.Errorf("getIndexTweets occurs error[2]: %s", err)
		return nil, web.ErrGetPostsFailed
	}
	resp := joint.PageRespFrom(postsFormated, req.Page, req.PageSize, total)
	// 缓存处理
	base.OnCacheRespEvent(s.ac, key, resp, s.idxTweetsExpire)
	return &web.TimelineResp{
		CachePageResp: joint.CachePageResp{
			Data: resp,
		},
	}, nil
}

func (s *looseSrv) indexTweetsFromCache(req *web.TimelineReq, limit int, offset int) (res *web.TimelineResp, key string, ok bool) {
	username := "_"
	if req.User != nil {
		username = req.User.Username
	}
	switch req.Style {
	case web.StyleTweetsFollowing:
		key = fmt.Sprintf("%s%s:%d:%d", s.prefixIdxTweetsFollowing, username, offset, limit)
	case web.StyleTweetsNewest:
		key = fmt.Sprintf("%s%s:%d:%d", s.prefixIdxTweetsNewest, username, offset, limit)
	case web.StyleTweetsHots:
		key = fmt.Sprintf("%s%s:%d:%d", s.prefixIdxTweetsHots, username, offset, limit)
	default:
		return
	}
	key, data := cache.GetAvatarSnapshot(s.ac, key)
	if len(data) != 0 {
		ok, res = true, &web.TimelineResp{
			CachePageResp: joint.CachePageResp{
				JsonResp: data,
			},
		}
	}
	return
}

func (s *looseSrv) tweetCommentsFromCache(req *web.TweetCommentsReq, limit int, offset int) (res *web.TweetCommentsResp, key string, ok bool) {
	key = fmt.Sprintf("%s%d:%s:%d:%d", s.prefixTweetComment, req.TweetId, req.Style, limit, offset)
	key, data := cache.GetAvatarSnapshot(s.ac, key)
	if len(data) != 0 {
		ok, res = true, &web.TweetCommentsResp{
			CachePageResp: joint.CachePageResp{
				JsonResp: data,
			},
		}
	}
	return
}

func (s *looseSrv) GetUserTweets(req *web.GetUserTweetsReq) (res *web.GetUserTweetsResp, err error) {
	user, xerr := s.RelationTypFrom(req.User, req.Username)
	if xerr != nil {
		return nil, web.ErrNoExistUsername
	}
	// 尝试直接从缓存中获取数据
	key, ok := "", false
	if res, key, ok = s.userTweetsFromCache(req, user); ok {
		// logrus.Debugf("GetUserTweets from cache key:%s", key)
		return
	}
	// 缓存获取未成功，只能查库了
	switch req.Style {
	case web.UserPostsStyleComment, web.UserPostsStyleMedia:
		res, err = s.listUserTweets(req, user)
	case web.UserPostsStyleHighlight:
		res, err = s.getUserPostTweets(req, user, true)
	case web.UserPostsStyleStar:
		res, err = s.getUserStarTweets(req, user)
	case web.UserPostsStylePost:
		fallthrough
	default:
		res, err = s.getUserPostTweets(req, user, false)
	}
	// 缓存处理
	if err == nil && req.Style != web.UserPostsStyleStar {
		base.OnCacheRespEvent(s.ac, key, res.Data, s.userTweetsExpire)
	}
	return
}

func (s *looseSrv) userTweetsFromCache(req *web.GetUserTweetsReq, user *cs.VistUser) (res *web.GetUserTweetsResp, key string, ok bool) {
	switch req.Style {
	case web.UserPostsStylePost, web.UserPostsStyleHighlight, web.UserPostsStyleMedia:
		key = fmt.Sprintf("%s%d:%s:%s:%d:%d", s.prefixUserTweets, user.UserId, req.Style, user.RelTyp, req.Page, req.PageSize)
	case web.UserPostsStyleStar:
		// Visibility changes immediately on unfollow/moderation/permission updates.
		return nil, "", false
	default:
		meName := "_"
		if user.RelTyp != cs.RelationGuest {
			meName = req.User.Username
		}
		key = fmt.Sprintf("%s%d:%s:%s:%d:%d", s.prefixUserTweets, user.UserId, req.Style, meName, req.Page, req.PageSize)
	}
	key, data := cache.GetAvatarSnapshot(s.ac, key)
	if len(data) != 0 {
		ok, res = true, &web.GetUserTweetsResp{
			CachePageResp: joint.CachePageResp{
				JsonResp: data,
			},
		}
	}
	return
}

func (s *looseSrv) getUserStarTweets(req *web.GetUserTweetsReq, user *cs.VistUser) (*web.GetUserTweetsResp, error) {
	stars, totalRows, err := s.Ds.ListUserStarTweets(user, req.User, req.PageSize, (req.Page-1)*req.PageSize)
	if err != nil {
		logrus.Errorf("getUserStarTweets err[1]: %s", err)
		return nil, web.ErrGetStarsFailed
	}
	var posts []*ms.Post
	for _, star := range stars {
		if star.Post != nil {
			posts = append(posts, star.Post)
		}
	}
	postsFormated, err := s.Ds.MergePosts(posts)
	if err != nil {
		logrus.Errorf("Ds.MergePosts err: %s", err)
		return nil, web.ErrGetStarsFailed
	}
	userId := int64(-1)
	if req.User != nil {
		userId = req.User.ID
	}
	if err := s.PrepareTweets(userId, postsFormated); err != nil {
		logrus.Errorf("getUserStarTweets err[2]: %s", err)
		return nil, web.ErrGetPostsFailed
	}
	resp := joint.PageRespFrom(postsFormated, req.Page, req.PageSize, totalRows)
	return &web.GetUserTweetsResp{
		CachePageResp: joint.CachePageResp{
			Data: resp,
		},
	}, nil
}

func (s *looseSrv) listUserTweets(req *web.GetUserTweetsReq, user *cs.VistUser) (*web.GetUserTweetsResp, error) {
	var (
		tweets []*ms.Post
		total  int64
		err    error
	)
	if req.Style == web.UserPostsStyleComment {
		tweets, total, err = s.Ds.ListUserCommentTweets(user, req.PageSize, (req.Page-1)*req.PageSize)
	} else if req.Style == web.UserPostsStyleMedia {
		tweets, total, err = s.Ds.ListUserMediaTweets(user, req.PageSize, (req.Page-1)*req.PageSize)
	} else {
		logrus.Errorf("s.listUserTweets unknow style[1]: %s", req.Style)
		return nil, web.ErrGetPostsFailed
	}
	if err != nil {
		logrus.Errorf("s.listUserTweets err[2]: %s", err)
		return nil, web.ErrGetPostsFailed
	}
	postsFormated, err := s.Ds.MergePosts(tweets)
	if err != nil {
		logrus.Errorf("s.listUserTweets err[3]: %s", err)
		return nil, web.ErrGetPostsFailed
	}
	userId := int64(-1)
	if req.User != nil {
		userId = req.User.ID
	}
	if err := s.PrepareTweets(userId, postsFormated); err != nil {
		logrus.Errorf("s.listUserTweets err[4]: %s", err)
		return nil, web.ErrGetPostsFailed
	}
	resp := joint.PageRespFrom(postsFormated, req.Page, req.PageSize, total)
	return &web.GetUserTweetsResp{
		CachePageResp: joint.CachePageResp{
			Data: resp,
		},
	}, nil
}

func (s *looseSrv) getUserPostTweets(req *web.GetUserTweetsReq, user *cs.VistUser, isHighlight bool) (*web.GetUserTweetsResp, error) {
	style := cs.StyleUserTweetsGuest
	switch user.RelTyp {
	case cs.RelationAdmin:
		style = cs.StyleUserTweetsAdmin
	case cs.RelationSelf:
		style = cs.StyleUserTweetsSelf
	case cs.RelationFriend:
		style = cs.StyleUserTweetsFriend
	case cs.RelationFollowing:
		style = cs.StyleUserTweetsFollowing
	case cs.RelationGuest:
		fallthrough
	default:
		// nothing
	}
	posts, total, err := s.Ds.ListUserTweets(user.UserId, style, isHighlight, req.PageSize, (req.Page-1)*req.PageSize)
	if err != nil {
		logrus.Errorf("s.GetTweetList error[1]: %s", err)
		return nil, web.ErrGetPostsFailed
	}
	postsFormated, xerr := s.Ds.MergePosts(posts)
	if xerr != nil {
		logrus.Errorf("s.GetTweetList error[2]: %s", err)
		return nil, web.ErrGetPostsFailed
	}
	userId := int64(-1)
	if req.User != nil {
		userId = req.User.ID
	}
	if err := s.PrepareTweets(userId, postsFormated); err != nil {
		logrus.Errorf("s.GetTweetList error[3]: %s", err)
		return nil, web.ErrGetPostsFailed
	}
	resp := joint.PageRespFrom(postsFormated, req.Page, req.PageSize, total)
	return &web.GetUserTweetsResp{
		CachePageResp: joint.CachePageResp{
			Data: resp,
		},
	}, nil
}

func (s *looseSrv) GetUserProfile(req *web.GetUserProfileReq) (*web.GetUserProfileResp, error) {
	ctx := req.RequestContext
	if ctx == nil {
		ctx = context.Background()
	}
	githubID, err := s.Ds.PublicUserGitHubID(ctx, req.Username)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, web.ErrNoExistUsername
	}
	if err != nil {
		return nil, xerror.ServerError
	}
	he, err := s.Ds.UserProfileByName(req.Username)
	if err != nil {
		logrus.Errorf("looseSrv.GetUserProfile occurs error[1]: %s", err)
		return nil, web.ErrNoExistUsername
	}
	currentUser, err := s.Ds.GetUserByID(he.ID)
	if err != nil || !publicAccountOpen(currentUser) || currentUser.Username != req.Username {
		return nil, web.ErrNoExistUsername
	}
	isFollowing := false
	if req.User != nil {
		isFollowing = s.Ds.IsFollow(req.User.ID, he.ID)
	}
	follows, followings, err := s.Ds.GetFollowCount(he.ID)
	if err != nil {
		return nil, web.ErrGetPostsFailed
	}
	return &web.GetUserProfileResp{
		ID:           he.ID,
		Nickname:     currentUser.Nickname,
		Username:     currentUser.Username,
		Status:       currentUser.Status,
		Avatar:       currentUser.AvatarURL(),
		IsAdmin:      currentUser.HasPermission("user.manage"),
		Roles:        currentUser.RoleList(),
		Identity:     currentUser.DisplayIdentity(),
		IsFollowing:  isFollowing,
		CreatedOn:    he.CreatedOn,
		Follows:      follows,
		Followings:   followings,
		TweetsCount:  he.TweetsCount,
		GitHubLinked: githubID > 0,
	}, nil
}

func (s *looseSrv) TopicList(req *web.TopicListReq) (*web.TopicListResp, error) {
	var (
		tags, extralTags cs.TagList
		err              error
	)
	num := req.Num
	switch req.Type {
	case web.TagTypeHot:
		tags, err = s.Ds.GetHotTags(req.Uid, num, 0)
	case web.TagTypeNew:
		tags, err = s.Ds.GetNewestTags(req.Uid, num, 0)
	case web.TagTypeFollow:
		tags, err = s.Ds.GetFollowTags(req.Uid, false, num, 0)
	case web.TagTypePin:
		tags, err = s.Ds.GetFollowTags(req.Uid, true, num, 0)
	case web.TagTypeHotExtral:
		extralNum := req.ExtralNum
		if extralNum <= 0 {
			extralNum = num
		}
		tags, err = s.Ds.GetHotTags(req.Uid, num, 0)
		if err == nil {
			extralTags, err = s.Ds.GetFollowTags(req.Uid, false, extralNum, 0)
		}
	default:
		// TODO: return good error
		err = web.ErrGetPostTagsFailed
	}
	if err != nil {
		return nil, web.ErrGetPostTagsFailed
	}
	return &web.TopicListResp{
		Topics:       tags,
		ExtralTopics: extralTags,
	}, nil
}

func (s *looseSrv) TweetComments(req *web.TweetCommentsReq) (res *web.TweetCommentsResp, err error) {
	limit, offset := req.PageSize, (req.Page-1)*req.PageSize
	// 越权修复: 私密/好友/关注/未过审帖子的评论不可被任意读取(与TweetDetail同口径)
	post, err := s.Ds.GetPostByID(req.TweetId)
	if err != nil {
		logrus.Errorf("looseSrv.TweetComments get post err: %s", err)
		return nil, web.ErrGetPostFailed
	}
	if !s.CanViewTweet(req.User, post) {
		return nil, web.ErrNoPermission
	}
	// 仅游客走缓存: 缓存键不含用户身份，登录用户的点赞状态(IsThumbsUp/Down)直接查库，避免跨用户串页
	key, ok := "", false
	if req.Uid <= 0 {
		if res, key, ok = s.tweetCommentsFromCache(req, limit, offset); ok {
			logrus.Debugf("looseSrv.TweetComments from cache key:%s", key)
			return
		}
	}

	// 评论审核可见范围: 审核员全部/作者见本人待审/其余仅过审(与GetComments同口径)
	viewerIsAuditor := req.User != nil && req.User.HasPermission("audit.view_all")

	comments, totalRows, xerr := s.Ds.GetComments(req.TweetId, req.Style.ToInnerValue(), req.Uid, viewerIsAuditor, limit, offset)
	if xerr != nil {
		logrus.Errorf("looseSrv.TweetComments occurs error[1]: %s", xerr)
		return nil, web.ErrGetCommentsFailed
	}

	userIDs := []int64{}
	commentIDs := []int64{}
	for _, comment := range comments {
		userIDs = append(userIDs, comment.UserID)
		commentIDs = append(commentIDs, comment.ID)
	}

	users, xerr := s.Ds.GetUsersByIDs(userIDs)
	if xerr != nil {
		logrus.Errorf("looseSrv.TweetComments occurs error[2]: %s", xerr)
		return nil, web.ErrGetCommentsFailed
	}

	contents, xerr := s.Ds.GetCommentContentsByIDs(commentIDs)
	if xerr != nil {
		logrus.Errorf("looseSrv.TweetComments occurs error[3]: %s", xerr)
		return nil, web.ErrGetCommentsFailed
	}
	// 存库是对象键, 返回前展开 (#227); 文字段落不受影响
	dbr.FormatCommentContents(contents)

	replies, xerr := s.Ds.GetCommentRepliesByID(commentIDs, req.Uid, viewerIsAuditor)
	if xerr != nil {
		logrus.Errorf("looseSrv.TweetComments occurs error[4]: %s", xerr)
		return nil, web.ErrGetCommentsFailed
	}

	var commentThumbs, replyThumbs cs.CommentThumbsMap
	if req.Uid > 0 {
		commentThumbs, replyThumbs, xerr = s.Ds.GetCommentThumbsMap(req.Uid, req.TweetId)
		if xerr != nil {
			logrus.Errorf("looseSrv.TweetComments occurs error[5]: %s", xerr)
			return nil, web.ErrGetCommentsFailed
		}
	}

	replyMap := make(map[int64][]*dbr.CommentReplyFormated)
	if len(replyThumbs) > 0 {
		for _, reply := range replies {
			if thumbs, exist := replyThumbs[reply.ID]; exist {
				reply.IsThumbsUp, reply.IsThumbsDown = thumbs.IsThumbsUp, thumbs.IsThumbsDown
			}
			replyMap[reply.CommentID] = append(replyMap[reply.CommentID], reply)
		}
	} else {
		for _, reply := range replies {
			replyMap[reply.CommentID] = append(replyMap[reply.CommentID], reply)
		}
	}

	commentsFormated := []*ms.CommentFormated{}
	for _, comment := range comments {
		commentFormated := comment.Format()
		if thumbs, exist := commentThumbs[comment.ID]; exist {
			commentFormated.IsThumbsUp, commentFormated.IsThumbsDown = thumbs.IsThumbsUp, thumbs.IsThumbsDown
		}
		for _, content := range contents {
			if content.CommentID == comment.ID {
				commentFormated.Contents = append(commentFormated.Contents, content)
			}
		}
		if replySlice, exist := replyMap[commentFormated.ID]; exist {
			commentFormated.Replies = replySlice
		}
		for _, user := range users {
			if user.ID == comment.UserID {
				commentFormated.User = user.Format()
			}
		}
		if commentFormated.User == nil {
			// 作者用户已不存在时填充占位 避免前端空指针
			commentFormated.User = ms.GhostUserFormated
		}
		commentsFormated = append(commentsFormated, commentFormated)
	}
	resp := joint.PageRespFrom(commentsFormated, req.Page, req.PageSize, totalRows)
	// 缓存处理(仅游客结果入缓存，见函数开头说明)
	if req.Uid <= 0 {
		base.OnCacheRespEvent(s.ac, key, resp, s.tweetCommentsExpire)
	}
	return &web.TweetCommentsResp{
		CachePageResp: joint.CachePageResp{
			Data: resp,
		},
	}, nil
}

func (s *looseSrv) TweetDetail(req *web.TweetDetailReq) (*web.TweetDetailResp, error) {
	post, err := s.Ds.GetPostByID(req.TweetId)
	if err != nil {
		return nil, web.ErrGetPostFailed
	}
	// 检测访问权限: 统一走 CanViewTweet(关闭手写switch的重复实现, 与其它读入口同口径)
	// 作者/管理员/审核员直接可见; 其余要求已过审且满足可见性(公开 / 关注可见=已关注作者),
	// 私密/好友及未知可见性一律拒绝 —— 同时关闭上方 "TODO: 提到最前面去检测"
	if !s.CanViewTweet(req.User, post) {
		return nil, web.ErrNoPermission
	}
	postContents, err := s.Ds.GetPostContentsByIDs([]int64{post.ID})
	if err != nil {
		return nil, web.ErrGetPostFailed
	}
	users, err := s.Ds.GetUsersByIDs([]int64{post.UserID})
	if err != nil {
		return nil, web.ErrGetPostFailed
	}
	// 数据整合
	postFormated := post.Format()
	for _, user := range users {
		postFormated.User = user.Format()
	}
	if postFormated.User == nil {
		// 作者用户已不存在时填充占位 避免前端空指针
		postFormated.User = ms.GhostUserFormated
	}
	for _, content := range postContents {
		if content.PostID == post.ID {
			postFormated.Contents = append(postFormated.Contents, content.Format())
		}
	}
	if err = s.PrepareTweet(req.User, postFormated); err != nil {
		return nil, web.ErrGetPostFailed
	}
	return (*web.TweetDetailResp)(postFormated), nil
}

func newLooseSrv(s *base.DaoServant, ac core.AppCache) *looseSrv {
	var userTweetsExpire, idxTweetsExpire, tweetCommentsExpire int64
	if cs := conf.CacheSetting; cs != nil {
		userTweetsExpire = cs.UserTweetsExpire
		idxTweetsExpire = cs.IndexTweetsExpire
		tweetCommentsExpire = cs.TweetCommentsExpire
	}
	return &looseSrv{
		DaoServant:               s,
		ac:                       ac,
		githubProfiles:           newPublicGitHubProfiles(githubnet.PublicClient()),
		userTweetsExpire:         userTweetsExpire,
		idxTweetsExpire:          idxTweetsExpire,
		tweetCommentsExpire:      tweetCommentsExpire,
		prefixUserTweets:         conf.PrefixUserTweets,
		prefixIdxTweetsNewest:    conf.PrefixIdxTweetsNewest,
		prefixIdxTweetsHots:      conf.PrefixIdxTweetsHots,
		prefixIdxTweetsFollowing: conf.PrefixIdxTweetsFollowing,
		prefixTweetComment:       conf.PrefixTweetComment,
	}
}
