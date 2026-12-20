package accountsecurity

import (
	"crypto/rand"
	"net"
	"net/http"
	"strconv"
	"strings"
	"time"
)

// Keep the JWT in an HttpOnly cookie. A tab must also present the public
// session tag it started with. Cookies alone never authorize API requests,
// and an old tab cannot operate on a newly signed-in account.
func browserCookie(r *http.Request) *http.Cookie {
	host, port, err := net.SplitHostPort(r.Host)
	if err != nil {
		host = r.Host
	}
	cookie := &http.Cookie{
		Name: "__Host-starisle", Path: "/", Secure: true,
		HttpOnly: true, SameSite: http.SameSiteLaxMode,
	}
	// The development server uses plain HTTP only on loopback.
	if r.TLS == nil && (host == "localhost" || host == "127.0.0.1" || host == "::1") {
		cookie.Name = "starisle-local-" + port
		cookie.Path, cookie.Secure = "/v1/", false
	}
	return cookie
}

func sameOrigin(r *http.Request, secure bool) bool {
	if site := r.Header.Get("Sec-Fetch-Site"); site != "" && site != "same-origin" {
		return false
	}
	origin := r.Header.Get("Origin")
	if origin == "" && (r.Method == http.MethodGet || r.Method == http.MethodHead) {
		return true
	}
	scheme := "https://"
	if !secure {
		scheme = "http://"
	}
	return strings.EqualFold(origin, scheme+r.Host)
}

func StartBrowserSession(w http.ResponseWriter, r *http.Request, uid int64, expires time.Time, remember bool) string {
	cookie := browserCookie(r)
	token, bearer := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
	if !bearer || token == "" || !sameOrigin(r, cookie.Secure) || time.Until(expires) <= 0 {
		return ""
	}
	tag := strconv.FormatInt(uid, 10) + "." + rand.Text()
	cookie.Value = tag + ":" + token
	if remember {
		// Never renew the original signed expiry by opening another tab.
		cookie.Expires = expires.UTC()
	}
	http.SetCookie(w, cookie)
	return tag
}

func BrowserToken(r *http.Request) string {
	tag, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Session ")
	if !ok || tag == "" {
		return ""
	}
	cookie := browserCookie(r)
	if !sameOrigin(r, cookie.Secure) {
		return ""
	}
	stored, err := r.Cookie(cookie.Name)
	if err != nil {
		return ""
	}
	id, token, ok := strings.Cut(stored.Value, ":")
	if !ok || tag != id {
		return ""
	}
	return token
}

// A delayed logout must not clear a different session. Expired JWTs can
// still be removed without authenticating or accessing any user data.
func EndBrowserSession(w http.ResponseWriter, r *http.Request) {
	if BrowserToken(r) == "" {
		return
	}
	cookie := browserCookie(r)
	cookie.MaxAge = -1
	cookie.Expires = time.Unix(1, 0).UTC()
	http.SetCookie(w, cookie)
}
