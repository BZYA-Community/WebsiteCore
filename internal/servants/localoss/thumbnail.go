// Copyright 2022 ROC. All rights reserved.
// Use of this source code is governed by a MIT style
// license that can be found in the LICENSE file.

package localoss

import (
	"bufio"
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"sync"

	"github.com/sirupsen/logrus"
	"golang.org/x/image/draw"
	_ "golang.org/x/image/webp"
)

const (
	// thumbnailDir lives in the storage root. Requests for dotted path components
	// are refused, so cached files are only reachable through their originals.
	thumbnailDir       = ".thumbnails"
	thumbnailMaxPixels = 40_000_000
)

// The frontend asks for pictures the way Alibaba Cloud OSS takes it. Only the
// resize step matters here: the result is always upright and recompressed.
var resizeProcess = regexp.MustCompile(`^image/resize,m_(fill|lfit),w_(\d{2,4}),h_(\d{2,4})(?:[,/]|$)`)

type thumbnailSpec struct {
	fill          bool
	width, height int
}

// Every size is cached on disk, so visitors cannot be free to invent them.
var thumbnailSizes = map[thumbnailSpec]bool{
	{true, 300, 300}: true, {true, 600, 600}: true, {true, 900, 620}: true,
	{true, 400, 400}: true, {true, 800, 800}: true, {true, 1200, 1200}: true,
	{true, 800, 600}: true, {true, 1200, 900}: true, {true, 1600, 1200}: true,
	{false, 2000, 2000}: true,
}

// Decoding takes far more memory than the file. Others wait; nobody does the same work twice.
var (
	thumbnailSlots  = make(chan struct{}, 2)
	thumbnailFlight sync.Map // cache path -> *sync.Mutex
)

func parseThumbnail(process string) (thumbnailSpec, bool) {
	parts := resizeProcess.FindStringSubmatch(process)
	if parts == nil {
		return thumbnailSpec{}, false
	}
	width, _ := strconv.Atoi(parts[2])
	height, _ := strconv.Atoi(parts[3])
	spec := thumbnailSpec{fill: parts[1] == "fill", width: width, height: height}
	return spec, thumbnailSizes[spec]
}

func (s thumbnailSpec) name() string {
	mode := "lfit"
	if s.fill {
		mode = "fill"
	}
	return mode + "-" + strconv.Itoa(s.width) + "x" + strconv.Itoa(s.height)
}

// thumbnailFolder holds every rendition of one object. Its name is a digest, so
// nothing a visitor sends becomes part of a path that is written or removed.
func thumbnailFolder(savePath, objectPath string) string {
	sum := sha256.Sum256([]byte(objectPath))
	return filepath.Join(savePath, thumbnailDir, hex.EncodeToString(sum[:]))
}

// openThumbnail returns the cached rendition of an object, making it on first
// use. ok is false when the original should be sent instead.
func openThumbnail(savePath, objectPath string, source *os.File, size int64, spec thumbnailSpec) (_ *os.File, ok bool) {
	folder := thumbnailFolder(savePath, objectPath)
	target := filepath.Join(folder, spec.name())
	if file, ok, done := cachedThumbnail(target); done {
		return file, ok
	}
	lock, _ := thumbnailFlight.LoadOrStore(target, &sync.Mutex{})
	mutex := lock.(*sync.Mutex)
	mutex.Lock()
	defer func() {
		thumbnailFlight.Delete(target)
		mutex.Unlock()
	}()
	if file, ok, done := cachedThumbnail(target); done {
		return file, ok
	}
	thumbnailSlots <- struct{}{}
	body, err := makeThumbnail(source, spec)
	<-thumbnailSlots
	if err != nil || int64(len(body)) >= size {
		// An empty file records that the original is the better answer.
		body = nil
	}
	if err := writeThumbnail(folder, target, body); err != nil {
		logrus.WithError(err).Warn("image rendition could not be stored")
		return nil, false
	}
	file, ok, _ := cachedThumbnail(target)
	return file, ok
}

func cachedThumbnail(target string) (file *os.File, ok, done bool) {
	file, err := os.Open(target)
	if err != nil {
		return nil, false, false
	}
	if info, err := file.Stat(); err != nil || info.Size() == 0 {
		file.Close()
		return nil, false, true
	}
	return file, true, true
}

func writeThumbnail(folder, target string, body []byte) error {
	if err := os.MkdirAll(folder, 0o750); err != nil {
		return err
	}
	part, err := os.CreateTemp(folder, "part-*")
	if err != nil {
		return err
	}
	defer os.Remove(part.Name())
	_, err = part.Write(body)
	if err = errors.Join(err, part.Close()); err != nil {
		return err
	}
	return os.Rename(part.Name(), target)
}

// dropThumbnails forgets renditions of an object that no longer exists.
func dropThumbnails(savePath, objectPath string) {
	_ = os.RemoveAll(thumbnailFolder(savePath, objectPath))
}

