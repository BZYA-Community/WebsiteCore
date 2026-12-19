package jinzhu

import (
	"context"

	"github.com/BZYA-Community/WebsiteCore/internal/conf"
	"github.com/BZYA-Community/WebsiteCore/internal/core"
	"github.com/BZYA-Community/WebsiteCore/internal/dao/jinzhu/dbr"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// Some older bindings include the dialling prefix, while the unique index
// covers literal strings. Never guess which account owns an ambiguous number.
func phoneLoginAccount(db *gorm.DB, address string) (dbr.User, error) {
	var users []dbr.User
	err := db.Select("id", "username", "salt", "status").Where("phone IN ? AND is_del = 0", []string{address, "+86" + address}).
		Order("id").Limit(2).Find(&users).Error
	if err != nil {
		return dbr.User{}, err
	}
	if len(users) != 1 || users[0].Status != dbr.UserStatusNormal {
		return dbr.User{}, core.ErrContactCode
	}
	return users[0], nil
}

func (s *securitySrv) SendPhoneLoginCode(ctx context.Context, phone, ip string) error {
	if !conf.PhoneVerificationAvailable() {
		return core.ErrContactDisabled
	}
	address, err := normalizeContact("phone", phone)
	if err != nil {
		return core.ErrContactCode
	}
	user, err := phoneLoginAccount(s.recoveryDB(ctx), address)
	if err != nil {
		return err
	}
	return s.sendContactCode(ctx, user.ID, contactChallenge{
		mode: "phone", address: address, purpose: phoneLoginPurpose, sessionSalt: user.Salt,
	}, ip)
}

func (s *securitySrv) VerifyPhoneLoginCode(ctx context.Context, phone, code string) (core.PhoneLoginIdentity, error) {
	var identity core.PhoneLoginIdentity
	if !conf.PhoneVerificationAvailable() {
		return identity, core.ErrContactDisabled
	}
	address, err := normalizeContact("phone", phone)
	if err != nil || !contactCode.MatchString(code) {
		return identity, core.ErrContactCode
	}
	err = s.recoveryDB(ctx).Transaction(func(tx *gorm.DB) error {
		user, err := phoneLoginAccount(tx.Clauses(clause.Locking{Strength: "UPDATE"}), address)
		if err != nil {
			return err
		}
		ch := contactChallenge{mode: "phone", address: address, purpose: phoneLoginPurpose, sessionSalt: user.Salt}
		record, matched, err := s.contactVerificationForCode(tx, user.ID, ch, code)
		if err != nil || !matched {
			// Commit the failed-attempt counter before returning a generic error.
			return err
		}
		if err := tx.Model(&record).Updates(map[string]any{
			"used": true, "attempts": record.Attempts, "code_hash": "",
		}).Error; err != nil {
			return err
		}
		identity = core.PhoneLoginIdentity{UserID: user.ID, Username: user.Username, SessionSalt: user.Salt}
		return nil
	})
	if err != nil {
		return core.PhoneLoginIdentity{}, err
	}
	if identity.UserID == 0 {
		return identity, core.ErrContactCode
	}
	return identity, nil
}
