package web

import (
	"context"

	"github.com/gin-gonic/gin"
)

type GetUserGitHubProfileReq struct {
	BaseInfo       `form:"-" binding:"-"`
	Username       string          `form:"username" binding:"required,max=100"`
	RequestContext context.Context `form:"-" binding:"-"`
}

func (r *GetUserGitHubProfileReq) Bind(c *gin.Context) error {
	c.Header("Cache-Control", "no-store")
	r.RequestContext = c.Request.Context()
	return bindAny(c, r)
}

type GetUserGitHubProfileResp struct {
	Login        string                       `json:"login"`
	URL          string                       `json:"url"`
	Readme       string                       `json:"readme,omitempty"`
	ReadmeBase   string                       `json:"readme_base,omitempty"`
	Repositories []PublicGitHubRepositoryInfo `json:"repositories,omitempty"`
}

type PublicGitHubRepositoryInfo struct {
	Name        string `json:"name"`
	URL         string `json:"url"`
	Description string `json:"description,omitempty"`
	Language    string `json:"language,omitempty"`
	Stars       int    `json:"stars"`
}
