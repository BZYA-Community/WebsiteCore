package web

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"strconv"
	"strings"
	"time"

	"github.com/BZYA-Community/WebsiteCore/internal/conf"
	"github.com/BZYA-Community/WebsiteCore/internal/core"
	"github.com/BZYA-Community/WebsiteCore/internal/core/ms"
	model "github.com/BZYA-Community/WebsiteCore/internal/model/web"
	"github.com/BZYA-Community/WebsiteCore/internal/postcaptcha"
	"github.com/BZYA-Community/WebsiteCore/pkg/app"
	"github.com/BZYA-Community/WebsiteCore/pkg/utils"
	"github.com/BZYA-Community/WebsiteCore/pkg/xerror"
	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
)

type passwordRecovery struct {
	security *accountSecurity
	data     core.SecurityService
	cache    core.RedisCache
	delivery chan struct{}
}

func newPasswordRecovery(security *accountSecurity, ds core.SecurityService, cache core.RedisCache) passwordRecovery {
	return passwordRecovery{security: security, data: ds, cache: cache, delivery: make(chan struct{}, 16)}
}

func passwordRecoveryRoutes(recovery passwordRecovery) []route {
	return []route{
		rawPost("/v1/auth/sms/code", securityHandler(recovery.sendLoginCode)),
		rawPost("/v1/auth/sms/login", securityHandler(recovery.smsLogin)),
		rawPost("/v1/auth/password/recovery/code", securityHandler(recovery.sendCode)),
		rawPost("/v1/auth/password/recovery/verify", securityHandler(recovery.verifyCode)),
		rawPost("/v1/auth/password/recovery/reset", securityHandler(recovery.reset)),
	}
}

func passwordRecoveryAvailable(gate *postcaptcha.Gate) bool {
	return conf.PhoneVerificationAvailable() && (gate.Enabled(postcaptcha.SMS) || (gate == nil && conf.ContactVerificationDevBypass()))
}

func passwordRecoveryGate() (*postcaptcha.Gate, error) {
	if !conf.PhoneVerificationAvailable() {
		return nil, contactError(core.ErrContactDisabled)
	}
	gate, err := postcaptcha.Default()
	if err != nil || !passwordRecoveryAvailable(gate) {
		return nil, model.ErrWriteCaptchaUnavailable
	}
	return gate, nil
}

func passwordRecoveryScene(*gin.Context) (any, error) {
	gate, err := passwordRecoveryGate()
	if err != nil || gate == nil {
		return nil, err
	}
	scene, err := gate.WidgetScene(postcaptcha.SMS)
	if err != nil {
		return nil, model.ErrWriteCaptchaUnavailable
	}
	return scene, nil
}

type recoveryIdentity struct {
	Username string `json:"username" binding:"required,max=64"`
	Phone    string `json:"phone" binding:"required,max=25"`
}

func (identity recoveryIdentity) limitKey() string {
	mac := hmac.New(sha256.New, app.GetJWTSecret())
	mac.Write([]byte("password-recovery\x00" + strings.ToLower(strings.TrimSpace(identity.Username)) + "\x00" + strings.TrimPrefix(strings.TrimSpace(identity.Phone), "+86")))
	return hex.EncodeToString(mac.Sum(nil))
}

func (s passwordRecovery) limit(ctx context.Context, scope, key string, max int64, window time.Duration) error {
	err := s.security.rate(ctx, "password-recovery-"+scope, key, max, window)
	if errors.Is(err, errSecurityLimited) {
		return contactError(core.ErrContactRateLimited)
	}
	return err
}

func (s passwordRecovery) sendCode(c *gin.Context) (any, error) {
	var req struct {
		recoveryIdentity
		CaptchaVerifyParam string `json:"captcha_verify_param"`
	}
	if c.ShouldBindJSON(&req) != nil {
		return nil, xerror.InvalidParams
	}
	return s.sendChallenge(c, req.recoveryIdentity, req.CaptchaVerifyParam, func(ctx context.Context, ip string) error {
		return s.data.SendPasswordRecoveryCode(ctx, req.Username, req.Phone, ip)
	})
}

