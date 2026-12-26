package conf

import (
	"encoding/json"
	"os"
	"strings"
	"testing"
)

func TestWriteCaptchaAndMessageStreamYAML(t *testing.T) {
	t.Chdir(t.TempDir())
	// Old environment settings must not override the file.
	t.Setenv("PAOPAO_CAPTCHA_PROVIDER", "off")
	t.Setenv("PAOPAO_CAPTCHA_ACCESS_KEY_SECRET", "legacy-secret")
	t.Setenv("WEBSITECORE_MESSAGE_STREAM_ORIGINS", "https://legacy.example")
	if err := os.WriteFile("config.yaml", []byte(`
write_captcha:
  provider: aliyun
  prefix: test_prefix
  post_scene_id: p
  comment_scene_id: c
  access_key_id: "ram-id"
  access_key_secret: "ram-secret"
  security_token: "ram-token"
  ekey: "ram-scene-key"
  allow_test_result: true
WebServer:
  message_stream_origins: ["https://split.example:8443"]
`), 0600); err != nil {
		t.Fatal(err)
	}
	vp, err := newViper()
	if err != nil {
		t.Fatal(err)
	}
	var captcha WriteCaptchaConf
	if err = vp.UnmarshalKey("write_captcha", &captcha); err != nil {
		t.Fatal(err)
	}
	if captcha.Provider != "aliyun" || captcha.Region != "cn" || captcha.Prefix != "test_prefix" ||
		captcha.PostSceneID != "p" || captcha.CommentSceneID != "c" || captcha.AccessKeyID != "ram-id" ||
		captcha.AccessKeySecret != "ram-secret" || captcha.SecurityToken != "ram-token" || captcha.EKey != "ram-scene-key" || !captcha.AllowTestResult {
		t.Fatal("CAPTCHA config was not loaded from server YAML")
	}
	raw, err := json.Marshal(captcha)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(raw), "ram-") {
		t.Fatal("sensitive CAPTCHA YAML values reached JSON")
	}
	var server httpServerConf
	if err = vp.UnmarshalKey("WebServer", &server); err != nil {
		t.Fatal(err)
	}
	if len(server.MessageStreamOrigins) != 1 || server.MessageStreamOrigins[0] != "https://split.example:8443" {
		t.Fatal("stream origins were not loaded solely from YAML")
	}
}
