//go:build starisle && !(slim && embed)

package statick

import (
	"bytes"
	"encoding/json"
	"fmt"
	"image/png"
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
	for _, marker := range []string{`name="starisle-source" content="service"`, "./app.css", "./app.js", `href="./favicon.ico?v=`, `href="./apple-touch-icon.png?v=`, `href="./icon.svg?v=`, `rel="manifest" href="./manifest.json"`} {
		if !bytes.Contains(index.Body.Bytes(), []byte(marker)) {
			t.Fatalf("missing service entry %q", marker)
		}
	}
	for _, path := range []string{"/", "/app.js", "/app.css", "/NOTICES.txt", "/favicon.ico", "/apple-touch-icon.png", "/icon.svg",
		"/logo.png", "/manifest.json", "/sw.js", "/icons/favicon-96x96.png", "/icons/apple-touch-icon.png",
		"/icons/web-app-manifest-192x192.png", "/icons/web-app-manifest-512x512.png",
	} {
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
	manifest := request("GET", "/manifest.json")
	var app struct {
		ID, Name, Scope, Display string
		Start                    string `json:"start_url"`
		Icons                    []struct{ Src, Sizes, Type string }
	}
	if manifest.Header().Get("Content-Type") != "application/manifest+json" ||
		json.Unmarshal(manifest.Body.Bytes(), &app) != nil ||
		!strings.Contains(app.Name, "Starisle") || app.ID != "/" || app.Scope != "/" ||
		app.Start != "/" || app.Display != "standalone" || len(app.Icons) != 3 {
		t.Fatal("invalid Starisle manifest")
	}
	sizes := map[string]bool{"any": true, "192x192": true, "512x512": true}
	for _, icon := range app.Icons {
		resp := request("GET", icon.Src)
		if !sizes[icon.Sizes] || !strings.Contains(icon.Src, "?v=") || resp.Code != 200 ||
			!strings.HasPrefix(resp.Header().Get("Content-Type"), icon.Type) {
			t.Fatalf("bad install icon %s", icon.Src)
		}
		delete(sizes, icon.Sizes)
		if icon.Type == "image/png" {
			cfg, err := png.DecodeConfig(resp.Body)
			if err != nil || fmt.Sprintf("%dx%d", cfg.Width, cfg.Height) != icon.Sizes {
				t.Errorf("incorrect icon dimensions: %s", icon.Src)
			}
		}
	}
	if !bytes.Equal(request("GET", "/icons/apple-touch-icon.png").Body.Bytes(), request("GET", "/apple-touch-icon.png").Body.Bytes()) {
		t.Fatal("legacy touch icon differs from the current one")
	}
	for _, path := range []string{"/icons/", "/art/icon.svg", "/icons/app.js", "/src/main.ts", "/service-dist/app.js", "/app.js.map", "/v1/private"} {
		if request("GET", path).Code != http.StatusNotFound {
			t.Errorf("not a public frontend route: %s", path)
		}
	}
}
