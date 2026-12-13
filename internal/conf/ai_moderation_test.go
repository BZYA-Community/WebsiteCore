package conf

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestModerationAPIKeyFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "moderation-key")
	settings := AIModeration{Enabled: true, APIURL: "https://model.example.test/v1/chat/completions",
		APIKeyFile: path, APIKeyEnv: "WEBSITECORE_MODEL_TEST_ENV", Models: []string{"vision-fixture"}}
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
				if err := os.WriteFile(path, []byte(test.contents), 0600); err != nil {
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