func makeThumbnail(source io.ReadSeeker, spec thumbnailSpec) ([]byte, error) {
	if _, err := source.Seek(0, io.SeekStart); err != nil {
		return nil, err
	}
	config, format, err := image.DecodeConfig(source)
	if err != nil {
		return nil, err
	}
	// An animation must not be reduced to its first frame.
	if format == "gif" || config.Width <= 0 || config.Height <= 0 || config.Width > thumbnailMaxPixels/config.Height {
		return nil, image.ErrFormat
	}
	turn := 1
	if format == "jpeg" {
		if _, err := source.Seek(0, io.SeekStart); err != nil {
			return nil, err
		}
		turn = jpegOrientation(source)
	}
	if _, err := source.Seek(0, io.SeekStart); err != nil {
		return nil, err
	}
	original, _, err := image.Decode(source)
	if err != nil {
		return nil, err
	}
	// Orientations 5-8 lie on their side: measure the frame the same way.
	width, height := spec.width, spec.height
	if turn >= 5 {
		width, height = height, width
	}
	crop, to := fit(original.Bounds(), width, height, spec.fill)
	small := image.NewRGBA(to)
	draw.CatmullRom.Scale(small, to, original, crop, draw.Src, nil)
	upright := orient(small, turn)
	var out bytes.Buffer
	if upright.Opaque() {
		err = jpeg.Encode(&out, upright, &jpeg.Options{Quality: 80})
	} else {
		err = (&png.Encoder{CompressionLevel: png.BestCompression}).Encode(&out, upright)
	}
	return out.Bytes(), err
}

// fit picks the part of the source to use and the size to draw it at, never larger than it is.
func fit(from image.Rectangle, width, height int, fill bool) (image.Rectangle, image.Rectangle) {
	w, h := from.Dx(), from.Dy()
	if fill {
		if w*height > h*width {
			cut := max(1, h*width/height)
			from.Min.X += (w - cut) / 2
			from.Max.X = from.Min.X + cut
		} else {
			cut := max(1, w*height/width)
			from.Min.Y += (h - cut) / 2
			from.Max.Y = from.Min.Y + cut
		}
		w, h = from.Dx(), from.Dy()
	}
	scale := min(1, float64(width)/float64(w), float64(height)/float64(h))
	return from, image.Rect(0, 0, max(1, int(float64(w)*scale+0.5)), max(1, int(float64(h)*scale+0.5)))
}

// orient applies an EXIF orientation (1-8).
func orient(src *image.RGBA, turn int) *image.RGBA {
	if turn <= 1 || turn > 8 {
		return src
	}
	w, h := src.Bounds().Dx(), src.Bounds().Dy()
	size := image.Rect(0, 0, w, h)
	if turn >= 5 {
		size = image.Rect(0, 0, h, w)
	}
	out := image.NewRGBA(size)
	for y := range h {
		for x := range w {
			var tx, ty int
			switch turn {
			case 2:
				tx, ty = w-1-x, y
			case 3:
				tx, ty = w-1-x, h-1-y
			case 4:
				tx, ty = x, h-1-y
			case 5:
				tx, ty = y, x
			case 6:
				tx, ty = h-1-y, x
			case 7:
				tx, ty = h-1-y, w-1-x
			case 8:
				tx, ty = y, w-1-x
			}
			out.SetRGBA(tx, ty, src.At(x, y).(color.RGBA))
		}
	}
	return out
}

// jpegOrientation reads tag 0x0112 from the EXIF block; 1 (upright) when there is none.
func jpegOrientation(source io.Reader) int {
	reader := bufio.NewReader(source)
	var marker [4]byte
	if _, err := io.ReadFull(reader, marker[:2]); err != nil || marker[0] != 0xff || marker[1] != 0xd8 {
		return 1
	}
	for {
		if _, err := io.ReadFull(reader, marker[:]); err != nil || marker[0] != 0xff || marker[1] == 0xda {
			return 1
		}
		length := int(binary.BigEndian.Uint16(marker[2:])) - 2
		if length < 0 {
			return 1
		}
		if marker[1] != 0xe1 {
			if _, err := reader.Discard(length); err != nil {
				return 1
			}
			continue
		}
		block := make([]byte, length)
		if _, err := io.ReadFull(reader, block); err != nil {
			return 1
		}
		if !bytes.HasPrefix(block, []byte("Exif\x00\x00")) {
			continue
		}
		return tiffOrientation(block[6:])
	}
}

func tiffOrientation(data []byte) int {
	if len(data) < 8 {
		return 1
	}
	var order binary.ByteOrder = binary.BigEndian
	if data[0] == 'I' {
		order = binary.LittleEndian
	}
	start := uint64(order.Uint32(data[4:]))
	if start+2 > uint64(len(data)) {
		return 1
	}
	entries := data[start+2:]
	for range order.Uint16(data[start:]) {
		if len(entries) < 12 {
			return 1
		}
		if order.Uint16(entries) == 0x0112 {
			if value := int(order.Uint16(entries[8:])); value >= 1 && value <= 8 {
				return value
			}
			return 1
		}
		entries = entries[12:]
	}
	return 1
}
