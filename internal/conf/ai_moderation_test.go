package conf

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestModerationAPIKeyFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "moderation-key")
	settings := AIModeration{
		Enabled: true, APIURL: "https://model.example.test/v1/chat/completions",
		APIKeyFile: path, APIKeyEnv: "WEBSITECORE_MODEL_TEST_ENV", Models: []string{"vision-fixture"},
	}
	t.Setenv(settings.APIKeyEnv, "environment-test-key")
	for _, test := range []struct {
		name, contents string
		ok             bool
	}{
		{name: "missing"},
		{name: "line ending", contents: "file-test-key\r\n", ok: true},
		{name: "two lines", contents: "first-test-key\nsecond-test-key\n"},
		{name: "contains whitespace", contents: "not a single key\n"},
		{name: "too long", contents: strings.Repeat("a", maxModerationAPIKeyBytes+1)},
	} {
		t.Run(test.name, func(t *testing.T) {
			if test.contents != "" {
				if err := os.WriteFile(path, []byte(test.contents), 0o600); err != nil {
					t.Fatal(err)
				}
			}
			err := settings.Validate()
			if test.ok {
				if err != nil || settings.Key() != "file-test-key" {
					t.Fatal("file credential did not take precedence")
				}
			} else if err == nil || strings.Contains(err.Error(), path) || settings.Key() != "" {
				t.Fatal("invalid file did not fail without exposing its path or falling back to the environment")
			}
		})
	}
	settings.APIKey = "inline-test-key"
	if err := settings.Validate(); err == nil {
		t.Fatal("two explicit credentials were accepted")
	}
	settings.APIKeyFile = ""
	if err := settings.Validate(); err != nil || settings.Key() != "inline-test-key" {
		t.Fatal("existing inline credential no longer works")
	}
}

func TestScopedPublicationPolicy(t *testing.T) {
	previous := AIModerationSetting
	t.Cleanup(func() { AIModerationSetting = previous })
	for _, tc := range []struct {
		name, mode                             string
		global, auth, invalid, require, worker bool
	}{
		{name: "omitted mode holds new works", require: true},
		{name: "preview never contacts provider", mode: "queue", auth: true, require: true},
		{name: "unknown mode", mode: "automatic", invalid: true},
		{name: "legacy requires explicit choice", mode: "legacy"},
		{name: "worker needs key", mode: "auto", invalid: true},
		{name: "scoped worker preserves manual review", mode: "auto", auth: true, require: true, worker: true},
		{name: "global wins over legacy", mode: "legacy", global: true, auth: true, require: true, worker: true},
		{name: "global needs key", mode: "queue", global: true, invalid: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			cfg := &AIModeration{Enabled: tc.global, Publications: tc.mode, APIURL: "https://moderator.invalid/v1/chat/completions", Models: []string{"vision-test"}}
			if tc.auth {
				cfg.APIKey = "fixture-only"
			}
			AIModerationSetting = cfg
			err := cfg.Validate()
			if (err != nil) != tc.invalid {
				t.Fatalf("validation error: %v", err)
			}
			if tc.invalid {
				return
			}
			if AIModerationEnabled() != tc.global || PublicationAIRequired() != tc.require || AIWorkerEnabled() != tc.worker {
				t.Fatalf("global=%v required=%v worker=%v", AIModerationEnabled(), PublicationAIRequired(), AIWorkerEnabled())
			}
		})
	}
}

// Existing deployments may have enabled global review before the scoped
// discussion setting existed. Exercise the same YAML overlay as startup.
func TestExistingModerationConfigOverlay(t *testing.T) {
	for _, tc := range []struct {
		name                   string
		override               string
		enabled, conversations bool
	}{
		{"manual discussions", "enabled: false", false, false},
		{"existing global policy", "enabled: true", true, false},
		{"scoped review", "enabled: false\n  publications: auto\n  conversations: true", false, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Chdir(t.TempDir())
			t.Setenv("WEBSITECORE_AI_MODERATION_KEY", "test-only")
			if err := os.WriteFile("config.yaml", []byte("ai_moderation:\n  "+tc.override+"\n"), 0o600); err != nil {
				t.Fatal(err)
			}
			vp, err := newViper()
			if err != nil {
				t.Fatal(err)
			}
			var cfg AIModeration
			if err := vp.UnmarshalKey("ai_moderation", &cfg); err != nil {
				t.Fatal(err)
			}
			if err := cfg.Validate(); err != nil {
				t.Fatal(err)
			}
			if cfg.Enabled != tc.enabled || cfg.Conversations != tc.conversations || (!tc.conversations && cfg.Publications != "queue") {
				t.Fatal("unexpected moderation scope after merging config")
			}
		})
	}
}
