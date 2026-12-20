package web

import (
	"github.com/BZYA-Community/WebsiteCore/internal/accountsecurity"
	"github.com/BZYA-Community/WebsiteCore/internal/servants/chain"
	"github.com/BZYA-Community/WebsiteCore/pkg/xerror"
	"github.com/gin-gonic/gin"
)

// Exchange an already authenticated login result, including any required
// second factor. Existing non-browser clients continue using Bearer tokens.
func registerBrowserSession(e *gin.Engine) {
	e.POST("/v1/auth/session", chain.JWT(), securityHandler(func(c *gin.Context) (any, error) {
		var req struct {
			Remember bool `json:"remember"`
		}
		if c.ShouldBindJSON(&req) != nil {
			return nil, errSecurityInvalid
		}
		tag := accountsecurity.StartBrowserSession(c.Writer, c.Request, c.GetInt64("UID"), c.GetTime("JWT_EXPIRY"), req.Remember)
		if tag == "" {
			return nil, xerror.UnauthorizedTokenError
		}
		return gin.H{"tag": tag}, nil
	}))
	e.POST("/v1/auth/session/logout", securityHandler(func(c *gin.Context) (any, error) {
		accountsecurity.EndBrowserSession(c.Writer, c.Request)
		return gin.H{}, nil
	}))
}
