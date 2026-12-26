package jinzhu

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"math/big"
	"net/mail"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/BZYA-Community/WebsiteCore/internal/conf"
	"github.com/BZYA-Community/WebsiteCore/internal/core"
	"github.com/BZYA-Community/WebsiteCore/internal/dao/jinzhu/dbr"
	"github.com/BZYA-Community/WebsiteCore/internal/dao/security"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	"gorm.io/gorm/logger"
)

type securitySrv struct {
	db          *gorm.DB
	codeSecret  string
	phoneVerify core.PhoneVerifyService
	sendEmail   func(context.Context, string, string, time.Duration) error
}

func newSecurityService(db *gorm.DB, phoneVerify core.PhoneVerifyService) core.SecurityService {
	sender := security.NewAliyunMail(conf.AccountVerifySetting.Aliyun)
	return &securitySrv{db: db, codeSecret: conf.JWTSetting.Secret, phoneVerify: phoneVerify, sendEmail: sender.SendCode}
}

var mainlandPhone = regexp.MustCompile(`^(?:\+86)?1[3-9][0-9]{9}$`)
var contactCode = regexp.MustCompile(`^[0-9]{6}$`)

const contactBindingPurpose = "bind"
const initialPasswordPurpose = "initial_password"
const passwordRecoveryPurpose = "recovery"
const phoneLoginPurpose = "sms_login"

type contactChallenge struct {
	mode, address, purpose, sessionSalt string
}

func normalizeContact(mode, address string) (string, error) {
	address = strings.TrimSpace(address)
	if mode == "email" {
		m, err := mail.ParseAddress(address)
		if err != nil || m.Address != address || len(address) > 254 || strings.ContainsAny(address, "\r\n") {
			return "", core.ErrContactInvalid
		}
		return strings.ToLower(address), nil
	}
	if mode != "phone" || !mainlandPhone.MatchString(address) {
		return "", core.ErrContactInvalid
	}
	return strings.TrimPrefix(address, "+86"), nil
}

func (s *securitySrv) contactDigest(parts ...string) string {
	mac := hmac.New(sha256.New, []byte(s.codeSecret))
	for _, part := range parts {
		mac.Write([]byte(part))
		mac.Write([]byte{0})
	}
	return hex.EncodeToString(mac.Sum(nil))
}

func activeContactChannel(mode string, oauthSignup bool) error {
	if mode == "phone" && oauthSignup && conf.PhoneVerificationAvailable() {
		return nil
	}
	if mode != conf.VerificationMode() || !conf.VerificationAvailable() {
		return core.ErrContactDisabled
	}
	return nil
}

func firstPasswordPhone(user dbr.User, sessionSalt string) (string, error) {
	phone, err := normalizeContact("phone", user.Phone)
	if err != nil || !user.OAuthSignup || user.Password != "" || sessionSalt == "" || user.Salt != sessionSalt {
		return "", core.ErrInitialPasswordUnavailable
	}
	return phone, nil
}

func (ch contactChallenge) checkPhoneBinding(user dbr.User) error {
	if ch.mode != "phone" || !user.OAuthSignup || user.Password != "" || user.Phone == "" {
		return nil
	}
	oldPhone, err := normalizeContact("phone", user.Phone)
	if err != nil || oldPhone != ch.address {
		return core.ErrContactChangeProof
	}
	return nil
}

func (s *securitySrv) challengeDigest(userID int64, ch contactChallenge, code string) string {
	if ch.purpose != contactBindingPurpose {
		return s.contactDigest(ch.purpose, fmt.Sprint(userID), ch.sessionSalt, ch.mode, ch.address, code)
	}
	return s.contactDigest(fmt.Sprint(userID), ch.mode, ch.address, code)
}

func (s *securitySrv) SendContactCode(ctx context.Context, userID int64, mode, address, ip string) error {
	address, err := normalizeContact(mode, address)
	if err != nil || userID <= 0 {
		return core.ErrContactInvalid
	}
	return s.sendContactCode(ctx, userID, contactChallenge{mode: mode, address: address, purpose: contactBindingPurpose}, ip)
}

func (s *securitySrv) SendInitialPasswordCode(ctx context.Context, userID int64, sessionSalt, ip string) error {
	var user dbr.User
	err := s.db.WithContext(ctx).Where("id = ? AND status = ? AND is_del = 0", userID, dbr.UserStatusNormal).Take(&user).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return core.ErrInitialPasswordUnavailable
	}
	if err != nil {
		return err
	}
	phone, err := firstPasswordPhone(user, sessionSalt)
	if err != nil {
		return err
	}
	return s.sendContactCode(ctx, userID, contactChallenge{
		mode: "phone", address: phone, purpose: initialPasswordPurpose, sessionSalt: sessionSalt,
	}, ip)
}

