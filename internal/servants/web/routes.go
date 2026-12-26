// Copyright 2022 ROC. All rights reserved.
// Use of this source code is governed by a MIT style
// license that can be found in the LICENSE file.

package web

import (
	"net/http"

	"github.com/BZYA-Community/WebsiteCore/internal/conf"
	"github.com/gin-gonic/gin"
)

// servant is the request binding and rendering contract shared by all web
// servants. Every servant embeds either *base.DaoServant or *base.BaseServant,
// which provide these methods through httpx.Servant.
type servant interface {
	Bind(*gin.Context, any) error
	Render(*gin.Context, any, error)
}

// route describes one Gin endpoint.
type route struct {
	method  string
	path    string
	chain   gin.HandlersChain
	handler gin.HandlerFunc
}

// routeGroup binds a set of routes to the middleware of one servant.
//
// policy marks groups protected by chain.Authorize: every route in such a
// group must have an entry in chain's route policy table.
type routeGroup struct {
	name    string
	policy  bool
	chain   func() gin.HandlersChain
	enabled func() bool
	routes  []route
}

type webServants struct {
	communityLoose *communityLooseSrv
	communityPriv  *communityPrivSrv
	columnsLoose   *columnsLooseSrv
	columnsPriv    *columnsPrivSrv
	identity       *identitySrv
	admin          *adminSrv
	audit          *auditSrv
	core           *coreSrv
	courseLoose    *courseLooseSrv
	coursePriv     *coursePrivSrv
	courseAdmin    *courseAdminSrv
	chat           *chatSrv
	relax          *relaxSrv
	loose          *looseSrv
	priv           *privSrv
	pub            *pubSrv
	trends         *trendsSrv
	followship     *followshipSrv
	site           *siteSrv
}

// routeGroups is the single route table for the /v1 API. Course groups carry a
// feature gate because their routes are only served when courses are enabled.
func (s *webServants) routeGroups() []routeGroup {
	return []routeGroup{
		{name: "communityLoose", policy: true, chain: s.communityLoose.Chain, routes: communityLooseRoutes(s.communityLoose)},
		{name: "communityPriv", policy: true, chain: s.communityPriv.Chain, routes: communityPrivRoutes(s.communityPriv)},
		{name: "columnsLoose", policy: true, chain: s.columnsLoose.Chain, routes: columnsLooseRoutes(s.columnsLoose)},
		{name: "columnsPriv", policy: true, chain: s.columnsPriv.Chain, routes: columnsPrivRoutes(s.columnsPriv)},
		{name: "identity", chain: s.identity.Chain, routes: identityRoutes(s.identity)},
		{name: "admin", policy: true, chain: s.admin.Chain, routes: adminRoutes(s.admin)},
		{name: "audit", policy: true, chain: s.audit.Chain, routes: auditRoutes(s.audit)},
		{name: "core", policy: true, chain: s.core.Chain, routes: coreRoutes(s.core)},
		{name: "courseLoose", policy: true, chain: s.courseLoose.Chain, enabled: conf.CoursesEnabled, routes: courseLooseRoutes(s.courseLoose)},
		{name: "coursePriv", policy: true, chain: s.coursePriv.Chain, enabled: conf.CoursesEnabled, routes: coursePrivRoutes(s.coursePriv)},
		{name: "courseAdmin", policy: true, chain: s.courseAdmin.Chain, enabled: conf.CoursesEnabled, routes: courseAdminRoutes(s.courseAdmin)},
		{name: "chat", policy: true, chain: s.chat.Chain, routes: chatRoutes(s.chat)},
		{name: "relax", policy: true, chain: s.relax.Chain, routes: relaxRoutes(s.relax)},
		{name: "loose", policy: true, chain: s.loose.Chain, routes: looseRoutes(s.loose)},
		{name: "priv", policy: true, chain: s.priv.Chain, routes: privRoutes(s.priv)},
		{name: "pub", chain: nil, routes: pubRoutes(s.pub)},
		{name: "trends", policy: true, chain: s.trends.Chain, routes: trendsRoutes(s.trends)},
		{name: "followship", policy: true, chain: s.followship.Chain, routes: followshipRoutes(s.followship)},
		{name: "site", chain: nil, routes: siteRoutes(s.site)},
	}
}

// registerRoutes registers all enabled route groups on e.
func (s *webServants) registerRoutes(e *gin.Engine) {
	for _, group := range s.routeGroups() {
		if group.enabled != nil && !group.enabled() {
			continue
		}
		registerRouteGroup(e, group)
	}
}

