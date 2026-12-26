// Copyright 2022 ROC. All rights reserved.
// Use of this source code is governed by a MIT style
// license that can be found in the LICENSE file.

package web

import (
	"net/http"

	"github.com/BZYA-Community/WebsiteCore/internal/conf"
	"github.com/BZYA-Community/WebsiteCore/internal/core"
	"github.com/BZYA-Community/WebsiteCore/internal/servants/base"
	"github.com/BZYA-Community/WebsiteCore/internal/servants/chain"
	"github.com/BZYA-Community/WebsiteCore/internal/sitesetting"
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

// routeGroup binds a set of routes to the middleware of one handler group.
// protected groups are built with protectedGroup, which installs
// chain.Authorize and requires every route in the group to have a policy entry.
type routeGroup struct {
	name       string
	enabled    func() bool
	middleware func() gin.HandlersChain
	routes     []route
	protected  bool
}

func publicGroup(name string, routes []route) routeGroup {
	return routeGroup{name: name, routes: routes}
}

// middlewareGroup adds non-authorizing middleware to its routes. Use
// protectedGroup for routes that must be covered by the authorization policy.
func middlewareGroup(name string, middleware func() gin.HandlersChain, routes []route) routeGroup {
	return routeGroup{name: name, middleware: middleware, routes: routes}
}

// protectedGroup is the only group constructor that installs chain.Authorize;
// the constructor and its route-policy coverage requirement are one fact.
func protectedGroup(name string, middleware func() gin.HandlersChain, routes []route, after ...gin.HandlerFunc) routeGroup {
	return routeGroup{
		name: name,
		middleware: func() gin.HandlersChain {
			var handlers gin.HandlersChain
			if middleware != nil {
				handlers = append(handlers, middleware()...)
			}
			handlers = append(handlers, chain.Authorize())
			return append(handlers, after...)
		},
		routes:    routes,
		protected: true,
	}
}

func enabledWhen(group routeGroup, enabled func() bool) routeGroup {
	group.enabled = enabled
	return group
}

// webRouteDeps are the services needed to build the complete web route table.
type webRouteDeps struct {
	ds            *base.DaoServant
	oss           core.ObjectStorageService
	ac            core.AppCache
	wc            core.WebCache
	settings      *sitesetting.Service
	security      *accountSecurity
	securityData  core.SecurityService
	recoveryCache core.RedisCache
	github        *accountOAuth
	codeberg      *accountOAuth
	irc           *ircLogin
	ops           *opsTools
	messageStore  messageStreamStore
}

// newWebRouteGroups is the single route table for the web service. Course
// groups and direct handlers carry feature gates where routes are optional.
func newWebRouteGroups(d webRouteDeps) []routeGroup {
	communityLoose := &communityLooseSrv{DaoServant: d.ds}
	communityPriv := &communityPrivSrv{DaoServant: d.ds, oss: d.oss}
	columnsLoose := &columnsLooseSrv{DaoServant: d.ds, oss: d.oss}
	columnsPriv := &columnsPrivSrv{DaoServant: d.ds, oss: d.oss}
	identity := &identitySrv{DaoServant: d.ds}
	admin := newAdminSrv(d.ds, d.wc, d.settings)
	audit := newAuditSrv(d.ds, d.oss)
	coreSrv := newCoreSrv(d.ds, d.oss, d.wc, d.security)
	courseLoose := newCourseLooseSrv(d.ds, d.oss)
	coursePriv := newCoursePrivSrv(d.ds, d.oss)
	courseAdmin := newCourseAdminSrv(d.ds, d.oss)
	chat := newChatSrv(d.ds, d.ac)
	relax := newRelaxSrv(d.ds, d.wc)
	loose := newLooseSrv(d.ds, d.ac)
	priv := newPrivSrv(d.ds, d.oss)
	pub := newPubSrv(d.ds, d.security)
	trends := newTrendsSrv(d.ds)
	followship := newFollowshipSrv(d.ds)
	site := newSiteSrv(d.settings, d.security, d.github, d.codeberg, d.irc)

	groups := []routeGroup{
		protectedGroup("communityLoose", communityLoose.Chain, communityLooseRoutes(communityLoose)),
		protectedGroup("communityPriv", communityPriv.Chain, communityPrivRoutes(communityPriv)),
		protectedGroup("columnsLoose", columnsLoose.Chain, columnsLooseRoutes(columnsLoose)),
		protectedGroup("columnsPriv", columnsPriv.Chain, columnsPrivRoutes(columnsPriv)),
		middlewareGroup("identity", identity.Chain, identityRoutes(identity)),
		protectedGroup("admin", admin.Chain, adminRoutes(admin)),
		protectedGroup("audit", audit.Chain, auditRoutes(audit)),
		protectedGroup("core", coreSrv.Chain, coreRoutes(coreSrv)),
		enabledWhen(protectedGroup("courseLoose", courseLoose.Chain, courseLooseRoutes(courseLoose)), conf.CoursesEnabled),
		enabledWhen(protectedGroup("coursePriv", coursePriv.Chain, coursePrivRoutes(coursePriv)), conf.CoursesEnabled),
		enabledWhen(protectedGroup("courseAdmin", courseAdmin.Chain, courseAdminRoutes(courseAdmin)), conf.CoursesEnabled),
		protectedGroup("chat", chat.Chain, chatRoutes(chat)),
		protectedGroup("relax", relax.Chain, relaxRoutes(relax)),
		protectedGroup("loose", loose.Chain, looseRoutes(loose)),
		protectedGroup("priv", priv.Chain, privRoutes(priv), chain.UploadBodyLimit()),
		publicGroup("pub", pubRoutes(pub)),
		protectedGroup("trends", trends.Chain, trendsRoutes(trends)),
		protectedGroup("followship", followship.Chain, followshipRoutes(followship)),
		publicGroup("site", siteRoutes(site)),
	}
	groups = append(groups, writeCaptchaRouteGroups()...)
	groups = append(groups, courseUploadRouteGroups()...)
	groups = append(groups, accountSecurityRouteGroups(d.security, d.securityData, d.recoveryCache)...)
	groups = append(groups, accountOAuthRouteGroups(d.github)...)
	groups = append(groups, accountOAuthRouteGroups(d.codeberg)...)
	groups = append(groups, ircLoginRouteGroups(d.irc)...)
	groups = append(groups, opsToolsRouteGroups(d.ops)...)
	groups = append(groups, messageStreamRouteGroups(d.messageStore)...)
	groups = append(groups, publicMediaRouteGroups(d.oss)...)
	return groups
}

func registerRouteGroup(e *gin.Engine, group routeGroup) {
	var middlewares gin.HandlersChain
	if group.middleware != nil {
		middlewares = group.middleware()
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

func rawRoute(method, path string, handler gin.HandlerFunc) route {
	return route{method: method, path: path, handler: handler}
}

func rawGet(path string, handler gin.HandlerFunc) route {
	return rawRoute(http.MethodGet, path, handler)
}

func rawPost(path string, handler gin.HandlerFunc) route {
	return rawRoute(http.MethodPost, path, handler)
}

func rawPut(path string, handler gin.HandlerFunc) route {
	return rawRoute(http.MethodPut, path, handler)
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
	return handleRequest(s, func(req *Req) (any, error) {
		return fn(req)
	})
}

func handleErr[Req any](s servant, fn func(*Req) error) gin.HandlerFunc {
	return handleRequest(s, func(req *Req) (any, error) {
		return nil, fn(req)
	})
}

func handleRequest[Req any](s servant, fn func(*Req) (any, error)) gin.HandlerFunc {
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
		withChain(post(s, "/v1/post", s.CreateTweet), createTweetRouteChain()...),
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
		withChain(get(s, "/v1/user/msgcount/unread", s.GetUnreadMsgCount), unreadMsgCountRouteChain()...),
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
