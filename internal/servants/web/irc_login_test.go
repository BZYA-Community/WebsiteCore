package web

import (
	"bytes"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/BZYA-Community/WebsiteCore/internal/accountsecurity"
	"github.com/BZYA-Community/WebsiteCore/internal/conf"
	model "github.com/BZYA-Community/WebsiteCore/internal/model/web"
	"github.com/BZYA-Community/WebsiteCore/pkg/app"
	"github.com/gin-gonic/gin"
	"github.com/redis/rueidis"
)

func TestIRCBrowserChallengeAndRequiredTOTP(t *testing.T) {
	addr := os.Getenv("TEST_REDIS_ADDR")
	if addr == "" {
		t.Skip("TEST_REDIS_ADDR is not configured")
	}
	security := newOAuthIdentityTest(t)
	var err error
	security.redis, err = rueidis.NewClient(rueidis.ClientOption{InitAddress: []string{addr}, ForceSingleClient: true})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(security.redis.Close)
	security.config, err = accountsecurity.NewConfig(&conf.AccountSecurityConf{
		TOTPKey: base64.StdEncoding.EncodeToString(make([]byte, 32)),
	})
	if err != nil {
		t.Fatal(err)
	}
	oldJWT := conf.JWTSetting
	t.Cleanup(func() { conf.JWTSetting = oldJWT })
	conf.JWTSetting = nil
	if err := json.Unmarshal([]byte(`{"Secret":"websitecore-irc-test-signature"}`), &conf.JWTSetting); err != nil {
		t.Fatal(err)
	}
	conf.JWTSetting.Expire = time.Hour
	s := &ircLogin{security: security, nickname: "FixtureBot"}
	user := githubTestPasswordUser(t, security, "ircfixture")
	codes, hashes := accountsecurity.NewRecoveryCodes()
	encodedHashes, err := json.Marshal(hashes)
	if err != nil {
		t.Fatal(err)
	}
	seed := accountsecurity.SealSeed(security.config.TOTP, user.ID, accountsecurity.NewSeed())
	if err := security.db.Exec(`INSERT INTO p_account_totp (user_id, encrypted_seed, last_step, recovery_hashes)
		VALUES (?, decode(?, 'hex'), 0, ?::jsonb)`, user.ID, hex.EncodeToString(seed), string(encodedHashes)).Error; err != nil {
		t.Fatal(err)
	}

	request := func(body gin.H) *gin.Context {
		t.Helper()
		encoded, err := json.Marshal(body)
		if err != nil {
			t.Fatal(err)
		}
		c, _ := gin.CreateTestContext(httptest.NewRecorder())
		c.Request = httptest.NewRequest(http.MethodPost, "/", bytes.NewReader(encoded)).WithContext(t.Context())
		c.Request.Header.Set("Content-Type", "application/json")
		c.Set("USER", user)
		return c
	}
	begin := func(account string, userID int64, salt string) (string, string) {
		t.Helper()
		reply, err := s.begin(t.Context(), account, userID, salt)
		if err != nil {
			t.Fatal(err)
		}
		data := reply.(gin.H)
		return data["challenge"].(string), strings.Fields(data["command"].(string))[3]
	}
	loginTicket := func(account string) string {
		t.Helper()
		challenge, code := begin(account, 0, "")
		s.approve(t.Context(), account, code)
		reply, err := s.finishLogin(request(gin.H{"challenge": challenge}))
		if err != nil {
			t.Fatal(err)
		}
		data := reply.(gin.H)
		ticket, ok := data["two_factor_ticket"].(string)
		if !ok || ticket == "" || data["token"] != nil || data["pending"] != false {
			t.Fatal("IRC proof must return a second-factor ticket and must not issue a session")
		}
		return ticket
	}

	// Use a valid IRC account name which could otherwise collide with the
	// pending state sentinel used by the challenge store.
	const account = "pending"
	challenge, code := begin(account, user.ID, user.Salt)
	if _, err := s.finishLink(request(gin.H{"challenge": code})); !errors.Is(err, errIRCInvalid) {
		t.Fatalf("DM code acted as the browser challenge: %v", err)
	}
	s.approve(t.Context(), "different", code)
	if result, err := s.finishLink(request(gin.H{"challenge": challenge})); err != nil || result.(gin.H)["pending"] != true {
		t.Fatalf("mismatched IRC account approved the link: %v", err)
	}
	s.approve(t.Context(), account, code)
	if _, err := s.finishLogin(request(gin.H{"challenge": challenge})); !errors.Is(err, errIRCInvalid) {
		t.Fatalf("linking proof was accepted as a public login: %v", err)
	}
	if result, err := s.finishLink(request(gin.H{"challenge": challenge})); err != nil || result.(gin.H)["linked"] != true {
		t.Fatalf("valid IRC approval did not link existing account: %v", err)
	}
	if _, err := s.finishLink(request(gin.H{"challenge": challenge})); !errors.Is(err, errIRCInvalid) {
		t.Fatalf("linking proof was reusable: %v", err)
	}
	if result, err := s.status(request(gin.H{})); err != nil || !result.(ircStatus).CanUnlink || result.(ircStatus).Available {
		t.Fatalf("offline link status was incorrect: %v", err)
	}
	ticket := loginTicket(account)
	login, err := security.finishTOTPLogin(request(gin.H{"ticket": ticket, "code": codes[0]}))
	if err != nil {
		t.Fatal(err)
	}
	claims, err := app.ParseToken(login.(*model.LoginResp).Token)
	if err != nil || claims.UID != user.ID {
		t.Fatal("TOTP completion did not issue a session for the linked forum account")
	}
	if _, err := security.finishTOTPLogin(request(gin.H{"ticket": ticket, "code": codes[1]})); !errors.Is(err, errSecurityInvalid) {
		t.Fatalf("IRC second-factor ticket was reusable: %v", err)
	}
	unlinkedTicket := loginTicket(account)
	if _, err := s.unlink(request(gin.H{"password": "fixture-password", "code": codes[1]})); err != nil {
		t.Fatalf("IRC link could not be removed while offline: %v", err)
	}
	if _, err := security.finishTOTPLogin(request(gin.H{"ticket": unlinkedTicket, "code": codes[2]})); !errors.Is(err, errSecurityInvalid) {
		t.Fatalf("pending IRC login survived unlink: %v", err)
	}
}
