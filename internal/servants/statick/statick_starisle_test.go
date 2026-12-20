//go:build starisle && !(slim && embed)

package statick

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestStarisleEmbeddedClient(t *testing.T) {
	engine := gin.New()
	RegisterWebStatick(engine)
	request := func(method, path string) *httptest.ResponseRecorder {
		t.Helper()
		w := httptest.NewRecorder()
		engine.ServeHTTP(w, httptest.NewRequest(method, path, nil))
		return w
	}
	index := request("GET", "/")
	for _, marker := range []string{`name="starisle-source" content="service"`, "./app.css", "./app.js", `href="./favicon.ico"`, `href="./apple-touch-icon.png"`} {
		if !bytes.Contains(index.Body.Bytes(), []byte(marker)) {
			t.Fatalf("missing service entry %q", marker)
		}
	}
	for _, path := range []string{"/", "/app.js", "/app.css", "/NOTICES.txt", "/favicon.ico", "/apple-touch-icon.png"} {
		body := request("GET", path)
		head := request("HEAD", path)
		if body.Code != http.StatusOK || body.Body.Len() == 0 || head.Code != http.StatusOK || head.Body.Len() != 0 ||
			body.Header().Get("Cache-Control") != "no-cache" || body.Header().Get("Content-Type") == "" {
			t.Errorf("bad GET/HEAD for %s: %d/%d", path, body.Code, head.Code)
		}
	}
	for path, magic := range map[string][]byte{
		"/favicon.ico":          {0, 0, 1, 0},
		"/apple-touch-icon.png": {0x89, 'P', 'N', 'G'},
	} {
		w := request("GET", path)
		if !bytes.HasPrefix(w.Body.Bytes(), magic) || !strings.HasPrefix(w.Header().Get("Content-Type"), "image/") {
			t.Errorf("invalid Starisle icon at %s", path)
		}
	}
	for _, path := range []string{"/src/main.ts", "/service-dist/app.js", "/app.js.map", "/v1/private"} {
		if request("GET", path).Code != http.StatusNotFound {
			t.Errorf("not a public frontend route: %s", path)
		}
	}
}
