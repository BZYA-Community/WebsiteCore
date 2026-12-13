package sitesetting

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"github.com/BZYA-Community/WebsiteCore/internal/conf"
	"github.com/BZYA-Community/WebsiteCore/pkg/xerror"
	"github.com/alimy/tryst/cfg"
)

func TestAliyunSMSSettingsProtectCredentials(t *testing.T) {
	previousSMS, previousBootstrap := conf.SmsAliyunSetting, bootstrapConfig
	t.Cleanup(func() { conf.SmsAliyunSetting, bootstrapConfig = previousSMS, previousBootstrap })
	conf.SmsAliyunSetting, bootstrapConfig = nil, nil
	if err := json.Unmarshal([]byte(`{"AccessKeyID":"synthetic-id","AccessKeySecret":"synthetic-secret","SignName":"测试签名","TemplateCode":"SMS_synthetic"}`), &conf.SmsAliyunSetting); err != nil {
		t.Fatal(err)
	}
	definitions := registryMap()
	for _, field := range []string{"access_key_id", "access_key_secret", "sign_name", "template_code"} {
		key := "sms_aliyun." + field
		def, ok := definitions[key]
		if !ok {
			t.Fatalf("missing SMS setting %s", key)
		}
		secret := field == "access_key_id" || field == "access_key_secret"
		if def.Group != "notifications" || def.Section != "sms_aliyun" || def.Secret != secret || def.Readonly || def.ApplyMode != ApplyModeRestartRequired || activeState(def) != cfg.If("Sms") {
			t.Fatalf("incorrect SMS registration for %s", key)
		}
	}
	for key := range definitions {
		if strings.HasPrefix(key, "sms_juhe.") {
			t.Fatalf("retired SMS provider still registered: %s", key)
		}
	}
	response, err := (&Service{registry: definitions}).GetSchema()
	if err != nil {
		t.Fatal(err)
	}
	for _, item := range response.Items {
		if item.Key == "sms_aliyun.access_key_id" || item.Key == "sms_aliyun.access_key_secret" {
			if !item.Secret || !item.BootstrapConfigured || item.BootstrapValue != nil {
				t.Fatalf("SMS credential was exposed or lost its configured state: %s", item.Key)
			}
		}
	}
}

func TestGitHubOAuthSettingsKeepSecretFileLocal(t *testing.T) {
	previousGitHub, previousBootstrap := conf.GitHubOAuthSetting, bootstrapConfig
	t.Cleanup(func() { conf.GitHubOAuthSetting, bootstrapConfig = previousGitHub, previousBootstrap })
	conf.GitHubOAuthSetting = &conf.GitHubOAuthConf{
		Enabled: true, ClientID: "synthetic-client", ClientSecretFile: "private/synthetic-path.secret", ClientSecret: "synthetic-private-secret",
	}
	bootstrapConfig = nil
	definitions := registryMap()
	for _, key := range []string{"enabled", "client_id", "callback_url"} {
		def := definitions["github_oauth."+key]
		if def.Readonly || def.BootstrapOverride == nil || def.ApplyMode != ApplyModeRestartRequired || def.Section != "github_oauth" {
			t.Fatalf("GitHub OAuth setting %q must be restart-editable", key)
		}
	}
	def := definitions["github_oauth.client_secret_file"]
	if !def.Readonly || !def.Secret || def.BootstrapOverride != nil || def.ApplyMode != ApplyModeBootstrapOnly {
		t.Fatal("the GitHub secret file must remain a masked local setting")
	}
	_, validationErr := definitions["github_oauth.callback_url"].ValidateValue("http://example.com" + conf.GitHubOAuthCallbackPath)
	if status, _ := xerror.HttpStatusCode(validationErr); status != http.StatusBadRequest {
		t.Fatalf("invalid GitHub callback HTTP status = %d", status)
	}
	result, err := (&Service{registry: definitions}).GetSchema()
	if err != nil {
		t.Fatal(err)
	}
	encoded, err := json.Marshal(result)
	if err != nil || strings.Contains(string(encoded), "synthetic-path") || strings.Contains(string(encoded), "synthetic-private-secret") {
		t.Fatal("settings schema leaked the private path or credential")
	}
}
