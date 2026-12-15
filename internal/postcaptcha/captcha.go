package postcaptcha

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"regexp"
	"strings"
	"sync"
	"time"

	"github.com/BZYA-Community/WebsiteCore/internal/conf"
	aliyun "github.com/alibabacloud-go/captcha-20230305/client"
	openapi "github.com/alibabacloud-go/darabonba-openapi/v2/utils"
	"github.com/alibabacloud-go/tea/dara"
)

type Action int

const (
	Post Action = iota + 1
	Comment
	SMS
	Login
	Register
	Traffic
)

var (
	ErrRejected    = errors.New("captcha was rejected")
	ErrUnavailable = errors.New("captcha is unavailable")
	opaqueProof    = regexp.MustCompile(`^[A-Za-z0-9_+/-]+={0,2}$`)
	captchaID      = regexp.MustCompile(`^[a-zA-Z0-9_-]{1,64}$`)
)

// PublicConfig contains widget settings only. Never serialize server credentials.
type PublicConfig struct {
	Region          string `json:"region"`
	Prefix          string `json:"prefix"`
	PostSceneID     string `json:"post_scene_id,omitempty"`
	CommentSceneID  string `json:"comment_scene_id,omitempty"`
	SMSSceneID      string `json:"sms_scene_id,omitempty"`
	LoginSceneID    string `json:"login_scene_id,omitempty"`
	RegisterSceneID string `json:"register_scene_id,omitempty"`
	LoginEnabled    bool   `json:"login_enabled,omitempty"`
	RegisterEnabled bool   `json:"register_enabled,omitempty"`
	Encrypted       bool   `json:"encrypted,omitempty"`
}

type gateVerifier func(context.Context, string, string) error

type Gate struct {
	public       PublicConfig
	trafficScene string
	verify       gateVerifier
	ekey         []byte
}

var loadDefault = sync.OnceValues(func() (*Gate, error) {
	return loadConfigured(conf.WriteCaptchaSetting, conf.AppSetting != nil && conf.RunMode() == "debug", conf.VerificationMode())
})

// Default loads immutable startup configuration. The feature is opt-in.
func Default() (*Gate, error) { return loadDefault() }

func loadConfigured(settings *conf.WriteCaptchaConf, debug bool, mode string) (*Gate, error) {
	gate, err := load(settings, debug)
	if err == nil && gate != nil && mode == "phone" && gate.scene(SMS) == "" {
		return nil, errors.New("write_captcha.sms_scene_id is required with phone verification")
	}
	return gate, err
}

func load(settings *conf.WriteCaptchaConf, debug bool) (*Gate, error) {
	if settings == nil {
		return nil, nil
	}
	switch strings.TrimSpace(settings.Provider) {
	case "", "off":
		return nil, nil
	case "aliyun":
	default:
		return nil, errors.New("write_captcha.provider must be off or aliyun")
	}
	if settings.AllowTestResult && !debug {
		return nil, errors.New("write_captcha.allow_test_result requires App.RunMode debug")
	}
	public := PublicConfig{
		Region:          strings.TrimSpace(settings.Region),
		Prefix:          strings.TrimSpace(settings.Prefix),
		PostSceneID:     strings.TrimSpace(settings.PostSceneID),
		CommentSceneID:  strings.TrimSpace(settings.CommentSceneID),
		SMSSceneID:      strings.TrimSpace(settings.SMSSceneID),
		LoginSceneID:    strings.TrimSpace(settings.LoginSceneID),
		RegisterSceneID: strings.TrimSpace(settings.RegisterSceneID),
	}
	if public.Region == "" {
		public.Region = "cn"
	}
	var endpoint string
	switch public.Region {
	case "cn":
		endpoint = "captcha.cn-shanghai.aliyuncs.com"
	case "sgp":
		endpoint = "captcha.ap-southeast-1.aliyuncs.com"
	default:
		return nil, errors.New("write_captcha.region must be cn or sgp")
	}
	if !captchaID.MatchString(public.Prefix) || !captchaID.MatchString(public.PostSceneID) || !captchaID.MatchString(public.CommentSceneID) {
		return nil, errors.New("valid CAPTCHA prefix, post scene and comment scene are required")
	}
	if public.SMSSceneID != "" && !captchaID.MatchString(public.SMSSceneID) {
		return nil, errors.New("write_captcha.sms_scene_id is invalid")
	}
	if settings.TrafficLimit < 0 || settings.TrafficLimit > 1000000 {
		return nil, errors.New("write_captcha.traffic_requests_per_minute must be between 0 and 1000000")
	}
	trafficScene := strings.TrimSpace(settings.TrafficSceneID)
	if settings.TrafficLimit > 0 && trafficScene == "" {
		return nil, errors.New("write_captcha.traffic_scene_id is required when traffic CAPTCHA is enabled")
	}
	seen := map[string]bool{public.PostSceneID: true, public.CommentSceneID: true, public.SMSSceneID: true}
	for _, field := range []struct{ name, id string }{
		{"login_scene_id", public.LoginSceneID}, {"register_scene_id", public.RegisterSceneID}, {"traffic_scene_id", trafficScene},
	} {
		if field.id == "" {
			continue
		}
		if !captchaID.MatchString(field.id) || seen[field.id] {
			return nil, errors.New("write_captcha." + field.name + " must be a valid, distinct CAPTCHA scene")
		}
		seen[field.id] = true
	}
	if settings.TrafficLimit == 0 {
		trafficScene = ""
	}
	public.LoginEnabled, public.RegisterEnabled = public.LoginSceneID != "", public.RegisterSceneID != ""
	id, secret := strings.TrimSpace(settings.AccessKeyID), strings.TrimSpace(settings.AccessKeySecret)
	if id == "" || secret == "" {
		return nil, errors.New("CAPTCHA RAM credentials are required")
	}
	var ekey []byte
	if raw := strings.TrimSpace(settings.EKey); raw != "" {
		var err error
		ekey, err = base64.StdEncoding.Strict().DecodeString(raw)
		if err != nil || len(ekey) != 32 {
			return nil, errors.New("write_captcha.ekey must be a Base64-encoded 32-byte key")
		}
	}
	cfg := &openapi.Config{
		AccessKeyId:     dara.String(id),
		AccessKeySecret: dara.String(secret),
		Endpoint:        dara.String(endpoint),
	}
	if token := strings.TrimSpace(settings.SecurityToken); token != "" {
		cfg.SecurityToken = dara.String(token)
	}
	client, err := aliyun.NewClient(cfg)
	if err != nil {
		// SDK errors can include request or configuration details.
		return nil, errors.New("cannot initialize the CAPTCHA provider")
	}
	return &Gate{public: public, trafficScene: trafficScene, ekey: ekey, verify: aliyunVerifier(client, settings.AllowTestResult)}, nil
}