func registerRouteGroup(e *gin.Engine, group routeGroup) {
	var middlewares gin.HandlersChain
	if group.chain != nil {
		middlewares = group.chain()
	}
	for _, r := range group.routes {
		handlers := make(gin.HandlersChain, 0, len(middlewares)+len(r.chain)+1)
		handlers = append(handlers, middlewares...)
		handlers = append(handlers, r.chain...)
		handlers = append(handlers, r.handler)
		e.Handle(r.method, r.path, handlers...)
	}
}

func withChain(r route, chain ...gin.HandlerFunc) route {
	r.chain = append(gin.HandlersChain{}, chain...)
	return r
}

func get[Req, Resp any](s servant, path string, fn func(*Req) (*Resp, error)) route {
	return route{method: http.MethodGet, path: path, handler: handle(s, fn)}
}

func getErr[Req any](s servant, path string, fn func(*Req) error) route {
	return route{method: http.MethodGet, path: path, handler: handleErr(s, fn)}
}

func getNoReq[Resp any](s servant, path string, fn func() (*Resp, error)) route {
	return route{method: http.MethodGet, path: path, handler: handleNoReq(s, fn)}
}

func post[Req, Resp any](s servant, path string, fn func(*Req) (*Resp, error)) route {
	return route{method: http.MethodPost, path: path, handler: handle(s, fn)}
}

func postErr[Req any](s servant, path string, fn func(*Req) error) route {
	return route{method: http.MethodPost, path: path, handler: handleErr(s, fn)}
}

func deleteErr[Req any](s servant, path string, fn func(*Req) error) route {
	return route{method: http.MethodDelete, path: path, handler: handleErr(s, fn)}
}

func handle[Req, Resp any](s servant, fn func(*Req) (*Resp, error)) gin.HandlerFunc {
	return func(c *gin.Context) {
		if requestCanceled(c) {
			return
		}
		req := new(Req)
		if err := bindRequest(c, s, req); err != nil {
			s.Render(c, nil, err)
			return
		}
		resp, err := fn(req)
		renderResponse(c, s, resp, err)
	}
}

func handleErr[Req any](s servant, fn func(*Req) error) gin.HandlerFunc {
	return func(c *gin.Context) {
		if requestCanceled(c) {
			return
		}
		req := new(Req)
		if err := bindRequest(c, s, req); err != nil {
			s.Render(c, nil, err)
			return
		}
		s.Render(c, nil, fn(req))
	}
}

func handleNoReq[Resp any](s servant, fn func() (*Resp, error)) gin.HandlerFunc {
	return func(c *gin.Context) {
		if requestCanceled(c) {
			return
		}
		resp, err := fn()
		renderResponse(c, s, resp, err)
	}
}

func bindRequest(c *gin.Context, s servant, req any) error {
	if b, ok := req.(interface{ Bind(*gin.Context) error }); ok {
		return b.Bind(c)
	}
	return s.Bind(c, req)
}

func renderResponse(c *gin.Context, s servant, resp any, err error) {
	if err != nil {
		s.Render(c, nil, err)
		return
	}
	if r, ok := resp.(interface{ Render(*gin.Context) }); ok {
		r.Render(c)
		return
	}
	s.Render(c, resp, nil)
}

func requestCanceled(c *gin.Context) bool {
	select {
	case <-c.Request.Context().Done():
		return true
	default:
		return false
	}
}

func adminRoutes(s *adminSrv) []route {
	return []route{
		postErr(s, "/v1/admin/user/delete", s.AdminUserDelete),
		get(s, "/v1/admin/identity/logs", s.ListIdentityLogs),
		postErr(s, "/v1/admin/user/identity", s.SetUserIdentityGroups),
		getNoReq(s, "/v1/admin/identity/permissions", s.ListIdentityPermissions),
		deleteErr(s, "/v1/admin/identity/groups", s.DeleteIdentityGroup),
		post(s, "/v1/admin/identity/badge", s.SaveGroupBadge),
		post(s, "/v1/admin/identity/groups", s.SaveIdentityGroup),
		get(s, "/v1/admin/identity/access", s.ManagedAccess),
		getNoReq(s, "/v1/admin/identity/groups", s.ListIdentityGroups),
		get(s, "/v1/admin/user/detail", s.AdminUserDetail),
		get(s, "/v1/admin/user/phones/export", s.AdminUserPhoneExport),
		get(s, "/v1/admin/user/list", s.AdminUserList),
		post(s, "/v1/admin/settings/save", s.SaveSettings),
		getNoReq(s, "/v1/admin/settings/values", s.GetSettingsValues),
		getNoReq(s, "/v1/admin/settings/schema", s.GetSettingsSchema),
		post(s, "/v1/admin/site/profile", s.UpdateSiteSettings),
		getNoReq(s, "/v1/admin/site/profile", s.GetSiteSettings),
		get(s, "/v1/admin/site/status", s.SiteInfo),
		postErr(s, "/v1/admin/user/status", s.ChangeUserStatus),
	}
}

