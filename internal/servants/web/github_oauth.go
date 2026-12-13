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
	githubOAuthCookie   = "websitecore_github_oauth"
	githubOAuthPrefix   = "websitecore:github-oauth:v1:"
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

type githubOAuth struct {
	account  *accountSecurity
	client   *http.Client
	config   *conf.GitHubOAuthConf
	callback *url.URL
}

type githubIntent struct {
	Mode     githubOAuthMode `json:"mode"`
	UID      int64           `json:"uid,omitempty"`
	Salt     string          `json:"salt,omitempty"`
	Verifier string          `json:"verifier"`
}

type githubResult struct {
	Mode     githubOAuthMode `json:"mode"`
	UID      int64           `json:"uid,omitempty"`
	Salt     string          `json:"salt,omitempty"`
	Identity githubIdentity  `json:"identity,omitempty"`
	Error    int             `json:"error,omitempty"`
}

type githubCompletion struct {
	Mode githubOAuthMode `json:"mode"`
	*model.LoginResp
}

func newGitHubOAuth(account *accountSecurity) *githubOAuth {
	s := &githubOAuth{account: account, config: conf.GitHubOAuthSetting, client: githubnet.DirectClient()}
	if s.config != nil && s.config.Enabled && s.config.ClientID != "" && s.config.ClientSecret != "" {
		s.callback, _ = url.Parse(s.config.CallbackURL)
	}
	return s
}

func (s *githubOAuth) available() bool {
	return s != nil && s.account != nil && s.account.redis != nil && s.callback != nil
}

// The callback and handoff use browser cookies, a redirect, and a different
// authentication rule for binding than for signing in. Register them together.
func registerGitHubOAuth(e *gin.Engine, s *githubOAuth) {
	if s.account == nil {
		return
	}
	auth := e.Group(githubOAuthAuthPath)
	auth.POST("/start", securityHandler(s.startAuth))
	e.GET(conf.GitHubOAuthCallbackPath, s.receiveCallback)
	auth.POST("/finish", chain.JwtLoose(), securityHandler(s.finish))
	user := e.Group(githubOAuthUserPath, chain.JWT(), chain.Authorize())
	user.GET("", securityHandler(s.status))
	user.POST("/start", securityHandler(s.startBind))
	user.POST("/unlink", securityHandler(s.unlink))
	user.POST("/avatar", securityHandler(s.updateAvatarPreference))
}

func githubSignupAllowed() bool {
	return !_disallowUserRegister && (conf.WebProfileSetting == nil || conf.WebProfileSetting.AllowUserRegister)
}

