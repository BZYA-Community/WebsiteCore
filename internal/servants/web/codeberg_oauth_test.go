package web

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strings"
	"testing"

	"github.com/BZYA-Community/WebsiteCore/internal/conf"
	"github.com/BZYA-Community/WebsiteCore/internal/core"
	"github.com/gin-gonic/gin"
	"github.com/redis/rueidis"
)

func codebergFixtureOAuth(t *testing.T, account *accountSecurity) *accountOAuth {
	t.Helper()
	config := &conf.GitHubOAuthConf{
		Enabled: true, ClientID: "fixture-codeberg-client", ClientSecret: "fixture-codeberg-secret",
		CallbackURL: githubFixtureOrigin + conf.CodebergOAuthCallbackPath,
	}
	service := newCodebergOAuth(account)
	service.config = config
	service.callback, _ = url.Parse(config.CallbackURL)
	return service
}

func TestCodebergProviderUsesFixedEndpointsAndStableNumericIdentity(t *testing.T) {
	service := codebergFixtureOAuth(t, nil)
	verifier := githubNonce()
	token := strings.Repeat("a", 800)
	requests := 0
	service.client.Transport = githubMockTransport(func(req *http.Request) (*http.Response, error) {
		requests++
		if requests == 1 {
			if req.Method != http.MethodPost || req.URL.String() != codebergAccessURL || req.ParseForm() != nil ||
				req.PostForm.Get("grant_type") != "authorization_code" || req.PostForm.Get("code_verifier") != verifier ||
				req.PostForm.Get("redirect_uri") != service.config.CallbackURL {
				t.Fatal("unexpected Codeberg token exchange request")
			}
			return githubFixtureResponse(http.StatusOK, `{"token_type":"Bearer","access_token":"`+token+`","refresh_token":"unused"}`), nil
		}
		if requests != 2 || req.Method != http.MethodGet || req.URL.String() != codebergUserURL ||
			req.Header.Get("Authorization") != "Bearer "+token || req.Header.Get("X-GitHub-Api-Version") != "" {
			t.Fatal("unexpected Codeberg identity request")
		}
		return githubFixtureResponse(http.StatusOK, `{"id":123456,"login":"codeberg.fixture","email":"ignored@example.test","avatar_url":"https://invalid.example/image"}`), nil
	})
	identity, err := service.resolveIdentity(context.Background(), "fixture-auth-code", verifier)
	if err != nil || requests != 2 || identity.ID != 123456 || identity.Login != "codeberg.fixture" {
		t.Fatalf("unexpected Codeberg identity or request count: %d, %v", requests, err)
	}
	service.client.Transport = githubMockTransport(func(req *http.Request) (*http.Response, error) {
		return githubFixtureResponse(http.StatusBadRequest, `{"error":"invalid_grant"}`), nil
	})
	if _, err := service.resolveIdentity(context.Background(), "expired", verifier); err != codebergProvider.invalid {
		t.Fatal("expired code did not return a Codeberg authorization error")
	}
	service.client.Transport = githubMockTransport(func(req *http.Request) (*http.Response, error) {
		if req.URL.String() != codebergAccessURL {
			t.Fatal("token exchange followed a redirect")
		}
		response := githubFixtureResponse(http.StatusTemporaryRedirect, "")
		response.Header.Set("Location", "https://redirect.example/token")
		return response, nil
	})
	if _, err := service.resolveIdentity(context.Background(), "redirected", verifier); err != codebergProvider.unavailable {
		t.Fatal("token exchange accepted a redirect")
	}
}

func TestOAuthSignupRequiresSMSChannel(t *testing.T) {
	oldVerify, oldSMS, oldRegister := conf.AccountVerifySetting, conf.SmsAliyunSetting, _disallowUserRegister
	t.Cleanup(func() {
		conf.AccountVerifySetting, conf.SmsAliyunSetting, _disallowUserRegister = oldVerify, oldSMS, oldRegister
	})
	conf.AccountVerifySetting, conf.SmsAliyunSetting, _disallowUserRegister = &conf.AccountVerifyConf{Mode: "email"}, nil, false
	github := githubFixtureOAuth(t)
	account := &accountSecurity{redis: unusedOAuthRedis{}}
	github.account = account
	for _, service := range []*accountOAuth{github, codebergFixtureOAuth(t, account)} {
		ctx, _ := gin.CreateTestContext(httptest.NewRecorder())
		ctx.Request = httptest.NewRequest(http.MethodPost, githubFixtureOrigin+service.provider.authPath()+"/start", strings.NewReader(`{"intent":"signup"}`))
		if _, err := service.startAuth(ctx); err == nil || err.Error() != contactError(core.ErrContactDisabled).Error() {
			t.Fatalf("%s signup returned %v with no SMS channel", service.provider.name, err)
		}
	}
}

type unusedOAuthRedis struct{ rueidis.Client }