func (g *Gate) Public() *PublicConfig {
	if g == nil {
		return nil
	}
	public := g.public
	if len(g.ekey) > 0 {
		public.Encrypted = true
		public.PostSceneID, public.CommentSceneID, public.SMSSceneID = "", "", ""
		public.LoginSceneID, public.RegisterSceneID = "", ""
	}
	return &public
}

// Enabled reports whether an optional action has a configured CAPTCHA scene.
func (g *Gate) Enabled(action Action) bool {
	return g != nil && g.scene(action) != ""
}

func (g *Gate) scene(action Action) string {
	switch action {
	case Post:
		return g.public.PostSceneID
	case Comment:
		return g.public.CommentSceneID
	case SMS:
		return g.public.SMSSceneID
	case Login:
		return g.public.LoginSceneID
	case Register:
		return g.public.RegisterSceneID
	case Traffic:
		return g.trafficScene
	default:
		return ""
	}
}

// Verify only forwards the original proof. For V3 the opaque provider proof is
// bound to the server-selected scene by VerifyIntelligentCaptcha.
func (g *Gate) Verify(ctx context.Context, action Action, proof string) error {
	if g == nil {
		return nil
	}
	scene := g.scene(action)
	if scene == "" || len(proof) > 64*1024 {
		return ErrRejected
	}
	if len(g.ekey) > 0 {
		if !opaqueProof.MatchString(proof) {
			return ErrRejected
		}
	} else {
		var challenge struct {
			SceneID string `json:"sceneId"`
		}
		if json.Unmarshal([]byte(proof), &challenge) != nil || challenge.SceneID != scene {
			return ErrRejected
		}
	}
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	return g.verify(ctx, scene, proof)
}

type aliyunClient interface {
	VerifyIntelligentCaptchaWithContext(context.Context, *aliyun.VerifyIntelligentCaptchaRequest, *dara.RuntimeOptions) (*aliyun.VerifyIntelligentCaptchaResponse, error)
}

func aliyunVerifier(client aliyunClient, allowTestResult bool) gateVerifier {
	return func(ctx context.Context, scene, proof string) error {
		req := (&aliyun.VerifyIntelligentCaptchaRequest{}).SetSceneId(scene).SetCaptchaVerifyParam(proof)
		response, err := client.VerifyIntelligentCaptchaWithContext(ctx, req, &dara.RuntimeOptions{
			Autoretry:      dara.Bool(false),
			ConnectTimeout: dara.Int(2000),
			ReadTimeout:    dara.Int(3500),
		})
		if err != nil || response == nil || response.Body == nil ||
			!dara.BoolValue(response.Body.Success) || response.Body.Result == nil ||
			response.Body.Result.VerifyResult == nil {
			return ErrUnavailable
		}
		result := response.Body.Result
		if !dara.BoolValue(result.VerifyResult) {
			return ErrRejected // includes expired/replayed proofs.
		}
		switch dara.StringValue(result.VerifyCode) {
		case "T001":
			return nil
		case "T005":
			if allowTestResult {
				return nil
			}
		}
		// Do not accept provider fail-open/degradation (T002) or unknown codes.
		return ErrUnavailable
	}
}
