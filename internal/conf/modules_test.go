package conf

import (
	"strings"
	"testing"

	"github.com/spf13/viper"
)

func TestProjectsEnabled(t *testing.T) {
	previous := ProjectSetting
	t.Cleanup(func() { ProjectSetting = previous })

	ProjectSetting = nil
	if !ProjectsEnabled() {
		t.Fatal("projects should default to enabled when the section is absent")
	}
	ProjectSetting = &ProjectsConf{Enabled: false}
	if ProjectsEnabled() {
		t.Fatal("projects remained enabled after explicitly disabling them")
	}
	ProjectSetting.Enabled = true
	if !ProjectsEnabled() {
		t.Fatal("projects did not become enabled")
	}
}

func TestAccountVerificationConfiguration(t *testing.T) {
	c := AccountVerifyConf{Mode: "email", CodeTTLSeconds: 300, CooldownSeconds: 60, MaxAttempts: 5, MaxDailySends: 10, Aliyun: AliyunMailConf{Endpoint: "https://alimail-cn.aliyuncs.com"}}
	if err := c.Validate(); err != nil {
		t.Fatal(err)
	}
	for _, mode := range []string{"", "both", "EMAIL"} {
		c.Mode = mode
		if c.Validate() == nil {
			t.Fatalf("accepted mode %q", mode)
		}
	}
	c.Mode = "phone"
	if err := c.Validate(); err != nil {
		t.Fatal(err)
	}
	c.Aliyun.Endpoint = "http://mail.example.test"
	if c.Validate() == nil {
		t.Fatal("accepted plaintext credential endpoint")
	}
	c.Aliyun.Endpoint = "https://mail.example.test"
	c.MaxAttempts = 0
	if c.Validate() == nil {
		t.Fatal("accepted unbounded/zero attempts")
	}
}

func TestAliyunSMSConfigurationAvailability(t *testing.T) {
	previousSMS, previousVerify, previousApp := SmsAliyunSetting, AccountVerifySetting, AppSetting
	t.Cleanup(func() { SmsAliyunSetting, AccountVerifySetting, AppSetting = previousSMS, previousVerify, previousApp })
	AccountVerifySetting, AppSetting = &AccountVerifyConf{Mode: "phone"}, &appConf{RunMode: "release"}
	SmsAliyunSetting = nil
	if SmsConfigured() || VerificationAvailable() {
		t.Fatal("missing SMS configuration enabled phone verification")
	}
	complete := smsAliyunConf{AccessKeyID: "synthetic-id", AccessKeySecret: "synthetic-secret", SignName: "测试签名", TemplateCode: "SMS_synthetic"}
	SmsAliyunSetting = &complete
	if !SmsConfigured() || !VerificationAvailable() || !PhoneVerificationAvailable() {
		t.Fatal("complete Aliyun SMS configuration did not enable phone verification")
	}
	AccountVerifySetting.Mode = "email"
	if VerificationAvailable() || !PhoneVerificationAvailable() {
		t.Fatal("SMS availability must be independent from configured email verification")
	}
	AccountVerifySetting.Mode = "phone"
	for _, missing := range []string{"AccessKeyID", "AccessKeySecret", "SignName", "TemplateCode"} {
		partial := complete
		switch missing {
		case "AccessKeyID":
			partial.AccessKeyID = " \t"
		case "AccessKeySecret":
			partial.AccessKeySecret = " \t"
		case "SignName":
			partial.SignName = " \t"
		case "TemplateCode":
			partial.TemplateCode = " \t"
		}
		SmsAliyunSetting = &partial
		if SmsConfigured() || VerificationAvailable() {
			t.Fatalf("blank %s enabled phone verification", missing)
		}
	}
	AccountVerifySetting.DevSkipCode, AppSetting.RunMode = true, "debug"
	if SmsConfigured() || !VerificationAvailable() {
		t.Fatal("explicit development bypass changed the provider configuration requirement")
	}
}

func TestAccountVerificationDevSkipCode(t *testing.T) {
	previousVerify, previousApp := AccountVerifySetting, AppSetting
	t.Cleanup(func() { AccountVerifySetting, AppSetting = previousVerify, previousApp })

	newConf := func(devSkip bool) AccountVerifyConf {
		return AccountVerifyConf{Mode: "email", CodeTTLSeconds: 300, CooldownSeconds: 60, MaxAttempts: 5, MaxDailySends: 10, DevSkipCode: devSkip, Aliyun: AliyunMailConf{Endpoint: "https://alimail-cn.aliyuncs.com"}}
	}

	// Flag off: unchanged behavior, no provider credentials -> unavailable.
	off := newConf(false)
	if err := off.Validate(); err != nil {
		t.Fatal(err)
	}
	AccountVerifySetting, AppSetting = &off, nil
	if ContactVerificationDevBypass() || VerificationAvailable() {
		t.Fatal("flag off activated the development bypass")
	}

	// Flag on outside a development run mode: startup must refuse it.
	on := newConf(true)
	AppSetting = &appConf{RunMode: "release"}
	if err := on.Validate(); err == nil {
		t.Fatal("accepted dev_skip_code with a non-development run mode")
	}
	AccountVerifySetting = &on
	if ContactVerificationDevBypass() || VerificationAvailable() {
		t.Fatal("bypass active outside development")
	}

	// Flag on in debug: verification works without provider credentials.
	AppSetting = &appConf{RunMode: "debug"}
	if err := on.Validate(); err != nil {
		t.Fatal(err)
	}
	if !ContactVerificationDevBypass() || !VerificationAvailable() {
		t.Fatal("debug run mode with dev_skip_code did not enable verification")
	}

	// Missing run mode: inert, the bypass never activates.
	AppSetting = nil
	if ContactVerificationDevBypass() || VerificationAvailable() {
		t.Fatal("bypass active without a run mode")
	}
}

func TestIdentityOwnerConfiguration(t *testing.T) {
	previous := OperatorSetting
	t.Cleanup(func() { OperatorSetting = previous })
	OperatorSetting = nil
	if IdentityOwnerID() != 0 {
		t.Fatal("missing configuration must preserve the legacy policy")
	}
	v := viper.New()
	v.SetConfigType("yaml")
	if err := v.ReadConfig(strings.NewReader("Operator:\n  Username: operator\n  IdentityOwnerID: 104\n")); err != nil {
		t.Fatal(err)
	}
	if err := v.UnmarshalKey("Operator", &OperatorSetting); err != nil {
		t.Fatal(err)
	}
	if IdentityOwnerID() != 104 || OperatorSetting.Username != "operator" {
		t.Fatal("failed to parse a policy owner separately from the operator")
	}
}
