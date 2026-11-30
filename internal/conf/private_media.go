package conf

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"fmt"
	"net/url"
	"regexp"
	"strings"

	"github.com/alimy/tryst/cfg"
)

const PublicMediaPath = "/v1/media/object/"

var publicMediaKeyPattern = regexp.MustCompile(`^(public/(avatar|image|video)|image)/[A-Za-z0-9_./-]+$`)

func PublicMediaKey(key string) bool {
	if len(key) > 1023 || !publicMediaKeyPattern.MatchString(key) {
		return false
	}
	for _, segment := range strings.Split(key, "/") {
		if segment == "" || segment == "." || segment == ".." {
			return false
		}
	}
	return true
}

func PrivateMediaEnabled() bool {
	return AliOSSSetting != nil && AliOSSSetting.MediaBaseURL != "" && cfg.If("AliOSS")
}

func validatePrivateMedia() error {
	if AliOSSSetting == nil {
		return nil
	}
	origin := AliOSSSetting.MediaBaseURL
	if origin != "" {
		if !cfg.If("AliOSS") || !httpsOrigin(origin) {
			return fmt.Errorf("AliOSS.media_base_url must be an HTTPS site origin with AliOSS enabled")
		}
		if AliOSSSetting.DownloadEndpoint == "" {
			return fmt.Errorf("AliOSS.download_endpoint required with media_base_url")
		}
	}
	if endpoint := AliOSSSetting.DownloadEndpoint; endpoint != "" {
		if !httpsOrigin(endpoint) {
			return fmt.Errorf("AliOSS.download_endpoint must be an HTTPS public OSS regional endpoint")
		}
		u, _ := url.Parse(endpoint)
		if strings.Contains(strings.ToLower(u.Hostname()), "-internal.") {
			return fmt.Errorf("AliOSS.download_endpoint must be reachable by browsers, not internal")
		}
	}
	return nil
}

func httpsOrigin(raw string) bool {
	u, err := url.ParseRequestURI(raw)
	return err == nil && u.Scheme == "https" && u.Hostname() != "" && u.User == nil &&
		u.Path == "" && u.RawQuery == "" && !strings.ContainsAny(raw, "?#%\\")
}

// PublicMediaURL provides a stable site URL only for historically public object
// namespaces. Protected attachments must keep using their resource-specific APIs.
func PublicMediaURL(key string) string {
	if !PrivateMediaEnabled() || !PublicMediaKey(key) {
		return ""
	}
	return AliOSSSetting.MediaBaseURL + PublicMediaPath + publicMediaToken(key, JWTSetting.Secret)
}

func PrivateMediaObjectKey(raw string) (string, bool) {
	if !PrivateMediaEnabled() {
		return "", false
	}
	prefix := AliOSSSetting.MediaBaseURL + PublicMediaPath
	if !strings.HasPrefix(raw, prefix) {
		return "", false
	}
	return PublicMediaTokenKey(strings.TrimPrefix(raw, prefix))
}

func PublicMediaTokenKey(token string) (string, bool) {
	if !PrivateMediaEnabled() {
		return "", false
	}
	return publicMediaTokenKey(token, JWTSetting.Secret)
}

func publicMediaToken(key, secret string) string {
	mac := hmac.New(sha256.New, []byte(secret))
	_, _ = mac.Write([]byte("websitecore/public-oss-media/v1\x00" + key))
	return base64.RawURLEncoding.EncodeToString([]byte(key)) + "." + base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
}

func publicMediaTokenKey(token, secret string) (string, bool) {
	if len(token) > 1450 || secret == "" {
		return "", false
	}
	payload, _, ok := strings.Cut(token, ".")
	if !ok {
		return "", false
	}
	raw, err := base64.RawURLEncoding.Strict().DecodeString(payload)
	key := string(raw)
	if err != nil || !PublicMediaKey(key) || !hmac.Equal([]byte(token), []byte(publicMediaToken(key, secret))) {
		return "", false
	}
	return key, true
}
