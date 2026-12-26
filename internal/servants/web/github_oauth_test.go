package web

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strings"
	"testing"

	"github.com/BZYA-Community/WebsiteCore/internal/conf"
	"github.com/gin-gonic/gin"
	"github.com/redis/rueidis"
)

const githubFixtureOrigin = "https://forum.example.test"

type githubMockTransport func(*http.Request) (*http.Response, error)

func (f githubMockTransport) RoundTrip(req *http.Request) (*http.Response, error) { return f(req) }

func githubFixtureOAuth(t *testing.T) *accountOAuth {
	t.Helper()
	s := newGitHubOAuth(nil)
	s.config = &conf.GitHubOAuthConf{
		Enabled: true, ClientID: "fixture-client", ClientSecret: "fixture-secret",
		CallbackURL: githubFixtureOrigin + conf.GitHubOAuthCallbackPath,
	}
	var err error
	s.callback, err = url.Parse(s.config.CallbackURL)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func githubFixtureResponse(status int, body string) *http.Response {
	return &http.Response{StatusCode: status, Header: make(http.Header), Body: io.NopCloser(strings.NewReader(body))}
}

func TestGitHubProviderUsesFixedEndpointsAndPKCE(t *testing.T) {
	s := githubFixtureOAuth(t)
	verifier := githubNonce()
	var calls int
	s.client.Transport = githubMockTransport(func(req *http.Request) (*http.Response, error) {
		calls++
		switch calls {
		case 1:
			if req.Method != http.MethodPost || req.URL.String() != githubAccessURL || req.Header.Get("Accept") != "application/json" {
				t.Fatalf("unexpected token request: %s %s", req.Method, req.URL)
			}
			if err := req.ParseForm(); err != nil {
				t.Fatal(err)
			}
			for key, want := range map[string]string{
				"client_id": s.config.ClientID, "client_secret": s.config.ClientSecret, "code": "fixture-code",
				"redirect_uri": s.config.CallbackURL, "code_verifier": verifier,
			} {
				if req.PostForm.Get(key) != want {
					t.Fatalf("missing or incorrect token form field %s", key)
				}
			}
			return githubFixtureResponse(200, `{"access_token":"fixture-provider-token","token_type":"bearer","refresh_token":"not-used"}`), nil
		case 2:
			if req.Method != http.MethodGet || req.URL.String() != githubUserURL || req.Header.Get("Authorization") != "Bearer fixture-provider-token" {
				t.Fatalf("unexpected identity request: %s %s", req.Method, req.URL)
			}
			return githubFixtureResponse(200, `{"id":723456,"login":"github-fixture","email":"ignored@example.test"}`), nil
		default:
			t.Fatal("unexpected additional provider call")
			return nil, nil
		}
	})
	profile, err := s.resolveGitHubIdentity(context.Background(), "fixture-code", verifier)
	if err != nil || profile != (githubIdentity{ID: 723456, Login: "github-fixture"}) || calls != 2 {
		t.Fatalf("profile = %+v, calls = %d, error = %v", profile, calls, err)
	}
}

func TestGitHubProviderRefusesRedirect(t *testing.T) {
	s := githubFixtureOAuth(t)
	var calls int
	s.client.Transport = githubMockTransport(func(req *http.Request) (*http.Response, error) {
		calls++
		resp := githubFixtureResponse(http.StatusTemporaryRedirect, "")
		resp.Header.Set("Location", "https://elsewhere.example.test/token")
		return resp, nil
	})
	if _, err := s.resolveGitHubIdentity(context.Background(), "fixture-code", githubNonce()); err != errGitHubUnavailable || calls != 1 {
		t.Fatalf("calls = %d, error = %v", calls, err)
	}
}

func TestGitHubOAuthBrowserStateAndSingleUseHandoff(t *testing.T) {
	addr := os.Getenv("TEST_REDIS_ADDR")
	if addr == "" {
		t.Skip("TEST_REDIS_ADDR is not configured")
	}
	redis, err := rueidis.NewClient(rueidis.ClientOption{InitAddress: []string{addr}, ForceSingleClient: true})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(redis.Close)
	s := githubFixtureOAuth(t)
	s.account = &accountSecurity{redis: redis}
	var calls int
	var challenge string
	s.client.Transport = githubMockTransport(func(req *http.Request) (*http.Response, error) {
		calls++
		if req.URL.String() == githubAccessURL {
			if err := req.ParseForm(); err != nil {
				t.Fatal(err)
			}
			hash := sha256.Sum256([]byte(req.PostForm.Get("code_verifier")))
			if base64.RawURLEncoding.EncodeToString(hash[:]) != challenge {
				t.Fatal("callback did not send the matching PKCE verifier")
			}
			return githubFixtureResponse(200, `{"access_token":"fixture-provider-token","token_type":"bearer"}`), nil
		}
		return githubFixtureResponse(200, `{"id":723456,"login":"fixture"}`), nil
	})
	e := gin.New()
	e.POST(githubOAuthUserPath+"/start", securityHandler(func(c *gin.Context) (any, error) {
		return s.start(c, githubIntent{Mode: githubBindMode, UID: 123, Salt: "session-salt"})
	}))
	e.GET(conf.GitHubOAuthCallbackPath, s.receiveCallback)
	e.POST(githubOAuthAuthPath+"/finish", securityHandler(s.finish))
	call := func(method, path, origin string, cookie *http.Cookie) *httptest.ResponseRecorder {
		req := httptest.NewRequest(method, githubFixtureOrigin+path, nil)
		if cookie != nil {
			req.AddCookie(cookie)
		}
		if origin != "" {
			req.Header.Set("Origin", origin)
		}
		response := httptest.NewRecorder()
		e.ServeHTTP(response, req)
		return response
	}
	start := call(http.MethodPost, githubOAuthUserPath+"/start", githubFixtureOrigin, nil)
	var payload struct {
		Code int `json:"code"`
		Data struct {
			URL string `json:"url"`
		} `json:"data"`
	}
	if err := json.Unmarshal(start.Body.Bytes(), &payload); err != nil || payload.Code != 0 {
		t.Fatalf("start failed and returned application code %d: %v", payload.Code, err)
	}
	redirect, err := url.Parse(payload.Data.URL)
	if err != nil || redirect.Host != "github.com" || redirect.Scheme != "https" ||
		redirect.Query().Get("redirect_uri") != s.config.CallbackURL || redirect.Query().Has("scope") {
		t.Fatal("authorization URL did not use the fixed, minimal-scope GitHub flow")
	}
	state := redirect.Query().Get("state")
	challenge = redirect.Query().Get("code_challenge")
	if !validGitHubNonce(state) || !validGitHubNonce(challenge) || redirect.Query().Get("code_challenge_method") != "S256" {
		t.Fatal("authorization URL is missing state or PKCE")
	}
	cookies := start.Result().Cookies()
	if len(cookies) != 1 || !cookies[0].Secure || !cookies[0].HttpOnly || cookies[0].SameSite != http.SameSiteLaxMode ||
		cookies[0].Path != "/" || cookies[0].Domain != "" || !strings.HasPrefix(cookies[0].Name, "__Host-") {
		t.Fatal("authorization browser ticket cookie is not host bound")
	}
	browser := cookies[0]
	callback := conf.GitHubOAuthCallbackPath + "?code=fixture-code&state=" + state
	foreign := *browser
	foreign.Value = githubNonce()
	call(http.MethodGet, callback, "", &foreign)
	call(http.MethodGet, conf.GitHubOAuthCallbackPath+"?code=fixture-code&state="+githubNonce(), "", browser)
	if calls != 0 {
		t.Fatal("a mismatched browser or state reached the token endpoint")
	}
	received := call(http.MethodGet, callback, "", browser)
	if received.Code != http.StatusSeeOther || received.Header().Get("Location") != githubOAuthReturn ||
		received.Header().Get("Referrer-Policy") != "no-referrer" || received.Header().Get("Cache-Control") != "no-store" {
		t.Fatalf("unexpected callback status or headers: %d", received.Code)
	}
	call(http.MethodGet, callback, "", browser)
	if calls != 2 {
		t.Fatalf("unexpected provider call count after replay: %d", calls)
	}
	resultKey := githubKey("result", browser.Value)
	stored, err := redis.Do(context.Background(), redis.B().Get().Key(resultKey).Build()).ToString()
	if err != nil || strings.Contains(stored, "fixture-provider-token") || strings.Contains(stored, "fixture-code") {
		t.Fatalf("callback handoff missing or stored a credential: %v", err)
	}
	call(http.MethodPost, githubOAuthAuthPath+"/finish", "https://other.example.test", browser)
	if err := redis.Do(context.Background(), redis.B().Get().Key(resultKey).Build()).Error(); err != nil {
		t.Fatal("a foreign origin consumed the handoff")
	}
	finish := call(http.MethodPost, githubOAuthAuthPath+"/finish", githubFixtureOrigin, browser)
	var failed struct{ Code int }
	if err := json.Unmarshal(finish.Body.Bytes(), &failed); err != nil || failed.Code != errGitHubInvalid.StatusCode() {
		t.Fatalf("binding handoff without its JWT returned code %d: %v", failed.Code, err)
	}
	if err := redis.Do(context.Background(), redis.B().Get().Key(resultKey).Build()).Error(); !rueidis.IsRedisNil(err) {
		t.Fatal("same-browser handoff was not consumed atomically")
	}
}

// In-process issuer for the opt-in test pipe only. Exercise the actual start,
// callback and finish routes and never request a token from a network service.
func smokeGitHub(account *accountSecurity) *accountOAuth {
	config := &conf.GitHubOAuthConf{
		Enabled: true, ClientID: "smoke-client", ClientSecret: "smoke-only",
		CallbackURL: "https://starisle.test" + conf.GitHubOAuthCallbackPath,
	}
	client := &http.Client{Transport: githubMockTransport(func(req *http.Request) (*http.Response, error) {
		switch req.URL.String() {
		case githubAccessURL:
			if req.Method == http.MethodPost && req.ParseForm() == nil {
				form := req.PostForm
				challenge := sha256.Sum256([]byte(form.Get("code_verifier")))
				if form.Get("code") == base64.RawURLEncoding.EncodeToString(challenge[:]) &&
					form.Get("client_id") == config.ClientID && form.Get("client_secret") == config.ClientSecret &&
					form.Get("redirect_uri") == config.CallbackURL {
					return githubFixtureResponse(200, `{"access_token":"smoke-issuer-only","token_type":"bearer"}`), nil
				}
			}
		case githubUserURL:
			if req.Method == http.MethodGet && req.Header.Get("Authorization") == "Bearer smoke-issuer-only" {
				return githubFixtureResponse(200, `{"id":723456,"login":"github-fixture","name":"星屿同学","bio":"Studying robotics","blog":"https://example.org/robotics","email":"hidden@example.invalid","location":"private-location"}`), nil
			}
		}
		return githubFixtureResponse(http.StatusBadRequest, `{"error":"invalid_grant"}`), nil
	})}
	return newAccountOAuth(account, config, client, githubProvider)
}

func TestGitHubProfileDraft(t *testing.T) {
	identity := githubIdentity{ID: 4, Login: "octo", Name: "  Public  User ", Bio: "  bio  ", Blog: " https://example.org "}
	if got := *identity.draft(); got != (githubProfileDraft{GitHub: "octo", Display: "Public User", Bio: "bio", Website: "https://example.org"}) {
		t.Fatalf("unexpected public details %#v", got)
	}
	identity.Blog = "https://127.0.0.1/private"
	identity.Name = strings.Repeat("界", 13)
	identity.Bio = "unsafe\u202e"
	if got := *identity.draft(); got != (githubProfileDraft{GitHub: "octo", Display: "octo"}) {
		t.Fatalf("invalid draft did not fall back safely %#v", got)
	}
}
