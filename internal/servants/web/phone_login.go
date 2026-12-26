package web

import (
	"context"
	"time"

	"github.com/BZYA-Community/WebsiteCore/internal/core/ms"
	"github.com/BZYA-Community/WebsiteCore/internal/postcaptcha"
	"github.com/BZYA-Community/WebsiteCore/pkg/xerror"
	"github.com/gin-gonic/gin"
)

func (s passwordRecovery) sendLoginCode(c *gin.Context) (any, error) {
	var req struct {
		Phone string `json:"phone" binding:"required,max=25"`
		Proof string `json:"captcha_verify_param"`
	}
	if c.ShouldBindJSON(&req) != nil {
		return nil, xerror.InvalidParams
	}
	return s.sendChallenge(c, recoveryIdentity{Phone: req.Phone}, req.Proof, func(ctx context.Context, ip string) error {
		return s.data.SendPhoneLoginCode(ctx, req.Phone, ip)
	})
}

func (s passwordRecovery) smsLogin(c *gin.Context) (any, error) {
	var req struct {
		Phone string `json:"phone" binding:"required,max=25"`
		Code  string `json:"code" binding:"required,len=6,numeric"`
		Proof string `json:"captcha_verify_param"`
	}
	if c.ShouldBindJSON(&req) != nil {
		return nil, xerror.InvalidParams
	}
	gate, err := passwordRecoveryGate()
	if err != nil {
		return nil, err
	}
	ctx := c.Request.Context()
	if err := s.limit(ctx, "verify-ip", securityIP(c), 35, 5*time.Minute); err != nil {
		return nil, err
	}
	key := recoveryIdentity{Phone: req.Phone}.limitKey()
	if err := s.limit(ctx, "verify-account", key, 10, 5*time.Minute); err != nil {
		return nil, err
	}
	if gate.Enabled(postcaptcha.Login) {
		if err := checkWriteCaptcha(ctx, gate, postcaptcha.Login, req.Proof); err != nil {
			return nil, err
		}
	}
	identity, err := s.data.VerifyPhoneLoginCode(ctx, req.Phone, req.Code)
	if err != nil {
		return nil, contactError(err)
	}
	return s.security.afterFirstFactor(ctx, &ms.User{
		Model: &ms.Model{ID: identity.UserID}, Username: identity.Username, Salt: identity.SessionSalt,
	})
}
