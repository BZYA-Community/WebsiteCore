package web

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/BZYA-Community/WebsiteCore/internal/conf"
	"github.com/BZYA-Community/WebsiteCore/internal/core"
	"github.com/BZYA-Community/WebsiteCore/internal/core/ms"
	"github.com/BZYA-Community/WebsiteCore/internal/githubnet"
	model "github.com/BZYA-Community/WebsiteCore/internal/model/web"
	"github.com/BZYA-Community/WebsiteCore/internal/postcaptcha"
	"github.com/BZYA-Community/WebsiteCore/internal/servants/chain"
	"github.com/BZYA-Community/WebsiteCore/pkg/xerror"
	"github.com/gin-gonic/gin"
	"github.com/redis/rueidis"
)

const (
	githubOAuthAuthPath = "/v1/auth/github"
	githubOAuthUserPath = "/v1/user/github"
	githubOAuthReturn   = "/#/github-auth"
	githubAuthorizeURL  = "https://github.com/login/oauth/authorize"
	githubAccessURL     = "https://github.com/login/oauth/access_token"
	githubUserURL       = "https://api.github.com/user"
	githubIntentTTL     = 10 * time.Minute
	githubResultTTL     = 2 * time.Minute
)

type githubOAuthMode string

const (
	githubSignInMode githubOAuthMode = "signin"
	githubSignUpMode githubOAuthMode = "signup"
	githubBindMode   githubOAuthMode = "bind"
)

var (
	errGitHubInvalid      = xerror.NewError(23301, "GitHub 授权已取消、无效或已过期")
	errGitHubUnavailable  = xerror.NewError(23302, "GitHub 登录暂不可用")
	errGitHubConflict     = xerror.NewError(23303, "该 GitHub 账号或本站账号已绑定")
	errGitHubNotLinked    = xerror.NewError(23304, "该 GitHub 账号尚未绑定本站账号")
	errGitHubCannotUnlink = xerror.NewError(23305, "无法解绑唯一的登录方式")
)

type accountOAuth struct {
	account  *accountSecurity
	client   *http.Client
	config   *conf.GitHubOAuthConf
	callback *url.URL
	provider oauthProvider
}

type githubIntent struct {
	Mode     githubOAuthMode `json:"mode"`
	UID      int64           `json:"uid,omitempty"`
	Salt     string          `json:"salt,omitempty"`
	Verifier string          `json:"verifier"`
}

type githubResult struct {
	Mode     githubOAuthMode     `json:"mode"`
	UID      int64               `json:"uid,omitempty"`
	Salt     string              `json:"salt,omitempty"`
	Identity githubIdentity      `json:"identity,omitempty"`
	Error    int                 `json:"error,omitempty"`
	Profile  *githubProfileDraft `json:"profile,omitempty"`
}

type githubCompletion struct {
	Mode    githubOAuthMode     `json:"mode"`
	Profile *githubProfileDraft `json:"profile,omitempty"`
	*model.LoginResp
}

func newGitHubOAuth(account *accountSecurity) *accountOAuth {
	return newAccountOAuth(account, conf.GitHubOAuthSetting, githubnet.DirectClient(), githubProvider)
}

func newAccountOAuth(account *accountSecurity, config *conf.GitHubOAuthConf, client *http.Client, provider oauthProvider) *accountOAuth {
	s := &accountOAuth{account: account, config: config, client: client, provider: provider}
	if s.config != nil && s.config.Enabled && s.config.ClientID != "" && s.config.ClientSecret != "" {
		s.callback, _ = url.Parse(s.config.CallbackURL)
	}
	return s
}

func (s *accountOAuth) available() bool {
	return s != nil && s.account != nil && s.account.redis != nil && s.callback != nil
}

// The callback and handoff use browser cookies, a redirect, and a different
// authentication rule for binding than for signing in. Register them together.
func accountOAuthRouteGroups(s *accountOAuth) []routeGroup {
	if s == nil || s.account == nil {
		return nil
	}
	authRoutes := []route{
		rawPost(s.provider.authPath()+"/start", securityHandler(s.startAuth)),
		rawGet(s.provider.callbackPath, s.receiveCallback),
		withChain(rawPost(s.provider.authPath()+"/finish", securityHandler(s.finish)), chain.JwtLoose()),
	}
	userRoutes := []route{
		rawGet(s.provider.userPath(), securityHandler(s.status)),
		rawPost(s.provider.userPath()+"/start", securityHandler(s.startBind)),
		rawPost(s.provider.userPath()+"/unlink", securityHandler(s.unlink)),
	}
	if s.provider.name == "github" {
		userRoutes = append(userRoutes, rawPost(s.provider.userPath()+"/avatar", securityHandler(s.updateAvatarPreference)))
	}
	return []routeGroup{
		publicGroup("oauthAuth-"+s.provider.name, authRoutes),
		protectedGroup("oauthUser-"+s.provider.name, func() gin.HandlersChain {
			return gin.HandlersChain{chain.JWT()}
		}, userRoutes),
	}
}

