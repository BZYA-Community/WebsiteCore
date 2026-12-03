package conf

// WriteCaptchaConf is read only from server YAML. Only a separate widget
// configuration is exposed in the public profile.
type WriteCaptchaConf struct {
	Provider        string `mapstructure:"provider"`
	Region          string `mapstructure:"region"`
	Prefix          string `mapstructure:"prefix"`
	PostSceneID     string `mapstructure:"post_scene_id"`
	CommentSceneID  string `mapstructure:"comment_scene_id"`
	SMSSceneID      string `mapstructure:"sms_scene_id"`
	LoginSceneID    string `mapstructure:"login_scene_id"`
	RegisterSceneID string `mapstructure:"register_scene_id"`
	TrafficSceneID  string `mapstructure:"traffic_scene_id"`
	TrafficLimit    int    `mapstructure:"traffic_requests_per_minute"`
	AccessKeyID     string `mapstructure:"access_key_id" json:"-"`
	AccessKeySecret string `mapstructure:"access_key_secret" json:"-"`
	SecurityToken   string `mapstructure:"security_token" json:"-"`
	EKey            string `mapstructure:"ekey" json:"-"`
	AllowTestResult bool   `mapstructure:"allow_test_result" json:"-"`
}

var WriteCaptchaSetting *WriteCaptchaConf
