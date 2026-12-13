package conf

import (
	"errors"
	"io"
	"net/netip"
	"net/url"
	"os"
	"regexp"
	"strconv"
	"strings"
)

const GitHubOAuthCallbackPath = "/v1/auth/github/callback"

const maxGitHubClientSecretFileSize = 4096

var githubClientIDPattern = regexp.MustCompile(`^[A-Za-z0-9_-]{1,128}$`)

type GitHubOAuthConf struct {
	Enabled          bool   `mapstructure:"enabled"`
	ClientID         string `mapstructure:"client_id"`
	CallbackURL      string `mapstructure:"callback_url"`
	ClientSecretFile string `mapstructure:"client_secret_file"`
	ClientSecret     string `mapstructure:"-" json:"-"`
}

var GitHubOAuthSetting = &GitHubOAuthConf{}

func ValidateGitHubOAuthClientID(value string) error {
	if value != "" && !githubClientIDPattern.MatchString(value) {
		return errors.New("github_oauth.client_id must be a valid GitHub OAuth Client ID")
	}
	return nil
}

func ValidateGitHubOAuthCallbackURL(value string) error {
	if value == "" {
		return nil
	}
	invalid := errors.New("github_oauth.callback_url must be an exact HTTPS URL ending in " + GitHubOAuthCallbackPath + " (HTTP loopback is allowed)")
	if len(value) > 512 || strings.ContainsAny(value, "*#") {
		return invalid
	}
	parsed, err := url.Parse(value)
	if err != nil || parsed.Hostname() == "" || strings.HasSuffix(parsed.Host, ":") || parsed.User != nil || parsed.Opaque != "" ||
		parsed.EscapedPath() != GitHubOAuthCallbackPath || parsed.RawQuery != "" || parsed.ForceQuery {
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
		return errors.New("github_oauth requires client_id, callback_url and client_secret_file")
	}
	if err := ValidateGitHubOAuthClientID(c.ClientID); err != nil {
		return err
	}
	if err := ValidateGitHubOAuthCallbackURL(c.CallbackURL); err != nil {
		return err
	}
	fileError := errors.New("github_oauth.client_secret_file must be a readable text file containing one client secret")
	info, err := os.Stat(path)
	if err != nil || !info.Mode().IsRegular() || info.Size() > maxGitHubClientSecretFileSize {
		return fileError
	}
	file, err := os.Open(path)
	if err != nil {
		return fileError
	}
	defer file.Close()
	data, err := io.ReadAll(io.LimitReader(file, maxGitHubClientSecretFileSize+1))
	if err != nil || len(data) > maxGitHubClientSecretFileSize {
		return fileError
	}
	secret := strings.TrimSpace(strings.TrimPrefix(string(data), "\ufeff"))
	if secret == "" || strings.IndexFunc(secret, func(ch rune) bool { return ch < '!' || ch > '~' }) >= 0 {
		return fileError
	}
	c.ClientSecret = secret
	return nil
}
