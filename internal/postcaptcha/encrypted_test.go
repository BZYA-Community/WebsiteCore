package postcaptcha

import (
	"bytes"
	"context"
	"crypto/aes"
	"crypto/cipher"
	"encoding/base64"
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"github.com/BZYA-Community/WebsiteCore/internal/conf"
)

func TestEncryptedSceneWireFormat(t *testing.T) {
	key := bytes.Repeat([]byte{7}, 32)
	for i := range 2 {
		encoded, err := encryptScene("comment_test", key, 1712345678)
		if err != nil {
			t.Fatal(err)
		}
		wire, err := base64.StdEncoding.DecodeString(encoded)
		if err != nil || len(wire) <= aes.BlockSize || len(wire)%aes.BlockSize != 0 {
			t.Fatal("not Alibaba wire format")
		}
		if i == 1 {
			other, err := encryptScene("comment_test", key, 1712345678)
			if err != nil || other == encoded {
				t.Fatal("random IV was reused")
			}
		}
		block, _ := aes.NewCipher(key)
		plain := bytes.Clone(wire[aes.BlockSize:])
		cipher.NewCBCDecrypter(block, wire[:aes.BlockSize]).CryptBlocks(plain, plain)
		padding := int(plain[len(plain)-1])
		if padding < 1 || padding > aes.BlockSize || !bytes.Equal(plain[len(plain)-padding:], bytes.Repeat([]byte{byte(padding)}, padding)) {
			t.Fatal("bad PKCS#7 padding")
		}
		if string(plain[:len(plain)-padding]) != "comment_test&1712345678&300" {
			t.Fatal("incorrect scene, timestamp or TTL")
		}
	}
}

func TestEncryptedModeConfigAndProof(t *testing.T) {
	s := &conf.WriteCaptchaConf{Provider: "aliyun", Prefix: "fixture", PostSceneID: "post_test", CommentSceneID: "comment_test",
		AccessKeyID: "synthetic_id", AccessKeySecret: "synthetic_secret", EKey: "not-an-ekey"}
	if _, err := load(s, false); err == nil || strings.Contains(err.Error(), s.EKey) {
		t.Fatal("invalid key was not rejected safely")
	}
	s.EKey = base64.StdEncoding.EncodeToString(bytes.Repeat([]byte{42}, 32))
	gate, err := load(s, false)
	if err != nil {
		t.Fatal(err)
	}
	raw, err := json.Marshal(gate.Public())
	if err != nil || string(raw) != `{"region":"cn","prefix":"fixture","encrypted":true}` {
		t.Fatal("encrypted public profile must not include raw scene IDs or keys")
	}
	scene, err := gate.WidgetScene(Comment)
	if err != nil || scene.SceneID != "comment_test" || scene.EncryptedSceneID == "" {
		t.Fatal("comment widget failed to obtain its encrypted scene")
	}
	const proof = "QWxpYmFiYS1vcGFxdWU="
	calls := 0
	gate.verify = func(_ context.Context, scene, got string) error {
		calls++
		if scene != "comment_test" || got != proof {
			t.Fatal("provider must receive the server-selected scene and unchanged proof")
		}
		return nil
	}
	for _, invalid := range []string{"", "  " + proof, `{"sceneId":"comment_test"}`, strings.Repeat("A", 65537)} {
		if err := gate.Verify(context.Background(), Comment, invalid); !errors.Is(err, ErrRejected) {
			t.Fatal("unexpected proof reached V3")
		}
	}
	if calls != 0 {
		t.Fatal("invalid proof was forwarded")
	}
	if err := gate.Verify(context.Background(), Comment, proof); err != nil || calls != 1 {
		t.Fatal("valid opaque proof was not forwarded")
	}
}

func TestPhoneModeRequiresConfiguredSMSScene(t *testing.T) {
	s := &conf.WriteCaptchaConf{Provider: "aliyun", Prefix: "fixture", PostSceneID: "post_test", CommentSceneID: "comment_test",
		AccessKeyID: "synthetic_id", AccessKeySecret: "synthetic_secret"}
	if _, err := loadConfigured(s, false, "phone"); err == nil {
		t.Fatal("phone mode must not silently bypass CAPTCHA without an SMS scene")
	}
	if _, err := loadConfigured(s, false, "email"); err != nil {
		t.Fatal(err)
	}
	s.SMSSceneID = "sms_test"
	g, err := loadConfigured(s, false, "phone")
	if err != nil || g.scene(SMS) != "sms_test" || g.Public().SMSSceneID != "sms_test" {
		t.Fatal("SMS scene not wired")
	}
}