func auditRoutes(s *auditSrv) []route {
	return []route{
		get(s, "/v1/admin/audit/logs", s.ListAuditLogs),
		postErr(s, "/v1/admin/audit/avatar", s.AuditAvatarAction),
		get(s, "/v1/admin/audit/avatars", s.ListAuditAvatars),
		postErr(s, "/v1/admin/audit/profile", s.AuditProfileAction),
		get(s, "/v1/admin/audit/profiles", s.ListAuditProfiles),
		postErr(s, "/v1/admin/audit/nickname", s.AuditNicknameAction),
		get(s, "/v1/admin/audit/nicknames", s.ListAuditNicknames),
		postErr(s, "/v1/admin/audit/comment", s.AuditCommentAction),
		get(s, "/v1/admin/audit/comments", s.ListAuditComments),
		postErr(s, "/v1/admin/audit/post", s.AuditPostAction),
		get(s, "/v1/admin/audit/posts", s.ListAuditPosts),
		get(s, "/v1/admin/audit/history", s.ReviewHistory),
		get(s, "/v1/admin/audit/statistics", s.ReviewStatistics),
	}
}

func chatRoutes(s *chatSrv) []route {
	return []route{
		post(s, "/v1/user/chat/send", s.SendChatMessage),
		get(s, "/v1/user/chat/history", s.GetChatHistory),
		get(s, "/v1/user/chat/contacts", s.GetChatContacts),
	}
}

func columnsLooseRoutes(s *columnsLooseSrv) []route {
	return []route{
		get(s, "/v1/column/comments", s.ColumnComments),
		get(s, "/v1/column/entries", s.ColumnEntries),
		get(s, "/v1/column", s.Column),
		get(s, "/v1/columns", s.Columns),
		get(s, "/v1/column/attachment", s.ColumnAttachment),
	}
}

func columnsPrivRoutes(s *columnsPrivSrv) []route {
	return []route{
		postErr(s, "/v1/admin/audit/column", s.DecideColumnReview),
		get(s, "/v1/admin/audit/columns", s.ColumnReviews),
		postErr(s, "/v1/column/comment/action", s.ColumnCommentAction),
		post(s, "/v1/column/comment", s.CreateColumnComment),
		postErr(s, "/v1/column/entries", s.SetColumnEntries),
		postErr(s, "/v1/column/action", s.ColumnAction),
		post(s, "/v1/column/submit", s.SubmitColumn),
		get(s, "/v1/column/returned/attachment", s.ColumnReturnedAttachment),
		get(s, "/v1/column/returned", s.ColumnReturned),
		get(s, "/v1/column/submission", s.ColumnSubmission),
	}
}

func communityLooseRoutes(s *communityLooseSrv) []route {
	return []route{
		get(s, "/v1/community/person", s.Person),
		get(s, "/v1/community/feed", s.Feed),
		get(s, "/v1/course/checkpoints", s.CourseChecks),
		get(s, "/v1/community/programs", s.Programs),
		get(s, "/v1/community/labels", s.Labels),
	}
}

