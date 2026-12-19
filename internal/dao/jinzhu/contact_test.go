package jinzhu

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/BZYA-Community/WebsiteCore/internal/conf"
	"github.com/BZYA-Community/WebsiteCore/internal/core"
	"github.com/BZYA-Community/WebsiteCore/internal/dao/jinzhu/dbr"
	"github.com/BZYA-Community/WebsiteCore/pkg/utils"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/schema"
)

type contactPhoneSender struct {
	code    string
	address string
	ttl     time.Duration
	calls   int
}

func (s *contactPhoneSender) SendPhoneCaptcha(address string, code string, ttl time.Duration) error {
	s.code, s.address, s.ttl = code, address, ttl
	s.calls++
	return nil
}

func TestContactNormalization(t *testing.T) {
	for _, address := range []string{"name <user@example.test>", "user@example.test\r\nBcc: x@example.test", "not an address"} {
		if _, err := normalizeContact("email", address); err == nil {
			t.Fatalf("accepted %q", address)
		}
	}
	if got, err := normalizeContact("email", "User@Example.TEST"); err != nil || got != "user@example.test" {
		t.Fatal(got, err)
	}
	if got, err := normalizeContact("phone", "+8613800000000"); err != nil || got != "13800000000" {
		t.Fatal(got, err)
	}
	if _, err := normalizeContact("phone", "123456"); err == nil {
		t.Fatal("accepted invalid phone")
	}
}

