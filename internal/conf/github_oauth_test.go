package conf

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestGitHubOAuthCallbackURL(t *testing.T) {
	for _, origin := range []string{"https://forum.example.com", "http://127.0.0.1:8008", "http://[::1]:8008"} {
		if err := ValidateGitHubOAuthCallbackURL(origin + GitHubOAuthCallbackPath); err != nil {
			t.Error(err)
		}
	}
	for _, value := range []string{
		"http://forum.example.com" + GitHubOAuthCallbackPath,
		"https://*.example.com" + GitHubOAuthCallbackPath,
		"https://user@forum.example.com" + GitHubOAuthCallbackPath,
		"https://forum.example.com:70000" + GitHubOAuthCallbackPath,
		"https://forum.example.com:" + GitHubOAuthCallbackPath,
		"https://forum.example.com" + GitHubOAuthCallbackPath + "?next=evil",
		"https://forum.example.com" + GitHubOAuthCallbackPath + "#",
		"https://forum.example.com/v1/auth/github/%63allback",
		"//forum.example.com" + GitHubOAuthCallbackPath,
	} {
		if err := ValidateGitHubOAuthCallbackURL(value); err == nil {
			t.Errorf("accepted callback %q", value)
		}
	}
}

func TestGitHubOAuthReadsOnlyTheSecretFile(t *testing.T) {
	file := filepath.Join(t.TempDir(), "test-client-secret")
	config := GitHubOAuthConf{Enabled: true, ClientID: "synthetic-client", CallbackURL: "https://forum.example.com" + GitHubOAuthCallbackPath, ClientSecretFile: file, ClientSecret: "stale"}
	if err := config.LoadClientSecret(); err == nil || strings.Contains(err.Error(), file) || config.ClientSecret != "" {
		t.Fatal("missing secret must fail closed without exposing the path")
	}
	for _, contents := range []string{"\n", "one\ntwo", strings.Repeat("a", maxGitHubClientSecretFileSize+1)} {
		if err := os.WriteFile(file, []byte(contents), 0o600); err != nil {
			t.Fatal(err)
		}
		if err := config.LoadClientSecret(); err == nil || config.ClientSecret != "" {
			t.Fatal("invalid secret file must leave the feature unavailable")
		}
	}
	if err := os.WriteFile(file, []byte("\ufeffsynthetic-secret\r\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := config.LoadClientSecret(); err != nil || config.ClientSecret != "synthetic-secret" {
		t.Fatal("could not read the single line secret")
	}
	config.Enabled = false
	if err := config.LoadClientSecret(); err != nil || config.ClientSecret != "" {
		t.Fatal("disabled GitHub OAuth must clear the in-memory secret")
	}
}
