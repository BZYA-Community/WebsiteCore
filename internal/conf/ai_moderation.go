package conf

import (
	"errors"
	"fmt"
	"io"
	"net"
	"net/url"
	"os"
	"strings"
	"unicode"
)

const maxModerationAPIKeyBytes = 4096

// AIModerationSetting is read from the server configuration at startup.
var AIModerationSetting = &AIModeration{
	APIURL:    "https://api.openai.com/v1/chat/completions",
	APIKeyEnv: "WEBSITECORE_AI_MODERATION_KEY",
	Models:    []string{"gpt-5.4-mini"},
}

type AIModeration struct {
	Enabled    bool     `mapstructure:"enabled"`
	APIURL     string   `mapstructure:"api_url"`
	APIKey     string   `mapstructure:"api_key"`
	APIKeyEnv  string   `mapstructure:"api_key_env"`
	APIKeyFile string   `mapstructure:"api_key_file" json:"-"`
	Models     []string `mapstructure:"models"`
	fileKey    string
}

func AIModerationEnabled() bool {
	return AIModerationSetting != nil && AIModerationSetting.Enabled
}

func (s *AIModeration) Key() string {
	if strings.TrimSpace(s.APIKeyFile) != "" {
		return s.fileKey
	}
	if key := strings.TrimSpace(s.APIKey); key != "" {
		return key
	}
	return strings.TrimSpace(os.Getenv(s.APIKeyEnv))
}

func (s *AIModeration) Validate() error {
	if s == nil {
		return nil
	}
	s.fileKey = ""
	if !s.Enabled {
		return nil
	}
	endpoint, err := url.Parse(s.APIURL)
	if err != nil || endpoint.Hostname() == "" || endpoint.User != nil || endpoint.RawQuery != "" || endpoint.Fragment != "" {
		return fmt.Errorf("ai_moderation.api_url must be a valid chat-completions endpoint without credentials, query or fragment")
	}
	if endpoint.Scheme != "https" && !(endpoint.Scheme == "http" && isModerationLoopback(endpoint.Hostname())) {
		return fmt.Errorf("ai_moderation.api_url requires HTTPS or loopback HTTP")
	}
	if path := strings.TrimSpace(s.APIKeyFile); path != "" {
		if strings.TrimSpace(s.APIKey) != "" {
			return errors.New("ai_moderation.api_key_file cannot be used together with api_key")
		}
		key, err := readModerationAPIKey(path)
		if err != nil {
			return err
		}
		s.fileKey = key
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

func readModerationAPIKey(path string) (string, error) {
	invalid := errors.New("ai_moderation.api_key_file must be a readable text file containing one API key")
	info, err := os.Stat(path)
	if err != nil || !info.Mode().IsRegular() || info.Size() > maxModerationAPIKeyBytes {
		return "", invalid
	}
	file, err := os.Open(path)
	if err != nil {
		return "", invalid
	}
	defer file.Close()
	data, err := io.ReadAll(io.LimitReader(file, maxModerationAPIKeyBytes+1))
	if err != nil || len(data) > maxModerationAPIKeyBytes {
		return "", invalid
	}
	key := strings.TrimSuffix(strings.TrimSuffix(strings.TrimPrefix(string(data), "\ufeff"), "\n"), "\r")
	if key == "" || strings.ContainsFunc(key, func(r rune) bool { return unicode.IsSpace(r) || unicode.IsControl(r) }) {
		return "", invalid
	}
	return key, nil
}

func isModerationLoopback(host string) bool {
	if host == "localhost" {
		return true
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}
