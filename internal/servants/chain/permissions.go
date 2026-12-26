package chain

import (
	"github.com/BZYA-Community/WebsiteCore/internal/authz"
	"github.com/BZYA-Community/WebsiteCore/internal/core/ms"
	"github.com/BZYA-Community/WebsiteCore/pkg/app"
	"github.com/BZYA-Community/WebsiteCore/pkg/xerror"
	"github.com/gin-gonic/gin"
)

type routeRule struct {
	All                  []string
	Any                  []string
	Login                bool
	OperatorOnly         bool
	OAuthPhoneOnboarding bool
}

// Every protected route is explicit; a new route without a policy fails closed.
var routeRules = func() map[string]routeRule {
	rules := make(map[string]routeRule)
	add := func(permission string, login bool, routes ...string) {
		for _, route := range routes {
			rules[route] = routeRule{All: []string{permission}, Login: login}
		}
	}
	add(authz.PostView, false, "GET /v1/posts", "GET /v1/project", "GET /v1/projects", "GET /v1/user/posts", "GET /v1/user/profile", "GET /v1/tags", "GET /v1/post/comments", "GET /v1/post", "GET /v1/user/follows", "GET /v1/user/followings")
	add(authz.PostView, false, "GET /v1/user/github-profile")
	add(authz.PostView, false, "GET /v1/community/feed", "GET /v1/community/person")
	add(authz.PostView, true, "GET /v1/community/wallet", "GET /v1/community/submissions")
	add(authz.PostView, true, "GET /v1/community/dashboard", "GET /v1/community/updates")
	add(authz.PostView, true, "GET /v1/community/team", "GET /v1/community/directory")
	rules["GET /v1/admin/audit/manual"] = routeRule{Any: []string{authz.ContentReview, authz.AuditViewAll}, Login: true}
	rules["POST /v1/community/team/change"] = routeRule{All: []string{authz.PostView, authz.CommunityInteract}, Login: true}
	add(authz.PostView, false, "GET /v1/community/programs")
	rules["GET /v1/community/labels"] = routeRule{Any: []string{authz.PostView, authz.TaxonomyManage, authz.ContentManage}}
	add(authz.ContentManage, true, "GET /v1/admin/community/reports", "POST /v1/admin/community/report")
	add(authz.PostView, true, "POST /v1/community/report")
	add(authz.TaxonomyManage, true, "POST /v1/admin/community/label")
	add(authz.RewardManage, true, "GET /v1/admin/community/rewards", "POST /v1/admin/community/reward", "POST /v1/admin/community/order")
	add(authz.PostView, true, "GET /v1/community/rewards")
	rules["POST /v1/community/redeem"] = routeRule{All: []string{authz.PostView, authz.CommunityInteract}, Login: true}
	add(authz.ContentManage, true, "POST /v1/admin/community/program", "GET /v1/admin/community/roster")
	rules["POST /v1/community/participation"] = routeRule{Any: []string{authz.CommunityInteract, authz.ContentManage}, Login: true}
	rules["POST /v1/community/wallet"] = routeRule{All: []string{authz.CommunityInteract, authz.PostView}, Login: true}
	add(authz.CourseView, false, "GET /v1/course/checkpoints")
	add(authz.CourseCatalog, true, "POST /v1/course/library")
	rules["POST /v1/course/answer"] = routeRule{All: []string{authz.CourseView, authz.CommunityInteract}, Login: true}
	rules["POST /v1/admin/course/checkpoint"] = routeRule{Any: []string{authz.CourseManage, authz.CourseManageOwn}, Login: true}
	rules["POST /v1/community/feedback"] = routeRule{All: []string{authz.CommunityInteract, authz.PostView}, Login: true}
	add(authz.PostView, true, "GET /v1/attachment", "GET /v1/user/collections", "GET /v1/user/stars", "GET /v1/post/star", "GET /v1/post/collection", "GET /v1/suggest/tags", "GET /v1/suggest/users", "GET /v1/trends/index")
	add(authz.ProfileEdit, true, "GET /v1/user/info", "GET /v1/user/messages", "POST /v1/user/message/read", "POST /v1/user/message/readall", "POST /v1/user/phone", "POST /v1/user/password", "POST /v1/user/nickname", "POST /v1/user/avatar", "GET /v1/user/msgcount/unread", "GET /v1/user/chat/contacts", "GET /v1/user/chat/history")
	add(authz.ProfileEdit, true, "POST /v1/user/github/avatar", "GET /v1/community/profile", "POST /v1/community/profile")
	for _, route := range []string{
		"POST /v1/user/security/password/code", "POST /v1/user/security/password",
		"POST /v1/user/security/totp/start", "POST /v1/user/security/totp/finish", "POST /v1/user/security/totp/disable",
		"POST /v1/user/security/passkey/start", "POST /v1/user/security/passkey/finish",
		"POST /v1/user/security/passkey/rename", "POST /v1/user/security/passkey/remove",
		"GET /v1/user/github", "POST /v1/user/github/start", "POST /v1/user/github/unlink",
		"GET /v1/user/codeberg", "POST /v1/user/codeberg/start", "POST /v1/user/codeberg/unlink",
		"GET /v1/user/irc", "POST /v1/user/irc/start", "POST /v1/user/irc/finish", "POST /v1/user/irc/unlink",
	} {
		rules[route] = routeRule{Login: true}
	}
	for _, route := range []string{
		"GET /v1/user/info", "GET /v1/user/security", "GET /v1/write-captcha/sms",
		"POST /v1/user/contact/code", "POST /v1/user/contact/verify",
	} {
		rules[route] = routeRule{Login: true, OAuthPhoneOnboarding: true}
	}
	add(authz.PostCreate, true, "POST /v1/post", "POST /v1/post/visibility", "GET /v1/write-captcha/post")
	rules["POST /v1/project"] = routeRule{All: []string{authz.PostCreate, authz.ContentUpload}, Login: true}
	rules["POST /v1/project/update"] = routeRule{All: []string{authz.PostCreate, authz.ContentUpload}, Login: true}
	add(authz.CommentCreate, true, "POST /v1/post/comment", "POST /v1/post/comment/reply", "GET /v1/write-captcha/comment")
	add(authz.ContentUpload, true, "POST /v1/attachment")
	add(authz.ImageHostUpload, true, "POST /v1/image-host")
	add(authz.CommunityInteract, true, "POST /v1/project/follow", "POST /v1/project/unfollow", "POST /v1/post/star", "POST /v1/post/collection", "POST /v1/tweet/comment/thumbsup", "POST /v1/tweet/comment/thumbsdown", "POST /v1/tweet/reply/thumbsup", "POST /v1/tweet/reply/thumbsdown", "POST /v1/topic/follow", "POST /v1/topic/unfollow", "POST /v1/user/follow", "POST /v1/user/unfollow")
	add(authz.ContentManage, true, "POST /v1/post/stick", "POST /v1/post/highlight", "POST /v1/topic/stick", "POST /v1/topic/pin")
	// Authors may remove their own content even after losing the ability to
	// interact. Each handler checks the owner or content.manage on the object.
	for _, path := range []string{"DELETE /v1/post", "DELETE /v1/post/comment", "DELETE /v1/post/comment/reply"} {
		rules[path] = routeRule{Login: true}
	}
	for _, path := range []string{"POST /v1/post/lock", "POST /v1/post/comment/highlight"} {
		rules[path] = routeRule{Any: []string{authz.CommunityInteract, authz.ContentManage}, Login: true}
	}
	add(authz.CourseCatalog, false, "GET /v1/course/groups", "GET /v1/course/list")
	add(authz.CourseView, false, "GET /v1/course", "GET /v1/course/comments", "GET /v1/course/video", "POST /v1/course/play", "GET /v1/course/lessons", "GET /v1/course/attachment")
	for _, path := range []string{"POST /v1/course/comment", "POST /v1/course/comment/reply"} {
		rules[path] = routeRule{All: []string{authz.CourseView, authz.CommentCreate}, Login: true}
	}
	for _, path := range []string{"DELETE /v1/course/comment", "DELETE /v1/course/comment/reply"} {
		rules[path] = routeRule{All: []string{authz.CourseView}, Login: true}
	}
	add(authz.CourseManage, true, "POST /v1/admin/course/group", "POST /v1/admin/course/group/update", "POST /v1/admin/course/group/delete")
	for _, path := range []string{"GET /v1/admin/course/edition", "POST /v1/admin/course/edition", "POST /v1/admin/course", "POST /v1/admin/course/update", "POST /v1/admin/course/delete", "POST /v1/admin/course/lesson", "POST /v1/admin/course/lesson/update", "POST /v1/admin/course/lesson/delete"} {
		rules[path] = routeRule{Any: []string{authz.CourseManage, authz.CourseManageOwn}, Login: true}
	}
	for _, path := range []string{"POST /v1/admin/course/upload/init", "POST /v1/admin/course/upload/complete", "GET /v1/admin/course/materials"} {
		rules[path] = routeRule{All: []string{authz.CourseUpload}, Any: []string{authz.CourseManage, authz.CourseManageOwn}, Login: true}
	}
	add(authz.UserManage, true, "POST /v1/admin/user/status", "GET /v1/admin/user/list", "GET /v1/admin/user/detail", "POST /v1/admin/user/delete")
	rules["GET /v1/admin/user/phones/export"] = routeRule{All: []string{authz.UserManage}, Login: true, OperatorOnly: true}
	add(authz.SiteManage, true, "GET /v1/admin/site/status", "GET /v1/admin/site/profile", "POST /v1/admin/site/profile", "GET /v1/admin/settings/schema", "GET /v1/admin/settings/values", "POST /v1/admin/settings/save", "GET /v1/sync/index")
	for _, route := range []string{"GET /v1/admin/ops", "POST /v1/admin/ops/cache/refresh", "POST /v1/admin/ops/sql"} {
		rules[route] = routeRule{All: []string{authz.SiteManage}, Login: true, OperatorOnly: true}
	}
	add(authz.IdentityManage, true, "POST /v1/admin/identity/badge", "POST /v1/admin/identity/groups", "DELETE /v1/admin/identity/groups", "GET /v1/admin/identity/permissions", "GET /v1/admin/identity/logs", "POST /v1/admin/user/identity")
	rules["GET /v1/admin/identity/groups"] = routeRule{Any: []string{authz.UserManage, authz.IdentityManage}, Login: true}
	rules["GET /v1/admin/identity/access"] = rules["GET /v1/admin/identity/groups"]
	rules["POST /v1/user/chat/send"] = routeRule{Any: []string{authz.MessageInitiate, authz.MessageReply}, Login: true}
	add(authz.ContentReview, true, "POST /v1/admin/audit/post", "POST /v1/admin/audit/comment", "POST /v1/admin/audit/nickname", "POST /v1/admin/audit/avatar", "POST /v1/admin/audit/profile")
	for _, path := range []string{"posts", "comments", "nicknames", "avatars", "profiles", "logs", "statistics", "history"} {
		rules["GET /v1/admin/audit/"+path] = routeRule{Any: []string{authz.ContentReview, authz.AuditViewAll}, Login: true}
	}

	for _, route := range []string{"GET /v1/columns", "GET /v1/column", "GET /v1/column/entries", "GET /v1/column/comments", "GET /v1/column/attachment"} {
		rules[route] = routeRule{}
	}
	for _, route := range []string{"GET /v1/column/submission", "GET /v1/column/returned", "GET /v1/column/returned/attachment", "POST /v1/column/action", "POST /v1/column/entries", "POST /v1/column/comment/action"} {
		rules[route] = routeRule{Login: true}
	}
	add(authz.ColumnPublish, true, "POST /v1/column/submit")
	add(authz.CommentCreate, true, "POST /v1/column/comment")
	rules["GET /v1/admin/audit/columns"] = routeRule{Any: []string{authz.ContentReview, authz.AuditViewAll}, Login: true}
	add(authz.ContentReview, true, "POST /v1/admin/audit/column")
	return rules
}()

