package web

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"strconv"
	"strings"
	"time"

	"github.com/BZYA-Community/WebsiteCore/internal/conf"
	"github.com/BZYA-Community/WebsiteCore/internal/core/ms"
	"github.com/BZYA-Community/WebsiteCore/internal/dao/jinzhu/dbr"
	"github.com/BZYA-Community/WebsiteCore/internal/ircauth"
	model "github.com/BZYA-Community/WebsiteCore/internal/model/web"
	"github.com/BZYA-Community/WebsiteCore/internal/postcaptcha"
	"github.com/BZYA-Community/WebsiteCore/internal/servants/chain"
	"github.com/BZYA-Community/WebsiteCore/pkg/xerror"
	"github.com/gin-gonic/gin"
	"github.com/redis/rueidis"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

const ircLinkTable = "p_account_irc"
const ircChallengeTTL = 3 * time.Minute

var (
	errIRCUnavailable = xerror.NewError(23321, "IRC 登录暂不可用")
	errIRCInvalid     = xerror.NewError(23322, "IRC 验证请求无效或已过期")
	errIRCLink        = xerror.NewError(23323, "该 IRC 账号未绑定或已被绑定")
	errIRCNeedsTOTP   = xerror.NewError(23324, "IRC 登录需要先启用验证器两步验证")
)

// The DM code and the browser-only secret are separate. A user with the DM code
// cannot finish a browser challenge, and a valid proof can be used only once.
var ircApproveChallenge = rueidis.NewLuaScript(`
local raw = redis.call("GET", KEYS[1])
if not raw then return 0 end
local session = cjson.decode(raw)
if session.account ~= ARGV[1] or session.approved then return 0 end
session.approved = true
redis.call("SET", KEYS[1], cjson.encode(session), "KEEPTTL")
return 1
`)

var ircConsumeChallenge = rueidis.NewLuaScript(`
local raw = redis.call("GET", KEYS[1])
if not raw then return "" end
local session = cjson.decode(raw)
if session.secret ~= ARGV[1] or session.user_id ~= ARGV[2] or session.salt ~= ARGV[3] then
    return ""
end
if not session.approved then return ":" end
redis.call("DEL", KEYS[1])
return session.account
`)

type ircLogin struct {
	security *accountSecurity
	bot      *ircauth.Bot
	nickname string
}

type ircBrowserChallenge struct {
	Account  string `json:"account"`
	Secret   string `json:"secret"`
	UserID   string `json:"user_id"`
	Salt     string `json:"salt"`
	Approved bool   `json:"approved"`
}

type ircStatus struct {
	Available   bool   `json:"available"`
	Linked      bool   `json:"linked"`
	Account     string `json:"account,omitempty"`
	HasPassword bool   `json:"has_password"`
	TOTPEnabled bool   `json:"totp_enabled"`
	CanUnlink   bool   `json:"can_unlink"`
}

func newIRCLogin(security *accountSecurity) *ircLogin {
	s := &ircLogin{security: security}
	settings := conf.IRCLoginSetting
	if security == nil || settings.BotPassword() == "" {
		return s
	}
	s.nickname = settings.Nickname
	if security.config.TOTP != nil {
		s.bot = ircauth.NewBot(s.nickname, settings.Account, settings.BotPassword(), settings.Realname, s.approve)
		go s.bot.Run(context.Background())
	}
	return s
}

func (s *ircLogin) configured() bool { return s != nil && s.nickname != "" }
func (s *ircLogin) available() bool  { return s != nil && s.bot.Ready() }

func ircLoginRouteGroups(s *ircLogin) []routeGroup {
	if s == nil || s.security == nil {
		return nil
	}
	return []routeGroup{
		publicGroup("ircAuth", []route{
			rawPost("/v1/auth/irc/start", securityHandler(s.startLogin)),
			rawPost("/v1/auth/irc/finish", securityHandler(s.finishLogin)),
		}),
		protectedGroup("ircAccount", func() gin.HandlersChain {
			return gin.HandlersChain{chain.JWT()}
		}, []route{
			rawGet("/v1/user/irc", securityHandler(s.status)),
			rawPost("/v1/user/irc/start", securityHandler(s.startLink)),
			rawPost("/v1/user/irc/finish", securityHandler(s.finishLink)),
			rawPost("/v1/user/irc/unlink", securityHandler(s.unlink)),
		}),
	}
}

func ircDigest(value string) string {
	hash := sha256.Sum256([]byte(value))
	return hex.EncodeToString(hash[:])
}

func ircChallengeKey(code string) string { return accountSecurityPrefix + "irc:" + code }

func (s *ircLogin) approve(ctx context.Context, account, code string) {
	request, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	ircApproveChallenge.Exec(request, s.security.redis, []string{ircChallengeKey(code)}, []string{account})
}