func TestCodebergOAuthBrowserCookieAndStateIsolation(t *testing.T) {
	addr := os.Getenv("TEST_REDIS_ADDR")
	if addr == "" {
		t.Skip("TEST_REDIS_ADDR is not configured")
	}
	redis, err := rueidis.NewClient(rueidis.ClientOption{InitAddress: []string{addr}, ForceSingleClient: true})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(redis.Close)
	service := codebergFixtureOAuth(t, &accountSecurity{redis: redis})
	e := gin.New()
	e.POST(service.provider.authPath()+"/start", securityHandler(func(c *gin.Context) (any, error) {
		return service.start(c, githubIntent{Mode: githubSignInMode})
	}))
	e.GET(conf.CodebergOAuthCallbackPath, service.receiveCallback)
	e.POST(service.provider.authPath()+"/finish", securityHandler(service.finish))
	call := func(method, path string, cookie *http.Cookie) *httptest.ResponseRecorder {
		request := httptest.NewRequest(method, githubFixtureOrigin+path, nil)
		if cookie != nil {
			request.AddCookie(cookie)
		}
		response := httptest.NewRecorder()
		e.ServeHTTP(response, request)
		return response
	}
	start := call(http.MethodPost, service.provider.authPath()+"/start", nil)
	var initial struct {
		Data struct{ URL string }
	}
	if start.Code != http.StatusOK || json.Unmarshal(start.Body.Bytes(), &initial) != nil {
		t.Fatal("could not start Codeberg OAuth")
	}
	auth, err := url.Parse(initial.Data.URL)
	if err != nil || auth.Scheme != "https" || auth.Host != "codeberg.org" || auth.Path != "/login/oauth/authorize" ||
		auth.Query().Get("response_type") != "code" || auth.Query().Get("code_challenge_method") != "S256" {
		t.Fatal("unexpected Codeberg authorization URL")
	}
	cookies := start.Result().Cookies()
	if len(cookies) != 1 || cookies[0].Name != "__Host-websitecore_codeberg_oauth" ||
		!cookies[0].Secure || !cookies[0].HttpOnly || cookies[0].SameSite != http.SameSiteLaxMode {
		t.Fatal("browser does not have an isolated Codeberg MFA handoff cookie")
	}
	codebergCookie := cookies[0]
	forgedGitHubCookie := *codebergCookie
	forgedGitHubCookie.Name = "__Host-websitecore_github_oauth"
	callback := conf.CodebergOAuthCallbackPath + "?error=access_denied&state=" + url.QueryEscape(auth.Query().Get("state"))
	call(http.MethodGet, callback, &forgedGitHubCookie)
	key := codebergProvider.key("result", codebergCookie.Value)
	if count, err := redis.Do(t.Context(), redis.B().Exists().Key(key).Build()).AsInt64(); err != nil || count != 0 {
		t.Fatal("GitHub cookie used Codeberg state")
	}
	received := call(http.MethodGet, callback, codebergCookie)
	if received.Code != http.StatusSeeOther || received.Header().Get("Location") != "/#/codeberg-auth" {
		t.Fatal("unexpected Codeberg callback redirect")
	}
	if count, err := redis.Do(t.Context(), redis.B().Exists().Key(key).Build()).AsInt64(); err != nil || count != 1 {
		t.Fatal("Codeberg callback did not create a single-use result")
	}
	finish := call(http.MethodPost, service.provider.authPath()+"/finish", codebergCookie)
	var result struct{ Code int }
	if json.Unmarshal(finish.Body.Bytes(), &result) != nil || result.Code != codebergProvider.invalid.StatusCode() {
		t.Fatal("Codeberg callback did not return its provider-specific cancellation")
	}
	if count, err := redis.Do(t.Context(), redis.B().Exists().Key(key).Build()).AsInt64(); err != nil || count != 0 {
		t.Fatal("Codeberg handoff was not consumed")
	}
}

func TestCodebergAccountBindingAndLastLoginProtection(t *testing.T) {
	service := newOAuthIdentityTest(t)
	ctx := t.Context()
	owner := githubTestPasswordUser(t, service, "codeberg-local-existing")
	other := githubTestPasswordUser(t, service, "codeberg-other-existing")
	identity := githubIdentity{ID: 123456, Login: "stable.login"}
	proof := securityProof{Password: "fixture-password"}
	if err := service.confirmOAuthLink(ctx, codebergProvider, owner, proof); err != nil {
		t.Fatal(err)
	}
	if err := service.bindOAuth(ctx, codebergProvider, owner.ID, owner.Salt, identity); err != nil {
		t.Fatal(err)
	}
	if err := service.bindOAuth(ctx, codebergProvider, other.ID, other.Salt, identity); !errors.Is(err, codebergProvider.conflict) {
		t.Fatal("same Codeberg identity bound to two site accounts")
	}
	// A different provider may use the same numeric ID.
	if err := service.bindOAuth(ctx, githubProvider, other.ID, other.Salt, githubIdentity{ID: identity.ID, Login: "different-provider"}); err != nil {
		t.Fatal(err)
	}
	identity.Login = "new.login"
	if user, err := service.resolveOAuthUser(ctx, codebergProvider, identity); err != nil || user.ID != owner.ID {
		t.Fatal("Codeberg username change detached the numeric identity")
	}
	if status, err := service.codebergLinkStatus(ctx, owner); err != nil || !status.Linked || !status.CanUnlink || status.Login != "new.login" {
		t.Fatalf("unexpected Codeberg status: %+v, %v", status, err)
	}
	if err := service.unlinkOAuth(ctx, codebergProvider, owner, proof); err != nil {
		t.Fatal(err)
	}
	if _, err := service.resolveOAuthUser(ctx, codebergProvider, identity); !errors.Is(err, codebergProvider.notLinked) {
		t.Fatal("unlinked Codeberg identity can still sign in")
	}
	newUser, err := service.createOAuthUser(ctx, codebergProvider, identity, oauthUsername(codebergProvider, identity.ID, 0), "fixture-avatar")
	if err != nil || newUser == nil {
		t.Fatalf("could not create a passwordless Codeberg account: %v", err)
	}
	if err := service.unlinkOAuth(ctx, codebergProvider, newUser, proof); !errors.Is(err, codebergProvider.cannotUnlink) {
		t.Fatal("Codeberg registration can lose its only sign-in method")
	}
}
