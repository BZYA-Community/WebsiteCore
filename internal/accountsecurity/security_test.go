package accountsecurity

import (
	"encoding/base64"
	"strings"
	"testing"
	"time"

	"github.com/BZYA-Community/WebsiteCore/internal/conf"
	"github.com/go-webauthn/webauthn/protocol"
	"github.com/go-webauthn/webauthn/webauthn"
)

func TestTOTPWindowAndReplay(t *testing.T) {
	seed := []byte("12345678901234567890")
	// RFC 6238 SHA-1 vector (the last six digits of the eight-digit reference).
	for _, v := range []struct {
		second int64
		code   string
	}{
		{59, "287082"}, {1111111109, "081804"}, {1111111111, "050471"}, {1234567890, "005924"},
	} {
		stamp := time.Unix(v.second, 0)
		step, ok := MatchStep(seed, v.code, stamp, -1)
		if !ok || step != v.second/30 {
			t.Fatalf("RFC vector at %d rejected", v.second)
		}
		if _, ok = MatchStep(seed, v.code, stamp, step); ok {
			t.Fatal("used OTP step accepted")
		}
		if _, ok = MatchStep(seed, v.code, stamp.Add(60*time.Second), -1); ok {
			t.Fatal("expired OTP accepted")
		}
	}
}

func TestAccountSecurityConfiguration(t *testing.T) {
	c, err := NewConfig(&conf.AccountSecurityConf{})
	if err != nil || c.TOTP != nil || c.WebAuthn != nil {
		t.Fatal("disabled defaults changed")
	}
	for _, origin := range []string{"http://example.test", "https://sub.example.test", "https://example.test/", "https://user@example.test", "https://example.test?x=1"} {
		if _, err = NewConfig(&conf.AccountSecurityConf{PasskeyOrigin: origin, PasskeyRPID: "example.test"}); err == nil {
			t.Errorf("unapproved origin accepted: %s", origin)
		}
	}
	if _, err = NewConfig(&conf.AccountSecurityConf{TOTPKey: "not-allowed-secret"}); err == nil || strings.Contains(err.Error(), "not-allowed-secret") {
		t.Fatal("invalid key accepted or exposed")
	}
	key := base64.StdEncoding.EncodeToString(make([]byte, 32))
	c, err = NewConfig(&conf.AccountSecurityConf{PasskeyOrigin: "https://example.test", PasskeyRPID: "example.test", TOTPKey: key})
	if err != nil || c.WebAuthn == nil || c.TOTP == nil {
		t.Fatalf("valid configuration rejected: %v", err)
	}
	seed := NewSeed()
	sealed := SealSeed(c.TOTP, 1, seed)
	if got, err := OpenSeed(c.TOTP, 1, sealed); err != nil || SeedString(got) != SeedString(seed) {
		t.Fatal("seed round trip failed")
	}
	if _, err = OpenSeed(c.TOTP, 2, sealed); err == nil {
		t.Fatal("another account's seed decrypted")
	}
	sealed[0] ^= 1
	if _, err = OpenSeed(c.TOTP, 1, sealed); err == nil {
		t.Fatal("tampered seed decrypted")
	}
}

func TestRecoveryCodesAreDistinct(t *testing.T) {
	codes, hashes := NewRecoveryCodes()
	seen := map[string]bool{}
	if len(codes) != 8 || len(hashes) != 8 {
		t.Fatal("incorrect number of recovery codes")
	}
	for i, code := range codes {
		if len(code) < 20 || seen[code] || string(hashes[i]) != string(RecoveryHash(strings.ToLower(code))) {
			t.Fatal("invalid recovery code")
		}
		seen[code] = true
	}
}

func TestPasskeyBrowserTimeoutFitsTicket(t *testing.T) {
	cfg, err := NewConfig(&conf.AccountSecurityConf{PasskeyOrigin: "https://example.test", PasskeyRPID: "example.test"})
	if err != nil {
		t.Fatal(err)
	}
	options, _, err := cfg.WebAuthn.BeginDiscoverableLogin(webauthn.WithUserVerification(protocol.VerificationRequired))
	if err != nil {
		t.Fatal(err)
	}
	for name, timeout := range map[string]time.Duration{
		"login":        time.Duration(options.Response.Timeout) * time.Millisecond,
		"registration": cfg.WebAuthn.Config.Timeouts.Registration.Timeout,
	} {
		if timeout <= 0 || timeout >= PasskeyTicketLifetime {
			t.Errorf("%s browser timeout %v must fit inside ticket lifetime %v", name, timeout, PasskeyTicketLifetime)
		}
	}
}
