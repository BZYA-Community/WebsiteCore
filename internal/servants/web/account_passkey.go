package web

import (
	"bytes"
	"crypto/rand"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"strconv"
	"strings"
	"sync/atomic"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/BZYA-Community/WebsiteCore/internal/accountsecurity"
	"github.com/BZYA-Community/WebsiteCore/internal/core/ms"
	"github.com/BZYA-Community/WebsiteCore/internal/dao/jinzhu/dbr"
	model "github.com/BZYA-Community/WebsiteCore/internal/model/web"
	"github.com/BZYA-Community/WebsiteCore/internal/postcaptcha"
	"github.com/BZYA-Community/WebsiteCore/pkg/xerror"
	"github.com/gin-gonic/gin"
	"github.com/go-webauthn/webauthn/protocol"
	"github.com/go-webauthn/webauthn/webauthn"
	"github.com/sirupsen/logrus"
	"gorm.io/gorm"
)

const maxAccountPasskeys = 10

var nextPasskeyFailureLog atomic.Int64

// Log only a fixed verification stage. Protocol errors can include sensitive data.
func logPasskeyFailure(stage string) {
	now, next := time.Now().Unix(), nextPasskeyFailureLog.Load()
	if now >= next && nextPasskeyFailureLog.CompareAndSwap(next, now+10) {
		logrus.WithField("stage", stage).Warn("Passkey sign-in rejected")
	}
}

func passkeyVerificationStage(err error) string {
	var failure *protocol.Error
	if !errors.As(err, &failure) {
		return "assertion_verification"
	}
	switch failure.Type {
	case protocol.ErrChallengeMismatch.Type:
		return "challenge_verification"
	case protocol.ErrAssertionSignature.Type:
		return "signature_verification"
	case protocol.ErrPolicyRestriction.Type:
		return "assertion_policy"
	}
	switch failure.Details {
	case "Error validating origin", "Error validating cross origin flag", "Error validating top origin", "Error validating topOrigin":
		return "origin_verification"
	case "Error validating challenge":
		return "challenge_verification"
	case "Backup Eligible flag inconsistency detected during login validation", "Backup State Flag is true but Backup Eligible flag is false which is invalid":
		return "backup_flags"
	}
	switch {
	case strings.HasPrefix(failure.DevInfo, "RP Hash mismatch."):
		return "rp_id_verification"
	case failure.DevInfo == "User verification required but flag not set by authenticator":
		return "user_verification"
	case failure.DevInfo == "User presence required but flag not set by authenticator":
		return "user_presence"
	case strings.HasPrefix(failure.Details, "Error validating the client extension outputs:"):
		return "client_extension_outputs"
	}
	return "assertion_verification"
}

type passkeyPrincipal struct {
	user        securityUser
	handle      []byte
	credentials []webauthn.Credential
}

func (p *passkeyPrincipal) WebAuthnID() []byte                         { return p.handle }
func (p *passkeyPrincipal) WebAuthnName() string                       { return p.user.Username }
func (p *passkeyPrincipal) WebAuthnDisplayName() string                { return p.user.Username }
func (p *passkeyPrincipal) WebAuthnCredentials() []webauthn.Credential { return p.credentials }

type passkeyRow struct {
	CredentialID []byte
	Label        string
	Credential   []byte
	CreatedAt    time.Time
	LastUsedAt   *time.Time
}

type passkeySummary struct {
	ID         string     `json:"id"`
	Label      string     `json:"label"`
	CreatedAt  time.Time  `json:"created_at"`
	LastUsedAt *time.Time `json:"last_used_at,omitempty"`
}

type passkeyHandle struct {
	UserID int64
	Handle []byte
}

func loadPasskeyPrincipal(tx *gorm.DB, user securityUser, initialize bool) (*passkeyPrincipal, error) {
	var handle passkeyHandle
	const table = "p_account_webauthn_user"
	err := tx.Table(table).Where("user_id = ?", user.ID).Take(&handle).Error
	if errors.Is(err, gorm.ErrRecordNotFound) && initialize {
		handle = passkeyHandle{UserID: user.ID, Handle: make([]byte, 32)}
		rand.Read(handle.Handle)
		err = tx.Table(table).Create(&handle).Error
	}
	if err != nil {
		return nil, err
	}
	var rows []passkeyRow
	if err = tx.Table("p_account_passkey").Select("credential").Where("user_id = ?", user.ID).Find(&rows).Error; err != nil {
		return nil, err
	}
	p := &passkeyPrincipal{user: user, handle: handle.Handle}
	for _, row := range rows {
		var cred webauthn.Credential
		if err = json.Unmarshal(row.Credential, &cred); err != nil {
			return nil, err
		}
		p.credentials = append(p.credentials, cred)
	}
	return p, nil
}

