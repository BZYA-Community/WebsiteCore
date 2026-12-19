package web

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/BZYA-Community/WebsiteCore/internal/core/ms"
	"github.com/BZYA-Community/WebsiteCore/internal/dao/jinzhu/dbr"
	"github.com/BZYA-Community/WebsiteCore/internal/infra/avatar"
	model "github.com/BZYA-Community/WebsiteCore/internal/model/web"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

const githubAccountTable = "p_account_github"

type githubIdentity struct {
	ID    int64  `json:"id"`
	Login string `json:"login"`
	Name  string `json:"name,omitempty"`
	Bio   string `json:"bio,omitempty"`
	Blog  string `json:"blog,omitempty"`
}

// Only the browser completing signup or binding gets these optional fields.
// They are proposals, never credentials or automatically approved content.
type githubProfileDraft struct {
	Display string `json:"display,omitempty"`
	GitHub  string `json:"github"`
	Bio     string `json:"bio,omitempty"`
	Website string `json:"website,omitempty"`
}

func (identity githubIdentity) draft() *githubProfileDraft {
	draft := &githubProfileDraft{}
	if gitHubName.MatchString(identity.Login) && !strings.Contains(identity.Login, "--") {
		draft.GitHub = identity.Login
	}
	for _, name := range []string{strings.Join(strings.Fields(identity.Name), " "), draft.GitHub} {
		length := utf8.RuneCountInString(name)
		if length >= 2 && length <= 12 && requireVisibleName(name) == nil {
			draft.Display = name
			break
		}
	}
	if bio := strings.TrimSpace(identity.Bio); utf8.RuneCountInString(bio) <= 240 && validateTextFormatting(bio) == nil {
		draft.Bio = bio
	}
	if site := strings.TrimSpace(identity.Blog); len(site) <= 300 && profileLink(site) && validateTextFormatting(site) == nil {
		draft.Website = site
	}
	return draft
}

func (identity githubIdentity) valid() bool {
	return identity.validFor(githubProvider)
}

func (identity githubIdentity) validFor(provider oauthProvider) bool {
	return identity.ID > 0 && len(identity.Login) > 0 && len(identity.Login) <= 100 &&
		strings.IndexFunc(identity.Login, func(char rune) bool {
			return !(char >= 'a' && char <= 'z' || char >= 'A' && char <= 'Z' ||
				char >= '0' && char <= '9' || char == '-' || char == '_' || provider.name == "codeberg" && char == '.')
		}) == -1
}

type OAuthLinkStatus struct {
	Linked      bool   `json:"linked"`
	Login       string `json:"login,omitempty"`
	HasPassword bool   `json:"has_password"`
	TOTPEnabled bool   `json:"totp_enabled"`
	CanUnlink   bool   `json:"can_unlink"`
}

type githubLinkStatus struct {
	OAuthLinkStatus
	AvatarSync bool `json:"avatar_sync"`
}

func (s *accountSecurity) codebergLinkStatus(ctx context.Context, session *ms.User) (OAuthLinkStatus, error) {
	var status OAuthLinkStatus
	err := s.db.WithContext(ctx).Table("p_user").Select(`p_user.password <> '' AS has_password,
		p_account_totp.user_id IS NOT NULL AS totp_enabled,
		p_account_codeberg.user_id IS NOT NULL AS linked,
		COALESCE(p_account_codeberg.codeberg_login, '') AS login`).
		Joins("LEFT JOIN p_account_totp ON p_account_totp.user_id = p_user.id").
		Joins("LEFT JOIN p_account_codeberg ON p_account_codeberg.user_id = p_user.id").
		Where("p_user.id = ? AND p_user.salt = ? AND p_user.status = ? AND p_user.is_del = 0",
			session.ID, session.Salt, ms.UserStatusNormal).Take(&status).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return status, errSecurityInvalid
	}
	status.CanUnlink = status.Linked && status.HasPassword
	return status, err
}

