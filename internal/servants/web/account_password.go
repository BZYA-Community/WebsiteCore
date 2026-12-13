package web

import (
	"crypto/rand"
	"errors"
	"strconv"
	"time"

	"github.com/BZYA-Community/WebsiteCore/internal/conf"
	"github.com/BZYA-Community/WebsiteCore/internal/core"
	model "github.com/BZYA-Community/WebsiteCore/internal/model/web"
	"github.com/BZYA-Community/WebsiteCore/internal/postcaptcha"
	"github.com/BZYA-Community/WebsiteCore/pkg/utils"
	"github.com/BZYA-Community/WebsiteCore/pkg/xerror"
	"github.com/gin-gonic/gin"
)

var errInitialPasswordUnavailable = xerror.NewError(23007, "验证手机号后可设置首个论坛密码")

type initialPasswordSetup struct {
	security *accountSecurity
	data     core.SecurityService
}

func initialPasswordError(err error) error {
	if errors.Is(err, core.ErrInitialPasswordUnavailable) {
		return errInitialPasswordUnavailable
	}
	return contactError(err)
}

func (s initialPasswordSetup) sendCode(c *gin.Context) (any, error) {
	var req struct {
		CaptchaVerifyParam string `json:"captcha_verify_param"`
	}
	if c.ShouldBindJSON(&req) != nil {
		return nil, xerror.InvalidParams
	}
	if !conf.PhoneVerificationAvailable() {
		return nil, initialPasswordError(core.ErrContactDisabled)
	}
	gate, err := postcaptcha.Default()
	if err != nil {
		return nil, model.ErrWriteCaptchaUnavailable
	}
	ctx := c.Request.Context()
	if err := checkWriteCaptcha(ctx, gate, postcaptcha.SMS, req.CaptchaVerifyParam); err != nil {
		return nil, err
	}
	user := currentSecurityUser(c)
	return nil, initialPasswordError(s.data.SendInitialPasswordCode(ctx, user.ID, user.Salt, c.ClientIP()))
}

func (s initialPasswordSetup) finish(c *gin.Context) (any, error) {
	var req struct {
		Code     string `json:"code" binding:"required,len=6,numeric"`
		Password string `json:"password" binding:"required"`
	}
	if c.ShouldBindJSON(&req) != nil {
		return nil, xerror.InvalidParams
	}
	if err := checkPassword(req.Password); err != nil {
		return nil, err
	}
	ctx := c.Request.Context()
	user := currentSecurityUser(c)
	if err := s.security.rate(ctx, "initial-password", strconv.FormatInt(user.ID, 10), 8, 5*time.Minute); err != nil {
		return nil, err
	}
	passwordHash := utils.HashPassword(req.Password)
	if passwordHash == "" {
		return nil, xerror.ServerError
	}
	newSalt := rand.Text()[:16]
	token, err := securityToken(securityUser{ID: user.ID, Username: user.Username, Salt: newSalt})
	if err != nil {
		return nil, xerror.UnauthorizedTokenGenerate
	}
	if err := s.data.SetInitialPassword(ctx, user.ID, core.InitialPasswordProof{
		SessionSalt: user.Salt, Code: req.Code, PasswordHash: passwordHash, NewSalt: newSalt,
	}); err != nil {
		return nil, initialPasswordError(err)
	}
	return &model.LoginResp{Token: token}, nil
}