func (s *accountSecurity) status(c *gin.Context) (any, error) {
	uid := currentSecurityUser(c).ID
	db := s.db.WithContext(c.Request.Context())
	factor, err := dbr.FindTOTP(db, uid)
	if err != nil {
		return nil, err
	}
	var rows []passkeyRow
	err = db.Table("p_account_passkey").Select("credential_id", "label", "created_at", "last_used_at").
		Where("user_id = ?", uid).Order("created_at DESC").Find(&rows).Error
	if err != nil {
		return nil, err
	}
	keys := make([]passkeySummary, 0, len(rows))
	for _, row := range rows {
		keys = append(keys, passkeySummary{base64.RawURLEncoding.EncodeToString(row.CredentialID), row.Label, row.CreatedAt, row.LastUsedAt})
	}
	return gin.H{"passkey_available": s.config.WebAuthn != nil, "totp_available": s.config.TOTP != nil,
		"totp_enabled": factor != nil, "passkeys": keys}, nil
}

func validPasskeyLabel(label string) bool {
	return label != "" && utf8.RuneCountInString(label) <= 64 && strings.IndexFunc(label, unicode.IsControl) < 0
}

func parsePasskeyID(value string) ([]byte, error) {
	if value == "" || len(value) > 2048 {
		return nil, xerror.InvalidParams
	}
	id, err := base64.RawURLEncoding.Strict().DecodeString(value)
	if err != nil || len(id) == 0 {
		return nil, xerror.InvalidParams
	}
	return id, nil
}

// Check again under the account lock at finish, since enrollment spans two requests.
func (p *passkeyPrincipal) canEnroll(replaceID []byte) bool {
	if len(replaceID) == 0 {
		return len(p.credentials) < maxAccountPasskeys
	}
	for _, key := range p.credentials {
		if bytes.Equal(key.ID, replaceID) {
			return true
		}
	}
	return false
}

func (s *accountSecurity) beginPasskey(c *gin.Context) (any, error) {
	var req struct {
		securityProof
		Label     string `json:"label"`
		ReplaceID string `json:"replace_id"`
	}
	if c.ShouldBindJSON(&req) != nil || req.Password == "" {
		return nil, xerror.InvalidParams
	}
	label := strings.TrimSpace(req.Label)
	if !validPasskeyLabel(label) {
		return nil, xerror.InvalidParams
	}
	var replaceID []byte
	if req.ReplaceID != "" {
		id, err := parsePasskeyID(req.ReplaceID)
		if err != nil {
			return nil, err
		}
		replaceID = id
	}
	ctx := c.Request.Context()
	session := currentSecurityUser(c)
	if err := s.rate(ctx, "manage-proof", strconv.FormatInt(session.ID, 10), 8, 5*time.Minute); err != nil {
		return nil, err
	}
	var options *protocol.CredentialCreation
	var sessionData *webauthn.SessionData
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		user, err := lockSecurityUser(tx, session.ID, &session.Salt)
		if err != nil {
			return err
		}
		if err = s.confirmPassword(tx, user, req.securityProof); err != nil {
			return err
		}
		principal, err := loadPasskeyPrincipal(tx, user, true)
		if err != nil {
			return err
		}
		if !principal.canEnroll(replaceID) {
			return errSecurityConflict
		}
		options, sessionData, err = s.config.WebAuthn.BeginRegistration(principal,
			webauthn.WithResidentKeyRequirement(protocol.ResidentKeyRequirementRequired),
			webauthn.WithExclusions(webauthn.Credentials(principal.credentials).CredentialDescriptors()))
		return err
	})
	if err != nil {
		return nil, err
	}
	ticket, err := s.issue(ctx, "enroll-passkey", securityTicket{UID: session.ID, Salt: session.Salt, Session: sessionData, Label: label, ReplaceID: replaceID}, accountsecurity.PasskeyTicketLifetime)
	if err != nil {
		return nil, err
	}
	return gin.H{"ticket": ticket, "options": options.Response}, nil
}

type passkeyReply struct {
	Ticket     string          `json:"ticket"`
	Credential json.RawMessage `json:"credential"`
}