func TestContactVerificationTransactions(t *testing.T) {
	dsn := os.Getenv("TEST_POSTGRES_DSN")
	if dsn == "" {
		t.Skip("TEST_POSTGRES_DSN not set")
	}
	var random [6]byte
	if _, err := rand.Read(random[:]); err != nil {
		t.Fatal(err)
	}
	prefix := "ut_contact_" + hex.EncodeToString(random[:]) + "_"
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{NamingStrategy: schema.NamingStrategy{TablePrefix: prefix, SingularTable: true}})
	if err != nil {
		t.Fatal(err)
	}
	sqlDB, err := db.DB()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = sqlDB.Close() })
	models := []any{&dbr.User{}, &dbr.ContactVerification{}, &dbr.OperationLog{}, &dbr.AccountTOTP{}}
	if err := db.AutoMigrate(models...); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		for i := len(models) - 1; i >= 0; i-- {
			if err := db.Migrator().DropTable(models[i]); err != nil {
				t.Log(err)
			}
		}
	})
	if err := db.Exec("CREATE UNIQUE INDEX " + prefix + "email ON " + prefix + "user(lower(email)) WHERE email <> '' AND is_del=0").Error; err != nil {
		t.Fatal(err)
	}
	old := conf.AccountVerifySetting
	conf.AccountVerifySetting = &conf.AccountVerifyConf{Mode: "email", CodeTTLSeconds: 300, CooldownSeconds: 60, MaxAttempts: 5, MaxDailySends: 10, Aliyun: conf.AliyunMailConf{ClientID: "test", ClientSecret: "test", Sender: "test@example.test"}}
	t.Cleanup(func() { conf.AccountVerifySetting = old })
	codes := map[string]string{}
	s := &securitySrv{db: db, codeSecret: "test-only-hmac-secret", sendEmail: func(_ context.Context, address, code string, _ time.Duration) error {
		codes[address] = code
		return nil
	}}
	ctx := context.Background()
	next := 0
	newUser := func() *dbr.User {
		next++
		u := &dbr.User{Model: &dbr.Model{}, Username: fmt.Sprintf("user%d", next), Status: dbr.UserStatusNormal}
		if err := db.Create(u).Error; err != nil {
			t.Fatal(err)
		}
		return u
	}
	send := func(u *dbr.User, address string) {
		t.Helper()
		if err := s.SendContactCode(ctx, u.ID, "email", address, "127.0.0.1"); err != nil {
			t.Fatal(err)
		}
	}
	u := newUser()
	send(u, "member@example.test")
	if err := s.SendContactCode(ctx, u.ID, "email", "different@example.test", "127.0.0.1"); !errors.Is(err, core.ErrContactRateLimited) {
		t.Fatalf("cooldown bypass: %v", err)
	}
	if err := s.SendContactCode(ctx, newUser().ID, "email", "member@example.test", "127.0.0.1"); !errors.Is(err, core.ErrContactRateLimited) {
		t.Fatalf("address cooldown bypass: %v", err)
	}
	var successes atomic.Int32
	var wg sync.WaitGroup
	for range 8 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			err := s.VerifyContactCode(ctx, u.ID, "email", "member@example.test", codes["member@example.test"])
			if err == nil {
				successes.Add(1)
			} else if !errors.Is(err, core.ErrContactCode) {
				t.Error(err)
			}
		}()
	}
	wg.Wait()
	if successes.Load() != 1 {
		t.Fatalf("code consumed %d times", successes.Load())
	}
	var bound dbr.User
	if err := db.First(&bound, u.ID).Error; err != nil || !bound.ContactVerified() {
		t.Fatalf("verification not applied: %v", err)
	}
	if err := s.SendContactCode(ctx, newUser().ID, "email", "member@example.test", "127.0.0.1"); !errors.Is(err, core.ErrContactInUse) {
		t.Fatalf("duplicate address accepted: %v", err)
	}
	if err := s.VerifyContactCode(ctx, u.ID, "phone", "13800000000", "123456"); !errors.Is(err, core.ErrContactDisabled) {
		t.Fatalf("inactive channel accepted: %v", err)
	}
	w := newUser()
	send(w, "wrong@example.test")
	wrong := "000000"
	if codes["wrong@example.test"] == wrong {
		wrong = "111111"
	}
	for range 5 {
		if err := s.VerifyContactCode(ctx, w.ID, "email", "wrong@example.test", wrong); !errors.Is(err, core.ErrContactCode) {
			t.Fatal(err)
		}
	}
	if err := s.VerifyContactCode(ctx, w.ID, "email", "wrong@example.test", codes["wrong@example.test"]); !errors.Is(err, core.ErrContactCode) {
		t.Fatalf("exhausted code accepted: %v", err)
	}
	expired := newUser()
	send(expired, "expired@example.test")
	if err := db.Model(&dbr.ContactVerification{}).Where("user_id = ?", expired.ID).Update("expires_on", time.Now().Unix()-1).Error; err != nil {
		t.Fatal(err)
	}
	if err := s.VerifyContactCode(ctx, expired.ID, "email", "expired@example.test", codes["expired@example.test"]); !errors.Is(err, core.ErrContactCode) {
		t.Fatalf("expired code accepted: %v", err)
	}
	failed := newUser()
	s.sendEmail = func(_ context.Context, address, code string, _ time.Duration) error {
		codes[address] = code
		return errors.New("test delivery failure")
	}
	if err := s.SendContactCode(ctx, failed.ID, "email", "failed@example.test", "127.0.0.1"); err == nil {
		t.Fatal("ignored delivery failure")
	}
	if err := s.VerifyContactCode(ctx, failed.ID, "email", "failed@example.test", codes["failed@example.test"]); !errors.Is(err, core.ErrContactCode) {
		t.Fatalf("failed delivery code accepted: %v", err)
	}
	if err := s.SendContactCode(ctx, failed.ID, "email", "failed@example.test", "127.0.0.1"); !errors.Is(err, core.ErrContactRateLimited) {
		t.Fatalf("failure reset cooldown: %v", err)
	}
	s.sendEmail = func(_ context.Context, address, code string, _ time.Duration) error {
		codes[address] = code
		return nil
	}
	rollback := newUser()
	send(rollback, "rollback@example.test")
	const callback = "test:contact_log_failure"
	if err := db.Callback().Create().Before("gorm:create").Register(callback, func(tx *gorm.DB) {
		if _, ok := tx.Statement.Dest.(*dbr.OperationLog); ok {
			tx.AddError(errors.New("injected log failure"))
		}
	}); err != nil {
		t.Fatal(err)
	}
	if err := s.VerifyContactCode(ctx, rollback.ID, "email", "rollback@example.test", codes["rollback@example.test"]); err == nil {
		t.Fatal("ignored operation log failure")
	}
	if err := db.Callback().Create().Remove(callback); err != nil {
		t.Fatal(err)
	}
	var unchanged dbr.User
	if err := db.First(&unchanged, rollback.ID).Error; err != nil || unchanged.ContactVerified() {
		t.Fatalf("failed transaction bound contact: %v", err)
	}
	if err := s.VerifyContactCode(ctx, rollback.ID, "email", "rollback@example.test", codes["rollback@example.test"]); err != nil {
		t.Fatalf("rollback consumed code: %v", err)
	}
	previousApp, previousSkip := conf.AppSetting, conf.AccountVerifySetting.DevSkipCode
	t.Cleanup(func() { conf.AppSetting, conf.AccountVerifySetting.DevSkipCode = previousApp, previousSkip })
	conf.AppSetting = nil
	if err := json.Unmarshal([]byte(`{"RunMode":"debug"}`), &conf.AppSetting); err != nil {
		t.Fatal(err)
	}
	conf.AccountVerifySetting.DevSkipCode = true
	dev := newUser()
	if err := s.SendContactCode(ctx, dev.ID, "email", "dev@example.test", "127.0.0.1"); err != nil {
		t.Fatal(err)
	}
	if _, delivered := codes["dev@example.test"]; delivered {
		t.Fatal("dev_skip_code still handed the code to the mail provider")
	}
	if err := s.VerifyContactCode(ctx, dev.ID, "email", "dev@example.test", "000000"); err != nil {
		t.Fatal(err)
	}
	var devBound dbr.User
	if err := db.First(&devBound, dev.ID).Error; err != nil || !devBound.ContactVerified() {
		t.Fatalf("dev_skip_code did not bind the contact: %v", err)
	}
	conf.AppSetting, conf.AccountVerifySetting.DevSkipCode = previousApp, previousSkip
	oldSMS := conf.SmsAliyunSetting
	t.Cleanup(func() { conf.SmsAliyunSetting = oldSMS })
	conf.SmsAliyunSetting = nil
	if err := json.Unmarshal([]byte(`{"AccessKeyID":"synthetic","AccessKeySecret":"synthetic","SignName":"测试签名","TemplateCode":"SMS_synthetic"}`), &conf.SmsAliyunSetting); err != nil {
		t.Fatal(err)
	}
	conf.AccountVerifySetting.Mode = "phone"
	phone := &contactPhoneSender{}
	s.phoneVerify = phone
	phoneUser := newUser()
	if err := s.SendContactCode(ctx, phoneUser.ID, "phone", "+8613800000000", "127.0.0.1"); err != nil {
		t.Fatal(err)
	}
	if phone.ttl != 5*time.Minute || len(phone.code) != 6 {
		t.Fatal("phone provider did not receive the verification code and TTL")
	}
	if err := s.VerifyContactCode(ctx, phoneUser.ID, "phone", "13800000000", phone.code); err != nil {
		t.Fatal(err)
	}
	var verifiedPhone dbr.User
	if err := db.First(&verifiedPhone, phoneUser.ID).Error; err != nil || !verifiedPhone.ContactVerified() {
		t.Fatalf("phone mode did not verify account: %v", err)
	}
	if bound.ContactVerified() {
		t.Fatal("email-only account treated as verified in phone mode")
	}
	if err := s.SendContactCode(ctx, phoneUser.ID, "email", "disabled@example.test", "127.0.0.1"); !errors.Is(err, core.ErrContactDisabled) {
		t.Fatalf("email channel enabled in phone mode: %v", err)
	}

	t.Run("phone login consumes its own one-time proof", func(t *testing.T) {
		const address = "13900000125"
		const ip = "127.0.0.5"
		const salt = "test-login"
		account := newUser()
		if err := db.Model(account).Updates(map[string]any{"phone": "+86" + address, "salt": salt}).Error; err != nil {
			t.Fatal(err)
		}
		if err := s.SendPhoneLoginCode(ctx, address, ip); err != nil {
			t.Fatal(err)
		}
		code := phone.code
		if phone.address != address || len(code) != 6 || conf.ContactVerificationDevBypass() {
			t.Fatal("expected an actual provider challenge with development mode off")
		}
		if err := s.SendPasswordRecoveryCode(ctx, account.Username, address, ip); !errors.Is(err, core.ErrContactRateLimited) {
			t.Fatalf("account cooldown not shared: %v", err)
		}
		if _, err := s.VerifyPasswordRecoveryCode(ctx, account.Username, address, code); !errors.Is(err, core.ErrContactCode) {
			t.Fatalf("login code used as a reset code: %v", err)
		}
		wrong := "000000"
		if code == wrong {
			wrong = "000001"
		}
		if _, err := s.VerifyPhoneLoginCode(ctx, address, wrong); !errors.Is(err, core.ErrContactCode) {
			t.Fatalf("incorrect code: %v", err)
		}
		var record dbr.ContactVerification
		if err := db.Where("user_id = ? AND purpose = ?", account.ID, phoneLoginPurpose).Take(&record).Error; err != nil || record.Attempts != 1 || record.Used || record.CodeHash == code {
			t.Fatal("failed attempt or login challenge was not stored correctly")
		}
		var won atomic.Int32
		var requests sync.WaitGroup
		for range 8 {
			requests.Go(func() {
				result, err := s.VerifyPhoneLoginCode(ctx, "+86"+address, code)
				if err == nil {
					if result.UserID != account.ID || result.SessionSalt != salt || result.Username != account.Username {
						t.Error("mismatched login owner")
					}
					won.Add(1)
				} else if !errors.Is(err, core.ErrContactCode) {
					t.Error(err)
				}
			})
		}
		requests.Wait()
		if won.Load() != 1 {
			t.Fatalf("issued %d first factors for one code", won.Load())
		}
		if err := db.First(&record, record.ID).Error; err != nil || !record.Used || record.CodeHash != "" || record.Attempts != 2 {
			t.Fatal("consumed challenge not retired")
		}
	})

	t.Run("phone login rejects expired, revoked and ambiguous bindings", func(t *testing.T) {
		const ip = "127.0.0.6"
		for i, kind := range []string{"expired", "disabled", "rotated", "rebound", "ambiguous", "exhausted"} {
			address := fmt.Sprintf("139000002%02d", i)
			account := newUser()
			if err := db.Model(account).Updates(map[string]any{"phone": address, "salt": "before-login"}).Error; err != nil {
				t.Fatal(err)
			}
			if err := s.SendPhoneLoginCode(ctx, address, ip); err != nil {
				t.Fatal(err)
			}
			code := phone.code
			var err error
			switch kind {
			case "expired":
				err = db.Model(&dbr.ContactVerification{}).Where("user_id = ?", account.ID).Update("expires_on", time.Now().Unix()-1).Error
			case "disabled":
				err = db.Model(account).Update("status", dbr.UserStatusClosed).Error
			case "rotated":
				err = db.Model(account).Update("salt", "after-login").Error
			case "rebound":
				err = db.Model(account).Update("phone", "13900000960").Error
			case "ambiguous":
				err = db.Model(newUser()).Update("phone", "+86"+address).Error
			case "exhausted":
				wrong := "999999"
				if code == wrong {
					wrong = "999998"
				}
				for range conf.AccountVerifySetting.MaxAttempts {
					if _, err := s.VerifyPhoneLoginCode(ctx, address, wrong); !errors.Is(err, core.ErrContactCode) {
						t.Fatal("incorrect proof accepted")
					}
				}
			}
			if err != nil {
				t.Fatal(err)
			}
			if _, err = s.VerifyPhoneLoginCode(ctx, address, code); !errors.Is(err, core.ErrContactCode) {
				t.Fatalf("%s: %v", kind, err)
			}
			if kind == "disabled" || kind == "ambiguous" || kind == "rebound" {
				before := phone.calls
				if err = s.SendPhoneLoginCode(ctx, address, ip); !errors.Is(err, core.ErrContactCode) || phone.calls != before {
					t.Fatalf("%s should not send", kind)
				}
			}
		}
	})

	t.Run("reset and factor consumption commit together", func(t *testing.T) {
		const address = "13900000126"
		account := newUser()
		if err := db.Model(account).Updates(map[string]any{"phone": address, "salt": "before-2fa"}).Error; err != nil {
			t.Fatal(err)
		}
		factor := dbr.AccountTOTP{UserID: account.ID, EncryptedSeed: []byte("fixture"), LastStep: 9, RecoveryHashes: []byte("[]")}
		if err := db.Create(&factor).Error; err != nil {
			t.Fatal(err)
		}
		if err := s.SendPasswordRecoveryCode(ctx, account.Username, address, "127.0.0.7"); err != nil {
			t.Fatal(err)
		}
		grant, err := s.VerifyPasswordRecoveryCode(ctx, account.Username, address, phone.code)
		if err != nil || !grant.TOTPRequired {
			t.Fatal("missing second factor requirement")
		}
		hash := utils.HashPassword("newPassword42")
		if _, err := s.ResetRecoveredPassword(ctx, grant.Ticket, hash, "reset-salt", nil); !errors.Is(err, core.ErrContactCode) {
			t.Fatal("missing verifier accepted")
		}
		check := func(row *dbr.AccountTOTP) error {
			if row.UserID != account.ID || row.LastStep != 9 {
				t.Fatal("unexpected factor before reset")
			}
			row.LastStep++
			return nil
		}
		// Fail the password write after the factor update, then reuse the same proof.
		if err := db.Exec("ALTER TABLE " + prefix + "user ADD CONSTRAINT " + prefix + "rollback CHECK (salt <> 'rollback-salt')").Error; err != nil {
			t.Fatal(err)
		}
		if _, err := s.ResetRecoveredPassword(ctx, grant.Ticket, hash, "rollback-salt", check); err == nil {
			t.Fatal("expected failed password write")
		}
		if uid, err := s.ResetRecoveredPassword(ctx, grant.Ticket, hash, "reset-salt", check); err != nil || uid != account.ID {
			t.Fatalf("proof lost after rollback: %v", err)
		}
		got, err := dbr.FindTOTP(db, account.ID)
		if err != nil || got == nil || got.LastStep != 10 {
			t.Fatal("successful reset did not consume the proof")
		}
	})

	t.Run("initial password requires current phone proof", func(t *testing.T) {
		conf.AccountVerifySetting.Mode = "email"
		account := newUser()
		const originalSalt = "initial-oauth-salt"
		if err := db.Model(account).Updates(map[string]any{"oauth_signup": true, "salt": originalSalt}).Error; err != nil {
			t.Fatal(err)
		}
		if err := s.SendInitialPasswordCode(ctx, account.ID, originalSalt, "127.0.0.1"); !errors.Is(err, core.ErrInitialPasswordUnavailable) {
			t.Fatalf("sent password code before verifying phone: %v", err)
		}
		const address = "13900000000"
		if err := s.SendContactCode(ctx, account.ID, "phone", address, "127.0.0.1"); err != nil {
			t.Fatal(err)
		}
		const initialPassword = "localPass8"
		proof := core.InitialPasswordProof{
			SessionSalt: originalSalt, Code: phone.code, PasswordHash: utils.HashPassword(initialPassword), NewSalt: "rotated-salt",
		}
		if err := s.SetInitialPassword(ctx, account.ID, proof); !errors.Is(err, core.ErrInitialPasswordUnavailable) {
			t.Fatalf("set password before verifying phone: %v", err)
		}
		if err := s.VerifyContactCode(ctx, account.ID, "phone", address, phone.code); err != nil {
			t.Fatal(err)
		}
		if err := s.SetInitialPassword(ctx, account.ID, proof); !errors.Is(err, core.ErrContactCode) {
			t.Fatalf("accepted a contact-binding code for password setup: %v", err)
		}
		if err := s.SendContactCode(ctx, account.ID, "phone", "13900000001", "127.0.0.1"); !errors.Is(err, core.ErrContactChangeProof) {
			t.Fatalf("allowed passwordless account to request phone replacement: %v", err)
		}
		if err := s.VerifyContactCode(ctx, account.ID, "phone", "13900000001", phone.code); !errors.Is(err, core.ErrContactChangeProof) {
			t.Fatalf("allowed passwordless account to verify phone replacement: %v", err)
		}
		ageCodes := func(values map[string]any) {
			t.Helper()
			if err := db.Model(&dbr.ContactVerification{}).Where("user_id = ?", account.ID).Updates(values).Error; err != nil {
				t.Fatal(err)
			}
		}
		ageCodes(map[string]any{"created_on": time.Now().Unix() - 120})
		if err := s.SendInitialPasswordCode(ctx, account.ID, originalSalt, "127.0.0.1"); err != nil {
			t.Fatal(err)
		}
		proof.Code = phone.code
		if err := s.VerifyContactCode(ctx, account.ID, "phone", address, proof.Code); !errors.Is(err, core.ErrContactCode) {
			t.Fatalf("accepted password setup code for phone binding: %v", err)
		}
		ageCodes(map[string]any{"created_on": time.Now().Unix() - 120, "expires_on": time.Now().Unix() - 1})
		if err := s.SetInitialPassword(ctx, account.ID, proof); !errors.Is(err, core.ErrContactCode) {
			t.Fatalf("accepted expired password setup code: %v", err)
		}
		if err := s.SendInitialPasswordCode(ctx, account.ID, originalSalt, "127.0.0.1"); err != nil {
			t.Fatal(err)
		}
		proof.Code = phone.code
		staleSession := proof
		staleSession.SessionSalt = "stale-oauth-salt"
		if err := s.SetInitialPassword(ctx, account.ID, staleSession); !errors.Is(err, core.ErrInitialPasswordUnavailable) {
			t.Fatalf("accepted password setup from an outdated session: %v", err)
		}
		var setupSuccesses atomic.Int32
		var attempts sync.WaitGroup
		for range 8 {
			attempts.Go(func() {
				err := s.SetInitialPassword(ctx, account.ID, proof)
				if err == nil {
					setupSuccesses.Add(1)
				} else if !errors.Is(err, core.ErrInitialPasswordUnavailable) {
					t.Error(err)
				}
			})
		}
		attempts.Wait()
		if setupSuccesses.Load() != 1 {
			t.Fatalf("password setup OTP succeeded %d times", setupSuccesses.Load())
		}
		var saved dbr.User
		if err := db.First(&saved, account.ID).Error; err != nil {
			t.Fatal(err)
		}
		if saved.Phone != address || saved.Salt != proof.NewSalt || !utils.ComparePassword(saved.Password, initialPassword) {
			t.Fatal("password setup did not preserve the phone, rotate sessions, and store a usable password")
		}
		if err := s.SendInitialPasswordCode(ctx, account.ID, saved.Salt, "127.0.0.1"); !errors.Is(err, core.ErrInitialPasswordUnavailable) {
			t.Fatalf("sent first-password code to account with a password: %v", err)
		}
	})

	t.Run("public recovery requires matching verified phone and a one-use ticket", func(t *testing.T) {
		conf.AccountVerifySetting.Mode = "email"
		const address = "13900000002"
		const originalPassword = "originalPass1"
		const updatedPassword = "recoveredPass8"
		account := newUser()
		if err := db.Model(account).Updates(map[string]any{
			"phone": address, "password": utils.HashPassword(originalPassword), "salt": "before-recovery",
		}).Error; err != nil {
			t.Fatal(err)
		}
		deliveries := phone.calls
		if err := s.SendPasswordRecoveryCode(ctx, "missingUser", address, "127.0.0.2"); err != nil {
			t.Fatalf("unknown user did not receive generic acceptance: %v", err)
		}
		if err := s.SendPasswordRecoveryCode(ctx, account.Username, "13900000003", "127.0.0.2"); err != nil {
			t.Fatalf("mismatched phone did not receive generic acceptance: %v", err)
		}
		if phone.calls != deliveries {
			t.Fatal("delivery attempted to an unverified phone")
		}
		if err := s.SendPasswordRecoveryCode(ctx, account.Username, "+86"+address, "127.0.0.2"); err != nil {
			t.Fatal(err)
		}
		if phone.calls != deliveries+1 || phone.address != address {
			t.Fatal("recovery did not target the verified phone")
		}
		code := phone.code
		if _, err := s.ResetRecoveredPassword(ctx, "AAAAAAAAAAAAAAAAAAAAAAAAAA", utils.HashPassword(updatedPassword), "new-salt", nil); !errors.Is(err, core.ErrContactCode) {
			t.Fatalf("password changed without a verified ticket: %v", err)
		}
		if _, err := s.VerifyPasswordRecoveryCode(ctx, account.Username, "13900000003", code); !errors.Is(err, core.ErrContactCode) {
			t.Fatalf("SMS accepted for a different phone: %v", err)
		}
		wrong := "000000"
		if code == wrong {
			wrong = "111111"
		}
		if _, err := s.VerifyPasswordRecoveryCode(ctx, account.Username, address, wrong); !errors.Is(err, core.ErrContactCode) {
			t.Fatalf("invalid SMS code accepted: %v", err)
		}
		verifiedTickets := make(chan string, 8)
		startVerify := make(chan struct{})
		var verificationAttempts sync.WaitGroup
		for range 8 {
			verificationAttempts.Go(func() {
				<-startVerify
				ticket, err := s.VerifyPasswordRecoveryCode(ctx, account.Username, address, code)
				switch {
				case err == nil && len(ticket.Ticket) == 26 && !ticket.TOTPRequired:
					verifiedTickets <- ticket.Ticket
				case !errors.Is(err, core.ErrContactCode):
					t.Errorf("unexpected recovery verification result: %v", err)
				}
			})
		}
		close(startVerify)
		verificationAttempts.Wait()
		if len(verifiedTickets) != 1 {
			t.Fatalf("parallel SMS verification issued %d reset tickets, want 1", len(verifiedTickets))
		}
		ticket := <-verifiedTickets
		if _, err := s.VerifyPasswordRecoveryCode(ctx, account.Username, address, code); !errors.Is(err, core.ErrContactCode) {
			t.Fatalf("SMS code issued second ticket: %v", err)
		}
		var saved dbr.User
		if err := db.First(&saved, account.ID).Error; err != nil || !utils.ComparePassword(saved.Password, originalPassword) {
			t.Fatal("phone verification changed the password before explicit reset")
		}
		var record dbr.ContactVerification
		if err := db.Where("user_id = ? AND purpose = ?", account.ID, passwordRecoveryPurpose).Take(&record).Error; err != nil {
			t.Fatal(err)
		}
		if record.ResetTicketHash == nil || *record.ResetTicketHash == ticket || record.CodeHash == ticket || !record.Used {
			t.Fatal("SMS code was not consumed or ticket was stored without keyed hashing")
		}
		if err := db.Model(&record).Update("created_on", time.Now().Unix()-120).Error; err != nil {
			t.Fatal(err)
		}
		if err := s.SendPasswordRecoveryCode(ctx, account.Username, address, "127.0.0.2"); err != nil {
			t.Fatal(err)
		}
		laterCode := phone.code
		updatedHash := utils.HashPassword(updatedPassword)
		var successes atomic.Int32
		var attempts sync.WaitGroup
		startReset := make(chan struct{})
		var concurrentTicket string
		attempts.Go(func() {
			<-startReset
			issued, err := s.VerifyPasswordRecoveryCode(ctx, account.Username, address, laterCode)
			if err == nil {
				concurrentTicket = issued.Ticket
			} else if !errors.Is(err, core.ErrContactCode) {
				t.Errorf("unexpected simultaneous verification result: %v", err)
			}
		})
		for range 8 {
			attempts.Go(func() {
				<-startReset
				uid, err := s.ResetRecoveredPassword(ctx, ticket, updatedHash, "after-recovery", nil)
				if err == nil && uid == account.ID {
					successes.Add(1)
				} else if !errors.Is(err, core.ErrContactCode) {
					t.Errorf("unexpected reset completion: %v", err)
				}
			})
		}
		close(startReset)
		attempts.Wait()
		if successes.Load() != 1 {
			t.Fatalf("reset ticket allowed %d changes", successes.Load())
		}
		if concurrentTicket != "" {
			if _, err := s.ResetRecoveredPassword(ctx, concurrentTicket, updatedHash, "another-salt", nil); !errors.Is(err, core.ErrContactCode) {
				t.Fatalf("a simultaneously issued prior-session ticket remained valid after reset: %v", err)
			}
		}
		if err := db.First(&saved, account.ID).Error; err != nil || saved.Salt != "after-recovery" || saved.Phone != address || !utils.ComparePassword(saved.Password, updatedPassword) {
			t.Fatal("recovery failed to update the usable password and rotate sessions")
		}
	})

	t.Run("recovery and confirmed phone change cannot both succeed", func(t *testing.T) {
		conf.AccountVerifySetting.Mode = "phone"
		previousSecurity := conf.AccountSecuritySetting
		conf.AccountSecuritySetting = nil
		t.Cleanup(func() { conf.AccountSecuritySetting = previousSecurity })
		account := newUser()
		const oldPhone, newPhone = "13900000004", "13900000005"
		const oldSalt, newSalt = "phone-race-old", "phone-race-recovered"
		const oldPassword, newPassword = "beforeRace7", "afterRace7"
		if err := db.Model(account).Updates(map[string]any{
			"phone": oldPhone, "password": utils.HashPassword(oldPassword), "salt": oldSalt,
		}).Error; err != nil {
			t.Fatal(err)
		}
		factors := prefix + "account_totp"
		seed := []byte{12, 40, 88, 39}
		if err := db.Exec("INSERT INTO "+factors+" VALUES (?, ?, ?, ?::jsonb)", account.ID, seed, 1234, `["fixture"]`).Error; err != nil {
			t.Fatal(err)
		}
		if err := s.SendPasswordRecoveryCode(ctx, account.Username, oldPhone, "127.0.0.3"); err != nil {
			t.Fatal(err)
		}
		ticket, err := s.VerifyPasswordRecoveryCode(ctx, account.Username, oldPhone, phone.code)
		if err != nil {
			t.Fatal(err)
		}
		if err := db.Model(&dbr.ContactVerification{}).Where("user_id = ?", account.ID).Update("created_on", time.Now().Unix()-120).Error; err != nil {
			t.Fatal(err)
		}
		if err := s.SendContactCode(ctx, account.ID, "phone", newPhone, "127.0.0.3"); err != nil {
			t.Fatal(err)
		}
		bindCode, hash := phone.code, utils.HashPassword(newPassword)
		if err := s.VerifyContactCode(ctx, account.ID, "phone", newPhone, bindCode); !errors.Is(err, core.ErrContactChangeProof) {
			t.Fatalf("phone change without independent credential proof returned %v", err)
		}
		if !ticket.TOTPRequired {
			t.Fatal("the stored second factor was ignored")
		}
		if _, err := s.ResetRecoveredPassword(ctx, ticket.Ticket, hash, newSalt, nil); !errors.Is(err, core.ErrContactCode) {
			t.Fatal("TOTP service unavailable must not allow SMS-only recovery")
		}
		// Restore factor verification for the race. The losing operation must
		// leave the winning operation's credentials and factor state intact.
		verify := func(row *dbr.AccountTOTP) error {
			if row.UserID != account.ID || row.LastStep != 1234 || !bytes.Equal(row.EncryptedSeed, seed) {
				return core.ErrContactCode
			}
			row.LastStep++
			return nil
		}
		start := make(chan struct{})
		var resetErr, rebindErr error
		var wg sync.WaitGroup
		wg.Go(func() {
			<-start
			_, resetErr = s.ResetRecoveredPassword(ctx, ticket.Ticket, hash, newSalt, verify)
		})
		wg.Go(func() {
			<-start
			rebindErr = s.VerifyPhoneWithCredentials(ctx, account.ID, newPhone, bindCode,
				core.PhoneEnrollmentConfirmation{PreviousPhone: oldPhone, SessionSalt: oldSalt})
		})
		close(start)
		wg.Wait()
		var saved dbr.User
		if err := db.First(&saved, account.ID).Error; err != nil {
			t.Fatal(err)
		}
		switch {
		case resetErr == nil && errors.Is(rebindErr, core.ErrContactChangeProof):
			if saved.Phone != oldPhone || saved.Salt != newSalt || !utils.ComparePassword(saved.Password, newPassword) {
				t.Fatal("winning recovery left inconsistent phone or credentials")
			}
		case rebindErr == nil && errors.Is(resetErr, core.ErrContactCode):
			if saved.Phone != newPhone || saved.Salt != oldSalt || !utils.ComparePassword(saved.Password, oldPassword) {
				t.Fatal("winning phone change left inconsistent phone or credentials")
			}
			if err := db.Model(&dbr.ContactVerification{}).Where("user_id = ?", account.ID).
				Update("created_on", time.Now().Unix()-120).Error; err != nil {
				t.Fatal(err)
			}
			if err := s.SendPasswordRecoveryCode(ctx, account.Username, newPhone, "127.0.0.3"); err != nil {
				t.Fatal(err)
			}
			currentTicket, err := s.VerifyPasswordRecoveryCode(ctx, account.Username, newPhone, phone.code)
			if err != nil {
				t.Fatal(err)
			}
			if _, err := s.ResetRecoveredPassword(ctx, currentTicket.Ticket, hash, newSalt, verify); err != nil {
				t.Fatalf("recovery with newly verified phone failed: %v", err)
			}
		default:
			t.Fatalf("expected exactly one successful operation, got reset=%v rebind=%v", resetErr, rebindErr)
		}
		var factor struct {
			EncryptedSeed  []byte
			LastStep       int64
			RecoveryHashes string
		}
		if err := db.Table(factors).Where("user_id = ?", account.ID).Take(&factor).Error; err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(factor.EncryptedSeed, seed) || factor.LastStep != 1235 || factor.RecoveryHashes != `["fixture"]` {
			t.Fatal("exactly one reset should consume a step and preserve other TOTP state")
		}
	})

	t.Run("expired tickets and accounts closed after phone verification cannot reset", func(t *testing.T) {
		for index, closeAccount := range []bool{false, true} {
			account := newUser()
			address := fmt.Sprintf("1390000000%d", 6+index)
			original := utils.HashPassword("original7")
			if err := db.Model(account).Updates(map[string]any{"phone": address, "password": original, "salt": "before-proof"}).Error; err != nil {
				t.Fatal(err)
			}
			if err := s.SendPasswordRecoveryCode(ctx, account.Username, address, "127.0.0.4"); err != nil {
				t.Fatal(err)
			}
			ticket, err := s.VerifyPasswordRecoveryCode(ctx, account.Username, address, phone.code)
			if err != nil {
				t.Fatal(err)
			}
			if closeAccount {
				if err := db.Model(account).Update("status", dbr.UserStatusClosed).Error; err != nil {
					t.Fatal(err)
				}
				before := phone.calls
				if err := s.SendPasswordRecoveryCode(ctx, account.Username, address, "127.0.0.4"); err != nil || phone.calls != before {
					t.Fatalf("closed account should have a generic reply without SMS delivery: %v", err)
				}
			} else if err := db.Model(&dbr.ContactVerification{}).Where("user_id = ?", account.ID).
				Update("expires_on", time.Now().Unix()-1).Error; err != nil {
				t.Fatal(err)
			}
			if _, err := s.ResetRecoveredPassword(ctx, ticket.Ticket, utils.HashPassword("shouldFail7"), "after-proof", nil); !errors.Is(err, core.ErrContactCode) {
				t.Fatalf("invalid recovery ticket allowed a password reset, closed=%v: %v", closeAccount, err)
			}
			var saved dbr.User
			if err := db.First(&saved, account.ID).Error; err != nil || saved.Password != original || saved.Salt != "before-proof" {
				t.Fatalf("rejected reset changed account credentials: %v", err)
			}
		}
	})
}
