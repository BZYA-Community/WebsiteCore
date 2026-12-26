package accountsecurity

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha1" // RFC 6238 default for authenticator interoperability.
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base32"
	"encoding/base64"
	"encoding/binary"
	"errors"
	"fmt"
	"net"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/BZYA-Community/WebsiteCore/internal/conf"
	"github.com/go-webauthn/webauthn/protocol"
	"github.com/go-webauthn/webauthn/webauthn"
)

const Issuer = "WebsiteCore"

const PasskeyTicketLifetime = 3 * time.Minute

type Config struct {
	WebAuthn *webauthn.WebAuthn
	TOTP     cipher.AEAD
}

func NewConfig(c *conf.AccountSecurityConf) (Config, error) {
	var result Config
	if c == nil {
		return result, nil
	}
	if c.PasskeyOrigin != "" || c.PasskeyRPID != "" {
		u, err := url.Parse(c.PasskeyOrigin)
		if err != nil || u.Hostname() == "" || u.User != nil || u.RawQuery != "" || u.ForceQuery ||
			u.Fragment != "" || u.Path != "" || u.String() != c.PasskeyOrigin ||
			(u.Scheme != "https" && !(u.Scheme == "http" && u.Hostname() == "localhost")) ||
			net.ParseIP(u.Hostname()) != nil || u.Hostname() != c.PasskeyRPID ||
			c.PasskeyRPID != strings.ToLower(c.PasskeyRPID) {
			return result, errors.New("account_security.passkey_origin must be an HTTPS origin (or localhost) with the exact passkey_rp_id hostname")
		}
		result.WebAuthn, err = webauthn.New(&webauthn.Config{
			RPID: c.PasskeyRPID, RPDisplayName: Issuer, RPOrigins: []string{c.PasskeyOrigin},
			AuthenticatorSelection: protocol.AuthenticatorSelection{
				ResidentKey:      protocol.ResidentKeyRequirementRequired,
				UserVerification: protocol.VerificationRequired,
			},
			// Leave time to submit the result before the one-time ticket expires.
			Timeouts: webauthn.TimeoutsConfig{
				Login:        webauthn.TimeoutConfig{Timeout: PasskeyTicketLifetime - 30*time.Second},
				Registration: webauthn.TimeoutConfig{Timeout: PasskeyTicketLifetime - 30*time.Second},
			},
		})
		if err != nil {
			return Config{}, errors.New("account_security: invalid WebAuthn configuration")
		}
	}
	if c.TOTPKey != "" {
		key, err := base64.StdEncoding.Strict().DecodeString(c.TOTPKey)
		if err != nil || len(key) != 32 {
			return Config{}, errors.New("account_security.totp_encryption_key must be a Base64-encoded 32-byte key")
		}
		block, err := aes.NewCipher(key)
		if err != nil {
			return Config{}, err
		}
		result.TOTP, err = cipher.NewGCM(block)
		if err != nil {
			return Config{}, err
		}
	}
	return result, nil
}

func NewSeed() []byte {
	seed := make([]byte, 20)
	rand.Read(seed)
	return seed
}

func SeedString(seed []byte) string {
	return base32.StdEncoding.WithPadding(base32.NoPadding).EncodeToString(seed)
}

func SetupURI(username string, seed []byte) string {
	u := url.URL{Scheme: "otpauth", Host: "totp", Path: "/" + Issuer + ":" + username}
	u.RawQuery = url.Values{"secret": {SeedString(seed)}, "issuer": {Issuer}, "algorithm": {"SHA1"},
		"digits": {"6"}, "period": {"30"}}.Encode()
	return u.String()
}

func aad(uid int64) []byte { return []byte("websitecore:totp:v1:" + strconv.FormatInt(uid, 10)) }

func SealSeed(a cipher.AEAD, uid int64, seed []byte) []byte {
	nonce := make([]byte, a.NonceSize())
	rand.Read(nonce)
	return a.Seal(nonce, nonce, seed, aad(uid))
}

func OpenSeed(a cipher.AEAD, uid int64, sealed []byte) ([]byte, error) {
	if a == nil || len(sealed) < a.NonceSize()+a.Overhead() {
		return nil, errors.New("TOTP seed not available")
	}
	split := a.NonceSize()
	return a.Open(nil, sealed[:split], sealed[split:], aad(uid))
}

func codeAt(seed []byte, step int64) string {
	mac := hmac.New(sha1.New, seed)
	mac.Write(binary.BigEndian.AppendUint64(nil, uint64(step)))
	h := mac.Sum(nil)
	offset := h[len(h)-1] & 15
	return fmt.Sprintf("%06d", (binary.BigEndian.Uint32(h[offset:])&0x7fff_ffff)%1_000_000)
}

// MatchStep accepts only unconsumed RFC 6238 steps within one step of server time.
func MatchStep(seed []byte, code string, now time.Time, last int64) (int64, bool) {
	if len(code) != 6 {
		return 0, false
	}
	step := now.Unix() / 30
	var matched int64 = -1
	for _, candidate := range []int64{step - 1, step, step + 1} {
		if subtle.ConstantTimeCompare([]byte(codeAt(seed, candidate)), []byte(code)) == 1 && candidate > last {
			matched = candidate
		}
	}
	return matched, matched >= 0
}

func RecoveryHash(code string) []byte {
	sum := sha256.Sum256([]byte("websitecore:recovery:v1:" + strings.ToUpper(strings.TrimSpace(code))))
	return sum[:]
}

func NewRecoveryCodes() (codes []string, hashes [][]byte) {
	for range 8 {
		code := rand.Text()
		codes = append(codes, code)
		hashes = append(hashes, RecoveryHash(code))
	}
	return
}
