package web

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/BZYA-Community/WebsiteCore/internal/accountsecurity"
	"github.com/BZYA-Community/WebsiteCore/internal/conf"
	"github.com/BZYA-Community/WebsiteCore/internal/core"
	"github.com/BZYA-Community/WebsiteCore/internal/core/ms"
	"github.com/BZYA-Community/WebsiteCore/internal/dao/jinzhu/dbr"
	model "github.com/BZYA-Community/WebsiteCore/internal/model/web"
	"github.com/BZYA-Community/WebsiteCore/internal/servants/chain"
	"github.com/BZYA-Community/WebsiteCore/pkg/app"
	"github.com/BZYA-Community/WebsiteCore/pkg/xerror"
	"github.com/gin-gonic/gin"
	"github.com/go-webauthn/webauthn/webauthn"
	"github.com/redis/rueidis"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	"gorm.io/gorm/logger"
)

var (
	errSecurityInvalid     = xerror.NewError(23201, "安全凭证无效或已过期，请重试")
	errSecurityUnavailable = xerror.NewError(23202, "账号安全功能暂不可用")
	errSecurityConflict    = xerror.NewError(23203, "安全设置已变更，或已达到通行密钥数量上限")
	errSecurityLimited     = xerror.NewError(23204, "尝试次数过多，请稍后再试")
)

const accountSecurityPrefix = "websitecore:account-security:v1:"

var securityLimitScript = rueidis.NewLuaScript(`
local count = redis.call("INCR", KEYS[1])
if count == 1 then redis.call("EXPIRE", KEYS[1], ARGV[1]) end
return count
`)

type accountSecurity struct {
	config accountsecurity.Config
	db     *gorm.DB
	redis  rueidis.Client
}

type securityUser struct {
	ID                       int64
	Username, Password, Salt string
	Status                   int
}

type securityTicket struct {
	UID        int64                 `json:"uid,omitempty"`
	Salt       string                `json:"salt,omitempty"`
	IRCAccount string                `json:"irc_account,omitempty"`
	Session    *webauthn.SessionData `json:"session,omitempty"`
	Label      string                `json:"label,omitempty"`
	ReplaceID  []byte                `json:"replace_id,omitempty"`
	Seed       []byte                `json:"seed,omitempty"`
}

type securityProof struct {
	Password string `json:"password"`
	Code     string `json:"code"`
}

func newAccountSecurity() *accountSecurity {
	config, err := accountsecurity.NewConfig(conf.AccountSecuritySetting)
	if err != nil {
		// Web startup checks this configuration before any routes are registered.
		return nil
	}
	return &accountSecurity{config: config, db: conf.MustGormDB().Session(&gorm.Session{Logger: logger.Default.LogMode(logger.Silent)}), redis: conf.MustRedisClient()}
}

func (s *accountSecurity) rate(ctx context.Context, name, identity string, max int64, duration time.Duration) error {
	key := accountSecurityPrefix + "rate:" + name + ":" + identity
	count, err := securityLimitScript.Exec(ctx, s.redis, []string{key},
		[]string{strconv.FormatInt(int64(duration.Seconds()), 10)}).AsInt64()
	if err != nil {
		return errSecurityUnavailable
	}
	if count > max {
		return errSecurityLimited
	}
	return nil
}

func securityIP(c *gin.Context) string {
	sum := sha256.Sum256([]byte(c.ClientIP()))
	return base64.RawURLEncoding.EncodeToString(sum[:])
}

func (s *accountSecurity) issue(ctx context.Context, kind string, payload securityTicket, ttl time.Duration) (string, error) {
	ticket := rand.Text()
	value, err := json.Marshal(payload)
	if err != nil {
		return "", errSecurityUnavailable
	}
	key := accountSecurityPrefix + kind + ":" + ticket
	if err := s.redis.Do(ctx, s.redis.B().Set().Key(key).Value(string(value)).Ex(ttl).Build()).Error(); err != nil {
		return "", errSecurityUnavailable
	}
	return ticket, nil
}

