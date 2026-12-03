package service

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/BZYA-Community/WebsiteCore/internal/postcaptcha"
	"github.com/gin-gonic/gin"
)

type trafficTestProvider struct{ calls int }

func (f *trafficTestProvider) Verify(_ context.Context, action postcaptcha.Action, proof string) error {
	f.calls++
	if action != postcaptcha.Traffic || proof != "valid" || f.calls > 2 {
		return postcaptcha.ErrRejected
	}
	return nil
}

func (*trafficTestProvider) WidgetScene(postcaptcha.Action) (postcaptcha.WidgetScene, error) {
	return postcaptcha.WidgetScene{SceneID: "traffic", EncryptedSceneID: "encrypted"}, nil
}

func (*trafficTestProvider) Public() *postcaptcha.PublicConfig {
	return &postcaptcha.PublicConfig{Region: "cn", Prefix: "public-prefix"}
}

func TestTrafficCaptchaHTTP(t *testing.T) {
	provider := &trafficTestProvider{}
	g := newTrafficGuard(2, provider)
	now := time.Unix(1740000040, 0)
	g.now = func() time.Time { return now }
	e := gin.New()
	if err := e.SetTrustedProxies([]string{"192.0.2.1"}); err != nil {
		t.Fatal(err)
	}
	g.register(e)
	writes := 0
	e.POST("/v1/test", func(c *gin.Context) { writes++; c.Status(204) })
	e.GET("/x", func(c *gin.Context) { c.Status(204) })
	e.GET("/v1/media/object/:token", func(c *gin.Context) { c.Status(204) })
	e.PUT("/v1/course/upload/:ticket", func(c *gin.Context) { c.Status(204) })
	e.GET("/v1/site/profile", func(c *gin.Context) { c.Status(204) })
	e.GET("/v1/user/messages/stream", func(c *gin.Context) { c.Status(204) })

	const ip = "198.51.100.1"
	do := func(method, path, peer, forwarded, clearance, body string, expected int) *httptest.ResponseRecorder {
		t.Helper()
		var input io.Reader
		if body != "" {
			input = strings.NewReader(body)
		}
		req := httptest.NewRequest(method, path, input)
		req.RemoteAddr = peer + ":9999"
		req.Header.Set("X-Forwarded-For", forwarded)
		req.Header.Set(trafficHeader, clearance)
		req.Header.Set("Content-Type", "application/json")
		res := httptest.NewRecorder()
		e.ServeHTTP(res, req)
		if res.Code != expected {
			t.Fatalf("%s %s: status %d (want %d): %s", method, path, res.Code, expected, res.Body.String())
		}
		return res
	}

	// Verify requests cannot be used as an open proxy to Alibaba.
	do(http.MethodPost, trafficPath, ip, "", "", `{"captcha_verify_param":"valid"}`, 409)
	if provider.calls != 0 {
		t.Fatal("unchallenged addresses cannot call provider")
	}
	do(http.MethodPost, "/v1/test", ip, "10.0.0.1", "", "", 204)
	now = now.Add(25 * time.Second) // Crosses a calendar minute boundary.
	do(http.MethodPost, "/v1/test", ip, "10.0.0.2", "", "", 204)
	blocked := do(http.MethodPost, "/v1/test", ip, "10.0.0.3", "", "", 429)
	if writes != 2 || !strings.Contains(blocked.Body.String(), `"code":23103`) {
		t.Fatal("forwarded IP must not bypass the threshold, and denied write must not run")
	}
	for _, path := range []string{"/x", "/v1/media/object/abc", "/v1/site/profile", "/v1/user/messages/stream"} {
		do(http.MethodGet, path, ip, "", "", "", 204)
	}
	do(http.MethodPut, "/v1/course/upload/ticket", ip, "", "", "", 204)
	do(http.MethodGet, trafficPath, ip, "", "", "", 200)
	do(http.MethodPost, trafficPath, ip, "", "", `{"captcha_verify_param":"bad"}`, 400)
	do(http.MethodPost, "/v1/test", ip, "", "", "", 429)
	pass := do(http.MethodPost, trafficPath, ip, "", "", `{"captcha_verify_param":"valid"}`, 200)
	var result struct {
		Data struct {
			Clearance string `json:"clearance"`
			Expiry    int    `json:"expires_in"`
		} `json:"data"`
	}
	if err := json.Unmarshal(pass.Body.Bytes(), &result); err != nil || result.Data.Clearance == "" || result.Data.Expiry != 60 {
		t.Fatalf("invalid clearance response: %s", pass.Body.String())
	}
	grant := result.Data.Clearance
	do(http.MethodPost, "/v1/test", ip, "", grant, "", 204)
	do(http.MethodPost, "/v1/test", ip, "", grant, "", 204)
	do(http.MethodPost, "/v1/test", ip, "", "", "", 429) // same IP without proof receipt
	do(http.MethodPost, "/v1/test", ip, "", grant+"x", "", 429)
	do(http.MethodPost, trafficPath, ip, "", "", `{"captcha_verify_param":"valid"}`, 400) // replay rejected by provider
	other := "198.51.100.2"
	do(http.MethodPost, "/v1/test", "192.0.2.1", other, "", "", 204)
	do(http.MethodPost, "/v1/test", "192.0.2.1", other, "", "", 204)
	do(http.MethodPost, "/v1/test", "192.0.2.1", other, grant, "", 429)
	do(http.MethodPost, "/v1/test", "192.0.2.1", ip, grant, "", 204)
	now = now.Add(60 * time.Second)
	do(http.MethodPost, "/v1/test", ip, "", "", "", 204)
	do(http.MethodPost, "/v1/test", ip, "", "", "", 204)
	do(http.MethodPost, "/v1/test", ip, "", grant, "", 429)
}

func TestTrafficProviderAttemptsBounded(t *testing.T) {
	provider := &trafficTestProvider{}
	g := newTrafficGuard(1, provider)
	e := gin.New()
	g.register(e)
	e.GET("/v1/test", func(c *gin.Context) { c.Status(204) })
	for range 2 {
		e.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, "/v1/test", nil))
	}
	for i := 0; i <= attemptLimit; i++ {
		req := httptest.NewRequest(http.MethodPost, trafficPath, strings.NewReader(`{"captcha_verify_param":"bad"}`))
		req.Header.Set("Content-Type", "application/json")
		res := httptest.NewRecorder()
		e.ServeHTTP(res, req)
		want := http.StatusBadRequest
		if i == attemptLimit {
			want = http.StatusTooManyRequests
		}
		if res.Code != want {
			t.Fatalf("attempt %d: got %d want %d", i, res.Code, want)
		}
	}
	if provider.calls != attemptLimit {
		t.Fatalf("provider calls %d want %d", provider.calls, attemptLimit)
	}
}
