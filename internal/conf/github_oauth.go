package conf

import (
	"errors"
	"fmt"
	"io"
	"net/netip"
	"net/url"
	"os"
	"regexp"
	"strconv"
	"strings"
)

const GitHubOAuthCallbackPath = "/v1/auth/github/callback"
const CodebergOAuthCallbackPath = "/v1/auth/codeberg/callback"

const maxOAuthClientSecretFileSize = 4096

var oauthClientIDPattern = regexp.MustCompile(`^[A-Za-z0-9_-]{1,128}$`)

type GitHubOAuthConf struct {
	Enabled          bool   `mapstructure:"enabled"`
	ClientID         string `mapstructure:"client_id"`
	CallbackURL      string `mapstructure:"callback_url"`
	ClientSecretFile string `mapstructure:"client_secret_file"`
	ClientSecret     string `mapstructure:"-" json:"-"`
}

var GitHubOAuthSetting = &GitHubOAuthConf{}

type CodebergOAuthConf GitHubOAuthConf

var CodebergOAuthSetting = &CodebergOAuthConf{}

func ValidateGitHubOAuthClientID(value string) error {
	if value != "" && !oauthClientIDPattern.MatchString(value) {
		return errors.New("github_oauth.client_id must be a valid GitHub OAuth Client ID")
	}
	return nil
}

func ValidateGitHubOAuthCallbackURL(value string) error {
	return validateOAuthCallbackURL(value, "github_oauth", GitHubOAuthCallbackPath)
}

func validateOAuthCallbackURL(value, setting, callbackPath string) error {
	if value == "" {
		return nil
	}
	invalid := fmt.Errorf("%s.callback_url must be an exact HTTPS URL ending in %s (HTTP loopback is allowed)", setting, callbackPath)
	if len(value) > 512 || strings.ContainsAny(value, "*#") {
		return invalid
	}
	parsed, err := url.Parse(value)
	if err != nil || parsed.Hostname() == "" || strings.HasSuffix(parsed.Host, ":") || parsed.User != nil || parsed.Opaque != "" ||
		parsed.EscapedPath() != callbackPath || parsed.RawQuery != "" || parsed.ForceQuery {
		return invalid
	}
	if port := parsed.Port(); port != "" {
		if number, err := strconv.ParseUint(port, 10, 16); err != nil || number == 0 {
			return invalid
		}
	}
	if parsed.Scheme == "https" {
		return nil
	}
	address, err := netip.ParseAddr(parsed.Hostname())
	if parsed.Scheme == "http" && (strings.EqualFold(parsed.Hostname(), "localhost") || err == nil && address.IsLoopback() && address.Zone() == "") {
		return nil
	}
	return invalid
}

// LoadClientSecret runs after the restart-required administrator overrides are applied.
// Error messages deliberately omit the configured path and file contents.
func (c *GitHubOAuthConf) LoadClientSecret() error {
	return loadOAuthClientSecret(c, "github_oauth", GitHubOAuthCallbackPath)
}

func (c *CodebergOAuthConf) LoadClientSecret() error {
	return loadOAuthClientSecret((*GitHubOAuthConf)(c), "codeberg_oauth", CodebergOAuthCallbackPath)
}

func loadOAuthClientSecret(c *GitHubOAuthConf, setting, callbackPath string) error {
	if c == nil {
		return nil
	}
	c.ClientSecret = ""
	if !c.Enabled {
		return nil
	}
	c.ClientID, c.CallbackURL = strings.TrimSpace(c.ClientID), strings.TrimSpace(c.CallbackURL)
	path := strings.TrimSpace(c.ClientSecretFile)
	if c.ClientID == "" || c.CallbackURL == "" || path == "" {
		return fmt.Errorf("%s requires client_id, callback_url and client_secret_file", setting)
	}
	if !oauthClientIDPattern.MatchString(c.ClientID) {
		return fmt.Errorf("%s.client_id is invalid", setting)
	}
	if err := validateOAuthCallbackURL(c.CallbackURL, setting, callbackPath); err != nil {
		return err
	}
	fileError := fmt.Errorf("%s.client_secret_file must be a readable text file containing one client secret", setting)
	info, err := os.Stat(path)
	if err != nil || !info.Mode().IsRegular() || info.Size() > maxOAuthClientSecretFileSize {
		return fileError
	}
	file, err := os.Open(path)
	if err != nil {
		return fileError
	}
	defer file.Close()
	data, err := io.ReadAll(io.LimitReader(file, maxOAuthClientSecretFileSize+1))
	if err != nil || len(data) > maxOAuthClientSecretFileSize {
		return fileError
	}
	secret := strings.TrimSpace(strings.TrimPrefix(string(data), "\ufeff"))
	if secret == "" || strings.IndexFunc(secret, func(ch rune) bool { return ch < '!' || ch > '~' }) >= 0 {
		return fileError
	}
	c.ClientSecret = secret
	return nil
}
