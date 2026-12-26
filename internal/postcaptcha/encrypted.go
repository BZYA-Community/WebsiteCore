package postcaptcha

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/base64"
	"strconv"
	"time"
)

const sceneLifetimeSeconds = 300

type WidgetScene struct {
	SceneID          string `json:"scene_id"`
	EncryptedSceneID string `json:"encrypted_scene_id,omitempty"`
}

func (g *Gate) WidgetScene(action Action) (WidgetScene, error) {
	if !g.Enabled(action) {
		return WidgetScene{}, ErrUnavailable
	}
	scene := g.scene(action)
	if len(g.ekey) == 0 {
		return WidgetScene{SceneID: scene}, nil
	}
	encrypted, err := encryptScene(scene, g.ekey, time.Now().Unix())
	if err != nil {
		return WidgetScene{}, ErrUnavailable
	}
	return WidgetScene{SceneID: scene, EncryptedSceneID: encrypted}, nil
}

// Alibaba's wire format is Base64(IV || CBC-PKCS7(scene&unixSeconds&ttl)).
func encryptScene(scene string, ekey []byte, unixSeconds int64) (string, error) {
	block, err := aes.NewCipher(ekey)
	if err != nil {
		return "", err
	}
	payload := []byte(scene + "&" + strconv.FormatInt(unixSeconds, 10) + "&" + strconv.Itoa(sceneLifetimeSeconds))
	padding := aes.BlockSize - len(payload)%aes.BlockSize
	for i := 0; i < padding; i++ {
		payload = append(payload, byte(padding))
	}
	wire := make([]byte, aes.BlockSize+len(payload))
	iv := wire[:aes.BlockSize]
	if _, err := rand.Read(iv); err != nil {
		return "", err
	}
	cipher.NewCBCEncrypter(block, iv).CryptBlocks(wire[aes.BlockSize:], payload)
	return base64.StdEncoding.EncodeToString(wire), nil
}
