package web

import (
	"context"
	"errors"

	"github.com/BZYA-Community/WebsiteCore/internal/conf"
	"github.com/BZYA-Community/WebsiteCore/internal/model/web"
	"github.com/BZYA-Community/WebsiteCore/internal/postcaptcha"
	"github.com/BZYA-Community/WebsiteCore/internal/servants/chain"
	"github.com/BZYA-Community/WebsiteCore/pkg/app"
	"github.com/gin-gonic/gin"
)

type captchaVerifier interface {
	Verify(context.Context, postcaptcha.Action, string) error
}

func checkWriteCaptcha(ctx context.Context, verifier captchaVerifier, action postcaptcha.Action, proof string) error {
	if verifier == nil {
		return nil
	}
	if ctx == nil {
		ctx = context.Background()
	}
	switch err := verifier.Verify(ctx, action, proof); {
	case err == nil:
		return nil
	case errors.Is(err, postcaptcha.ErrRejected):
		return web.ErrWriteCaptchaRejected
	default:
		return web.ErrWriteCaptchaUnavailable
	}
}

func registerWriteCaptcha(e *gin.Engine) {
	e.GET("/v1/write-captcha/login", writeCaptchaScene(postcaptcha.Login))
	e.GET("/v1/write-captcha/register", writeCaptchaScene(postcaptcha.Register))
	e.GET("/v1/write-captcha/sms-login", securityHandler(passwordRecoveryScene))
	e.GET("/v1/write-captcha/recovery", securityHandler(passwordRecoveryScene))
	router := e.Group("/v1/write-captcha", chain.JWT(), chain.Authorize())
	router.GET("/post", writeCaptchaScene(postcaptcha.Post))
	router.GET("/comment", writeCaptchaScene(postcaptcha.Comment))
	router.GET("/sms", writeCaptchaScene(postcaptcha.SMS))
}

func writeCaptchaScene(action postcaptcha.Action) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Header("Cache-Control", "no-store")
		response := app.NewResponse(c)
		if action == postcaptcha.SMS {
			user := currentSecurityUser(c)
			if !conf.PhoneVerificationAvailable() || (conf.VerificationMode() != "phone" && !user.OAuthSignup) {
				response.ToErrorResponse(web.ErrWriteCaptchaUnavailable)
				return
			}
		}
		gate, err := postcaptcha.Default()
		if err != nil {
			response.ToErrorResponse(web.ErrWriteCaptchaUnavailable)
			return
		}
		scene, err := gate.WidgetScene(action)
		if err != nil {
			response.ToErrorResponse(web.ErrWriteCaptchaUnavailable)
			return
		}
		response.ToResponse(scene)
	}
}