func (s *accountSecurity) githubLinkStatus(ctx context.Context, session *ms.User) (githubLinkStatus, error) {
	var status githubLinkStatus
	err := s.db.WithContext(ctx).Table("p_user").Select(`p_user.password <> '' AS has_password,
		p_account_totp.user_id IS NOT NULL AS totp_enabled,
		p_account_github.user_id IS NOT NULL AS linked,
		p_user.github_avatar_id IS NOT NULL AS avatar_sync,
		COALESCE(p_account_github.github_login, '') AS login`).
		Joins("LEFT JOIN p_account_totp ON p_account_totp.user_id = p_user.id").
		Joins("LEFT JOIN p_account_github ON p_account_github.user_id = p_user.id").
		Where("p_user.id = ? AND p_user.salt = ? AND p_user.status = ? AND p_user.is_del = 0",
			session.ID, session.Salt, ms.UserStatusNormal).Take(&status).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return status, errSecurityInvalid
	}
	status.CanUnlink = status.Linked && status.HasPassword
	return status, err
}

func (s *accountSecurity) confirmOAuthLink(ctx context.Context, provider oauthProvider, session *ms.User, proof securityProof) error {
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		user, err := lockSecurityUser(tx, session.ID, &session.Salt)
		if err != nil {
			return err
		}
		var link struct{ UserID int64 }
		err = tx.Table(provider.table).Select("user_id").Where("user_id = ?", user.ID).Take(&link).Error
		if err == nil {
			return provider.conflict
		}
		if !errors.Is(err, gorm.ErrRecordNotFound) {
			return err
		}
		return s.confirmPassword(tx, user, proof)
	})
}

func (s *accountSecurity) bindOAuth(ctx context.Context, provider oauthProvider, sessionID int64, salt string, identity githubIdentity) error {
	if !identity.validFor(provider) || sessionID <= 0 || salt == "" {
		return provider.invalid
	}
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		user, err := lockSecurityUser(tx, sessionID, &salt)
		if err != nil {
			return err
		}
		if err := insertOAuthLink(tx, provider, user.ID, identity); err != nil {
			return err
		}
		return dbr.AppendOperationLog(tx, user.ID, provider.name+".link", "user", user.ID, false, true)
	})
}

func insertOAuthLink(tx *gorm.DB, provider oauthProvider, uid int64, identity githubIdentity) error {
	link := map[string]any{provider.idColumn: identity.ID, "user_id": uid, provider.loginColumn: identity.Login}
	result := tx.Table(provider.table).Clauses(clause.OnConflict{DoNothing: true}).Create(link)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected != 1 {
		return provider.conflict
	}
	return nil
}

func (s *accountSecurity) unlinkOAuth(ctx context.Context, provider oauthProvider, session *ms.User, proof securityProof) error {
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		user, err := lockSecurityUser(tx, session.ID, &session.Salt)
		if err != nil {
			return err
		}
		if user.Password == "" {
			return provider.cannotUnlink
		}
		if err := s.confirmPassword(tx, user, proof); err != nil {
			return err
		}
		result := tx.Exec("DELETE FROM "+provider.table+" WHERE user_id = ?", user.ID)
		if result.Error != nil {
			return result.Error
		}
		if result.RowsAffected != 1 {
			return provider.notLinked
		}
		if err := rotateSecuritySessions(tx, user.ID); err != nil {
			return err
		}
		return dbr.AppendOperationLog(tx, user.ID, provider.name+".unlink", "user", user.ID, true, false)
	})
	if err == nil && provider.name == "github" {
		expireAvatarCaches(session.ID, session.Username)
	}
	return err
}

