package postcaptcha

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/BZYA-Community/WebsiteCore/internal/conf"
	aliyun "github.com/alibabacloud-go/captcha-20230305/client"
	openapi "github.com/alibabacloud-go/darabonba-openapi/v2/utils"
	"github.com/alibabacloud-go/tea/dara"
)

func TestConfigurationDoesNotExposeCredentials(t *testing.T) {
	settings := &conf.WriteCaptchaConf{
		Prefix: "fixtureprefix", PostSceneID: "fixture_post", CommentSceneID: "fixture_comment",
		AccessKeyID: "fixture_id", AccessKeySecret: "fixture_secret", SecurityToken: "fixture_sts",
	}
	gate, err := load(settings, false)
	if err != nil || gate != nil || gate.Public() != nil || gate.Verify(context.Background(), Post, "") != nil {
		t.Fatal("unconfigured CAPTCHA should have no effect", err)
	}
	settings.Provider = "unknown"
	if _, err := load(settings, false); err == nil {
		t.Fatal("unknown provider should fail configuration")
	}
	settings.Provider = "aliyun"
	gate, err = load(settings, false)
	if err != nil {
		t.Fatal(err)
	}
	data, err := json.Marshal(gate.Public())
	expected := `{"region":"cn","prefix":"fixtureprefix","post_scene_id":"fixture_post","comment_scene_id":"fixture_comment"}`
	if err != nil || string(data) != expected {
		t.Errorf("wrong public profile: %s %v", data, err)
	}
	settings.AllowTestResult = true
	if _, err := load(settings, false); err == nil {
		t.Fatal("accepting vendor test mode in release should fail configuration")
	}
	if _, err := load(settings, true); err != nil {
		t.Fatal("cannot opt into vendor test mode in debug", err)
	}
	settings.AccessKeySecret = ""
	if _, err := load(settings, true); err == nil {
		t.Fatal("explicitly enabled CAPTCHA without credentials must fail configuration")
	}
}

func TestSceneBindingAndExactPayload(t *testing.T) {
	gate := &Gate{public: PublicConfig{PostSceneID: "p", CommentSceneID: "c"}}
	calls := 0
	gate.verify = func(_ context.Context, scene, proof string) error {
		calls++
		if scene != "c" || proof != ` { "sceneId":"c", "data":"original+data==" } ` {
			t.Fatalf("wrong scene or altered proof: %q %q", scene, proof)
		}
		return nil
	}
	for _, raw := range []string{"", "null", "not-json", `{"sceneId":"p"}`, `{"SceneId":"other"}`, strings.Repeat(" ", 65537)} {
		if err := gate.Verify(context.Background(), Comment, raw); !errors.Is(err, ErrRejected) {
			t.Fatalf("invalid proof was accepted: %v", err)
		}
	}
	if calls != 0 {
		t.Fatalf("invalid proof reached external API %d times", calls)
	}
	if err := gate.Verify(context.Background(), Comment, ` { "sceneId":"c", "data":"original+data==" } `); err != nil || calls != 1 {
		t.Fatalf("valid scene/payload was not verified: %v", err)
	}
}

type aliyunFixtureTransport func(*http.Request) (*http.Response, error)

func (f aliyunFixtureTransport) Call(req *http.Request, _ *http.Transport) (*http.Response, error) {
	return f(req)
}

