package web

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto/rand"
	"encoding/json"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/BZYA-Community/WebsiteCore/internal/conf"
	"github.com/BZYA-Community/WebsiteCore/internal/core/ms"
	"github.com/gin-gonic/gin"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

type uiBundleFixtureFile struct {
	path    string
	content string
	mode    fs.FileMode
}

func uiBundleFixtureZip(t *testing.T, files ...uiBundleFixtureFile) []byte {
	t.Helper()
	var archive bytes.Buffer
	writer := zip.NewWriter(&archive)
	for _, file := range files {
		header := &zip.FileHeader{Name: file.path, Method: zip.Deflate}
		if file.mode != 0 {
			header.SetMode(file.mode)
		}
		output, err := writer.CreateHeader(header)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := output.Write([]byte(file.content)); err != nil {
			t.Fatal(err)
		}
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	return archive.Bytes()
}

func TestUIBundleArchive(t *testing.T) {
	home := uiBundleFixtureFile{
		path: "index.html", content: `<script type="module" crossorigin src="./assets/@前端.js"></script>
		<link rel="stylesheet" href="assets/theme.css?v=test">
		<img src="data:image/png;base64,AAAA" alt="">
		<a href="https://example.com">Site</a>`,
	}
	files := []uiBundleFixtureFile{
		home, {path: "assets/", mode: fs.ModeDir | 0755},
		{path: "assets/@前端.js", content: "document.body.append('ready')"},
		{path: "assets/theme.css", content: "p{margin:0}"},
	}
	assets, total, err := parseUIBundleZip(context.Background(), uiBundleFixtureZip(t, files...))
	if err != nil || len(assets) != 3 || total != len(files[0].content)+len(files[2].content)+len(files[3].content) {
		t.Fatalf("compiled archive rejected, got %d files, %d bytes, %v", len(assets), total, err)
	}
	for _, tc := range []struct {
		name  string
		files []uiBundleFixtureFile
	}{
		{"missing root home", []uiBundleFixtureFile{{path: "dist/index.html", content: "dist home"}}},
		{"empty home", []uiBundleFixtureFile{{path: "index.html", content: " "}}},
		{"unsafe asset name", []uiBundleFixtureFile{home, {path: "../data.js"}}},
		{"windows separator", []uiBundleFixtureFile{home, {path: "assets\\script.js"}}},
		{"escaped separator", []uiBundleFixtureFile{home, {path: "assets%2Fscript.js"}}},
		{"portable device name", []uiBundleFixtureFile{home, {path: "aux.js"}}},
		{"symlink", []uiBundleFixtureFile{home, {path: "inline.js", content: "target.js", mode: fs.ModeSymlink | 0777}}},
		{"duplicate entry", []uiBundleFixtureFile{home, home}},
		{"case-insensitive directory collision", []uiBundleFixtureFile{home, {path: "ASSETS/start.js"}, {path: "assets/end.js"}}},
		{"file-directory collision", []uiBundleFixtureFile{home, {path: "a.js"}, {path: "a.js/b.js"}}},
		{"unsupported extension", []uiBundleFixtureFile{home, {path: "module.php"}}},
		{"expanded asset limit", []uiBundleFixtureFile{home, {path: "oversized.txt", content: strings.Repeat("a", uiBundleAssetMax+1)}}},
		{"external script", []uiBundleFixtureFile{{path: "index.html", content: `<script src="https://example.com/script.js"></script>`}}},
		{"site-root stylesheet", []uiBundleFixtureFile{{path: "index.html", content: `<link rel="stylesheet" href="/assets/a.css">`}}},
		{"resource outside archive", []uiBundleFixtureFile{{path: "index.html", content: `<img src="../a.png">`}}},
		{"HTML base", []uiBundleFixtureFile{{path: "index.html", content: `<base href="./assets/">`}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if _, _, err := parseUIBundleZip(context.Background(), uiBundleFixtureZip(t, tc.files...)); err == nil {
				t.Fatal("archive unexpectedly accepted")
			}
		})
	}
}

func TestUIBundleCSP(t *testing.T) {
	policy := uiBundleContentSecurityPolicy([]string{
		"https://ui.example.org", "http://127.0.0.1:5173", "https://*.example.org",
		"http://external.example", "https://host.example;other", "https://good.example/path", "https://bad.example:65536",
	})
	if !strings.Contains(policy, "sandbox allow-scripts") || !strings.Contains(policy, "connect-src 'none'") ||
		!strings.HasSuffix(policy, "frame-ancestors 'self' https://ui.example.org http://127.0.0.1:5173") {
		t.Fatal("CSP permits untrusted origins or lost its sandbox")
	}
}

// Run against a disposable database. The test creates and removes an isolated schema.
func TestUIBundlePostgres(t *testing.T) {
	dsn := os.Getenv("WEBSITECORE_UI_BUNDLE_TEST_POSTGRES")
	if dsn == "" {
		t.Skip("disposable PostgreSQL URL is not configured")
	}
	config := &gorm.Config{Logger: logger.Default.LogMode(logger.Silent)}
	base, err := gorm.Open(postgres.Open(dsn), config)
	if err != nil {
		t.Fatal("could not open disposable PostgreSQL")
	}
	raw, err := base.DB()
	if err != nil {
		t.Fatal("could not open database handle")
	}
	t.Cleanup(func() { _ = raw.Close() })
	schema := "ui_bundle_bvt_" + strings.ToLower(rand.Text())
	if err := base.Exec("CREATE SCHEMA " + schema).Error; err != nil {
		t.Fatal("could not create disposable schema")
	}
	t.Cleanup(func() {
		if err := base.Exec("DROP SCHEMA " + schema + " CASCADE").Error; err != nil {
			t.Error("could not remove disposable schema")
		}
	})
	connection, err := url.Parse(dsn)
	if err != nil || connection.Scheme == "" {
		t.Fatal("PostgreSQL URL required")
	}
	parameters := connection.Query()
	parameters.Set("search_path", schema)
	connection.RawQuery = parameters.Encode()
	db, err := gorm.Open(postgres.Open(connection.String()), config)
	if err != nil {
		t.Fatal("could not open isolated schema")
	}
	socket, err := db.DB()
	if err != nil {
		t.Fatal("could not open isolated database handle")
	}
	t.Cleanup(func() { _ = socket.Close() })
	if err := db.Exec("CREATE TABLE p_user (id BIGINT PRIMARY KEY, status INT NOT NULL, is_del INT NOT NULL DEFAULT 0)").Error; err != nil {
		t.Fatal("could not create fixture accounts")
	}
	if err := db.Exec("INSERT INTO p_user (id, status) VALUES (1, ?), (2, ?)", ms.UserStatusNormal, ms.UserStatusNormal).Error; err != nil {
		t.Fatal("could not insert fixture accounts")
	}
	up, err := os.ReadFile(filepath.Join("..", "..", "..", "scripts", "migration", "postgres", "0048_user_ui_bundle.up.sql"))
	if err != nil {
		t.Fatal(err)
	}
	if err := db.Exec(string(up)).Error; err != nil {
		t.Fatal("could not apply the UI bundle migration")
	}
	service := &uiBundleService{db: db, csp: uiBundleCSP, inflight: make(chan struct{}, 2)}
	router := gin.New()
	router.GET(conf.UIBundleAssetPath+":id/*asset", service.serveAsset)
	router.HEAD(conf.UIBundleAssetPath+":id/*asset", service.serveAsset)
	owner := router.Group("/v1/user/ui-bundle", func(c *gin.Context) {
		uid := int64(1)
		if c.GetHeader("X-Test-Owner") == "other" {
			uid = 2
		}
		c.Set("USER", &ms.User{Model: &ms.Model{ID: uid}})
	})
	owner.GET("", securityHandler(service.ownerBundle))
	owner.PUT("", service.upload)
	owner.PUT("/preference", securityHandler(service.savePreference))
	owner.DELETE("", securityHandler(service.deleteBundle))
	call := func(method, path, owner, mime string, input []byte) *httptest.ResponseRecorder {
		request := httptest.NewRequest(method, path, bytes.NewReader(input))
		request.Header.Set("X-Test-Owner", owner)
		request.Header.Set("Content-Type", mime)
		response := httptest.NewRecorder()
		router.ServeHTTP(response, request)
		return response
	}
	const endpoint = "/v1/user/ui-bundle"
	metadata := func(response *httptest.ResponseRecorder) *uiBundleMetadata {
		t.Helper()
		var result struct {
			Data uiBundleResponse
		}
		if response.Code != http.StatusOK || json.Unmarshal(response.Body.Bytes(), &result) != nil {
			t.Fatalf("unexpected bundle response: HTTP %d, %s", response.Code, response.Body.String())
		}
		return result.Data.Bundle
	}
	if metadata(call(http.MethodGet, endpoint, "", "", nil)) != nil {
		t.Fatal("new account unexpectedly has a frontend bundle")
	}
	bundle := func(label string) []byte {
		return uiBundleFixtureZip(t,
			uiBundleFixtureFile{path: "index.html", content: `<script type="module" src="./assets/app.js"></script>`},
			uiBundleFixtureFile{path: "assets/app.js", content: "document.title = '" + label + "'"},
		)
	}
	first := metadata(call(http.MethodPut, endpoint, "", "application/zip", bundle("first")))
	if first == nil || first.DefaultHome || first.Files != 2 || !uiBundleIDPattern.MatchString(first.ID) {
		t.Fatal("upload did not create inactive, opaque bundle metadata")
	}
	firstAsset := conf.UIBundleAssetPath + first.ID + "/assets/app.js"
	asset := call(http.MethodGet, firstAsset, "", "", nil)
	if asset.Code != http.StatusOK || !strings.Contains(asset.Body.String(), "first") ||
		asset.Header().Get("Access-Control-Allow-Origin") != "*" ||
		asset.Header().Get("Content-Security-Policy") != uiBundleCSP ||
		asset.Header().Get("Referrer-Policy") != "no-referrer" ||
		asset.Header().Get("Cache-Control") != "no-store" {
		t.Fatal("asset did not retain its body and isolation headers")
	}
	head := call(http.MethodHead, firstAsset, "", "", nil)
	if head.Code != http.StatusOK || head.Body.Len() != 0 || head.Header().Get("Content-Length") == "" {
		t.Fatal("HEAD must return asset metadata without its contents")
	}
	if metadata(call(http.MethodGet, endpoint, "other", "", nil)) != nil || metadata(call(http.MethodDelete, endpoint, "other", "", nil)) != nil {
		t.Fatal("another account saw bundle metadata or deleted a bundle")
	}
	active := metadata(call(http.MethodPut, endpoint+"/preference", "", "application/json", []byte(`{"default_home":true}`)))
	if active == nil || !active.DefaultHome || active.ID != first.ID {
		t.Fatal("preference did not activate the existing bundle")
	}
	if call(http.MethodPut, endpoint, "", "application/zip", []byte("not zip")).Code != http.StatusBadRequest ||
		call(http.MethodGet, firstAsset, "", "", nil).Code != http.StatusOK {
		t.Fatal("failed upload changed the active bundle")
	}
	second := metadata(call(http.MethodPut, endpoint, "", "application/zip", bundle("second")))
	if second == nil || !second.DefaultHome || first.ID == second.ID || call(http.MethodGet, firstAsset, "", "", nil).Code != http.StatusNotFound {
		t.Fatal("replacement lost owner preference or the old URL survived")
	}
	archives := [][]byte{bundle("parallel-one"), bundle("parallel-two")}
	ready := make(chan struct{})
	uploads := make(chan *httptest.ResponseRecorder, len(archives))
	for _, archive := range archives {
		go func() {
			<-ready
			uploads <- call(http.MethodPut, endpoint, "", "application/zip", archive)
		}()
	}
	close(ready)
	competingIDs := make([]string, 0, len(archives))
	for range archives {
		result := metadata(<-uploads)
		if result == nil || !result.DefaultHome || result.Files != 2 {
			t.Fatal("competing uploads did not keep the owner preference and complete assets")
		}
		competingIDs = append(competingIDs, result.ID)
	}
	latest := metadata(call(http.MethodGet, endpoint, "", "", nil))
	if latest == nil || (latest.ID != competingIDs[0] && latest.ID != competingIDs[1]) {
		t.Fatal("owner metadata does not identify a complete competing upload")
	}
	for _, id := range append(competingIDs, second.ID) {
		asset := call(http.MethodGet, conf.UIBundleAssetPath+id+"/assets/app.js", "", "", nil)
		if id == latest.ID {
			if asset.Code != http.StatusOK || !strings.Contains(asset.Body.String(), "parallel-") {
				t.Fatal("active upload contains incomplete or mismatched asset bytes")
			}
		} else if asset.Code != http.StatusNotFound {
			t.Fatal("superseded upload asset is still reachable")
		}
	}
	secondAsset := conf.UIBundleAssetPath + latest.ID + "/index.html"
	if err := db.Exec("UPDATE p_user SET status = ? WHERE id = 1", ms.UserStatusClosed).Error; err != nil ||
		call(http.MethodGet, secondAsset, "", "", nil).Code != http.StatusNotFound {
		t.Fatal("closed account's frontend bundle remains accessible")
	}
	if err := db.Exec("UPDATE p_user SET status = ? WHERE id = 1", ms.UserStatusNormal).Error; err != nil {
		t.Fatal("could not restore disposable account")
	}
	if metadata(call(http.MethodDelete, endpoint, "", "", nil)) != nil ||
		call(http.MethodGet, secondAsset, "", "", nil).Code != http.StatusNotFound {
		t.Fatal("deletion left the opaque URL accessible")
	}
}
