package web

import (
	"encoding/json"
	"errors"
	"sync"
	"testing"

	"github.com/BZYA-Community/WebsiteCore/internal/conf"
	"github.com/BZYA-Community/WebsiteCore/internal/core/ms"
	model "github.com/BZYA-Community/WebsiteCore/internal/model/web"
)

func TestPasswordRecoveryRequiresCaptchaOutsideDevBypass(t *testing.T) {
	app, sms, account := conf.AppSetting, conf.SmsAliyunSetting, conf.AccountVerifySetting
	t.Cleanup(func() { conf.AppSetting, conf.SmsAliyunSetting, conf.AccountVerifySetting = app, sms, account })
	conf.AppSetting, conf.SmsAliyunSetting = nil, nil
	if err := json.Unmarshal([]byte(`{"RunMode":"release"}`), &conf.AppSetting); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal([]byte(`{"AccessKeyID":"test-id","AccessKeySecret":"test-secret","SignName":"test-sender","TemplateCode":"SMS_test"}`), &conf.SmsAliyunSetting); err != nil {
		t.Fatal(err)
	}
	conf.AccountVerifySetting = &conf.AccountVerifyConf{Mode: "email", DevSkipCode: true}
	if !conf.PhoneVerificationAvailable() || passwordRecoveryAvailable(nil) {
		t.Fatal("release recovery was advertised without human CAPTCHA")
	}
	conf.AppSetting.RunMode = "debug"
	if !passwordRecoveryAvailable(nil) {
		t.Fatal("explicit development bypass could not exercise password recovery")
	}
	conf.AccountVerifySetting.DevSkipCode = false
	if passwordRecoveryAvailable(nil) {
		t.Fatal("debug mode without explicit bypass advertised recovery without CAPTCHA")
	}
}

func TestConcurrentAuthenticatedPasswordChangesRejectStaleSnapshot(t *testing.T) {
	security := newOAuthIdentityTest(t)
	account := githubTestPasswordUser(t, security, "passwordrace")
	servant := &coreSrv{security: security}
	const originalPassword = "fixture-password"
	passwords := []string{"firstPassword8", "secondPassword8"}
	results := make([]error, len(passwords))
	start := make(chan struct{})
	var changes sync.WaitGroup
	for index, password := range passwords {
		changes.Go(func() {
			snapshot := *account
			<-start
			results[index] = servant.ChangePassword(&model.ChangePasswordReq{
				BaseInfo: model.BaseInfo{User: &snapshot}, OldPassword: originalPassword, Password: password,
			})
		})
	}
	close(start)
	changes.Wait()
	var saved ms.User
	if err := security.db.First(&saved, account.ID).Error; err != nil {
		t.Fatal(err)
	}
	var winners int
	for index, err := range results {
		if err == nil {
			winners++
			if !validPassword(saved.Password, passwords[index]) {
				t.Fatal("durable password differs from the winning request")
			}
		} else if !errors.Is(err, errSecurityConflict) {
			t.Fatalf("losing request did not report a stale credential snapshot: %v", err)
		}
	}
	if winners != 1 || saved.Salt == account.Salt || validPassword(saved.Password, originalPassword) {
		t.Fatal("competing authenticated changes did not produce exactly one password and session rotation")
	}
}