func (s *accountSecurity) take(ctx context.Context, kind, ticket string) (securityTicket, error) {
	var data securityTicket
	if len(ticket) != 26 || strings.IndexFunc(ticket, func(r rune) bool { return !(r >= 'A' && r <= 'Z' || r >= '2' && r <= '7') }) >= 0 {
		return data, errSecurityInvalid
	}
	key := accountSecurityPrefix + kind + ":" + ticket
	value, err := s.redis.Do(ctx, s.redis.B().Getdel().Key(key).Build()).ToString()
	if rueidis.IsRedisNil(err) {
		return data, errSecurityInvalid
	}
	if err != nil || json.Unmarshal([]byte(value), &data) != nil {
		return data, errSecurityUnavailable
	}
	return data, nil
}

func lockSecurityUser(tx *gorm.DB, id int64, salt *string) (securityUser, error) {
	var user securityUser
	err := tx.Table("p_user").Select("id", "username", "password", "salt", "status").
		Clauses(clause.Locking{Strength: "UPDATE"}).Where("id = ? AND is_del = 0", id).Take(&user).Error
	if errors.Is(err, gorm.ErrRecordNotFound) || err == nil && (user.Status != ms.UserStatusNormal || salt != nil && *salt != user.Salt) {
		return user, errSecurityInvalid
	}
	return user, err
}

func rotateSecuritySessions(tx *gorm.DB, uid int64) error {
	return tx.Table("p_user").Where("id = ?", uid).Update("salt", rand.Text()[:16]).Error
}

// The caller holds the user's database row lock for all factor operations.
func (s *accountSecurity) verifyTOTP(tx *gorm.DB, factor *ms.AccountTOTP, code string) error {
	if factor == nil {
		return errSecurityInvalid
	}
	return factor.Consume(tx, func(current *ms.AccountTOTP) error {
		return s.matchTOTP(current, code)
	})
}

func (s *accountSecurity) matchTOTP(factor *ms.AccountTOTP, code string) error {
	if s.config.TOTP == nil {
		return errSecurityUnavailable
	}
	var hashes [][]byte
	if err := json.Unmarshal(factor.RecoveryHashes, &hashes); err != nil {
		return err
	}
	if len(code) != 6 {
		if len(code) > 40 {
			return errSecurityInvalid
		}
		presented := accountsecurity.RecoveryHash(code)
		for i, hash := range hashes {
			if subtle.ConstantTimeCompare(hash, presented) == 1 {
				codes, err := json.Marshal(append(hashes[:i:i], hashes[i+1:]...))
				if err != nil {
					return err
				}
				factor.RecoveryHashes = codes
				return nil
			}
		}
		return errSecurityInvalid
	}
	seed, err := accountsecurity.OpenSeed(s.config.TOTP, factor.UserID, factor.EncryptedSeed)
	if err != nil {
		return err
	}
	step, ok := accountsecurity.MatchStep(seed, code, time.Now(), factor.LastStep)
	if !ok {
		return errSecurityInvalid
	}
	factor.LastStep = step
	return nil
}

func (s *accountSecurity) confirmPassword(tx *gorm.DB, user securityUser, proof securityProof) error {
	if !validPassword(user.Password, proof.Password) {
		return errSecurityInvalid
	}
	factor, err := dbr.FindTOTP(tx, user.ID)
	if err != nil {
		return err
	}
	if factor != nil {
		return s.verifyTOTP(tx, factor, proof.Code)
	}
	return nil
}

func (s *accountSecurity) afterFirstFactor(ctx context.Context, user *ms.User) (*model.LoginResp, error) {
	factor, err := dbr.FindTOTP(s.db.WithContext(ctx), user.ID)
	if err != nil {
		return nil, errSecurityUnavailable
	}
	if factor != nil {
		if s.config.TOTP == nil {
			return nil, errSecurityUnavailable
		}
		ticket, err := s.issue(ctx, "login-totp", securityTicket{UID: user.ID, Salt: user.Salt}, 3*time.Minute)
		if err != nil {
			return nil, err
		}
		return &model.LoginResp{TwoFactorTicket: ticket}, nil
	}
	token, err := app.GenerateToken(user)
	if err != nil {
		return nil, xerror.UnauthorizedTokenGenerate
	}
	return &model.LoginResp{Token: token}, nil
}

func securityHandler(handler func(*gin.Context) (any, error)) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Header("Cache-Control", "no-store")
		c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 64<<10)
		payload, err := handler(c)
		response := app.NewResponse(c)
		if err != nil {
			var safe *xerror.Error
			if !errors.As(err, &safe) {
				safe = errSecurityUnavailable
			}
			response.ToErrorResponse(safe)
			return
		}
		response.ToResponse(payload)
	}
}