func (s *securitySrv) sendContactCode(ctx context.Context, userID int64, ch contactChallenge, ip string) error {
	n, err := rand.Int(rand.Reader, big.NewInt(1000000))
	if err != nil {
		return err
	}
	code := fmt.Sprintf("%06d", n.Int64())
	cfg := conf.AccountVerifySetting
	if cfg == nil {
		return core.ErrContactDisabled
	}
	mode, address := ch.mode, ch.address
	now := time.Now().Unix()
	record := &dbr.ContactVerification{UserID: userID, Mode: mode, Purpose: ch.purpose, Address: address, IPHash: s.contactDigest("ip", ip), CreatedOn: now, ExpiresOn: now + int64(cfg.CodeTTLSeconds)}
	record.CodeHash = s.challengeDigest(userID, ch, code)
	db := s.db.WithContext(ctx)
	if ch.purpose == passwordRecoveryPurpose || ch.purpose == phoneLoginPurpose {
		db = s.recoveryDB(ctx)
	}
	err = db.Transaction(func(tx *gorm.DB) error {
		keys := []string{"contact:user:" + fmt.Sprint(userID), "contact:address:" + mode + ":" + address, "contact:ip:" + record.IPHash}
		sort.Strings(keys)
		for _, key := range keys {
			if err := tx.Exec("SELECT pg_advisory_xact_lock(hashtextextended(?, 0))", key).Error; err != nil {
				return err
			}
		}
		var user dbr.User
		if err := tx.Clauses(clause.Locking{Strength: "SHARE"}).Where("id = ? AND status = ? AND is_del = 0", userID, dbr.UserStatusNormal).First(&user).Error; err != nil {
			return core.ErrContactInvalid
		}
		if ch.purpose == passwordRecoveryPurpose || ch.purpose == phoneLoginPurpose {
			if !conf.PhoneVerificationAvailable() {
				return core.ErrContactDisabled
			}
			phone, err := normalizeContact("phone", user.Phone)
			if err != nil || phone != address || user.Salt != ch.sessionSalt {
				return core.ErrContactCode
			}
		} else if err := activeContactChannel(mode, user.OAuthSignup); err != nil {
			return err
		} else if ch.purpose == initialPasswordPurpose {
			if phone, err := firstPasswordPhone(user, ch.sessionSalt); err != nil || phone != address {
				return core.ErrInitialPasswordUnavailable
			}
		} else if err := ch.checkPhoneBinding(user); err != nil {
			return err
		}
		var existing int64
		if err := tx.Model(&dbr.User{}).Where(mode+" = ? AND id <> ? AND is_del = 0", address, userID).Count(&existing).Error; err != nil {
			return err
		}
		if existing > 0 {
			return core.ErrContactInUse
		}
		var count int64
		if err := tx.Model(&dbr.ContactVerification{}).Where("created_on > ? AND (user_id = ? OR (mode = ? AND address = ?))", now-int64(cfg.CooldownSeconds), userID, mode, address).Count(&count).Error; err != nil {
			return err
		}
		if count > 0 {
			return core.ErrContactRateLimited
		}
		for _, check := range []struct {
			predicate string
			value     any
			limit     int64
		}{
			{"user_id = ?", userID, int64(cfg.MaxDailySends)}, {"address = ?", address, int64(cfg.MaxDailySends)}, {"ip_hash = ?", record.IPHash, int64(cfg.MaxDailySends * 10)},
		} {
			if err := tx.Model(&dbr.ContactVerification{}).Where("created_on > ?", now-86400).Where(check.predicate, check.value).Count(&count).Error; err != nil {
				return err
			}
			if count >= check.limit {
				return core.ErrContactRateLimited
			}
		}
		// Keep bounded per-account verification history without retaining old codes.
		if err := tx.Where("user_id = ? AND created_on < ?", userID, now-7*86400).Delete(&dbr.ContactVerification{}).Error; err != nil {
			return err
		}
		return tx.Create(record).Error
	})
	if err != nil {
		return err
	}
	if conf.ContactVerificationDevBypass() {
		// Development only: never call the mail/SMS provider, but keep the
		// record valid so any 6-digit code can complete verification.
		return db.Model(record).Update("delivered", true).Error
	}
	ttl := time.Duration(cfg.CodeTTLSeconds) * time.Second
	if mode == "email" {
		err = s.sendEmail(ctx, address, code, ttl)
	} else {
		err = s.phoneVerify.SendPhoneCaptcha(address, code, ttl)
	}
	if err != nil {
		// Preserve throttling after ambiguous provider failures; never leave their code usable.
		if updateErr := db.Model(record).Update("used", true).Error; updateErr != nil {
			return fmt.Errorf("verification delivery and invalidation failed")
		}
		return fmt.Errorf("verification delivery failed")
	}
	return db.Model(record).Update("delivered", true).Error
}

func (s *securitySrv) VerifyContactCode(ctx context.Context, userID int64, mode, address, code string) error {
	address, err := normalizeContact(mode, address)
	if err != nil || !contactCode.MatchString(code) || userID <= 0 {
		return core.ErrContactInvalid
	}
	return s.verifyContactCode(ctx, userID, contactChallenge{mode: mode, address: address, purpose: contactBindingPurpose}, code, nil, nil)
}