// RoutePolicy describes the authorization requirements for one method+path.
type RoutePolicy struct {
	All                  []string
	Any                  []string
	Login                bool
	OperatorOnly         bool
	OAuthPhoneOnboarding bool
}

// RoutePolicies returns a snapshot of the authorization table keyed by
// "METHOD /path". It is intended for diagnostics and route coverage tests.
func RoutePolicies() map[string]RoutePolicy {
	policies := make(map[string]RoutePolicy, len(routeRules))
	for route, rule := range routeRules {
		policies[route] = RoutePolicy{
			All:                  append([]string(nil), rule.All...),
			Any:                  append([]string(nil), rule.Any...),
			Login:                rule.Login,
			OperatorOnly:         rule.OperatorOnly,
			OAuthPhoneOnboarding: rule.OAuthPhoneOnboarding,
		}
	}
	return policies
}

func allowedByRule(user *ms.User, loggedIn bool, rule routeRule) bool {
	if rule.Login && !loggedIn {
		return false
	}
	if rule.OperatorOnly && (user == nil || !user.IsOperator) {
		return false
	}
	for _, permission := range rule.All {
		if !user.HasPermission(permission) {
			return false
		}
	}
	if len(rule.Any) == 0 {
		return true
	}
	for _, permission := range rule.Any {
		if user.HasPermission(permission) {
			return true
		}
	}
	return false
}

func Authorize() gin.HandlerFunc {
	return authorizeWith(func(users ...*ms.User) error { return userManageService().LoadUserIdentities(users...) })
}

func authorizeWith(load func(...*ms.User) error) gin.HandlerFunc {
	return func(c *gin.Context) {
		rule, exists := routeRules[c.Request.Method+" "+c.FullPath()]
		value, _ := c.Get("USER")
		user, _ := value.(*ms.User)
		loggedIn := user != nil && user.Model != nil && user.ID > 0
		if exists && rule.Login && !rule.OAuthPhoneOnboarding && user.OAuthPhonePending() {
			app.NewResponse(c).ToErrorResponse(_errAccountNoPhoneBind)
			c.Abort()
			return
		}
		if exists && user == nil && !rule.Login {
			user = &ms.User{Status: ms.UserStatusNormal}
			if err := load(user); err != nil {
				app.NewResponse(c).ToErrorResponse(xerror.ServerError)
				c.Abort()
				return
			}
		}
		if !exists || !allowedByRule(user, loggedIn, rule) {
			app.NewResponse(c).ToErrorResponse(xerror.NewError(20007, "无权限执行该请求"))
			c.Abort()
			return
		}
		c.Next()
	}
}
