package web

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/BZYA-Community/WebsiteCore/internal/accountsecurity"
	model "github.com/BZYA-Community/WebsiteCore/internal/model/web"
	"github.com/BZYA-Community/WebsiteCore/internal/servants/chain"
	"github.com/gin-gonic/gin"
	"github.com/go-webauthn/webauthn/webauthn"
)

var (
	_ interface{ Render(*gin.Context) } = (*model.GetUnreadMsgCountResp)(nil)
	_ interface{ Render(*gin.Context) } = (*model.AdminUserPhoneExportResp)(nil)
)

func testWebRouteDeps() webRouteDeps {
	security := &accountSecurity{config: accountsecurity.Config{WebAuthn: &webauthn.WebAuthn{}}}
	return webRouteDeps{
		security: security,
		github:   &accountOAuth{account: security, provider: githubProvider},
		codeberg: &accountOAuth{account: security, provider: codebergProvider},
		irc:      &ircLogin{security: security},
		ops:      &opsTools{},
	}
}

// TestRouteTableRegistersOnGin guards against duplicate paths and Gin radix
// tree conflicts without needing the initialized service stack.
func TestRouteTableRegistersOnGin(t *testing.T) {
	router := gin.New()
	expected := 0
	for _, group := range newWebRouteGroups(testWebRouteDeps()) {
		group.enabled = nil
		expected += len(group.routes)
		registerRouteGroup(router, group)
	}
	if got := len(router.Routes()); got != expected {
		t.Fatalf("registered %d routes, want %d", got, expected)
	}
}

// TestEveryProtectedRouteHasPolicy keeps the centralized route table and the
// authorization middleware in sync. Every route in a protected group must have
// a policy, every policy must point at a protected route, and the table must
// not declare duplicate method+path pairs.
func TestEveryProtectedRouteHasPolicy(t *testing.T) {
	policies := make(map[string]bool)
	for _, key := range chain.RoutePolicyKeys() {
		policies[key] = true
	}
	for _, route := range []string{"GET /v1/user/security",
		"POST /v1/user/security/password/code", "POST /v1/user/security/password",
		"POST /v1/user/security/totp/start", "POST /v1/user/security/totp/finish", "POST /v1/user/security/totp/disable",
		"POST /v1/user/security/passkey/start", "POST /v1/user/security/passkey/finish",
		"POST /v1/user/security/passkey/rename", "POST /v1/user/security/passkey/remove",
		"GET /v1/user/github", "POST /v1/user/github/start", "POST /v1/user/github/unlink", "POST /v1/user/github/avatar",
		"GET /v1/user/codeberg", "POST /v1/user/codeberg/start", "POST /v1/user/codeberg/unlink",
		"GET /v1/user/irc", "POST /v1/user/irc/start", "POST /v1/user/irc/finish", "POST /v1/user/irc/unlink"} {
		login, _, ok := chain.RoutePolicyRequirements(route)
		if !ok || !login {
			t.Errorf("account route does not require login: %s", route)
		}
	}
	for _, route := range []string{"GET /v1/admin/ops", "POST /v1/admin/ops/cache/refresh", "POST /v1/admin/ops/sql"} {
		login, operator, ok := chain.RoutePolicyRequirements(route)
		if !ok || !login || !operator {
			t.Errorf("ops route does not require an operator: %s", route)
		}
	}
	seen := make(map[string]string)
	protected := make(map[string]bool)
	for _, group := range newWebRouteGroups(testWebRouteDeps()) {
		if group.name == "" {
			t.Error("route group has no diagnostic name")
		}
		for _, r := range group.routes {
			key := r.method + " " + r.path
			if previous, ok := seen[key]; ok {
				t.Errorf("duplicate route %s in groups %s and %s", key, previous, group.name)
			}
			seen[key] = group.name
			if !group.protected {
				continue
			}
			protected[key] = true
			if !policies[key] {
				t.Errorf("route has no policy: %s (group %s)", key, group.name)
			}
		}
	}
	for route := range policies {
		if !protected[route] {
			t.Errorf("policy has no protected route: %s", route)
		}
	}
}

// hookRouteServant is a minimal servant used to verify that route helpers
// honor request/render hooks and cancellation without the service stack.
type hookRouteServant struct {
	bindCalls   int
	renderCalls int
	handled     int
}

func (s *hookRouteServant) Bind(c *gin.Context, _ any) error {
	s.bindCalls++
	c.Status(http.StatusInternalServerError)
	return errors.New("fallback bind called")
}

func (s *hookRouteServant) Render(c *gin.Context, _ any, _ error) {
	s.renderCalls++
	c.Status(http.StatusInternalServerError)
}

