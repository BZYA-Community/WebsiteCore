package service

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/binary"
	"errors"
	"fmt"
	"net/http"
	"net/netip"
	"strings"
	"sync"
	"time"

	"github.com/BZYA-Community/WebsiteCore/internal/conf"
	"github.com/BZYA-Community/WebsiteCore/internal/postcaptcha"
	"github.com/gin-gonic/gin"
)

const (
	trafficPath   = "/v1/write-captcha/traffic"
	trafficHeader = "X-WebsiteCore-Traffic-Clearance"
	trafficCode   = 23103
	trafficTTL    = time.Minute
	maxTrackedIPs = 16384
	attemptLimit  = 12
)

type trafficProvider interface {
	Verify(context.Context, postcaptcha.Action, string) error
	WidgetScene(postcaptcha.Action) (postcaptcha.WidgetScene, error)
	Public() *postcaptcha.PublicConfig
}

// trafficWindow tracks the last 60 one-second buckets. Space per IP is fixed,
// regardless of the configured threshold or the request rate.
type trafficWindow struct {
	counts [60]uint32
	total  uint32
	last   int64
}

func (w *trafficWindow) advance(now int64) {
	if now <= w.last {
		return
	}
	if now-w.last >= 60 {
		w.counts, w.total = [60]uint32{}, 0
	} else {
		for sec := w.last + 1; sec <= now; sec++ {
			slot := sec % 60
			w.total -= w.counts[slot]
			w.counts[slot] = 0
		}
	}
	w.last = now
}

func (w *trafficWindow) add(capacity uint32) {
	slot := w.last % 60
	if w.counts[slot] < capacity {
		w.counts[slot]++
		w.total++
	}
}

type trafficIP struct {
	requests trafficWindow
	attempts trafficWindow
}

type trafficGuard struct {
	limit    uint32
	provider trafficProvider
	secret   [32]byte
	now      func() time.Time
	mu       sync.Mutex
	ips      map[netip.Addr]*trafficIP
	swept    int64
	inflight chan struct{}
}

func newTrafficGuard(limit int, provider trafficProvider) *trafficGuard {
	g := &trafficGuard{
		limit: uint32(limit), provider: provider, now: time.Now,
		ips: make(map[netip.Addr]*trafficIP), inflight: make(chan struct{}, 16),
	}
	rand.Read(g.secret[:]) // crypto/rand guarantees success or terminates the process.
	return g
}

// captchaWebEngineFactory validates the effective configuration before any Web
// engine is constructed. Keep a distinct traffic guard for each HTTP engine.
func captchaWebEngineFactory(settings *conf.WriteCaptchaConf, load func() (*postcaptcha.Gate, error)) (func() *gin.Engine, error) {
	provider, err := load()
	if err != nil {
		return nil, fmt.Errorf("invalid write_captcha startup configuration: %w", err)
	}
	if provider == nil || settings == nil || settings.TrafficLimit == 0 {
		return newWebEngine, nil
	}
	limit := settings.TrafficLimit
	return func() *gin.Engine {
		e := newWebEngine()
		newTrafficGuard(limit, provider).register(e)
		return e
	}, nil
}

func (g *trafficGuard) register(e *gin.Engine) {
	e.Use(g.middleware)
	e.GET(trafficPath, g.scene)
	e.POST(trafficPath, g.verify)
}

func trafficClientIP(c *gin.Context) netip.Addr {
	// Gin only honors forwarding headers sent by configured trusted proxies.
	ip, err := netip.ParseAddr(c.ClientIP())
	if err != nil || ip.Zone() != "" {
		return netip.Addr{}
	}
	return ip.Unmap()
}

func (g *trafficGuard) observe(ip netip.Addr, now time.Time) bool {
	sec := now.Unix()
	g.mu.Lock()
	defer g.mu.Unlock()
	if sec-g.swept >= 60 {
		for addr, entry := range g.ips {
			if sec-entry.requests.last >= 60 {
				delete(g.ips, addr)
			}
		}
		g.swept = sec
	}
	entry := g.ips[ip]
	if entry == nil {
		if len(g.ips) >= maxTrackedIPs {
			return true
		}
		entry = &trafficIP{}
		g.ips[ip] = entry
	}
	entry.requests.advance(sec)
	entry.requests.add(g.limit + 1)
	return entry.requests.total > g.limit
}

func (g *trafficGuard) challengeStatus(ip netip.Addr, now time.Time, countAttempt bool) (blocked, limited bool) {
	sec := now.Unix()
	g.mu.Lock()
	defer g.mu.Unlock()
	entry := g.ips[ip]
	if entry == nil {
		// Keep overload bounded rather than adding unbounded entries.
		return len(g.ips) >= maxTrackedIPs, len(g.ips) >= maxTrackedIPs
	}
	entry.requests.advance(sec)
	if entry.requests.total <= g.limit {
		return false, false
	}
	if countAttempt {
		entry.attempts.advance(sec)
		if entry.attempts.total >= attemptLimit {
			return true, true
		}
		entry.attempts.add(attemptLimit)
	}
	return true, false
}