func (s *accountSecurity) oauthSignIn(ctx context.Context, provider oauthProvider, identity githubIdentity) (*model.LoginResp, error) {
	user, err := s.resolveOAuthUser(ctx, provider, identity)
	if err != nil {
		return nil, err
	}
	// Reuse the password and passkey second-factor gate, including accounts
	// whose TOTP is enrolled but cannot currently be decrypted.
	return s.afterFirstFactor(ctx, &ms.User{
		Model: &ms.Model{ID: user.ID}, Username: user.Username, Salt: user.Salt,
	})
}

func (s *accountSecurity) resolveOAuthUser(ctx context.Context, provider oauthProvider, identity githubIdentity) (securityUser, error) {
	var user securityUser
	if !identity.validFor(provider) {
		return user, provider.invalid
	}
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var link struct{ UserID int64 }
		err := tx.Table(provider.table).Select("user_id").Where(provider.idColumn+" = ?", identity.ID).Take(&link).Error
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return provider.notLinked
		}
		if err != nil {
			return err
		}
		user, err = lockSecurityUser(tx, link.UserID, nil)
		if err != nil {
			return err
		}
		// The binding may have changed before acquiring the same user lock
		// used by unlink. Recheck it before accepting this first factor.
		result := tx.Table(provider.table).Where(provider.idColumn+" = ? AND user_id = ?", identity.ID, user.ID).
			Update(provider.loginColumn, identity.Login)
		if result.Error != nil {
			return result.Error
		}
		if result.RowsAffected != 1 {
			return provider.notLinked
		}
		return nil
	})
	return user, err
}

func oauthUsername(provider oauthProvider, identityID int64, attempt int) string {
	sum := sha256.Sum256([]byte(fmt.Sprintf("%s:%d:%d", provider.name, identityID, attempt)))
	return provider.usernamePrefix + hex.EncodeToString(sum[:5])
}

func (s *accountSecurity) oauthSignUp(ctx context.Context, provider oauthProvider, identity githubIdentity) (*model.LoginResp, error) {
	if !githubSignupAllowed() {
		return nil, model.ErrDisallowUserRegister
	}
	if !identity.validFor(provider) {
		return nil, provider.invalid
	}
	var existing struct{ UserID int64 }
	err := s.db.WithContext(ctx).Table(provider.table).Select("user_id").Where(provider.idColumn+" = ?", identity.ID).Take(&existing).Error
	if err == nil {
		return nil, provider.conflict
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}
	for attempt := range 5 {
		username := oauthUsername(provider, identity.ID, attempt)
		avatarKey, err := avatar.Generate(username)
		if err != nil {
			return nil, model.ErrUserRegisterFailed
		}
		user, err := s.createOAuthUser(ctx, provider, identity, username, avatarKey)
		if err != nil {
			return nil, err
		}
		if user != nil {
			return s.afterFirstFactor(ctx, user)
		}
	}
	return nil, model.ErrUserRegisterFailed
}

// A nil user with no error means that the generated name collided with a
// local username. The caller can try the next candidate without an account link.
func (s *accountSecurity) createOAuthUser(ctx context.Context, provider oauthProvider, identity githubIdentity, username, avatarKey string) (*ms.User, error) {
	user := &ms.User{
		Model: &ms.Model{}, Username: username, Nickname: username, Status: ms.UserStatusNormal,
		Avatar: avatarKey, Salt: rand.Text()[:16], OAuthSignup: true,
	}
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		insert := tx.Clauses(clause.OnConflict{Columns: []clause.Column{{Name: "username"}}, DoNothing: true}).Create(user)
		if insert.Error != nil || insert.RowsAffected == 0 {
			return insert.Error
		}
		if err := insertOAuthLink(tx, provider, user.ID, identity); err != nil {
			return err
		}
		if _, err := (&dbr.UserMetric{Model: &dbr.Model{}, UserId: user.ID}).Create(tx); err != nil {
			return err
		}
		return dbr.AppendOperationLog(tx, user.ID, provider.name+".link", "user", user.ID, false, true)
	})
	if err != nil || user.ID == 0 {
		return nil, err
	}
	return user, nil
}