func githubSignupAllowed() bool {
	return !_disallowUserRegister && (conf.WebProfileSetting == nil || conf.WebProfileSetting.AllowUserRegister)
}

func (s *accountOAuth) startAuth(c *gin.Context) (any, error) {
	if err := s.checkBrowserRequest(c); err != nil {
		return nil, err
	}
	var req struct {
		Intent  githubOAuthMode `json:"intent"`
		Captcha string          `json:"captcha_verify_param"`
	}
	if c.ShouldBindJSON(&req) != nil {
		return nil, xerror.InvalidParams
	}
	action := postcaptcha.Login
	switch req.Intent {
	case githubSignUpMode:
		if !githubSignupAllowed() {
			return nil, model.ErrDisallowUserRegister
		}
		if !conf.PhoneVerificationAvailable() {
			return nil, contactError(core.ErrContactDisabled)
		}
		action = postcaptcha.Register
	case githubSignInMode:
	default:
		return nil, xerror.InvalidParams
	}
	ctx := c.Request.Context()
	if err := s.account.rate(ctx, "oauth-start", securityIP(c), 20, 5*time.Minute); err != nil {
		return nil, err
	}
	gate, err := postcaptcha.Default()
	if err != nil {
		return nil, model.ErrWriteCaptchaUnavailable
	}
	if gate != nil && gate.Enabled(action) {
		if err = checkWriteCaptcha(ctx, gate, action, req.Captcha); err != nil {
			return nil, err
		}
	}
	return s.start(c, githubIntent{Mode: req.Intent})
}

func (s *accountOAuth) startBind(c *gin.Context) (any, error) {
	if err := s.checkBrowserRequest(c); err != nil {
		return nil, err
	}
	var proof securityProof
	if c.ShouldBindJSON(&proof) != nil || proof.Password == "" {
		return nil, xerror.InvalidParams
	}
	ctx := c.Request.Context()
	user := currentSecurityUser(c)
	if err := s.account.rate(ctx, "manage-proof", strconv.FormatInt(user.ID, 10), 8, 5*time.Minute); err != nil {
		return nil, err
	}
	if err := s.account.confirmOAuthLink(ctx, s.provider, user, proof); err != nil {
		return nil, err
	}
	return s.start(c, githubIntent{Mode: githubBindMode, UID: user.ID, Salt: user.Salt})
}

func (s *accountOAuth) checkBrowserRequest(c *gin.Context) error {
	if !s.available() {
		return s.provider.unavailable
	}
	origin := c.GetHeader("Origin")
	if !strings.EqualFold(c.Request.Host, s.callback.Host) ||
		origin != "" && !strings.EqualFold(origin, s.callback.Scheme+"://"+s.callback.Host) {
		return s.provider.invalid
	}
	return nil
}

func (s *accountOAuth) start(c *gin.Context, intent githubIntent) (any, error) {
	state, browser := githubNonce(), githubNonce()
	intent.Verifier = githubNonce()
	if err := s.save(c.Request.Context(), s.provider.key("intent", state+browser), intent, githubIntentTTL); err != nil {
		return nil, err
	}
	s.setBrowserCookie(c, browser, githubIntentTTL+githubResultTTL)
	challenge := sha256.Sum256([]byte(intent.Verifier))
	params := url.Values{
		"client_id":             {s.config.ClientID},
		"redirect_uri":          {s.config.CallbackURL},
		"state":                 {state},
		"code_challenge":        {base64.RawURLEncoding.EncodeToString(challenge[:])},
		"code_challenge_method": {"S256"},
	}
	if s.provider.name == "codeberg" {
		params.Set("response_type", "code")
	} else if intent.Mode == githubBindMode {
		params.Set("prompt", "select_account")
	}
	return gin.H{"url": s.provider.authorizeURL + "?" + params.Encode()}, nil
}