func (s *accountSecurity) finishPasskey(c *gin.Context) (any, error) {
	var req passkeyReply
	if c.ShouldBindJSON(&req) != nil || len(req.Credential) == 0 {
		return nil, xerror.InvalidParams
	}
	ctx := c.Request.Context()
	session := currentSecurityUser(c)
	data, err := s.take(ctx, "enroll-passkey", req.Ticket)
	if err != nil {
		return nil, err
	}
	if data.UID != session.ID || data.Salt != session.Salt || data.Session == nil {
		return nil, errSecurityInvalid
	}
	parsed, err := protocol.ParseCredentialCreationResponseBytes(req.Credential)
	if err != nil {
		return nil, errSecurityInvalid
	}
	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		user, err := lockSecurityUser(tx, session.ID, &session.Salt)
		if err != nil {
			return err
		}
		principal, err := loadPasskeyPrincipal(tx, user, false)
		if err != nil {
			return err
		}
		if !principal.canEnroll(data.ReplaceID) {
			return errSecurityConflict
		}
		cred, err := s.config.WebAuthn.CreateCredential(principal, *data.Session, parsed)
		if err != nil || !cred.Flags.UserVerified {
			return errSecurityInvalid
		}
		encoded, err := json.Marshal(cred)
		if err != nil {
			return err
		}
		result := tx.Exec("INSERT INTO p_account_passkey (credential_id,user_id,label,credential) VALUES (decode(?, 'hex'),?,?,?::jsonb) ON CONFLICT DO NOTHING", hex.EncodeToString(cred.ID), user.ID, data.Label, string(encoded))
		if result.Error != nil {
			return result.Error
		}
		if result.RowsAffected != 1 {
			return errSecurityConflict
		}
		// Keep the old key until the new one is verified and stored. Failure
		// to retire the selected key rolls the entire replacement back.
		if len(data.ReplaceID) > 0 {
			return retirePasskey(tx, user.ID, data.ReplaceID)
		}
		return nil
	})
	return gin.H{}, err
}

func (s *accountSecurity) beginPasskeyLogin(c *gin.Context) (any, error) {
	var req struct {
		Captcha string `json:"captcha_verify_param"`
	}
	if c.ShouldBindJSON(&req) != nil {
		return nil, xerror.InvalidParams
	}
	ctx := c.Request.Context()
	if err := s.rate(ctx, "login-passkey-ip", securityIP(c), 40, 5*time.Minute); err != nil {
		return nil, err
	}
	gate, err := postcaptcha.Default()
	if err != nil {
		return nil, model.ErrWriteCaptchaUnavailable
	}
	if gate != nil && gate.Enabled(postcaptcha.Login) {
		if err = checkWriteCaptcha(ctx, gate, postcaptcha.Login, req.Captcha); err != nil {
			return nil, err
		}
	}
	options, session, err := s.config.WebAuthn.BeginDiscoverableLogin(webauthn.WithUserVerification(protocol.VerificationRequired))
	if err != nil {
		return nil, err
	}
	ticket, err := s.issue(ctx, "login-passkey", securityTicket{Session: session}, accountsecurity.PasskeyTicketLifetime)
	if err != nil {
		return nil, err
	}
	return gin.H{"ticket": ticket, "options": options.Response}, nil
}

func verifyDiscoverablePasskey(authn *webauthn.WebAuthn, principal *passkeyPrincipal, session webauthn.SessionData,
	parsed *protocol.ParsedCredentialAssertionData) (*webauthn.Credential, error) {
	assertion := *parsed
	if session.Extensions.IsZero() {
		// Some password managers return unsolicited client extension outputs. For a
		// challenge with no extensions, ignore them without changing the signed data.
		assertion.ClientExtensionResults = protocol.AuthenticationExtensionsClientOutputs{}
	}
	_, credential, err := authn.ValidatePasskeyLogin(func(rawID, handle []byte) (webauthn.User, error) {
		if !bytes.Equal(rawID, assertion.RawID) || !bytes.Equal(handle, principal.handle) {
			return nil, errSecurityInvalid
		}
		return principal, nil
	}, session, &assertion)
	return credential, err
}