func (s *ircLogin) begin(ctx context.Context, account string, userID int64, salt string) (any, error) {
	code, secret := rand.Text(), rand.Text()
	payload, err := json.Marshal(ircBrowserChallenge{Account: account, Secret: ircDigest(secret),
		UserID: strconv.FormatInt(userID, 10), Salt: salt})
	if err != nil {
		return nil, errIRCUnavailable
	}
	set := s.security.redis.B().Set().Key(ircChallengeKey(code)).Value(string(payload)).Nx().Ex(ircChallengeTTL).Build()
	if err := s.security.redis.Do(ctx, set).Error(); err != nil {
		return nil, errIRCUnavailable
	}
	return gin.H{
		"challenge":  code + "." + secret,
		"command":    "/msg " + s.nickname + " AUTH " + code,
		"bot_nick":   s.nickname,
		"expires_in": int(ircChallengeTTL.Seconds()),
	}, nil
}

func (s *ircLogin) consume(c *gin.Context, userID int64, salt string) (account string, pending bool, err error) {
	var request struct {
		Challenge string `json:"challenge" binding:"required"`
	}
	if c.ShouldBindJSON(&request) != nil {
		return "", false, xerror.InvalidParams
	}
	code, secret, ok := strings.Cut(request.Challenge, ".")
	if !ok || !ircauth.ValidCode(code) || !ircauth.ValidCode(secret) {
		return "", false, errIRCInvalid
	}
	ctx := c.Request.Context()
	digest := ircDigest(secret)
	if err := s.security.rate(ctx, "irc-finish-ip", securityIP(c), 240, ircChallengeTTL); err != nil {
		return "", false, err
	}
	account, err = ircConsumeChallenge.Exec(ctx, s.security.redis, []string{ircChallengeKey(code)},
		[]string{digest, strconv.FormatInt(userID, 10), salt}).ToString()
	if err != nil {
		return "", false, errIRCUnavailable
	}
	switch account {
	case "":
		return "", false, errIRCInvalid
	case ":":
		return "", true, nil
	default:
		return account, false, nil
	}
}

func (s *ircLogin) startLogin(c *gin.Context) (any, error) {
	if !s.available() {
		return nil, errIRCUnavailable
	}
	var request struct {
		Account string `json:"account" binding:"required"`
		Captcha string `json:"captcha_verify_param"`
	}
	if c.ShouldBindJSON(&request) != nil {
		return nil, xerror.InvalidParams
	}
	account := ircauth.FoldName(strings.TrimSpace(request.Account))
	if account == "" {
		return nil, xerror.InvalidParams
	}
	ctx := c.Request.Context()
	if err := s.security.rate(ctx, "irc-start-ip", securityIP(c), 20, 5*time.Minute); err != nil {
		return nil, err
	}
	gate, err := postcaptcha.Default()
	if err != nil {
		return nil, model.ErrWriteCaptchaUnavailable
	}
	if gate.Enabled(postcaptcha.Login) {
		if err := checkWriteCaptcha(ctx, gate, postcaptcha.Login, request.Captcha); err != nil {
			return nil, err
		}
	}
	return s.begin(ctx, account, 0, "")
}

func (s *ircLogin) finishLogin(c *gin.Context) (any, error) {
	if !s.configured() || s.security.config.TOTP == nil {
		return nil, errIRCUnavailable
	}
	account, pending, err := s.consume(c, 0, "")
	if err != nil {
		return nil, err
	}
	if pending {
		return gin.H{"pending": true}, nil
	}
	ctx := c.Request.Context()
	var ticket string
	err = s.security.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var link struct{ UserID int64 }
		err := tx.Table(ircLinkTable).Select("user_id").Where("account_name = ?", account).Take(&link).Error
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errIRCLink
		}
		if err != nil {
			return err
		}
		user, err := lockSecurityUser(tx, link.UserID, nil)
		if err != nil {
			return err
		}
		if err := verifyIRCLink(tx, user.ID, account); err != nil {
			return err
		}
		factor, err := dbr.FindTOTP(tx, user.ID)
		if err != nil {
			return err
		}
		if factor == nil {
			return errIRCNeedsTOTP
		}
		ticket, err = s.security.issue(ctx, "login-totp", securityTicket{UID: user.ID, Salt: user.Salt, IRCAccount: account}, 3*time.Minute)
		return err
	})
	if err != nil {
		return nil, err
	}
	return gin.H{"pending": false, "two_factor_ticket": ticket}, nil
}

func verifyIRCLink(tx *gorm.DB, userID int64, account string) error {
	var current struct{ AccountName string }
	err := tx.Table(ircLinkTable).Select("account_name").Where("user_id = ?", userID).Take(&current).Error
	if errors.Is(err, gorm.ErrRecordNotFound) || err == nil && current.AccountName != account {
		return errIRCLink
	}
	return err
}

