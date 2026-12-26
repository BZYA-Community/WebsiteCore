package jinzhu

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"errors"
	"strconv"
	"strings"
	"time"

	"github.com/BZYA-Community/WebsiteCore/internal/conf"
	"github.com/BZYA-Community/WebsiteCore/internal/core"
	"github.com/BZYA-Community/WebsiteCore/internal/dao/jinzhu/dbr"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	"gorm.io/gorm/logger"
)

const passwordRecoveryTicketTTL = 5 * time.Minute

func (s *securitySrv) recoveryDB(ctx context.Context) *gorm.DB {
	return s.db.WithContext(ctx).Session(&gorm.Session{Logger: logger.Default.LogMode(logger.Silent)})
}

func passwordRecoveryAccount(db *gorm.DB, username, phone string) (dbr.User, error) {
	var user dbr.User
	err := db.Where("username = ? AND phone IN ? AND status = ? AND is_del = 0",
		strings.TrimSpace(username), []string{phone, "+86" + phone}, dbr.UserStatusNormal).Take(&user).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return user, core.ErrContactCode
	}
	return user, err
}

func (s *securitySrv) SendPasswordRecoveryCode(ctx context.Context, username, phone, ip string) error {
	if !conf.PhoneVerificationAvailable() {
		return core.ErrContactDisabled
	}
	address, err := normalizeContact("phone", phone)
	if err != nil {
		return nil
	}
	user, err := passwordRecoveryAccount(s.recoveryDB(ctx), username, address)
	if errors.Is(err, core.ErrContactCode) {
		return nil
	}
	if err != nil {
		return err
	}
	return s.sendContactCode(ctx, user.ID, contactChallenge{
		mode: "phone", address: address, purpose: passwordRecoveryPurpose, sessionSalt: user.Salt,
	}, ip)
}

func (s *securitySrv) recoveryTicketProof(user dbr.User, phone, ticket string) string {
	return s.contactDigest("recovery-ticket-proof", strconv.FormatInt(user.ID, 10), user.Salt, phone, ticket)
}

func (s *securitySrv) VerifyPasswordRecoveryCode(ctx context.Context, username, phone, code string) (core.PasswordResetGrant, error) {
	if !conf.PhoneVerificationAvailable() {
		return core.PasswordResetGrant{}, core.ErrContactDisabled
	}
	address, err := normalizeContact("phone", phone)
	if err != nil || !contactCode.MatchString(code) {
		return core.PasswordResetGrant{}, core.ErrContactCode
	}
	var grant core.PasswordResetGrant
	err = s.recoveryDB(ctx).Transaction(func(tx *gorm.DB) error {
		user, err := passwordRecoveryAccount(tx.Clauses(clause.Locking{Strength: "UPDATE"}), username, address)
		if err != nil {
			return err
		}
		challenge := contactChallenge{mode: "phone", address: address, purpose: passwordRecoveryPurpose, sessionSalt: user.Salt}
		record, matched, err := s.contactVerificationForCode(tx, user.ID, challenge, code)
		if err != nil || !matched {
			return err
		}
		factor, err := dbr.FindTOTP(tx, user.ID)
		if err != nil {
			return err
		}
		ticket := rand.Text()
		grant = core.PasswordResetGrant{Ticket: ticket, TOTPRequired: factor != nil}
		return tx.Model(&record).Updates(map[string]any{
			"used": true, "attempts": record.Attempts, "expires_on": time.Now().Add(passwordRecoveryTicketTTL).Unix(),
			"reset_ticket_hash": s.contactDigest("recovery-ticket-lookup", ticket), "code_hash": s.recoveryTicketProof(user, address, ticket),
		}).Error
	})
	if err != nil {
		return core.PasswordResetGrant{}, err
	}
	if grant.Ticket == "" {
		return core.PasswordResetGrant{}, core.ErrContactCode
	}
	return grant, nil
}

func (s *securitySrv) ResetRecoveredPassword(ctx context.Context, ticket, passwordHash, newSalt string, verify func(*dbr.AccountTOTP) error) (int64, error) {
	if !conf.PhoneVerificationAvailable() {
		return 0, core.ErrContactDisabled
	}
	if len(ticket) != 26 || passwordHash == "" || newSalt == "" {
		return 0, core.ErrContactCode
	}
	ticketHash := s.contactDigest("recovery-ticket-lookup", ticket)
	var userID int64
	db := s.recoveryDB(ctx)
	err := db.Transaction(func(tx *gorm.DB) error {
		var record dbr.ContactVerification
		if err := tx.Select("id", "user_id").Where("reset_ticket_hash = ? AND purpose = ?", ticketHash, passwordRecoveryPurpose).Take(&record).Error; err != nil {
			return err
		}
		var user dbr.User
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("id = ? AND status = ? AND is_del = 0", record.UserID, dbr.UserStatusNormal).Take(&user).Error; err != nil {
			return err
		}
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("id = ? AND reset_ticket_hash = ?", record.ID, ticketHash).Take(&record).Error; err != nil {
			return err
		}
		phone, err := normalizeContact("phone", user.Phone)
		if err != nil || phone != record.Address || !record.Delivered || !record.Used || record.ExpiresOn <= time.Now().Unix() || newSalt == user.Salt ||
			!hmac.Equal([]byte(record.CodeHash), []byte(s.recoveryTicketProof(user, phone, ticket))) {
			return core.ErrContactCode
		}
		// Check the current enrollment under the same user lock as the reset.
		// A stale ticket, a conflicting reset or a failed write cannot burn a backup code.
		factor, err := dbr.FindTOTP(tx, user.ID)
		if err != nil {
			return err
		}
		if factor != nil {
			if verify == nil {
				return core.ErrContactCode
			}
			if err := factor.Consume(tx, verify); err != nil {
				return err
			}
		}
		if err := tx.Model(&record).Updates(map[string]any{"reset_ticket_hash": nil, "code_hash": ""}).Error; err != nil {
			return err
		}
		if err := tx.Model(&user).Updates(map[string]any{"password": passwordHash, "salt": newSalt}).Error; err != nil {
			return err
		}
		userID = user.ID
		return dbr.AppendOperationLog(tx, user.ID, "password.recover", "user", user.ID, nil, nil)
	})
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return 0, core.ErrContactCode
	}
	if err != nil {
		return 0, err
	}
	return userID, nil
}
