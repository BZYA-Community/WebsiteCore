package conf

import "testing"

func TestPublicMediaToken(t *testing.T) {
	const secret = "test-public-media-secret"
	key := "public/avatar/default/test.png"
	token := publicMediaToken(key, secret)
	if got, ok := publicMediaTokenKey(token, secret); !ok || got != key {
		t.Fatalf("could not verify %q", key)
	}
	for _, bad := range []string{token + "x", publicMediaToken("attachment/course/test.mp4", secret),
		publicMediaToken("public/image/../test.png", secret), publicMediaToken("public/image/%2e/test.png", secret),
		publicMediaToken(key, "wrong"), publicMediaToken("public/image/a//b", secret)} {
		if _, ok := publicMediaTokenKey(bad, secret); ok {
			t.Fatal("verified an invalid token")
		}
	}
}

func TestValidateObjectURLBases(t *testing.T) {
	bases := []string{"https://example.test/", "http://localhost:8080/oss/site/"}
	if got, err := validateObjectURLBases(bases); err != nil || len(got) != 2 {
		t.Fatalf("valid bases: %v %v", got, err)
	}
	for _, bad := range []string{"https://example.test", "https://example.test/../", "https://a@example.test/", "https://example.test/?q=x", "https://example.test/%2f/", "https://example.test/#"} {
		if _, err := validateObjectURLBases([]string{bad}); err == nil {
			t.Fatalf("accepted %s", bad)
		}
	}
}