func communityPrivRoutes(s *communityPrivSrv) []route {
	return []route{
		post(s, "/v1/community/wallet", s.WalletAction),
		get(s, "/v1/community/wallet", s.Wallet),
		post(s, "/v1/community/feedback", s.Feedback),
		post(s, "/v1/course/answer", s.AnswerCheckpoint),
		post(s, "/v1/admin/course/checkpoint", s.SaveCheckpoint),
		post(s, "/v1/admin/course/edition", s.PublishEdition),
		get(s, "/v1/admin/course/edition", s.CourseEdition),
		post(s, "/v1/community/participation", s.Participation),
		get(s, "/v1/admin/community/roster", s.ProgramRoster),
		post(s, "/v1/admin/community/program", s.SaveProgram),
		get(s, "/v1/community/submissions", s.MySubmissions),
		get(s, "/v1/community/directory", s.Directory),
		postErr(s, "/v1/community/team/change", s.ChangeTeam),
		get(s, "/v1/community/team", s.Team),
		get(s, "/v1/community/updates", s.Updates),
		get(s, "/v1/community/dashboard", s.Dashboard),
		postErr(s, "/v1/course/library", s.ChangeLibrary),
		post(s, "/v1/community/profile", s.EditProfile),
		get(s, "/v1/community/profile", s.MyProfile),
		get(s, "/v1/admin/course/materials", s.Materials),
		post(s, "/v1/admin/community/order", s.SettleReward),
		post(s, "/v1/community/redeem", s.RedeemReward),
		post(s, "/v1/admin/community/reward", s.SaveReward),
		get(s, "/v1/admin/community/rewards", s.ManageRewards),
		get(s, "/v1/community/rewards", s.Rewards),
		post(s, "/v1/admin/community/label", s.SaveLabel),
		post(s, "/v1/admin/community/report", s.ResolveReport),
		get(s, "/v1/admin/community/reports", s.Reports),
		post(s, "/v1/community/report", s.ReportContent),
		get(s, "/v1/admin/audit/manual", s.ManualReview),
	}
}

func coreRoutes(s *coreSrv) []route {
	return []route{
		get(s, "/v1/post/collection", s.TweetCollectionStatus),
		get(s, "/v1/post/star", s.TweetStarStatus),
		get(s, "/v1/suggest/tags", s.SuggestTags),
		get(s, "/v1/suggest/users", s.SuggestUsers),
		post(s, "/v1/user/avatar", s.ChangeAvatar),
		postErr(s, "/v1/user/nickname", s.ChangeNickname),
		postErr(s, "/v1/user/password", s.ChangePassword),
		postErr(s, "/v1/user/contact/verify", s.VerifyContactCode),
		postErr(s, "/v1/user/contact/code", s.SendContactCode),
		postErr(s, "/v1/user/phone", s.UserPhoneBind),
		get(s, "/v1/user/stars", s.GetStars),
		get(s, "/v1/user/collections", s.GetCollections),
		postErr(s, "/v1/user/message/readall", s.ReadAllMessage),
		postErr(s, "/v1/user/message/read", s.ReadMessage),
		get(s, "/v1/user/messages", s.GetMessages),
		get(s, "/v1/user/info", s.GetUserInfo),
		getErr(s, "/v1/sync/index", s.SyncSearchIndex),
	}
}

func courseAdminRoutes(s *courseAdminSrv) []route {
	return []route{
		post(s, "/v1/admin/course/upload/complete", s.CourseUploadComplete),
		post(s, "/v1/admin/course/upload/init", s.CourseUploadInit),
		postErr(s, "/v1/admin/course/lesson/delete", s.DeleteCourseLesson),
		post(s, "/v1/admin/course/lesson/update", s.UpdateCourseLesson),
		post(s, "/v1/admin/course/lesson", s.CreateCourseLesson),
		postErr(s, "/v1/admin/course/delete", s.DeleteCourse),
		postErr(s, "/v1/admin/course/update", s.UpdateCourse),
		post(s, "/v1/admin/course", s.CreateCourse),
		postErr(s, "/v1/admin/course/group/delete", s.DeleteCourseGroup),
		postErr(s, "/v1/admin/course/group/update", s.UpdateCourseGroup),
		post(s, "/v1/admin/course/group", s.CreateCourseGroup),
	}
}

func courseLooseRoutes(s *courseLooseSrv) []route {
	return []route{
		post(s, "/v1/course/play", s.CoursePlay),
		get(s, "/v1/course/video", s.CourseVideo),
		get(s, "/v1/course/comments", s.CourseComments),
		get(s, "/v1/course/attachment", s.CourseAttachment),
		get(s, "/v1/course/lessons", s.CourseLessons),
		get(s, "/v1/course", s.CourseDetail),
		get(s, "/v1/course/list", s.CourseList),
		get(s, "/v1/course/groups", s.CourseGroups),
	}
}

func coursePrivRoutes(s *coursePrivSrv) []route {
	return []route{
		deleteErr(s, "/v1/course/comment/reply", s.DeleteCourseCommentReply),
		post(s, "/v1/course/comment/reply", s.CreateCourseCommentReply),
		deleteErr(s, "/v1/course/comment", s.DeleteCourseComment),
		post(s, "/v1/course/comment", s.CreateCourseComment),
	}
}