func (s *securitySrv) VerifyPhoneWithCredentials(ctx context.Context, userID int64, address, code string, confirmation core.PhoneEnrollmentConfirmation) error {
	address, err := normalizeContact("phone", address)
	if err != nil || !contactCode.MatchString(code) || userID <= 0 {
		return core.ErrContactInvalid
	}
	return s.verifyContactCode(ctx, userID, contactChallenge{mode: "phone", address: address, purpose: contactBindingPurpose}, code, nil, &confirmation)
}

func (s *securitySrv) SetInitialPassword(ctx context.Context, userID int64, proof core.InitialPasswordProof) error {
	if userID <= 0 || !contactCode.MatchString(proof.Code) || proof.PasswordHash == "" || proof.NewSalt == "" || proof.NewSalt == proof.SessionSalt {
		return core.ErrContactInvalid
	}
	return s.verifyContactCode(ctx, userID, contactChallenge{
		mode: "phone", purpose: initialPasswordPurpose, sessionSalt: proof.SessionSalt,
	}, proof.Code, &proof, nil)
}

func (s *securitySrv) verifyContactCode(ctx context.Context, userID int64, ch contactChallenge, code string, password *core.InitialPasswordProof, confirmation *core.PhoneEnrollmentConfirmation) error {
	db := s.db.WithContext(ctx)
	if password != nil {
		db = db.Session(&gorm.Session{Logger: logger.Default.LogMode(logger.Silent)})
	}
	var result error
	err := db.Transaction(func(tx *gorm.DB) error {
		var user dbr.User
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("id = ? AND status = ? AND is_del = 0", userID, dbr.UserStatusNormal).First(&user).Error; err != nil {
			return core.ErrContactInvalid
		}
		mode := ch.mode
		if err := activeContactChannel(mode, user.OAuthSignup); err != nil {
			return err
		}
		if password != nil {
			phone, err := firstPasswordPhone(user, password.SessionSalt)
			if err != nil {
				return err
			}
			ch.address = phone
		} else if err := ch.checkPhoneBinding(user); err != nil {
			return err
		}
		if password == nil && mode == "phone" && strings.TrimPrefix(user.Phone, "+86") != ch.address && (user.Phone != "" || user.Password != "") {
			if confirmation == nil || confirmation.PreviousPhone != user.Phone || confirmation.SessionSalt == "" || confirmation.SessionSalt != user.Salt {
				return core.ErrContactChangeProof
			}
		}
		address := ch.address
		record, matched, err := s.contactVerificationForCode(tx, userID, ch, code)
		if err != nil {
			return err
		}
		if !matched {
			result = core.ErrContactCode
			return nil
		}
		if err := tx.Model(&record).Updates(map[string]any{"used": true, "attempts": record.Attempts}).Error; err != nil {
			return err
		}
		if password != nil {
			if err := tx.Model(&user).Updates(map[string]any{"password": password.PasswordHash, "salt": password.NewSalt}).Error; err != nil {
				return err
			}
			return dbr.AppendOperationLog(tx, userID, "password.set_initial", "user", userID, nil, nil)
		}
		var count int64
		if err := tx.Model(&dbr.User{}).Where(mode+" = ? AND id <> ? AND is_del = 0", address, userID).Count(&count).Error; err != nil {
			return err
		}
		if count > 0 {
			return core.ErrContactInUse
		}
		if err := tx.Model(&user).Update(mode, address).Error; err != nil {
			return err
		}
		return dbr.AppendOperationLog(tx, userID, "contact.verify", "user", userID, nil, map[string]any{"mode": mode})
	})
	if err != nil {
		var sqlErr interface{ SQLState() string }
		if errors.As(err, &sqlErr) && sqlErr.SQLState() == "23505" {
			return core.ErrContactInUse
		}
		return err
	}
	return result
}

// The caller holds the account row lock. Returning an invalid match without a
// transaction error lets the caller commit the failed-attempt increment.
func (s *securitySrv) contactVerificationForCode(tx *gorm.DB, userID int64, ch contactChallenge, code string) (dbr.ContactVerification, bool, error) {
	var record dbr.ContactVerification
	err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("user_id = ? AND purpose = ?", userID, ch.purpose).Order("id DESC").First(&record).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return record, false, core.ErrContactCode
	}
	if err != nil {
		return record, false, err
	}
	if !record.Delivered || record.Used || record.ExpiresOn <= time.Now().Unix() || record.Attempts >= conf.AccountVerifySetting.MaxAttempts {
		return record, false, core.ErrContactCode
	}
	record.Attempts++
	matched := record.Mode == ch.mode && record.Address == ch.address &&
		(conf.ContactVerificationDevBypass() || hmac.Equal([]byte(record.CodeHash), []byte(s.challengeDigest(userID, ch, code))))
	if !matched {
		err = tx.Model(&record).Update("attempts", record.Attempts).Error
	}
	return record, matched, err
}
