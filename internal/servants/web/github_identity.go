package web

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"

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
}

func (identity githubIdentity) valid() bool {
	return identity.ID > 0 && len(identity.Login) > 0 && len(identity.Login) <= 100 &&
		strings.IndexFunc(identity.Login, func(char rune) bool {
			return !(char >= 'a' && char <= 'z' || char >= 'A' && char <= 'Z' ||
				char >= '0' && char <= '9' || char == '-' || char == '_')
		}) == -1
}

type githubAccountLink struct {
	GitHubID int64 `gorm:"column:github_user_id;primaryKey;autoIncrement:false"`
	UserID   int64
	Login    string `gorm:"column:github_login"`
}

type githubLinkStatus struct {
	Linked      bool   `json:"linked"`
	Login       string `json:"login,omitempty"`
	HasPassword bool   `json:"has_password"`
	TOTPEnabled bool   `json:"totp_enabled"`
	CanUnlink   bool   `json:"can_unlink"`
	AvatarSync  bool   `json:"avatar_sync"`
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

func (s *accountSecurity) confirmGitHubLink(ctx context.Context, session *ms.User, proof securityProof) error {
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		user, err := lockSecurityUser(tx, session.ID, &session.Salt)
		if err != nil {
			return err
		}
		var link githubAccountLink
		err = tx.Table(githubAccountTable).Where("user_id = ?", user.ID).Take(&link).Error
		if err == nil {
			return errGitHubConflict
		}
		if !errors.Is(err, gorm.ErrRecordNotFound) {
			return err
		}
		return s.confirmPassword(tx, user, proof)
	})
}

func (s *accountSecurity) bindGitHub(ctx context.Context, sessionID int64, salt string, identity githubIdentity) error {
	if !identity.valid() || sessionID <= 0 || salt == "" {
		return errGitHubInvalid
	}
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		user, err := lockSecurityUser(tx, sessionID, &salt)
		if err != nil {
			return err
		}
		if err := insertGitHubLink(tx, user.ID, identity); err != nil {
			return err
		}
		return dbr.AppendOperationLog(tx, user.ID, "github.link", "user", user.ID, false, true)
	})
}

func insertGitHubLink(tx *gorm.DB, uid int64, identity githubIdentity) error {
	link := githubAccountLink{GitHubID: identity.ID, UserID: uid, Login: identity.Login}
	result := tx.Table(githubAccountTable).Clauses(clause.OnConflict{DoNothing: true}).Create(&link)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected != 1 {
		return errGitHubConflict
	}
	return nil
}

func (s *accountSecurity) unlinkGitHub(ctx context.Context, session *ms.User, proof securityProof) error {
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		user, err := lockSecurityUser(tx, session.ID, &session.Salt)
		if err != nil {
			return err
		}
		if user.Password == "" {
			return errGitHubCannotUnlink
		}
		if err := s.confirmPassword(tx, user, proof); err != nil {
			return err
		}
		result := tx.Table(githubAccountTable).Where("user_id = ?", user.ID).Delete(&githubAccountLink{})
		if result.Error != nil {
			return result.Error
		}
		if result.RowsAffected != 1 {
			return errGitHubNotLinked
		}
		if err := rotateSecuritySessions(tx, user.ID); err != nil {
			return err
		}
		return dbr.AppendOperationLog(tx, user.ID, "github.unlink", "user", user.ID, true, false)
	})
	if err == nil {
		expireGitHubAvatarCaches(session.ID, session.Username)
	}
	return err
}

func (s *accountSecurity) githubSignIn(ctx context.Context, identity githubIdentity) (*model.LoginResp, error) {
	user, err := s.resolveGitHubUser(ctx, identity)
	if err != nil {
		return nil, err
	}
	// Reuse the password and passkey second-factor gate, including accounts
	// whose TOTP is enrolled but cannot currently be decrypted.
	return s.afterFirstFactor(ctx, &ms.User{
		Model: &ms.Model{ID: user.ID}, Username: user.Username, Salt: user.Salt,
	})
}

func (s *accountSecurity) resolveGitHubUser(ctx context.Context, identity githubIdentity) (securityUser, error) {
	var user securityUser
	if !identity.valid() {
		return user, errGitHubInvalid
	}
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var link githubAccountLink
		err := tx.Table(githubAccountTable).Where("github_user_id = ?", identity.ID).Take(&link).Error
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errGitHubNotLinked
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
		result := tx.Table(githubAccountTable).Where("github_user_id = ? AND user_id = ?", identity.ID, user.ID).
			Update("github_login", identity.Login)
		if result.Error != nil {
			return result.Error
		}
		if result.RowsAffected != 1 {
			return errGitHubNotLinked
		}
		return nil
	})
	return user, err
}

func gitHubUsername(identityID int64, attempt int) string {
	sum := sha256.Sum256([]byte(fmt.Sprintf("github:%d:%d", identityID, attempt)))
	return "gh" + hex.EncodeToString(sum[:5])
}

func (s *accountSecurity) githubSignUp(ctx context.Context, identity githubIdentity) (*model.LoginResp, error) {
	if !githubSignupAllowed() {
		return nil, model.ErrDisallowUserRegister
	}
	if !identity.valid() {
		return nil, errGitHubInvalid
	}
	var existing githubAccountLink
	err := s.db.WithContext(ctx).Table(githubAccountTable).Where("github_user_id = ?", identity.ID).Take(&existing).Error
	if err == nil {
		return nil, errGitHubConflict
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}
	for attempt := range 5 {
		username := gitHubUsername(identity.ID, attempt)
		avatarKey, err := avatar.Generate(username)
		if err != nil {
			return nil, model.ErrUserRegisterFailed
		}
		user, err := s.createGitHubUser(ctx, identity, username, avatarKey)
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
func (s *accountSecurity) createGitHubUser(ctx context.Context, identity githubIdentity, username, avatarKey string) (*ms.User, error) {
	user := &ms.User{
		Model: &ms.Model{}, Username: username, Nickname: username, Status: ms.UserStatusNormal,
		Avatar: avatarKey, Salt: rand.Text()[:16],
	}
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		insert := tx.Clauses(clause.OnConflict{Columns: []clause.Column{{Name: "username"}}, DoNothing: true}).Create(user)
		if insert.Error != nil || insert.RowsAffected == 0 {
			return insert.Error
		}
		if err := insertGitHubLink(tx, user.ID, identity); err != nil {
			return err
		}
		if _, err := (&dbr.UserMetric{Model: &dbr.Model{}, UserId: user.ID}).Create(tx); err != nil {
			return err
		}
		return dbr.AppendOperationLog(tx, user.ID, "github.link", "user", user.ID, false, true)
	})
	if err != nil || user.ID == 0 {
		return nil, err
	}
	return user, nil
}