func (s *ircLogin) status(c *gin.Context) (any, error) {
	user := currentSecurityUser(c)
	var status ircStatus
	if err := s.security.db.WithContext(c.Request.Context()).Table("p_user").Select(`
		p_user.password <> '' AS has_password,
		p_account_irc.user_id IS NOT NULL AS linked,
		COALESCE(p_account_irc.account_name, '') AS account,
		p_account_totp.user_id IS NOT NULL AS totp_enabled`).
		Joins("LEFT JOIN p_account_irc ON p_account_irc.user_id = p_user.id").
		Joins("LEFT JOIN p_account_totp ON p_account_totp.user_id = p_user.id").
		Where("p_user.id = ? AND p_user.salt = ? AND p_user.status = ? AND p_user.is_del = 0",
			user.ID, user.Salt, ms.UserStatusNormal).Take(&status).Error; err != nil {
		return nil, err
	}
	status.Available = s.available()
	status.CanUnlink = status.Linked && status.HasPassword && (!status.TOTPEnabled || s.security.config.TOTP != nil)
	return status, nil
}

func (s *ircLogin) startLink(c *gin.Context) (any, error) {
	if !s.available() {
		return nil, errIRCUnavailable
	}
	var request struct {
		Account string `json:"account" binding:"required"`
		securityProof
	}
	if c.ShouldBindJSON(&request) != nil {
		return nil, xerror.InvalidParams
	}
	account := ircauth.FoldName(strings.TrimSpace(request.Account))
	if account == "" {
		return nil, xerror.InvalidParams
	}
	ctx := c.Request.Context()
	session := currentSecurityUser(c)
	if err := s.security.rate(ctx, "irc-link", strconv.FormatInt(session.ID, 10), 8, 5*time.Minute); err != nil {
		return nil, err
	}
	err := s.security.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		user, err := lockSecurityUser(tx, session.ID, &session.Salt)
		if err != nil {
			return err
		}
		factor, err := dbr.FindTOTP(tx, user.ID)
		if err != nil {
			return err
		}
		if factor == nil {
			return errIRCNeedsTOTP
		}
		return s.security.confirmPassword(tx, user, request.securityProof)
	})
	if err != nil {
		return nil, err
	}
	return s.begin(ctx, account, session.ID, session.Salt)
}

func (s *ircLogin) finishLink(c *gin.Context) (any, error) {
	if !s.configured() || s.security.config.TOTP == nil {
		return nil, errIRCUnavailable
	}
	session := currentSecurityUser(c)
	account, pending, err := s.consume(c, session.ID, session.Salt)
	if err != nil {
		return nil, err
	}
	if pending {
		return gin.H{"pending": true}, nil
	}
	err = s.security.db.WithContext(c.Request.Context()).Transaction(func(tx *gorm.DB) error {
		user, err := lockSecurityUser(tx, session.ID, &session.Salt)
		if err != nil {
			return err
		}
		link := map[string]any{"user_id": user.ID, "account_name": account}
		result := tx.Table(ircLinkTable).Clauses(clause.OnConflict{DoNothing: true}).Create(link)
		if result.Error != nil {
			return result.Error
		}
		if result.RowsAffected != 1 {
			return errIRCLink
		}
		return dbr.AppendOperationLog(tx, user.ID, "irc.link", "user", user.ID, false, true)
	})
	if err != nil {
		return nil, err
	}
	return gin.H{"pending": false, "linked": true, "account": account}, nil
}

func (s *ircLogin) unlink(c *gin.Context) (any, error) {
	var proof securityProof
	if c.ShouldBindJSON(&proof) != nil {
		return nil, xerror.InvalidParams
	}
	ctx := c.Request.Context()
	session := currentSecurityUser(c)
	if err := s.security.rate(ctx, "irc-unlink", strconv.FormatInt(session.ID, 10), 8, 5*time.Minute); err != nil {
		return nil, err
	}
	err := s.security.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		user, err := lockSecurityUser(tx, session.ID, &session.Salt)
		if err != nil {
			return err
		}
		if err := s.security.confirmPassword(tx, user, proof); err != nil {
			return err
		}
		result := tx.Exec("DELETE FROM "+ircLinkTable+" WHERE user_id = ?", user.ID)
		if result.Error != nil {
			return result.Error
		}
		if result.RowsAffected == 0 {
			return errIRCLink
		}
		if err := rotateSecuritySessions(tx, user.ID); err != nil {
			return err
		}
		return dbr.AppendOperationLog(tx, user.ID, "irc.unlink", "user", user.ID, true, false)
	})
	return nil, err
}
