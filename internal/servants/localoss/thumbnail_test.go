package localoss

import (
	"bytes"
	"image"
	"image/color"
	"image/color/palette"
	"image/gif"
	"image/jpeg"
	"image/png"
	"math/rand/v2"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/gin-gonic/gin"
)

func noisy(w, h int, alpha uint8) *image.NRGBA {
	random := rand.New(rand.NewPCG(1, 2))
	img := image.NewNRGBA(image.Rect(0, 0, w, h))
	for y := range h {
		for x := range w {
			img.SetNRGBA(x, y, color.NRGBA{uint8(random.IntN(256)), uint8(x), uint8(y), alpha})
		}
	}
	return img
}

func TestThumbnails(t *testing.T) {
	root := t.TempDir()
	put := func(name string, body []byte) string {
		full := filepath.Join(root, name)
		if err := os.MkdirAll(filepath.Dir(full), 0o750); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, body, 0o600); err != nil {
			t.Fatal(err)
		}
		return full
	}
	var photo, sticker, tiny bytes.Buffer
	if err := jpeg.Encode(&photo, noisy(1500, 1000, 255), nil); err != nil {
		t.Fatal(err)
	}
	if err := png.Encode(&sticker, noisy(700, 700, 120)); err != nil {
		t.Fatal(err)
	}
	if err := png.Encode(&tiny, image.NewGray(image.Rect(0, 0, 8, 8))); err != nil {
		t.Fatal(err)
	}
	photoFile := put("bucket/public/image/photo.jpg", photo.Bytes())
	put("bucket/public/image/sticker.png", sticker.Bytes())
	put("bucket/public/image/tiny.png", tiny.Bytes())
	var moving bytes.Buffer
	frame := image.NewPaletted(image.Rect(0, 0, 640, 640), palette.Plan9)
	if err := gif.EncodeAll(&moving, &gif.GIF{Image: []*image.Paletted{frame, frame}, Delay: []int{5, 5}}); err != nil {
		t.Fatal(err)
	}
	put("bucket/public/image/moving.gif", moving.Bytes())
	put("bucket/public/image/broken.jpg", photo.Bytes()[:900])
	put("bucket/attachment/secret.jpg", photo.Bytes())
	get := func(name, process string) *httptest.ResponseRecorder {
		recorder := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(recorder)
		c.Request = httptest.NewRequest(http.MethodGet, "/oss/"+name+"?x-oss-process="+process, nil)
		c.Params = gin.Params{{Key: "filepath", Value: "/" + name}}
		serveLocalOSSObject(c, root)
		return recorder
	}
	const square = "image/resize,m_fill,w_300,h_300,limit_0/auto-orient,1/format,webp"
	for _, test := range []struct {
		name, process, kind string
		width, height       int
	}{
		{"photo.jpg", square, "image/jpeg", 300, 300},
		{"photo.jpg", "image/resize,m_fill,w_900,h_620,limit_0", "image/jpeg", 900, 620},
		{"photo.jpg", "image/resize,m_fill,w_1600,h_1200,limit_0", "image/jpeg", 1333, 1000},
		{"photo.jpg", "image/resize,m_fill,w_301,h_300,limit_0", "image/jpeg", 1500, 1000},
		{"sticker.png", square, "image/png", 300, 300},
		{"tiny.png", square, "image/png", 8, 8},
	} {
		got := get("bucket/public/image/"+test.name, test.process)
		config, _, err := image.DecodeConfig(got.Body)
		if got.Code != 200 || err != nil || got.Header().Get("Content-Type") != test.kind || config.Width != test.width || config.Height != test.height {
			t.Errorf("%s %s: %d %s %dx%d %v", test.name, test.process, got.Code, got.Header().Get("Content-Type"), config.Width, config.Height, err)
		}
	}
	for _, name := range []string{"moving.gif", "broken.jpg"} {
		original, _ := os.ReadFile(filepath.Join(root, "bucket/public/image", name))
		if got := get("bucket/public/image/"+name, square); !bytes.Equal(got.Body.Bytes(), original) {
			t.Errorf("%s was not sent as it is", name)
		}
	}
	if got := get("bucket/attachment/secret.jpg", square); got.Code != http.StatusForbidden {
		t.Errorf("a resize parameter opened a private object: %d", got.Code)
	}
	renditions := thumbnailFolder(root, "/bucket/public/image/photo.jpg")
	if _, err := os.Stat(filepath.Join(renditions, "fill-300x300")); err != nil {
		t.Fatalf("the rendition was not cached: %v", err)
	}
	if got := get(thumbnailDir+"/"+filepath.Base(renditions)+"/fill-300x300", ""); got.Code != http.StatusNotFound {
		t.Errorf("the cache is served directly: %d", got.Code)
	}
	if err := os.Remove(photoFile); err != nil {
		t.Fatal(err)
	}
	if got := get("bucket/public/image/photo.jpg", square); got.Code != http.StatusNotFound {
		t.Errorf("a deleted picture is still served: %d", got.Code)
	}
	if _, err := os.Stat(renditions); !os.IsNotExist(err) {
		t.Errorf("renditions outlived their original: %v", err)
	}
}

func TestOrientation(t *testing.T) {
	exif := func(value byte) []byte {
		return append([]byte{0xff, 0xd8, 0xff, 0xe1, 0, 34}, append([]byte("Exif\x00\x00II*\x00\x08\x00\x00\x00\x01\x00\x12\x01\x03\x00\x01\x00\x00\x00"), value, 0, 0, 0, 0, 0, 0, 0)...)
	}
	for value := byte(1); value <= 8; value++ {
		if got := jpegOrientation(bytes.NewReader(exif(value))); got != int(value) {
			t.Errorf("orientation %d read as %d", value, got)
		}
	}
	for _, broken := range [][]byte{nil, {0xff, 0xd8}, exif(9), exif(6)[:20]} {
		if got := jpegOrientation(bytes.NewReader(broken)); got != 1 {
			t.Errorf("broken EXIF read as %d", got)
		}
	}
	// A phone held upright stores its picture lying down: the first stored pixel belongs at the top right.
	lying := image.NewRGBA(image.Rect(0, 0, 3, 2))
	mark := color.RGBA{255, 0, 0, 255}
	lying.SetRGBA(0, 0, mark)
	if upright := orient(lying, 6); upright.Bounds().Dx() != 2 || upright.RGBAAt(1, 0) != mark {
		t.Errorf("orientation 6 turned the wrong way: %v", upright.Bounds())
	}
}
