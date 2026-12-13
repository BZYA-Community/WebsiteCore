package web

import (
	"net/http"
	"time"

	"github.com/BZYA-Community/WebsiteCore/internal/conf"
	"github.com/BZYA-Community/WebsiteCore/pkg/xerror"
)

const (
	codebergAuthorizeURL = "https://codeberg.org/login/oauth/authorize"
	codebergAccessURL    = "https://codeberg.org/login/oauth/access_token"
	codebergUserURL      = "https://codeberg.org/api/v1/user"
)

type oauthProvider struct {
	name, authorizeURL, tokenURL, userURL, callbackPath     string
	table, idColumn, loginColumn, usernamePrefix            string
	invalid, unavailable, conflict, notLinked, cannotUnlink *xerror.Error
}

var githubProvider = oauthProvider{
	name: "github", authorizeURL: githubAuthorizeURL, tokenURL: githubAccessURL, userURL: githubUserURL,
	callbackPath: conf.GitHubOAuthCallbackPath,
	table:        githubAccountTable, idColumn: "github_user_id", loginColumn: "github_login", usernamePrefix: "gh",
	invalid: errGitHubInvalid, unavailable: errGitHubUnavailable, conflict: errGitHubConflict,
	notLinked: errGitHubNotLinked, cannotUnlink: errGitHubCannotUnlink,
}

var codebergProvider = oauthProvider{
	name: "codeberg", authorizeURL: codebergAuthorizeURL, tokenURL: codebergAccessURL, userURL: codebergUserURL,
	callbackPath: conf.CodebergOAuthCallbackPath,
	table:        "p_account_codeberg", idColumn: "codeberg_user_id", loginColumn: "codeberg_login", usernamePrefix: "cb",
	invalid:      xerror.NewError(23311, "Codeberg 授权已取消、无效或已过期"),
	unavailable:  xerror.NewError(23312, "Codeberg 登录暂不可用"),
	conflict:     xerror.NewError(23313, "该 Codeberg 账号或本站账号已绑定"),
	notLinked:    xerror.NewError(23314, "该 Codeberg 账号尚未绑定本站账号"),
	cannotUnlink: xerror.NewError(23315, "无法解绑唯一的登录方式"),
}

func (p oauthProvider) authPath() string { return "/v1/auth/" + p.name }
func (p oauthProvider) userPath() string { return "/v1/user/" + p.name }

func newCodebergOAuth(account *accountSecurity) *accountOAuth {
	client := &http.Client{
		Timeout:       8 * time.Second,
		CheckRedirect: func(_ *http.Request, _ []*http.Request) error { return http.ErrUseLastResponse },
	}
	return newAccountOAuth(account, (*conf.GitHubOAuthConf)(conf.CodebergOAuthSetting), client, codebergProvider)
}
