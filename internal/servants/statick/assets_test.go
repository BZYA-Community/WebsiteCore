package statick

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"testing/fstest"
)

func TestAssetHandler(t *testing.T) {
	handler, err := newAssetHandler(http.FS(fstest.MapFS{
		"index.html":         {Data: []byte("<!doctype html>page")},
		"assets/app-1.js":    {Data: []byte("plain script")},
		"assets/app-1.js.br": {Data: []byte("brotli")},
		"assets/app-1.js.gz": {Data: []byte("gzipped")},
		"assets/only.css":    {Data: []byte("body{}")},
	}))
	if err != nil {
		t.Fatal(err)
	}
	get := func(target string, headers map[string]string) *httptest.ResponseRecorder {
		request := httptest.NewRequest(http.MethodGet, target, nil)
		for key, value := range headers {
			request.Header.Set(key, value)
		}
		recorder := httptest.NewRecorder()
		handler.ServeHTTP(recorder, request)
		return recorder
	}
	for _, test := range []struct {
		name, target, accept, body, encoding, cache, kind string
		status                                            int
	}{
		{"brotli preferred", "/assets/app-1.js", "gzip, deflate, br", "brotli", "br", "public, max-age=31536000, immutable", "text/javascript; charset=utf-8", 200},
		{"gzip", "/assets/app-1.js", "gzip", "gzipped", "gzip", "public, max-age=31536000, immutable", "text/javascript; charset=utf-8", 200},
		{"refused brotli", "/assets/app-1.js", "br;q=0, gzip;q=0.5", "gzipped", "gzip", "public, max-age=31536000, immutable", "text/javascript; charset=utf-8", 200},
		{"identity", "/assets/app-1.js", "", "plain script", "", "public, max-age=31536000, immutable", "text/javascript; charset=utf-8", 200},
		{"no twin", "/assets/only.css", "br", "body{}", "", "public, max-age=31536000, immutable", "text/css; charset=utf-8", 200},
		{"page", "/", "br", "<!doctype html>page", "", "no-cache", "text/html; charset=utf-8", 200},
		{"twin is not an address", "/assets/app-1.js.br", "br", "404 page not found\n", "", "", "", 404},
		{"directory", "/assets", "", "404 page not found\n", "", "", "", 404},
		{"escape", "/assets/../../index.html", "", "<!doctype html>page", "", "no-cache", "", 200},
	} {
		t.Run(test.name, func(t *testing.T) {
			got := get(test.target, map[string]string{"Accept-Encoding": test.accept})
			if got.Code != test.status || got.Body.String() != test.body || got.Header().Get("Content-Encoding") != test.encoding || got.Header().Get("Cache-Control") != test.cache {
				t.Fatalf("got %d %q encoding=%q cache=%q", got.Code, got.Body.String(), got.Header().Get("Content-Encoding"), got.Header().Get("Cache-Control"))
			}
			if test.kind != "" && got.Header().Get("Content-Type") != test.kind {
				t.Fatalf("content type %q", got.Header().Get("Content-Type"))
			}
		})
	}
	first := get("/", nil)
	if again := get("/", map[string]string{"If-None-Match": first.Header().Get("ETag")}); first.Header().Get("ETag") == "" || again.Code != http.StatusNotModified {
		t.Fatalf("revalidation: etag=%q status=%d", first.Header().Get("ETag"), again.Code)
	}
	if vary := get("/assets/app-1.js", nil).Header().Get("Vary"); vary != "Accept-Encoding" {
		t.Fatalf("Vary = %q", vary)
	}
}