func (s *githubOAuth) startAuth(c *gin.Context) (any, error) {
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
		action = postcaptcha.Register
	case githubSignInMode:
	default:
		return nil, xerror.InvalidParams
	}
	ctx := c.Request.Context()
	if err := s.account.rate(ctx, "github-start", securityIP(c), 20, 5*time.Minute); err != nil {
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

func (s *githubOAuth) startBind(c *gin.Context) (any, error) {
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
	if err := s.account.confirmGitHubLink(ctx, user, proof); err != nil {
		return nil, err
	}
	return s.start(c, githubIntent{Mode: githubBindMode, UID: user.ID, Salt: user.Salt})
}

func (s *githubOAuth) checkBrowserRequest(c *gin.Context) error {
	if !s.available() {
		return errGitHubUnavailable
	}
	origin := c.GetHeader("Origin")
	if !strings.EqualFold(c.Request.Host, s.callback.Host) ||
		origin != "" && !strings.EqualFold(origin, s.callback.Scheme+"://"+s.callback.Host) {
		return errGitHubInvalid
	}
	return nil
}

func (s *githubOAuth) start(c *gin.Context, intent githubIntent) (any, error) {
	state, browser := githubNonce(), githubNonce()
	intent.Verifier = githubNonce()
	if err := s.save(c.Request.Context(), githubKey("intent", state+browser), intent, githubIntentTTL); err != nil {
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
	if intent.Mode == githubBindMode {
		params.Set("prompt", "select_account")
	}
	return gin.H{"url": githubAuthorizeURL + "?" + params.Encode()}, nil
}

func (s *githubOAuth) receiveCallback(c *gin.Context) {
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
		if err := s.take(ctx, githubKey("intent", state+browser), &intent); err == nil {
			result := githubResult{Mode: intent.Mode, UID: intent.UID, Salt: intent.Salt}
			code := c.Query("code")
			if c.Query("error") != "" || code == "" || len(code) > 1024 {
				result.Error = errGitHubInvalid.StatusCode()
			} else {
				identity, err := s.resolveGitHubIdentity(ctx, code, intent.Verifier)
				if err != nil {
					result.Error = err.StatusCode()
				} else {
					result.Identity = identity
				}
			}
			_ = s.save(ctx, githubKey("result", browser), result, githubResultTTL)
		}
	}
	c.Redirect(http.StatusSeeOther, githubOAuthReturn)
}

func (s *githubOAuth) finish(c *gin.Context) (any, error) {
	if err := s.checkBrowserRequest(c); err != nil {
		return nil, err
	}
	browser, _ := c.Cookie(s.cookieName())
	if !validGitHubNonce(browser) {
		return nil, errGitHubInvalid
	}
	ctx := c.Request.Context()
	var result githubResult
	if err := s.take(ctx, githubKey("result", browser), &result); err != nil {
		return nil, err
	}
	s.setBrowserCookie(c, "", 0)
	switch result.Error {
	case errGitHubInvalid.StatusCode():
		return nil, errGitHubInvalid
	case errGitHubUnavailable.StatusCode():
		return nil, errGitHubUnavailable
	}
	if !result.Identity.valid() {
		return nil, errGitHubInvalid
	}
	completion := &githubCompletion{Mode: result.Mode}
	var err error
	switch result.Mode {
	case githubSignInMode:
		completion.LoginResp, err = s.account.githubSignIn(ctx, result.Identity)
	case githubSignUpMode:
		if !githubSignupAllowed() {
			return nil, model.ErrDisallowUserRegister
		}
		completion.LoginResp, err = s.account.githubSignUp(ctx, result.Identity)
	case githubBindMode:
		value, _ := c.Get("USER")
		user, _ := value.(*ms.User)
		if user == nil || user.Model == nil || user.ID != result.UID || user.Salt != result.Salt {
			return nil, errGitHubInvalid
		}
		err = s.account.bindGitHub(ctx, user.ID, user.Salt, result.Identity)
	default:
		return nil, errGitHubInvalid
	}
	return completion, err
}

func (s *githubOAuth) status(c *gin.Context) (any, error) {
	status, err := s.account.githubLinkStatus(c.Request.Context(), currentSecurityUser(c))
	return struct {
		githubLinkStatus
		Available bool `json:"available"`
	}{githubLinkStatus: status, Available: s.available()}, err
}

func (s *githubOAuth) unlink(c *gin.Context) (any, error) {
	var proof securityProof
	if c.ShouldBindJSON(&proof) != nil || proof.Password == "" {
		return nil, xerror.InvalidParams
	}
	ctx := c.Request.Context()
	user := currentSecurityUser(c)
	if err := s.account.rate(ctx, "manage-proof", strconv.FormatInt(user.ID, 10), 8, 5*time.Minute); err != nil {
		return nil, err
	}
	return nil, s.account.unlinkGitHub(ctx, user, proof)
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
	sum := sha256.Sum256([]byte(nonce))
	return githubOAuthPrefix + kind + ":" + base64.RawURLEncoding.EncodeToString(sum[:])
}

func (s *githubOAuth) save(ctx context.Context, key string, value any, ttl time.Duration) error {
	encoded, err := json.Marshal(value)
	if err != nil {
		return errGitHubUnavailable
	}
	if err := s.account.redis.Do(ctx, s.account.redis.B().Set().Key(key).Value(string(encoded)).Ex(ttl).Build()).Error(); err != nil {
		return errGitHubUnavailable
	}
	return nil
}

func (s *githubOAuth) take(ctx context.Context, key string, value any) error {
	encoded, err := s.account.redis.Do(ctx, s.account.redis.B().Getdel().Key(key).Build()).ToString()
	if rueidis.IsRedisNil(err) {
		return errGitHubInvalid
	}
	if err != nil || json.Unmarshal([]byte(encoded), value) != nil {
		return errGitHubUnavailable
	}
	return nil
}

func (s *githubOAuth) cookieName() string {
	if s.callback.Scheme == "https" {
		return "__Host-" + githubOAuthCookie
	}
	return githubOAuthCookie
}

func (s *githubOAuth) setBrowserCookie(c *gin.Context, value string, age time.Duration) {
	maxAge := int(age.Seconds())
	if age == 0 {
		maxAge = -1
	}
	secure := s.callback.Scheme == "https"
	path := githubOAuthAuthPath
	if secure {
		// The __Host- prefix prevents sibling subdomains from setting this cookie.
		path = "/"
	}
	http.SetCookie(c.Writer, &http.Cookie{
		Name: s.cookieName(), Value: value, Path: path,
		MaxAge: maxAge, HttpOnly: true, Secure: secure, SameSite: http.SameSiteLaxMode,
	})
}

func (s *githubOAuth) resolveGitHubIdentity(ctx context.Context, code, verifier string) (githubIdentity, *xerror.Error) {
	var identity githubIdentity
	if !validGitHubNonce(verifier) {
		return identity, errGitHubInvalid
	}
	form := url.Values{
		"client_id":     {s.config.ClientID},
		"client_secret": {s.config.ClientSecret},
		"redirect_uri":  {s.config.CallbackURL},
		"code":          {code},
		"code_verifier": {verifier},
	}
	tokenRequest, err := http.NewRequestWithContext(ctx, http.MethodPost, githubAccessURL, strings.NewReader(form.Encode()))
	if err != nil {
		return identity, errGitHubUnavailable
	}
	tokenRequest.Header.Set("Accept", "application/json")
	tokenRequest.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	var credential struct {
		AccessToken string `json:"access_token"`
		TokenType   string `json:"token_type"`
		Error       string `json:"error"`
	}
	if !s.decodeResponse(tokenRequest, &credential) {
		return identity, errGitHubUnavailable
	}
	if credential.Error == "bad_verification_code" {
		return identity, errGitHubInvalid
	}
	if credential.Error != "" || !strings.EqualFold(credential.TokenType, "bearer") ||
		credential.AccessToken == "" || len(credential.AccessToken) > 512 ||
		strings.IndexFunc(credential.AccessToken, func(r rune) bool { return r <= ' ' || r >= 127 }) >= 0 {
		return identity, errGitHubUnavailable
	}
	userRequest, err := http.NewRequestWithContext(ctx, http.MethodGet, githubUserURL, nil)
	if err != nil {
		return identity, errGitHubUnavailable
	}
	userRequest.Header.Set("Accept", "application/vnd.github+json")
	userRequest.Header.Set("Authorization", "Bearer "+credential.AccessToken)
	userRequest.Header.Set("X-GitHub-Api-Version", "2022-11-28")
	if !s.decodeResponse(userRequest, &identity) || !identity.valid() {
		return githubIdentity{}, errGitHubUnavailable
	}
	return identity, nil
}

func (s *githubOAuth) decodeResponse(req *http.Request, result any) bool {
	req.Header.Set("User-Agent", "WebsiteCore")
	resp, err := s.client.Do(req)
	if err != nil {
		return false
	}
	defer resp.Body.Close()
	return resp.StatusCode == http.StatusOK && json.NewDecoder(io.LimitReader(resp.Body, 256<<10)).Decode(result) == nil
}
