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
type browserScope struct {
	name, path, origin string
}

func sessionScope(r *http.Request) browserScope {
	host, port, err := net.SplitHostPort(r.Host)
	if err != nil {
		host = r.Host
	}
	// The loopback development server has a different origin and path,
	// but uses the same Secure and HttpOnly attributes as production.
	if r.TLS == nil && (host == "localhost" || host == "127.0.0.1" || host == "::1") {
		return browserScope{"starisle-local-" + port, "/v1/", "http://" + r.Host}
	}
	return browserScope{"__Host-starisle", "/", "https://" + r.Host}
}

func (s browserScope) sameOrigin(r *http.Request) bool {
	if site := r.Header.Get("Sec-Fetch-Site"); site != "" && site != "same-origin" {
		return false
	}
	origin := r.Header.Get("Origin")
	if origin == "" && (r.Method == http.MethodGet || r.Method == http.MethodHead) {
		return true
	}
	return strings.EqualFold(origin, s.origin)
}

func (s browserScope) setCookie(w http.ResponseWriter, value string, expires time.Time) {
	maxAge := 0
	if value == "" {
		maxAge = -1
	}
	http.SetCookie(w, &http.Cookie{
		Name: s.name, Path: s.path, Value: value, Expires: expires, MaxAge: maxAge,
		HttpOnly: true, Secure: true, SameSite: http.SameSiteLaxMode,
	})
}

// StartBrowserSession accepts the login that the JWT middleware just verified.
func StartBrowserSession(w http.ResponseWriter, r *http.Request, uid int64, expires time.Time, remember bool) string {
	scope := sessionScope(r)
	token, bearer := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
	if uid <= 0 || !bearer || token == "" || !scope.sameOrigin(r) || time.Until(expires) <= 0 {
		return ""
	}
	tag := strconv.FormatInt(uid, 10) + "." + rand.Text()
	// A persistent cookie keeps the original signed expiry without renewing it.
	if !remember {
		expires = time.Time{}
	}
	scope.setCookie(w, tag+":"+token, expires.UTC())
	return tag
}

// BrowserToken returns the matching credential for normal JWT validation.
func BrowserToken(r *http.Request) string {
	tag, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Session ")
	if !ok || tag == "" {
		return ""
	}
	scope := sessionScope(r)
	if !scope.sameOrigin(r) {
		return ""
	}
	stored, err := r.Cookie(scope.name)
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
	sessionScope(r).setCookie(w, "", time.Unix(1, 0).UTC())
}