func (s *accountOAuth) receiveCallback(c *gin.Context) {
	c.Header("Cache-Control", "no-store")
	c.Header("Referrer-Policy", "no-referrer")
	if !s.available() || !strings.EqualFold(c.Request.Host, s.callback.Host) {
		c.Status(http.StatusNotFound)
		return
	}
	ctx := c.Request.Context()
	browser, _ := c.Cookie(s.cookieName())
	state := c.Query("state")
	if validGitHubNonce(browser) && validGitHubNonce(state) {
		var intent githubIntent
		if err := s.take(ctx, s.provider.key("intent", state+browser), &intent); err == nil {
			result := githubResult{Mode: intent.Mode, UID: intent.UID, Salt: intent.Salt}
			code := c.Query("code")
			if c.Query("error") != "" || code == "" || len(code) > 1024 {
				result.Error = s.provider.invalid.StatusCode()
			} else {
				identity, err := s.resolveIdentity(ctx, code, intent.Verifier)
				if err != nil {
					result.Error = err.StatusCode()
				} else {
					result.Identity = githubIdentity{ID: identity.ID, Login: identity.Login}
					if s.provider.name == "github" && (intent.Mode == githubSignUpMode || intent.Mode == githubBindMode) {
						result.Profile = identity.draft()
					}
				}
			}
			_ = s.save(ctx, s.provider.key("result", browser), result, githubResultTTL)
		}
	}
	c.Redirect(http.StatusSeeOther, "/#/"+s.provider.name+"-auth")
}

func (s *accountOAuth) finish(c *gin.Context) (any, error) {
	if err := s.checkBrowserRequest(c); err != nil {
		return nil, err
	}
	browser, _ := c.Cookie(s.cookieName())
	if !validGitHubNonce(browser) {
		return nil, s.provider.invalid
	}
	ctx := c.Request.Context()
	var result githubResult
	if err := s.take(ctx, s.provider.key("result", browser), &result); err != nil {
		return nil, err
	}
	s.setBrowserCookie(c, "", 0)
	switch result.Error {
	case s.provider.invalid.StatusCode():
		return nil, s.provider.invalid
	case s.provider.unavailable.StatusCode():
		return nil, s.provider.unavailable
	}
	if !result.Identity.validFor(s.provider) {
		return nil, s.provider.invalid
	}
	completion := &githubCompletion{Mode: result.Mode}
	var err error
	switch result.Mode {
	case githubSignInMode:
		completion.LoginResp, err = s.account.oauthSignIn(ctx, s.provider, result.Identity)
	case githubSignUpMode:
		if !githubSignupAllowed() {
			return nil, model.ErrDisallowUserRegister
		}
		if !conf.PhoneVerificationAvailable() {
			return nil, contactError(core.ErrContactDisabled)
		}
		completion.LoginResp, err = s.account.oauthSignUp(ctx, s.provider, result.Identity)
	case githubBindMode:
		value, _ := c.Get("USER")
		user, _ := value.(*ms.User)
		if user == nil || user.Model == nil || user.ID != result.UID || user.Salt != result.Salt || user.OAuthPhonePending() {
			return nil, s.provider.invalid
		}
		err = s.account.bindOAuth(ctx, s.provider, user.ID, user.Salt, result.Identity)
	default:
		return nil, s.provider.invalid
	}
	if err == nil && s.provider.name == "github" && result.Mode != githubSignInMode {
		completion.Profile = result.Profile
	}
	return completion, err
}

func (s *accountOAuth) status(c *gin.Context) (any, error) {
	if s.provider.name == "codeberg" {
		status, err := s.account.codebergLinkStatus(c.Request.Context(), currentSecurityUser(c))
		return struct {
			OAuthLinkStatus
			Available bool `json:"available"`
		}{OAuthLinkStatus: status, Available: s.available()}, err
	}
	status, err := s.account.githubLinkStatus(c.Request.Context(), currentSecurityUser(c))
	return struct {
		githubLinkStatus
		Available bool `json:"available"`
	}{githubLinkStatus: status, Available: s.available()}, err
}

func (s *accountOAuth) unlink(c *gin.Context) (any, error) {
	var proof securityProof
	if c.ShouldBindJSON(&proof) != nil || proof.Password == "" {
		return nil, xerror.InvalidParams
	}
	ctx := c.Request.Context()
	user := currentSecurityUser(c)
	if err := s.account.rate(ctx, "manage-proof", strconv.FormatInt(user.ID, 10), 8, 5*time.Minute); err != nil {
		return nil, err
	}
	return nil, s.account.unlinkOAuth(ctx, s.provider, user, proof)
}

func githubNonce() string {
	var bytes [32]byte
	rand.Read(bytes[:])
	return base64.RawURLEncoding.EncodeToString(bytes[:])
}

func validGitHubNonce(value string) bool {
	if len(value) != base64.RawURLEncoding.EncodedLen(32) {
		return false
	}
	_, err := base64.RawURLEncoding.Strict().DecodeString(value)
	return err == nil
}

func githubKey(kind, nonce string) string {
	return githubProvider.key(kind, nonce)
}

func (p oauthProvider) key(kind, nonce string) string {
	sum := sha256.Sum256([]byte(nonce))
	return "websitecore:" + p.name + "-oauth:v1:" + kind + ":" + base64.RawURLEncoding.EncodeToString(sum[:])
}