func accountSecurityRouteGroups(s *accountSecurity, ds core.SecurityService, recoveryCache core.RedisCache) []routeGroup {
	if s == nil {
		return nil
	}
	recovery := newPasswordRecovery(s, ds, recoveryCache)
	authRoutes := []route{
		rawPost("/v1/auth/totp", securityHandler(s.finishTOTPLogin)),
	}
	authRoutes = append(authRoutes, passwordRecoveryRoutes(recovery)...)
	if s.config.WebAuthn != nil {
		authRoutes = append(authRoutes,
			rawPost("/v1/auth/passkey/start", securityHandler(s.beginPasskeyLogin)),
			rawPost("/v1/auth/passkey/finish", securityHandler(s.finishPasskeyLogin)),
		)
	}
	password := initialPasswordSetup{security: s, data: ds}
	userRoutes := []route{
		rawGet("/v1/user/security", securityHandler(s.status)),
		rawPost("/v1/user/security/password/code", securityHandler(password.sendCode)),
		rawPost("/v1/user/security/password", securityHandler(password.finish)),
		rawPost("/v1/user/security/totp/start", securityHandler(s.beginTOTP)),
		rawPost("/v1/user/security/totp/finish", securityHandler(s.finishTOTP)),
		rawPost("/v1/user/security/totp/disable", securityHandler(s.disableTOTP)),
	}
	if s.config.WebAuthn != nil {
		userRoutes = append(userRoutes,
			rawPost("/v1/user/security/passkey/start", securityHandler(s.beginPasskey)),
			rawPost("/v1/user/security/passkey/finish", securityHandler(s.finishPasskey)),
		)
	}
	// Existing keys can still be managed when new enrollment is disabled.
	userRoutes = append(userRoutes,
		rawPost("/v1/user/security/passkey/rename", securityHandler(s.renamePasskey)),
		rawPost("/v1/user/security/passkey/remove", securityHandler(s.removePasskey)),
	)
	return []routeGroup{
		publicGroup("accountSecurityAuth", authRoutes),
		protectedGroup("accountSecurityUser", func() gin.HandlersChain {
			return gin.HandlersChain{chain.JWT()}
		}, userRoutes),
	}
}

func currentSecurityUser(c *gin.Context) *ms.User { return c.MustGet("USER").(*ms.User) }

func (s *accountSecurity) finishTOTPLogin(c *gin.Context) (any, error) {
	var req struct{ Ticket, Code string }
	if c.ShouldBindJSON(&req) != nil || req.Code == "" {
		return nil, xerror.InvalidParams
	}
	ctx := c.Request.Context()
	if err := s.rate(ctx, "login-otp-ip", securityIP(c), 50, 5*time.Minute); err != nil {
		return nil, err
	}
	data, err := s.take(ctx, "login-totp", req.Ticket)
	if err != nil {
		return nil, err
	}
	if err = s.rate(ctx, "proof", strconv.FormatInt(data.UID, 10), 8, 5*time.Minute); err != nil {
		return nil, err
	}
	var token string
	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		user, err := lockSecurityUser(tx, data.UID, &data.Salt)
		if err != nil {
			return err
		}
		if data.IRCAccount != "" {
			if err := verifyIRCLink(tx, user.ID, data.IRCAccount); err != nil {
				return err
			}
		}
		factor, err := dbr.FindTOTP(tx, user.ID)
		if err != nil {
			return err
		}
		if err = s.verifyTOTP(tx, factor, req.Code); err != nil {
			return err
		}
		token, err = securityToken(user)
		return err
	})
	if err != nil {
		return nil, err
	}
	return &model.LoginResp{Token: token}, nil
}

func securityToken(user securityUser) (string, error) {
	return app.GenerateToken(&ms.User{Model: &ms.Model{ID: user.ID}, Username: user.Username, Salt: user.Salt})
}