// Public SMS entry points share delivery bounds, CAPTCHA and rate limits.
// The server selects which purpose to issue, never a value in the payload.
func (s passwordRecovery) sendChallenge(c *gin.Context, identity recoveryIdentity, proof string, deliver func(context.Context, string) error) (any, error) {
	gate, err := passwordRecoveryGate()
	if err != nil {
		return nil, err
	}
	ctx := c.Request.Context()
	if err := s.limit(ctx, "send-ip", securityIP(c), 16, 5*time.Minute); err != nil {
		return nil, err
	}
	if err := checkWriteCaptcha(ctx, gate, postcaptcha.SMS, proof); err != nil {
		return nil, err
	}
	if err := s.limit(ctx, "send-account", identity.limitKey(), 3, 15*time.Minute); err != nil {
		return nil, err
	}
	select {
	case s.delivery <- struct{}{}:
		ip := c.ClientIP()
		// Schedule the same work regardless of whether the account exists. This
		// keeps SMS delivery time and account cooldowns outside the HTTP reply.
		go func() {
			defer func() { <-s.delivery }()
			ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
			defer cancel()
			if err := deliver(ctx, ip); err != nil &&
				!errors.Is(err, core.ErrContactRateLimited) && !errors.Is(err, core.ErrContactCode) && !errors.Is(err, core.ErrContactInvalid) {
				logrus.Warn("could not deliver an account verification code")
			}
		}()
		return nil, nil
	default:
		return nil, contactError(core.ErrContactRateLimited)
	}
}

func (s passwordRecovery) verifyCode(c *gin.Context) (any, error) {
	var req struct {
		recoveryIdentity
		Code string `json:"code" binding:"required,len=6,numeric"`
	}
	if c.ShouldBindJSON(&req) != nil {
		return nil, xerror.InvalidParams
	}
	if _, err := passwordRecoveryGate(); err != nil {
		return nil, err
	}
	ctx := c.Request.Context()
	if err := s.limit(ctx, "verify-ip", securityIP(c), 35, 5*time.Minute); err != nil {
		return nil, err
	}
	if err := s.limit(ctx, "verify-account", req.limitKey(), 10, 5*time.Minute); err != nil {
		return nil, err
	}
	grant, err := s.data.VerifyPasswordRecoveryCode(ctx, req.Username, req.Phone, req.Code)
	if err != nil {
		return nil, contactError(err)
	}
	if grant.TOTPRequired && s.security.config.TOTP == nil {
		return nil, errSecurityUnavailable
	}
	return grant, nil
}

func (s passwordRecovery) reset(c *gin.Context) (any, error) {
	var req struct {
		Ticket   string `json:"ticket" binding:"required,len=26"`
		Password string `json:"password" binding:"required"`
		Code     string `json:"code" binding:"max=40"`
	}
	if c.ShouldBindJSON(&req) != nil {
		return nil, xerror.InvalidParams
	}
	if _, err := passwordRecoveryGate(); err != nil {
		return nil, err
	}
	if err := checkPassword(req.Password); err != nil {
		return nil, err
	}
	ctx := c.Request.Context()
	if err := s.limit(ctx, "reset-ip", securityIP(c), 20, 5*time.Minute); err != nil {
		return nil, err
	}
	confirm := func(factor *ms.AccountTOTP) error {
		if err := s.security.rate(ctx, "proof", strconv.FormatInt(factor.UserID, 10), 8, 5*time.Minute); err != nil {
			return err
		}
		return s.security.matchTOTP(factor, strings.TrimSpace(req.Code))
	}
	passwordHash := utils.HashPassword(req.Password)
	if passwordHash == "" {
		return nil, xerror.ServerError
	}
	userID, err := s.data.ResetRecoveredPassword(ctx, req.Ticket, passwordHash, rand.Text()[:16], confirm)
	if err != nil {
		var safe *xerror.Error
		if errors.As(err, &safe) {
			return nil, safe
		}
		return nil, contactError(err)
	}
	_ = s.cache.DelCountLoginErr(ctx, userID)
	return nil, nil
}