// Exclude browser resources, CORS preflight, the bootstrap/verification paths
// and the authenticated WebSocket handshake (which cannot send a custom header).
func trafficCounted(req *http.Request) bool {
	if req.Method == http.MethodOptions || !strings.HasPrefix(req.URL.Path, "/v1/") ||
		strings.HasPrefix(req.URL.Path, conf.PublicMediaPath) {
		return false
	}
	if (req.Method == http.MethodGet || req.Method == http.MethodHead) && strings.HasPrefix(req.URL.Path, conf.UIBundleAssetPath) {
		return false
	}
	// This transfer uses a separately authorized, signed upload ticket.
	if req.Method == http.MethodPut && strings.HasPrefix(req.URL.Path, "/v1/course/upload/") {
		return false
	}
	switch req.URL.Path {
	case trafficPath, "/v1/user/messages/stream":
		return false
	case conf.GitHubOAuthCallbackPath, conf.CodebergOAuthCallbackPath:
		return req.Method != http.MethodGet
	case "/v1/auth/github/finish", "/v1/auth/codeberg/finish":
		// OAuth navigation resets in-memory clearance. A successful start and
		// the same one-use browser handoff are required to complete the exchange.
		return req.Method != http.MethodPost
	case "/v1/site/profile", "/v1/write-captcha/login", "/v1/write-captcha/register", "/v1/write-captcha/recovery",
		"/v1/write-captcha/post", "/v1/write-captcha/comment", "/v1/write-captcha/sms":
		return req.Method != http.MethodGet && req.Method != http.MethodHead
	default:
		return true
	}
}

func (g *trafficGuard) middleware(c *gin.Context) {
	if !trafficCounted(c.Request) {
		c.Next()
		return
	}
	ip, now := trafficClientIP(c), g.now()
	overLimit := g.observe(ip, now)
	if !overLimit || g.accept(c.GetHeader(trafficHeader), ip, now) {
		c.Next()
		return
	}
	c.Header("Cache-Control", "no-store")
	c.AbortWithStatusJSON(http.StatusTooManyRequests, gin.H{"code": trafficCode, "msg": "访问过于频繁，请先完成安全验证"})
}

func (g *trafficGuard) scene(c *gin.Context) {
	c.Header("Cache-Control", "no-store")
	ip := trafficClientIP(c)
	blocked, limited := g.challengeStatus(ip, g.now(), false)
	if !ip.IsValid() || !blocked || limited {
		c.JSON(http.StatusConflict, gin.H{"code": 23104, "msg": "当前无需验证或验证暂不可用，请重试原操作"})
		return
	}
	scene, err := g.provider.WidgetScene(postcaptcha.Traffic)
	if err != nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"code": 23102, "msg": "安全验证暂不可用，请稍后重试"})
		return
	}
	config := g.provider.Public()
	c.JSON(http.StatusOK, gin.H{"code": 0, "data": gin.H{
		"scene_id": scene.SceneID, "encrypted_scene_id": scene.EncryptedSceneID,
		"region": config.Region, "prefix": config.Prefix,
	}})
}

func (g *trafficGuard) verify(c *gin.Context) {
	c.Header("Cache-Control", "no-store")
	ip := trafficClientIP(c)
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 70*1024)
	var req struct {
		Proof string `json:"captcha_verify_param" binding:"required"`
	}
	if !ip.IsValid() || c.ShouldBindJSON(&req) != nil || len(req.Proof) > 64*1024 {
		c.JSON(http.StatusBadRequest, gin.H{"code": 23101, "msg": "请完成安全验证后重试"})
		return
	}
	select {
	case g.inflight <- struct{}{}:
		defer func() { <-g.inflight }()
	default:
		c.JSON(http.StatusServiceUnavailable, gin.H{"code": 23102, "msg": "安全验证暂不可用，请稍后重试"})
		return
	}
	blocked, limited := g.challengeStatus(ip, g.now(), true)
	if limited {
		c.Header("Retry-After", "60")
		c.JSON(http.StatusTooManyRequests, gin.H{"code": 23102, "msg": "安全验证暂不可用，请稍后重试"})
		return
	}
	if !blocked {
		// The triggering requests aged out while the user opened the popup.
		// Do not issue clearance without verifying a proof.
		c.JSON(http.StatusConflict, gin.H{"code": 23104, "msg": "当前无需验证，请重试原操作"})
		return
	}
	if err := g.provider.Verify(c.Request.Context(), postcaptcha.Traffic, req.Proof); err != nil {
		if errors.Is(err, postcaptcha.ErrRejected) {
			c.JSON(http.StatusBadRequest, gin.H{"code": 23101, "msg": "请完成安全验证后重试"})
		} else {
			c.JSON(http.StatusServiceUnavailable, gin.H{"code": 23102, "msg": "安全验证暂不可用，请稍后重试"})
		}
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "data": gin.H{
		"clearance": g.issue(ip, g.now()), "expires_in": int(trafficTTL.Seconds()),
	}})
}

// Clearance is a short-lived bearer token, scoped to the observed address.
// It is not an account credential and does not replace per-action challenges.
func (g *trafficGuard) sign(data []byte, ip netip.Addr) []byte {
	mac := hmac.New(sha256.New, g.secret[:])
	mac.Write(data)
	addr := ip.As16()
	mac.Write(addr[:])
	return mac.Sum(nil)
}

func (g *trafficGuard) issue(ip netip.Addr, now time.Time) string {
	var data [24]byte
	binary.BigEndian.PutUint64(data[:8], uint64(now.Add(trafficTTL).Unix()))
	rand.Read(data[8:])
	return base64.RawURLEncoding.EncodeToString(append(data[:], g.sign(data[:], ip)...))
}

func (g *trafficGuard) accept(token string, ip netip.Addr, now time.Time) bool {
	if !ip.IsValid() || len(token) != base64.RawURLEncoding.EncodedLen(24+sha256.Size) {
		return false
	}
	raw, err := base64.RawURLEncoding.Strict().DecodeString(token)
	if err != nil || len(raw) != 24+sha256.Size {
		return false
	}
	expires := binary.BigEndian.Uint64(raw[:8])
	return expires > uint64(now.Unix()) && hmac.Equal(raw[24:], g.sign(raw[:24], ip))
}