func TestAliyunSDKVerificationResponses(t *testing.T) {
	cases := []struct {
		name, response string
		allowTest      bool
		expected       error
	}{
		{"verified", `{"Success":true,"Result":{"VerifyResult":true,"VerifyCode":"T001"}}`, false, nil},
		{"rejected", `{"Success":true,"Result":{"VerifyResult":false,"VerifyCode":"F004"}}`, false, ErrRejected},
		{"replayed", `{"Success":true,"Result":{"VerifyResult":false,"VerifyCode":"F008"}}`, false, ErrRejected},
		{"degraded", `{"Success":true,"Result":{"VerifyResult":true,"VerifyCode":"T002"}}`, false, ErrUnavailable},
		{"testing-suppressed", `{"Success":true,"Result":{"VerifyResult":true,"VerifyCode":"T005"}}`, false, ErrUnavailable},
		{"testing-explicitly-allowed", `{"Success":true,"Result":{"VerifyResult":true,"VerifyCode":"T005"}}`, true, nil},
		{"missing-result", `{"Success":true}`, false, ErrUnavailable},
		{"unexpected-result", `{"Success":true,"Result":{"VerifyResult":true}}`, false, ErrUnavailable},
		{"invalid-response", "garbage", false, ErrUnavailable},
		{"network-error", "", false, ErrUnavailable},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			const proof = `{ "sceneId":"fixture_scene", "data":"fixture+data==" }`
			calls := 0
			client, err := aliyun.NewClient(&openapi.Config{
				AccessKeyId:     dara.String("fixture_id"),
				AccessKeySecret: dara.String("fixture_secret"),
				Endpoint:        dara.String("captcha.cn-shanghai.aliyuncs.com"),
				HttpClient: aliyunFixtureTransport(func(req *http.Request) (*http.Response, error) {
					calls++
					if req.URL.Scheme != "https" || req.Method != http.MethodPost || len(req.Header["x-acs-action"]) != 1 || req.Header["x-acs-action"][0] != "VerifyIntelligentCaptcha" || req.Header.Get("Authorization") == "" {
						t.Fatalf("expected signed HTTPS POST: %s %s", req.Method, req.URL)
					}
					// Dara's custom transport gets the original lowercase map; HTTP header names are case-insensitive on the wire.
					for k, values := range req.Header {
						if canonical := http.CanonicalHeaderKey(k); k != canonical {
							req.Header[canonical] = values
							delete(req.Header, k)
						}
					}
					if err := req.ParseForm(); err != nil {
						t.Fatal(err)
					}
					if req.PostForm.Get("SceneId") != "fixture_scene" || req.PostForm.Get("CaptchaVerifyParam") != proof {
						t.Fatal("scene or proof missing from signed request")
					}
					if tt.response == "" {
						return nil, errors.New("synthetic unavailable transport")
					}
					return &http.Response{
						StatusCode: 200,
						Header:     http.Header{"Content-Type": []string{"application/json"}},
						Body:       io.NopCloser(strings.NewReader(tt.response)),
					}, nil
				}),
			})
			if err != nil {
				t.Fatal(err)
			}
			err = aliyunVerifier(client, tt.allowTest)(context.Background(), "fixture_scene", proof)
			if !errors.Is(err, tt.expected) || calls != 1 {
				t.Fatalf("error %v, want %v; request count %d", err, tt.expected, calls)
			}
		})
	}
}

func TestOptionalAuthAndTrafficConfiguration(t *testing.T) {
	settings := &conf.WriteCaptchaConf{
		Provider: "aliyun", Prefix: "prefix", PostSceneID: "post", CommentSceneID: "comment",
		LoginSceneID: "login", RegisterSceneID: "register", TrafficSceneID: "traffic", TrafficLimit: 100,
		AccessKeyID: "fixture", AccessKeySecret: "fixture-secret",
		EKey: "AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA=",
	}

	gate, err := load(settings, false)
	if err != nil {
		t.Fatal(err)
	}
	widget := gate.Public()
	if !widget.LoginEnabled || !widget.RegisterEnabled || !widget.Encrypted ||
		widget.LoginSceneID != "" || widget.RegisterSceneID != "" {
		t.Fatalf("wrong public action flags: %+v", widget)
	}
	for action, want := range map[Action]string{Login: "login", Register: "register", Traffic: "traffic"} {
		scene, err := gate.WidgetScene(action)
		if err != nil || scene.SceneID != want || scene.EncryptedSceneID == "" {
			t.Fatalf("action %d: got %v, err %v", action, scene, err)
		}
		gate.verify = func(_ context.Context, actual, proof string) error {
			if actual != want || proof != "opaque" {
				t.Fatalf("wanted action %s, got %s", want, actual)
			}
			return nil
		}
		if err := gate.Verify(context.Background(), action, "opaque"); err != nil {
			t.Fatal(err)
		}
	}

	shared := *settings
	shared.RegisterSceneID = shared.LoginSceneID
	if _, err := load(&shared, false); err == nil {
		t.Fatal("new scene IDs must not be shared")
	}
	missing := *settings
	missing.TrafficSceneID = ""
	if _, err := load(&missing, false); err == nil {
		t.Fatal("positive threshold without traffic scene must be rejected")
	}
	disabled := *settings
	disabled.TrafficLimit = 0
	disabled.RegisterSceneID = ""
	disabled.EKey = ""
	gate, err = load(&disabled, false)
	if err != nil || gate.Enabled(Traffic) || gate.Enabled(Register) {
		t.Fatalf("disabled scene unexpectedly enabled: %v", err)
	}
	v2, err := gate.WidgetScene(Login)
	if err != nil || v2.SceneID != "login" || v2.EncryptedSceneID != "" {
		t.Fatalf("wrong unencrypted scene: %+v, %v", v2, err)
	}
}