func (s *accountSecurity) beginTOTP(c *gin.Context) (any, error) {
	if s.config.TOTP == nil {
		return nil, errSecurityUnavailable
	}
	var req securityProof
	if c.ShouldBindJSON(&req) != nil || req.Password == "" {
		return nil, xerror.InvalidParams
	}
	session := currentSecurityUser(c)
	ctx := c.Request.Context()
	if err := s.rate(ctx, "manage-proof", strconv.FormatInt(session.ID, 10), 8, 5*time.Minute); err != nil {
		return nil, err
	}
	var username string
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		user, err := lockSecurityUser(tx, session.ID, &session.Salt)
		if err != nil {
			return err
		}
		if !validPassword(user.Password, req.Password) {
			return errSecurityInvalid
		}
		factor, err := dbr.FindTOTP(tx, user.ID)
		if err != nil {
			return err
		}
		if factor != nil {
			return errSecurityConflict
		}
		username = user.Username
		return nil
	})
	if err != nil {
		return nil, err
	}
	seed := accountsecurity.NewSeed()
	issue, err := s.issue(ctx, "enroll-totp", securityTicket{UID: session.ID, Salt: session.Salt, Seed: accountsecurity.SealSeed(s.config.TOTP, session.ID, seed)}, 5*time.Minute)
	if err != nil {
		return nil, err
	}
	return gin.H{"ticket": issue, "secret": accountsecurity.SeedString(seed), "setup_uri": accountsecurity.SetupURI(username, seed)}, nil
}

func (s *accountSecurity) finishTOTP(c *gin.Context) (any, error) {
	if s.config.TOTP == nil {
		return nil, errSecurityUnavailable
	}
	var req struct{ Ticket, Code string }
	if c.ShouldBindJSON(&req) != nil || req.Code == "" {
		return nil, xerror.InvalidParams
	}
	ctx := c.Request.Context()
	session := currentSecurityUser(c)
	if err := s.rate(ctx, "manage-proof", strconv.FormatInt(session.ID, 10), 8, 5*time.Minute); err != nil {
		return nil, err
	}
	data, err := s.take(ctx, "enroll-totp", req.Ticket)
	if err != nil {
		return nil, err
	}
	if data.UID != session.ID || data.Salt != session.Salt {
		return nil, errSecurityInvalid
	}
	seed, err := accountsecurity.OpenSeed(s.config.TOTP, session.ID, data.Seed)
	if err != nil {
		return nil, err
	}
	step, ok := accountsecurity.MatchStep(seed, req.Code, time.Now(), -1)
	if !ok {
		return nil, errSecurityInvalid
	}
	codes, hashes := accountsecurity.NewRecoveryCodes()
	hashesJSON, err := json.Marshal(hashes)
	if err != nil {
		return nil, err
	}
	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if _, err := lockSecurityUser(tx, session.ID, &session.Salt); err != nil {
			return err
		}
		factor, err := dbr.FindTOTP(tx, session.ID)
		if err != nil {
			return err
		}
		if factor != nil {
			return errSecurityConflict
		}
		err = tx.Exec("INSERT INTO p_account_totp (user_id, encrypted_seed, last_step, recovery_hashes) VALUES (?, decode(?, 'hex'), ?, ?::jsonb)",
			session.ID, hex.EncodeToString(data.Seed), step, string(hashesJSON)).Error
		if err != nil {
			return err
		}
		return rotateSecuritySessions(tx, session.ID)
	})
	if err != nil {
		return nil, err
	}
	return gin.H{"recovery_codes": codes}, nil
}

func (s *accountSecurity) disableTOTP(c *gin.Context) (any, error) {
	var proof securityProof
	if c.ShouldBindJSON(&proof) != nil || proof.Password == "" || proof.Code == "" {
		return nil, xerror.InvalidParams
	}
	session := currentSecurityUser(c)
	ctx := c.Request.Context()
	if err := s.rate(ctx, "manage-proof", strconv.FormatInt(session.ID, 10), 8, 5*time.Minute); err != nil {
		return nil, err
	}
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		user, err := lockSecurityUser(tx, session.ID, &session.Salt)
		if err != nil {
			return err
		}
		factor, err := dbr.FindTOTP(tx, user.ID)
		if err != nil {
			return err
		}
		if factor == nil || !validPassword(user.Password, proof.Password) {
			return errSecurityInvalid
		}
		if err = s.verifyTOTP(tx, factor, proof.Code); err != nil {
			return err
		}
		if err = tx.Exec("DELETE FROM p_account_totp WHERE user_id = ?", user.ID).Error; err != nil {
			return err
		}
		return rotateSecuritySessions(tx, user.ID)
	})
	return gin.H{}, err
}
