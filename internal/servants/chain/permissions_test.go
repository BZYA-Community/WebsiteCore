package chain

import (
	"errors"
	"net/http/httptest"
	"testing"

	"github.com/BZYA-Community/WebsiteCore/internal/authz"
	"github.com/BZYA-Community/WebsiteCore/internal/core/ms"
	"github.com/gin-gonic/gin"
)

func TestRoutePoliciesUseValidPermissions(t *testing.T) {
	for route, rule := range routeRules {
		for _, permission := range append(append([]string(nil), rule.All...), rule.Any...) {
			if !authz.Valid(permission) {
				t.Errorf("route %s uses unknown permission %s", route, permission)
			}
		}
	}
}

func TestRouteAuthorization(t *testing.T) {
	gin.SetMode(gin.TestMode)
	unverifiedOAuth := &ms.User{Model: &ms.Model{ID: 1}, Status: ms.UserStatusNormal, OAuthSignup: true,
		Email: "oauth@example.test", Permissions: []string{authz.PostView, authz.ProfileEdit, authz.PostCreate}}
	verifiedOAuth := *unverifiedOAuth
	verifiedOAuth.Phone = "13800000000"
	for _, tc := range []struct {
		name, method, path string
		user               *ms.User
		guest              []string
		loadErr            error
		want               bool
	}{
		{name: "guest public feed", method: "GET", path: "/v1/posts", guest: []string{authz.PostView}, want: true},
		{name: "OAuth user can read public feed while phone is unverified", method: "GET", path: "/v1/posts", user: unverifiedOAuth, want: true},
		{name: "OAuth user can load account info while phone is unverified", method: "GET", path: "/v1/user/info", user: unverifiedOAuth, want: true},
		{name: "OAuth user can request phone verification", method: "POST", path: "/v1/user/contact/code", user: unverifiedOAuth, want: true},
		{name: "verified email and explicit grants do not replace phone for OAuth signup", method: "POST", path: "/v1/post", user: unverifiedOAuth},
		{name: "OAuth user cannot read private messages before phone verification", method: "GET", path: "/v1/user/chat/history", user: unverifiedOAuth},
		{name: "OAuth user cannot set a first password before phone verification", method: "POST", path: "/v1/user/security/password", user: unverifiedOAuth},
		{name: "OAuth user can post with permission after phone verification", method: "POST", path: "/v1/post", user: &verifiedOAuth, want: true},
		{name: "OAuth user can set the first password after phone verification", method: "POST", path: "/v1/user/security/password", user: &verifiedOAuth, want: true},
		{name: "guest permission removed", method: "GET", path: "/v1/posts"},
		{name: "guest cannot mint encrypted scenes", method: "GET", path: "/v1/write-captcha/post", guest: []string{authz.PostCreate}},
		{name: "poster cannot mint comment scene", method: "GET", path: "/v1/write-captcha/comment", user: &ms.User{Model: &ms.Model{ID: 1}, Status: ms.UserStatusNormal, Permissions: []string{authz.PostCreate}}},
		{name: "commenter may mint its scene", method: "GET", path: "/v1/write-captcha/comment", user: &ms.User{Model: &ms.Model{ID: 1}, Status: ms.UserStatusNormal, Permissions: []string{authz.CommentCreate}}, want: true},
		{name: "guest cannot write even if misconfigured", method: "POST", path: "/v1/post", guest: []string{authz.PostCreate}},
		{name: "guest cannot view GitHub connection status", method: "GET", path: "/v1/user/github"},
		{name: "guest cannot start GitHub binding", method: "POST", path: "/v1/user/github/start"},
		{name: "active user can manage own GitHub binding without feature grants", method: "POST", path: "/v1/user/github/unlink", user: &ms.User{Model: &ms.Model{ID: 1}, Status: ms.UserStatusNormal}, want: true},
		{name: "GitHub avatar needs profile edit permission", method: "POST", path: "/v1/user/github/avatar", user: &ms.User{Model: &ms.Model{ID: 1}, Status: ms.UserStatusNormal}},
		{name: "profile editor can choose their GitHub avatar", method: "POST", path: "/v1/user/github/avatar", user: &ms.User{Model: &ms.Model{ID: 1}, Status: ms.UserStatusNormal, Permissions: []string{authz.ProfileEdit}}, want: true},
		{name: "database failure denies guest", method: "GET", path: "/v1/posts", loadErr: errors.New("unavailable")},
		{name: "legacy admin flag cannot grant access", method: "GET", path: "/v1/admin/user/list", user: &ms.User{Model: &ms.Model{ID: 1}, Status: ms.UserStatusNormal, IsAdmin: true}},
		{name: "explicit permission", method: "GET", path: "/v1/admin/user/list", user: &ms.User{Model: &ms.Model{ID: 1}, Status: ms.UserStatusNormal, Permissions: []string{authz.UserManage}}, want: true},
		{name: "administrator has audit oversight", method: "GET", path: "/v1/admin/audit/posts", user: &ms.User{Model: &ms.Model{ID: 1}, Status: ms.UserStatusNormal, Permissions: []string{authz.UserManage, authz.AuditViewAll}}, want: true},
		{name: "administrator with overlapping review grant cannot decide", method: "POST", path: "/v1/admin/audit/post", user: &ms.User{Model: &ms.Model{ID: 1}, Status: ms.UserStatusNormal, Permissions: []string{authz.UserManage, authz.ContentReview}}},
		{name: "reviewer can submit decision", method: "POST", path: "/v1/admin/audit/post", user: &ms.User{Model: &ms.Model{ID: 1}, Status: ms.UserStatusNormal, Permissions: []string{authz.ContentReview}}, want: true},
		{name: "operator", method: "GET", path: "/v1/admin/user/list", user: &ms.User{Model: &ms.Model{ID: 1}, Status: ms.UserStatusNormal, IsOperator: true}, want: true},
		{name: "banned operator", method: "GET", path: "/v1/admin/user/list", user: &ms.User{Model: &ms.Model{ID: 1}, Status: ms.UserStatusClosed, IsOperator: true}},
		{name: "guest cannot export phones", method: "GET", path: "/v1/admin/user/phones/export"},
		{name: "delegated user manager cannot export phones", method: "GET", path: "/v1/admin/user/phones/export", user: &ms.User{Model: &ms.Model{ID: 1}, Status: ms.UserStatusNormal, Permissions: []string{authz.UserManage}}},
		{name: "operator can export phones", method: "GET", path: "/v1/admin/user/phones/export", user: &ms.User{Model: &ms.Model{ID: 1}, Status: ms.UserStatusNormal, IsOperator: true}, want: true},
		{name: "delegated site manager cannot refresh Redis", method: "POST", path: "/v1/admin/ops/cache/refresh", user: &ms.User{Model: &ms.Model{ID: 1}, Status: ms.UserStatusNormal, Permissions: []string{authz.SiteManage}}},
		{name: "guest cannot use the SQL workbench", method: "POST", path: "/v1/admin/ops/sql", guest: []string{authz.SiteManage}},
		{name: "operator can refresh Redis", method: "POST", path: "/v1/admin/ops/cache/refresh", user: &ms.User{Model: &ms.Model{ID: 1}, Status: ms.UserStatusNormal, IsOperator: true}, want: true},
		{name: "operator can use the SQL workbench", method: "POST", path: "/v1/admin/ops/sql", user: &ms.User{Model: &ms.Model{ID: 1}, Status: ms.UserStatusNormal, IsOperator: true}, want: true},
		{name: "banned operator cannot export phones", method: "GET", path: "/v1/admin/user/phones/export", user: &ms.User{Model: &ms.Model{ID: 1}, Status: ms.UserStatusClosed, IsOperator: true}},
		{name: "deleted operator cannot export phones", method: "GET", path: "/v1/admin/user/phones/export", user: &ms.User{Model: &ms.Model{ID: 1, IsDel: 1}, Status: ms.UserStatusNormal, IsOperator: true}},
		{name: "unknown route denies operator", method: "POST", path: "/v1/forgotten", user: &ms.User{Model: &ms.Model{ID: 1}, Status: ms.UserStatusNormal, IsOperator: true}},
		{name: "guest cannot edit projects", method: "POST", path: "/v1/project/update", guest: []string{authz.PostCreate, authz.ContentUpload}},
		{name: "project edit needs upload grant", method: "POST", path: "/v1/project/update", user: &ms.User{Model: &ms.Model{ID: 1}, Status: ms.UserStatusNormal, Permissions: []string{authz.PostCreate}}},
		{name: "project edit needs create grant", method: "POST", path: "/v1/project/update", user: &ms.User{Model: &ms.Model{ID: 1}, Status: ms.UserStatusNormal, Permissions: []string{authz.ContentUpload}}},
		{name: "project edit grants", method: "POST", path: "/v1/project/update", user: &ms.User{Model: &ms.Model{ID: 1}, Status: ms.UserStatusNormal, Permissions: []string{authz.PostCreate, authz.ContentUpload}}, want: true},
		{name: "course comment needs view", method: "POST", path: "/v1/course/comment", user: &ms.User{Model: &ms.Model{ID: 1}, Status: ms.UserStatusNormal, Permissions: []string{authz.CommentCreate}}},
		{name: "course upload needs manage grant", method: "POST", path: "/v1/admin/course/upload/init", user: &ms.User{Model: &ms.Model{ID: 1}, Status: ms.UserStatusNormal, Permissions: []string{authz.CourseUpload}}},
		{name: "course upload needs upload grant", method: "POST", path: "/v1/admin/course/upload/init", user: &ms.User{Model: &ms.Model{ID: 1}, Status: ms.UserStatusNormal, Permissions: []string{authz.CourseManage}}},
		{name: "course manager can upload", method: "POST", path: "/v1/admin/course/upload/init", user: &ms.User{Model: &ms.Model{ID: 1}, Status: ms.UserStatusNormal, Permissions: []string{authz.CourseManage, authz.CourseUpload}}, want: true},
		{name: "course teacher can upload", method: "POST", path: "/v1/admin/course/upload/init", user: &ms.User{Model: &ms.Model{ID: 1}, Status: ms.UserStatusNormal, Permissions: []string{authz.CourseManageOwn, authz.CourseUpload}}, want: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			router := gin.New()
			reached := false
			router.Handle(tc.method, tc.path, func(c *gin.Context) {
				if tc.user != nil {
					c.Set("USER", tc.user)
				}
			}, authorizeWith(func(users ...*ms.User) error { users[0].Permissions = tc.guest; return tc.loadErr }), func(c *gin.Context) { reached = true; c.Status(204) })
			router.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(tc.method, tc.path, nil))
			if reached != tc.want {
				t.Fatalf("handler reached=%v, want %v", reached, tc.want)
			}
		})
	}
}