func followshipRoutes(s *followshipSrv) []route {
	return []route{
		get(s, "/v1/user/followings", s.ListFollowings),
		get(s, "/v1/user/follows", s.ListFollows),
		postErr(s, "/v1/user/unfollow", s.UnfollowUser),
		postErr(s, "/v1/user/follow", s.FollowUser),
	}
}

func identityRoutes(s *identitySrv) []route {
	return []route{
		get(s, "/v1/identity", s.GetIdentity),
	}
}

func looseRoutes(s *looseSrv) []route {
	return []route{
		get(s, "/v1/project", s.ProjectDetail),
		get(s, "/v1/projects", s.ProjectList),
		get(s, "/v1/post", s.TweetDetail),
		get(s, "/v1/post/comments", s.TweetComments),
		get(s, "/v1/tags", s.TopicList),
		get(s, "/v1/user/github-profile", s.GetUserGitHubProfile),
		get(s, "/v1/user/profile", s.GetUserProfile),
		get(s, "/v1/user/posts", s.GetUserTweets),
		get(s, "/v1/posts", s.Timeline),
	}
}

func privRoutes(s *privSrv) []route {
	return []route{
		postErr(s, "/v1/topic/unfollow", s.UnfollowTopic),
		postErr(s, "/v1/topic/follow", s.FollowTopic),
		post(s, "/v1/topic/pin", s.PinTopic),
		post(s, "/v1/topic/stick", s.StickTopic),
		postErr(s, "/v1/tweet/reply/thumbsdown", s.ThumbsDownTweetReply),
		postErr(s, "/v1/tweet/reply/thumbsup", s.ThumbsUpTweetReply),
		postErr(s, "/v1/tweet/comment/thumbsdown", s.ThumbsDownTweetComment),
		postErr(s, "/v1/tweet/comment/thumbsup", s.ThumbsUpTweetComment),
		deleteErr(s, "/v1/post/comment/reply", s.DeleteCommentReply),
		post(s, "/v1/post/comment/reply", s.CreateCommentReply),
		post(s, "/v1/post/comment/highlight", s.HighlightComment),
		deleteErr(s, "/v1/post/comment", s.DeleteComment),
		post(s, "/v1/post/comment", s.CreateComment),
		post(s, "/v1/post/visibility", s.VisibleTweet),
		post(s, "/v1/post/highlight", s.HighlightTweet),
		post(s, "/v1/post/stick", s.StickTweet),
		post(s, "/v1/post/lock", s.LockTweet),
		post(s, "/v1/post/collection", s.CollectionTweet),
		post(s, "/v1/post/star", s.StarTweet),
		deleteErr(s, "/v1/post", s.DeleteTweet),
		post(s, "/v1/project/unfollow", s.UnfollowProject),
		post(s, "/v1/project/follow", s.FollowProject),
		post(s, "/v1/project/update", s.UpdateProject),
		post(s, "/v1/project", s.CreateProject),
		withChain(post(s, "/v1/post", s.CreateTweet), newPrivChain().ChainCreateTweet()...),
		get(s, "/v1/attachment", s.DownloadAttachment),
		post(s, "/v1/image-host", s.UploadImageHost),
		post(s, "/v1/attachment", s.UploadAttachment),
	}
}

func pubRoutes(s *pubSrv) []route {
	return []route{
		postErr(s, "/v1/captcha", s.SendCaptcha),
		getNoReq(s, "/v1/captcha", s.GetCaptcha),
		post(s, "/v1/auth/register", s.Register),
		post(s, "/v1/auth/login", s.Login),
		getNoReq(s, "/v1/", s.Version),
	}
}

func relaxRoutes(s *relaxSrv) []route {
	return []route{
		withChain(get(s, "/v1/user/msgcount/unread", s.GetUnreadMsgCount), newRelaxChain().ChainGetUnreadMsgCount()...),
	}
}

func siteRoutes(s *siteSrv) []route {
	return []route{
		getNoReq(s, "/v1/site/profile", s.Profile),
		getNoReq(s, "/v1/site/version", s.Version),
	}
}

func trendsRoutes(s *trendsSrv) []route {
	return []route{
		get(s, "/v1/trends/index", s.GetIndexTrends),
	}
}
