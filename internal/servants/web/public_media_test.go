package web

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/BZYA-Community/WebsiteCore/internal/core"
	"github.com/gin-gonic/gin"
)

type publicMediaSigner struct {
	core.ObjectStorageService
	requests int
	key      string
	expiry   int64
	output   string
}

func (s *publicMediaSigner) SignURL(key string, expiry int64) (string, error) {
	s.requests++
	s.key, s.expiry = key, expiry
	return s.output, nil
}

func TestPublicMediaRedirectNeverSignsRestrictedKeys(t *testing.T) {
	r := gin.New()
	s := &publicMediaSigner{output: "https://oss.example.test/image?Signature=fake"}
	r.GET("/media/:token", publicMediaRedirect(s, func(token string) (string, bool) {
		switch token {
		case "public":
			return "public/image/a.png", true
		case "restricted":
			return "attachment/course/a.mp4", true
		case "bad":
			return "public/image/../secret.png", true
		default:
			return "", false
		}
	}))
	for _, token := range []string{"restricted", "bad", "unknown"} {
		w := httptest.NewRecorder()
		r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/media/"+token, nil))
		if w.Code != http.StatusNotFound || s.requests != 0 {
			t.Fatalf("%s: code=%d calls=%d", token, w.Code, s.requests)
		}
	}
	for i := 0; i < 2; i++ {
		w := httptest.NewRecorder()
		r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/media/public", nil))
		if w.Code != http.StatusTemporaryRedirect || w.Header().Get("Location") != s.output ||
			w.Header().Get("Cache-Control") != "private, no-store" ||
			s.key != "public/image/a.png" || s.expiry != 300 || s.requests != i+1 {
			t.Fatalf("bad redirect: %v %#v", w, s)
		}
	}
	s.output = "http://oss.example.test/image?Signature=fake"
	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/media/public", nil))
	if w.Code != http.StatusBadGateway || w.Header().Get("Location") != "" {
		t.Fatalf("insecure redirect: %v", w)
	}
}

func TestCommunityDownloadIsolatedFromCourseKeys(t *testing.T) {
	if !communityDownloadKey("attachment/aa/bb/file.zip") {
		t.Fatal("rejected community attachment")
	}
	for _, key := range []string{"attachment/course/private.mp4", "attachment/../public/file.zip",
		"attachment", "https://other.example.test/attachment/xx", "attachment/%2f/private.zip"} {
		if communityDownloadKey(key) {
			t.Fatalf("accepted restricted or malformed key %q", key)
		}
	}
}