type hookRouteReq struct {
	Value string
}

func (r *hookRouteReq) Bind(c *gin.Context) error {
	if c.Query("fail") == "1" {
		return errors.New("custom bind failed")
	}
	r.Value = c.Query("value")
	return nil
}

type hookRouteResp struct {
	Value string
}

func (r *hookRouteResp) Render(c *gin.Context) {
	c.String(http.StatusOK, "custom:"+r.Value)
}

func (s *hookRouteServant) Echo(req *hookRouteReq) (*hookRouteResp, error) {
	s.handled++
	return &hookRouteResp{Value: req.Value}, nil
}

func (s *hookRouteServant) Cached() (*model.GetUnreadMsgCountResp, error) {
	s.handled++
	return &model.GetUnreadMsgCountResp{JsonResp: json.RawMessage(`{"count":7}`)}, nil
}

type plainHookResp struct{ Value string }

func (s *hookRouteServant) Plain() (*plainHookResp, error) {
	s.handled++
	return &plainHookResp{Value: "plain"}, nil
}

func TestRouteHooksThroughRegistration(t *testing.T) {
	srv := &hookRouteServant{}
	router := gin.New()
	registerRouteGroup(router, publicGroup("hooks", []route{
		post(srv, "/hooks/echo", srv.Echo),
		getNoReq(srv, "/hooks/cached", srv.Cached),
		getNoReq(srv, "/hooks/plain", srv.Plain),
	}))

	res := httptest.NewRecorder()
	router.ServeHTTP(res, httptest.NewRequest(http.MethodPost, "/hooks/echo?value=7", nil))
	if res.Code != http.StatusOK || res.Body.String() != "custom:7" ||
		srv.bindCalls != 0 || srv.renderCalls != 0 || srv.handled != 1 {
		t.Fatalf("custom bind/render: status=%d body=%q bind=%d render=%d handled=%d",
			res.Code, res.Body.String(), srv.bindCalls, srv.renderCalls, srv.handled)
	}

	// A binding failure is rendered through the servant fallback path.
	res = httptest.NewRecorder()
	router.ServeHTTP(res, httptest.NewRequest(http.MethodPost, "/hooks/echo?fail=1", nil))
	if res.Code != http.StatusInternalServerError || srv.bindCalls != 0 || srv.renderCalls != 1 || srv.handled != 1 {
		t.Fatalf("binding failure: status=%d bind=%d render=%d handled=%d",
			res.Code, srv.bindCalls, srv.renderCalls, srv.handled)
	}

	// A cached response uses its Render method instead of the servant wrapper.
	srv.handled = 0
	res = httptest.NewRecorder()
	router.ServeHTTP(res, httptest.NewRequest(http.MethodGet, "/hooks/cached", nil))
	if res.Code != http.StatusOK || res.Body.String() != `{"count":7}` ||
		srv.renderCalls != 1 || srv.handled != 1 {
		t.Fatalf("cached response: status=%d body=%q render=%d handled=%d",
			res.Code, res.Body.String(), srv.renderCalls, srv.handled)
	}

	// A response without a Render method uses the servant renderer.
	res = httptest.NewRecorder()
	router.ServeHTTP(res, httptest.NewRequest(http.MethodGet, "/hooks/plain", nil))
	if res.Code != http.StatusInternalServerError || srv.renderCalls != 2 || srv.handled != 2 {
		t.Fatalf("fallback response: status=%d render=%d handled=%d",
			res.Code, srv.renderCalls, srv.handled)
	}
}

func TestRouteRequestCancellationSkipsHandler(t *testing.T) {
	srv := &hookRouteServant{}
	router := gin.New()
	registerRouteGroup(router, publicGroup("hooks", []route{
		post(srv, "/hooks/echo", srv.Echo),
		getNoReq(srv, "/hooks/cached", srv.Cached),
	}))

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	for _, request := range []*http.Request{
		httptest.NewRequest(http.MethodPost, "/hooks/echo?value=7", nil).WithContext(ctx),
		httptest.NewRequest(http.MethodGet, "/hooks/cached", nil).WithContext(ctx),
	} {
		res := httptest.NewRecorder()
		router.ServeHTTP(res, request)
		if res.Code != http.StatusOK || res.Body.Len() != 0 ||
			srv.bindCalls != 0 || srv.renderCalls != 0 || srv.handled != 0 {
			t.Fatalf("canceled request: status=%d body=%q bind=%d render=%d handled=%d",
				res.Code, res.Body.String(), srv.bindCalls, srv.renderCalls, srv.handled)
		}
	}
}
