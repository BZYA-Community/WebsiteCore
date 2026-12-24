package accountsecurity

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestBrowserSessionLifetime(t *testing.T) {
	for _, tc := range []struct {
		name, origin, cookie, path string
		remember                   bool
	}{
		{"session", "https://starisle.test", "__Host-starisle", "/", false},
		{"persistent", "https://starisle.test", "__Host-starisle", "/", true},
		{"localhost", "http://localhost:4174", "starisle-local-4174", "/v1/", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			expires := time.Now().Add(time.Hour).Truncate(time.Second)
			req := httptest.NewRequest(http.MethodPost, tc.origin+"/v1/auth/session", nil)
			req.Header.Set("Origin", tc.origin)
			req.Header.Set("Authorization", "Bearer fixture")
			w := httptest.NewRecorder()
			tag := StartBrowserSession(w, req, 12, expires, tc.remember)
			cookies := w.Result().Cookies()
			if len(cookies) != 1 || !strings.HasPrefix(tag, "12.") || strings.Contains(tag, "fixture") {
				t.Fatal("expected a public tag and one cookie")
			}
			c := cookies[0]
			if c.Name != tc.cookie || c.Path != tc.path || c.Domain != "" || !c.Secure || !c.HttpOnly || c.SameSite != http.SameSiteLaxMode {
				t.Fatal("incorrect browser session scope")
			}
			if tc.remember && !c.Expires.Equal(expires) || !tc.remember && (!c.Expires.IsZero() || c.MaxAge != 0) {
				t.Fatal("incorrect session expiry")
			}
			read := httptest.NewRequest(http.MethodGet, tc.origin+"/v1/identity", nil)
			read.AddCookie(c)
			if BrowserToken(read) != "" {
				t.Fatal("cookie alone must not authorize an API request")
			}
			read.Header.Set("Authorization", "Session "+tag)
			if BrowserToken(read) != "fixture" {
				t.Fatal("could not resume the tab")
			}
			logout := httptest.NewRequest(http.MethodPost, tc.origin+"/v1/auth/session/logout", nil)
			logout.AddCookie(c)
			logout.Header.Set("Origin", tc.origin)
			logout.Header.Set("Authorization", "Session 12.previous")
			w = httptest.NewRecorder()
			EndBrowserSession(w, logout)
			if w.Header().Get("Set-Cookie") != "" || BrowserToken(logout) != "" {
				t.Fatal("a stale tab must not affect a new login")
			}
			logout.Header.Set("Authorization", "Session "+tag)
			EndBrowserSession(w, logout)
			cleared := w.Result().Cookies()
			if len(cleared) != 1 || cleared[0].Name != c.Name || cleared[0].Path != tc.path || cleared[0].MaxAge >= 0 || !cleared[0].Secure || !cleared[0].HttpOnly {
				t.Fatal("logout must expire the original cookie")
			}
		})
	}
}

func TestBrowserSessionOrigin(t *testing.T) {
	const origin = "https://starisle.test"
	for _, source := range []string{"", "null", "http://starisle.test", "https://other.starisle.test"} {
		req := httptest.NewRequest(http.MethodPost, origin+"/v1/auth/session", nil)
		req.Header.Set("Origin", source)
		req.Header.Set("Authorization", "Bearer fixture")
		w := httptest.NewRecorder()
		if StartBrowserSession(w, req, 1, time.Now().Add(time.Hour), true) != "" || w.Header().Get("Set-Cookie") != "" {
			t.Error("browser session exchange requires the exact origin")
		}
	}
	req := httptest.NewRequest(http.MethodPost, origin+"/v1/auth/session", nil)
	req.Header.Set("Origin", origin)
	req.Header.Set("Authorization", "Bearer fixture")
	w := httptest.NewRecorder()
	if StartBrowserSession(w, req, 1, time.Now().Add(-time.Second), true) != "" {
		t.Fatal("must not renew an expired login")
	}
	req.Header.Set("Sec-Fetch-Site", "same-site")
	if StartBrowserSession(w, req, 1, time.Now().Add(time.Hour), true) != "" {
		t.Fatal("same-site is not sufficient for a browser session")
	}
}