func (s *accountSecurity) finishPasskeyLogin(c *gin.Context) (any, error) {
	var req passkeyReply
	if c.ShouldBindJSON(&req) != nil || len(req.Credential) == 0 {
		return nil, xerror.InvalidParams
	}
	ctx := c.Request.Context()
	data, err := s.take(ctx, "login-passkey", req.Ticket)
	if err != nil {
		if errors.Is(err, errSecurityInvalid) {
			logPasskeyFailure("ticket")
		}
		return nil, err
	}
	if data.Session == nil {
		logPasskeyFailure("ticket")
		return nil, errSecurityInvalid
	}
	parsed, err := protocol.ParseCredentialRequestResponseBytes(req.Credential)
	if err != nil {
		logPasskeyFailure("assertion_parse")
		return nil, errSecurityInvalid
	}
	var user securityUser
	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var owner struct{ UserID int64 }
		err := tx.Table("p_account_passkey").Select("user_id").Where("credential_id = decode(?, 'hex')", hex.EncodeToString(parsed.RawID)).Take(&owner).Error
		if errors.Is(err, gorm.ErrRecordNotFound) {
			logPasskeyFailure("credential_lookup")
			return errSecurityInvalid
		}
		if err != nil {
			return err
		}
		user, err = lockSecurityUser(tx, owner.UserID, nil)
		if err != nil {
			return err
		}
		principal, err := loadPasskeyPrincipal(tx, user, false)
		if err != nil {
			return err
		}
		credential, err := verifyDiscoverablePasskey(s.config.WebAuthn, principal, *data.Session, parsed)
		if err != nil {
			if !bytes.Equal(parsed.Response.UserHandle, principal.handle) {
				logPasskeyFailure("user_handle")
			} else {
				logPasskeyFailure(passkeyVerificationStage(err))
			}
			return errSecurityInvalid
		}
		if !credential.Flags.UserVerified {
			logPasskeyFailure("user_verification")
			return errSecurityInvalid
		}
		if credential.Authenticator.CloneWarning {
			logPasskeyFailure("signature_counter")
			return errSecurityInvalid
		}
		encoded, err := json.Marshal(credential)
		if err != nil {
			return err
		}
		res := tx.Exec("UPDATE p_account_passkey SET credential = ?::jsonb, last_used_at = now() WHERE credential_id = decode(?, 'hex') AND user_id = ?", string(encoded), hex.EncodeToString(credential.ID), user.ID)
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected != 1 {
			return errSecurityInvalid
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return s.afterFirstFactor(ctx, &ms.User{Model: &ms.Model{ID: user.ID}, Username: user.Username, Salt: user.Salt})
}

func retirePasskey(tx *gorm.DB, uid int64, id []byte) error {
	result := tx.Exec("DELETE FROM p_account_passkey WHERE credential_id = decode(?, 'hex') AND user_id = ?", hex.EncodeToString(id), uid)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected != 1 {
		return errSecurityInvalid
	}
	return rotateSecuritySessions(tx, uid)
}

func (s *accountSecurity) removePasskey(c *gin.Context) (any, error) {
	return s.editPasskey(c, false)
}

func (s *accountSecurity) renamePasskey(c *gin.Context) (any, error) {
	return s.editPasskey(c, true)
}

func (s *accountSecurity) editPasskey(c *gin.Context, rename bool) (any, error) {
	var req struct {
		securityProof
		ID    string `json:"id"`
		Label string `json:"label"`
	}
	if c.ShouldBindJSON(&req) != nil || req.Password == "" {
		return nil, xerror.InvalidParams
	}
	label := strings.TrimSpace(req.Label)
	if rename && !validPasskeyLabel(label) {
		return nil, xerror.InvalidParams
	}
	id, err := parsePasskeyID(req.ID)
	if err != nil {
		return nil, err
	}
	ctx := c.Request.Context()
	session := currentSecurityUser(c)
	if err = s.rate(ctx, "manage-proof", strconv.FormatInt(session.ID, 10), 8, 5*time.Minute); err != nil {
		return nil, err
	}
	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		user, err := lockSecurityUser(tx, session.ID, &session.Salt)
		if err != nil {
			return err
		}
		if err = s.confirmPassword(tx, user, req.securityProof); err != nil {
			return err
		}
		if !rename {
			return retirePasskey(tx, user.ID, id)
		}
		result := tx.Exec("UPDATE p_account_passkey SET label = ? WHERE credential_id = decode(?, 'hex') AND user_id = ?", label, hex.EncodeToString(id), user.ID)
		if result.Error != nil {
			return result.Error
		}
		if result.RowsAffected != 1 {
			return errSecurityInvalid
		}
		return nil
	})
	return gin.H{}, err
}
