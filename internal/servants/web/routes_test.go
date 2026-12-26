package web

import (
	"testing"

	"github.com/BZYA-Community/WebsiteCore/internal/authz"
	"github.com/BZYA-Community/WebsiteCore/internal/servants/chain"
	"github.com/gin-gonic/gin"
)

func testWebServants() *webServants {
	return &webServants{
		communityLoose: &communityLooseSrv{},
		communityPriv:  &communityPrivSrv{},
		columnsLoose:   &columnsLooseSrv{},
		columnsPriv:    &columnsPrivSrv{},
		identity:       &identitySrv{},
		admin:          &adminSrv{},
		audit:          &auditSrv{},
		core:           &coreSrv{},
		courseLoose:    &courseLooseSrv{},
		coursePriv:     &coursePrivSrv{},
		courseAdmin:    &courseAdminSrv{},
		chat:           &chatSrv{},
		relax:          &relaxSrv{},
		loose:          &looseSrv{},
		priv:           &privSrv{},
		pub:            &pubSrv{},
		trends:         &trendsSrv{},
		followship:     &followshipSrv{},
		site:           &siteSrv{},
	}
}

// TestRouteTableRegistersOnGin guards against duplicate paths and Gin radix
// tree conflicts without needing the initialized service stack.
func TestRouteTableRegistersOnGin(t *testing.T) {
	router := gin.New()
	expected := 0
	for _, group := range testWebServants().routeGroups() {
		group.chain = nil
		group.enabled = nil
		expected += len(group.routes)
		registerRouteGroup(router, group)
	}
	if got := len(router.Routes()); got != expected {
		t.Fatalf("registered %d routes, want %d", got, expected)
	}
}

// TestEveryProtectedRouteHasPolicy keeps the centralized route table and the
// authorization middleware in sync. Every route registered behind
// chain.Authorize must have a policy, every policy must point at a real route,
// and the table must not declare duplicate method+path pairs.
func TestEveryProtectedRouteHasPolicy(t *testing.T) {
	servants := testWebServants()
	policies := chain.RoutePolicies()
	// These non-cacheable, bootstrap-only endpoints are registered directly
	// in the web servant rather than through the route table.
	found := map[string]bool{
		"GET /v1/write-captcha/post":    true,
		"GET /v1/write-captcha/comment": true,
		"GET /v1/write-captcha/sms":     true,
	}
	for _, route := range []string{"GET /v1/user/security",
		"POST /v1/user/security/password/code", "POST /v1/user/security/password",
		"POST /v1/user/security/totp/start", "POST /v1/user/security/totp/finish", "POST /v1/user/security/totp/disable",
		"POST /v1/user/security/passkey/start", "POST /v1/user/security/passkey/finish",
		"POST /v1/user/security/passkey/rename", "POST /v1/user/security/passkey/remove",
		"GET /v1/user/github", "POST /v1/user/github/start", "POST /v1/user/github/unlink", "POST /v1/user/github/avatar",
		"GET /v1/user/codeberg", "POST /v1/user/codeberg/start", "POST /v1/user/codeberg/unlink",
		"GET /v1/user/irc", "POST /v1/user/irc/start", "POST /v1/user/irc/finish", "POST /v1/user/irc/unlink"} {
		found[route] = true
		if !policies[route].Login {
			t.Errorf("account route does not require login: %s", route)
		}
	}
	for _, route := range []string{"GET /v1/admin/ops", "POST /v1/admin/ops/cache/refresh", "POST /v1/admin/ops/sql"} {
		found[route] = true
		if rule := policies[route]; !rule.Login || !rule.OperatorOnly {
			t.Errorf("ops route does not require an operator: %s", route)
		}
	}
	seen := make(map[string]bool)
	for _, group := range servants.routeGroups() {
		for _, r := range group.routes {
			key := r.method + " " + r.path
			if seen[key] {
				t.Errorf("duplicate route: %s", key)
			}
			seen[key] = true
			if !group.policy {
				continue
			}
			found[key] = true
			if _, ok := policies[key]; !ok {
				t.Errorf("route has no policy: %s", key)
			}
		}
	}
	for route, rule := range policies {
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