func (s *accountOAuth) save(ctx context.Context, key string, value any, ttl time.Duration) error {
	encoded, err := json.Marshal(value)
	if err != nil {
		return s.provider.unavailable
	}
	if err := s.account.redis.Do(ctx, s.account.redis.B().Set().Key(key).Value(string(encoded)).Ex(ttl).Build()).Error(); err != nil {
		return s.provider.unavailable
	}
	return nil
}

func (s *accountOAuth) take(ctx context.Context, key string, value any) error {
	encoded, err := s.account.redis.Do(ctx, s.account.redis.B().Getdel().Key(key).Build()).ToString()
	if rueidis.IsRedisNil(err) {
		return s.provider.invalid
	}
	if err != nil || json.Unmarshal([]byte(encoded), value) != nil {
		return s.provider.unavailable
	}
	return nil
}

func (s *accountOAuth) cookieName() string {
	name := "websitecore_" + s.provider.name + "_oauth"
	if s.callback.Scheme == "https" {
		return "__Host-" + name
	}
	return name
}

func (s *accountOAuth) setBrowserCookie(c *gin.Context, value string, age time.Duration) {
	maxAge := int(age.Seconds())
	if age == 0 {
		maxAge = -1
	}
	secure := s.callback.Scheme == "https"
	path := s.provider.authPath()
	if secure {
		// The __Host- prefix prevents sibling subdomains from setting this cookie.
		path = "/"
	}
	http.SetCookie(c.Writer, &http.Cookie{
		Name: s.cookieName(), Value: value, Path: path,
		MaxAge: maxAge, HttpOnly: true, Secure: secure, SameSite: http.SameSiteLaxMode,
	})
}

func (s *accountOAuth) resolveGitHubIdentity(ctx context.Context, code, verifier string) (githubIdentity, *xerror.Error) {
	return s.resolveIdentity(ctx, code, verifier)
}

func (s *accountOAuth) resolveIdentity(ctx context.Context, code, verifier string) (githubIdentity, *xerror.Error) {
	var identity githubIdentity
	if !validGitHubNonce(verifier) {
		return identity, s.provider.invalid
	}
	form := url.Values{
		"client_id":     {s.config.ClientID},
		"client_secret": {s.config.ClientSecret},
		"redirect_uri":  {s.config.CallbackURL},
		"code":          {code},
		"code_verifier": {verifier},
	}
	if s.provider.name == "codeberg" {
		form.Set("grant_type", "authorization_code")
	}
	tokenRequest, err := http.NewRequestWithContext(ctx, http.MethodPost, s.provider.tokenURL, strings.NewReader(form.Encode()))
	if err != nil {
		return identity, s.provider.unavailable
	}
	tokenRequest.Header.Set("Accept", "application/json")
	tokenRequest.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	var credential struct {
		AccessToken string `json:"access_token"`
		TokenType   string `json:"token_type"`
		Error       string `json:"error"`
	}
	if !s.decodeResponse(tokenRequest, &credential) {
		return identity, s.provider.unavailable
	}
	if credential.Error == "bad_verification_code" || credential.Error == "invalid_grant" {
		return identity, s.provider.invalid
	}
	tokenLimit := 512
	if s.provider.name == "codeberg" {
		tokenLimit = 4096
	}
	if credential.Error != "" || !strings.EqualFold(credential.TokenType, "bearer") ||
		credential.AccessToken == "" || len(credential.AccessToken) > tokenLimit ||
		strings.IndexFunc(credential.AccessToken, func(r rune) bool { return r <= ' ' || r >= 127 }) >= 0 {
		return identity, s.provider.unavailable
	}
	userRequest, err := http.NewRequestWithContext(ctx, http.MethodGet, s.provider.userURL, nil)
	if err != nil {
		return identity, s.provider.unavailable
	}
	userRequest.Header.Set("Authorization", "Bearer "+credential.AccessToken)
	if s.provider.name == "github" {
		userRequest.Header.Set("Accept", "application/vnd.github+json")
		userRequest.Header.Set("X-GitHub-Api-Version", "2022-11-28")
	} else {
		userRequest.Header.Set("Accept", "application/json")
	}
	if !s.decodeResponse(userRequest, &identity) || !identity.validFor(s.provider) {
		return githubIdentity{}, s.provider.unavailable
	}
	return identity, nil
}

func (s *accountOAuth) decodeResponse(req *http.Request, result any) bool {
	req.Header.Set("User-Agent", "WebsiteCore")
	resp, err := s.client.Do(req)
	if err != nil {
		return false
	}
	defer resp.Body.Close()
	accepted := resp.StatusCode == http.StatusOK ||
		s.provider.name == "codeberg" && req.Method == http.MethodPost && resp.StatusCode == http.StatusBadRequest
	return accepted && json.NewDecoder(io.LimitReader(resp.Body, 256<<10)).Decode(result) == nil
}
