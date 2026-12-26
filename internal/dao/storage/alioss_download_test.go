package storage

import (
	"mime"
	"net/url"
	"testing"

	"github.com/aliyun/aliyun-oss-go-sdk/oss"
)

func TestAliOSSDownloadURLSignsDispositionWithoutChangingPlayback(t *testing.T) {
	client, err := oss.New("https://oss.example.test", "fake-id", "fake-secret")
	if err != nil {
		t.Fatal(err)
	}
	bucket, err := client.Bucket("test-course")
	if err != nil {
		t.Fatal(err)
	}
	s := &aliossServant{bucket: bucket}
	const objectKey = "attachment/course/resources/test.mp4"
	parse := func(raw string, err error) *url.URL {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
		u, err := url.Parse(raw)
		if err != nil {
			t.Fatal(err)
		}
		return u
	}
	inline := parse(s.SignURL(objectKey, 100))
	named := parse(s.SignDownloadURL(objectKey, 100, "第一课 + 视频.mp4"))
	other := parse(s.SignDownloadURL(objectKey, 100, "第二课.mp4"))
	disposition, params, err := mime.ParseMediaType(named.Query().Get("response-content-disposition"))
	if err != nil || disposition != "attachment" || params["filename"] != "第一课 + 视频.mp4" {
		t.Fatalf("unexpected response disposition %q, %v, %v", disposition, params, err)
	}
	if inline.Query().Has("response-content-disposition") || inline.Host != named.Host || inline.Path != named.Path {
		t.Fatalf("playback and download differ unexpectedly")
	}
	if signature := named.Query().Get("Signature"); signature == "" || signature == inline.Query().Get("Signature") || signature == other.Query().Get("Signature") {
		t.Fatal("response disposition is not covered by the AliOSS signature")
	}
}

func TestAliOSSSignsOnPublicEndpointWithoutChangingWriteEndpoint(t *testing.T) {
	private, err := oss.New("https://oss-cn-test-internal.aliyuncs.com", "fixture-id", "fixture-secret")
	if err != nil {
		t.Fatal(err)
	}
	public, err := oss.New("https://oss-cn-test.aliyuncs.com", "fixture-id", "fixture-secret")
	if err != nil {
		t.Fatal(err)
	}
	write, err := private.Bucket("fixture-bucket")
	if err != nil {
		t.Fatal(err)
	}
	read, err := public.Bucket("fixture-bucket")
	if err != nil {
		t.Fatal(err)
	}
	s := &aliossServant{bucket: write, signedBucket: read}
	raw, err := s.SignURL("public/image/test.png", 300)
	if err != nil {
		t.Fatal(err)
	}
	u, err := url.Parse(raw)
	if err != nil || u.Scheme != "https" || u.Host != "fixture-bucket.oss-cn-test.aliyuncs.com" ||
		u.Query().Get("Signature") == "" || u.Query().Get("Expires") == "" {
		t.Fatalf("unexpected signed download: %v, %v", u, err)
	}
}
