package conf

import (
	"fmt"
	"net"
	"net/url"
	"os"
	"strings"
)

// AIModerationSetting is read from the server configuration at startup.
var AIModerationSetting = &AIModeration{
	APIURL:    "https://api.openai.com/v1/chat/completions",
	APIKeyEnv: "WEBSITECORE_AI_MODERATION_KEY",
	Models:    []string{"gpt-5.4-mini"},
}

type AIModeration struct {
	Enabled   bool     `mapstructure:"enabled"`
	APIURL    string   `mapstructure:"api_url"`
	APIKey    string   `mapstructure:"api_key"`
	APIKeyEnv string   `mapstructure:"api_key_env"`
	Models    []string `mapstructure:"models"`
}

func AIModerationEnabled() bool {
	return AIModerationSetting != nil && AIModerationSetting.Enabled
}

func (s *AIModeration) Key() string {
	if key := strings.TrimSpace(s.APIKey); key != "" {
		return key
	}
	return strings.TrimSpace(os.Getenv(s.APIKeyEnv))
}

func (s *AIModeration) Validate() error {
	if s == nil || !s.Enabled {
		return nil
	}
	endpoint, err := url.Parse(s.APIURL)
	if err != nil || endpoint.Hostname() == "" || endpoint.User != nil || endpoint.RawQuery != "" || endpoint.Fragment != "" {
		return fmt.Errorf("ai_moderation.api_url must be a valid chat-completions endpoint without credentials, query or fragment")
	}
	if endpoint.Scheme != "https" && !(endpoint.Scheme == "http" && isModerationLoopback(endpoint.Hostname())) {
		return fmt.Errorf("ai_moderation.api_url requires HTTPS or loopback HTTP")
	}
	if s.Key() == "" {
		return fmt.Errorf("ai_moderation needs an API key")
	}
	if len(s.Models) == 0 {
		return fmt.Errorf("ai_moderation.models must specify at least one image-capable model")
	}
	for _, model := range s.Models {
		if strings.TrimSpace(model) == "" {
			return fmt.Errorf("ai_moderation.models contains an empty model name")
		}
	}
	return nil
}

func isModerationLoopback(host string) bool {
	if host == "localhost" {
		return true
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}
