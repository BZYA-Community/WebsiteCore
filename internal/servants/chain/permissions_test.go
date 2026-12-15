package chain

import (
	"errors"
	"go/ast"
	"go/parser"
	"go/token"
	"net/http/httptest"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"testing"

	"github.com/BZYA-Community/WebsiteCore/internal/authz"
	"github.com/BZYA-Community/WebsiteCore/internal/core/ms"
	"github.com/gin-gonic/gin"
)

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
		{name: "guest cannot upload a frontend bundle", method: "PUT", path: "/v1/user/ui-bundle"},
		{name: "active user can upload their bundle without feature grants", method: "PUT", path: "/v1/user/ui-bundle", user: &ms.User{Model: &ms.Model{ID: 1}, Status: ms.UserStatusNormal}, want: true},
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

// Keep middleware policy in sync with the source of truth, not generated code.
func TestEveryProtectedRouteHasPolicy(t *testing.T) {
	files, err := filepath.Glob("../../../mirc/web/v1/*.go")
	if err != nil || len(files) == 0 {
		t.Fatal("API definitions missing", err)
	}
	// These non-cacheable, bootstrap-only endpoints are registered directly
	// in the web servant rather than by the resource-route generator.
	found := map[string]bool{"GET /v1/write-captcha/post": true, "GET /v1/write-captcha/comment": true, "GET /v1/write-captcha/sms": true}
	for _, route := range []string{"GET /v1/user/security",
		"POST /v1/user/security/password/code", "POST /v1/user/security/password",
		"POST /v1/user/security/totp/start", "POST /v1/user/security/totp/finish", "POST /v1/user/security/totp/disable",
		"POST /v1/user/security/passkey/start", "POST /v1/user/security/passkey/finish", "POST /v1/user/security/passkey/remove",
		"GET /v1/user/github", "POST /v1/user/github/start", "POST /v1/user/github/unlink", "POST /v1/user/github/avatar",
		"GET /v1/user/codeberg", "POST /v1/user/codeberg/start", "POST /v1/user/codeberg/unlink",
		"GET /v1/user/irc", "POST /v1/user/irc/start", "POST /v1/user/irc/finish", "POST /v1/user/irc/unlink",
		"GET /v1/user/ui-config", "PUT /v1/user/ui-config",
		"GET /v1/user/ui-bundle", "PUT /v1/user/ui-bundle", "PUT /v1/user/ui-bundle/preference", "DELETE /v1/user/ui-bundle"} {
		found[route] = true
		if !routeRules[route].Login {
			t.Errorf("account route does not require login: %s", route)
		}
	}
	found["GET /v1/user/ui-config/shared"] = true
	for _, route := range []string{"GET /v1/admin/ops", "POST /v1/admin/ops/cache/refresh", "POST /v1/admin/ops/sql"} {
		found[route] = true
		if rule := routeRules[route]; !rule.Login || !rule.OperatorOnly {
			t.Errorf("ops route does not require an operator: %s", route)
		}
	}
	for _, path := range files {
		file, err := parser.ParseFile(token.NewFileSet(), path, nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		ast.Inspect(file, func(n ast.Node) bool {
			spec, ok := n.(*ast.TypeSpec)
			if !ok {
				return true
			}
			st, ok := spec.Type.(*ast.StructType)
			if !ok {
				return false
			}
			protected := false
			for _, field := range st.Fields.List {
				if field.Tag != nil {
					v, _ := strconv.Unquote(field.Tag.Value)
					if reflect.StructTag(v).Get("mir") == "v1,chain" {
						protected = true
					}
				}
			}
			if !protected || spec.Name.Name == "Identity" {
				return false
			}
			for _, field := range st.Fields.List {
				fn, ok := field.Type.(*ast.FuncType)
				if !ok || field.Tag == nil {
					continue
				}
				verb, ok := fn.Params.List[0].Type.(*ast.Ident)
				if !ok {
					t.Fatal("unsupported route method")
				}
				tag, _ := strconv.Unquote(field.Tag.Value)
				key := strings.ToUpper(verb.Name) + " /v1/" + strings.TrimPrefix(reflect.StructTag(tag).Get("mir"), "/")
				found[key] = true
				if _, ok := routeRules[key]; !ok {
					t.Errorf("route has no policy: %s", key)
				}
			}
			return false
		})
	}
	for route, rule := range routeRules {
		if !found[route] {
			t.Errorf("policy has no route: %s", route)
		}
		for _, p := range append(append([]string{}, rule.All...), rule.Any...) {
			if !authz.Valid(p) {
				t.Errorf("unknown permission %s", p)
			}
		}
	}
}
