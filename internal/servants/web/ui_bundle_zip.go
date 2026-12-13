package web

import (
	"archive/zip"
	"bytes"
	"context"
	"errors"
	"io"
	"net/url"
	"path"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"golang.org/x/net/html"
	"golang.org/x/text/cases"
	"golang.org/x/text/unicode/norm"
)

const (
	uiBundleZipMax      = 12 << 20
	uiBundleExpandedMax = 32 << 20
	uiBundleAssetMax    = 8 << 20
	uiBundleFileMax     = 256
	uiBundleEntryMax    = 2 * uiBundleFileMax
	uiBundlePathMax     = 240
)

var errUIBundleInvalid = errors.New("invalid custom frontend ZIP")

type uiBundleAsset struct {
	BundleID string
	Path     string
	Content  []byte
}

var uiBundleContentTypes = map[string]string{
	".html":  "text/html; charset=utf-8",
	".js":    "text/javascript; charset=utf-8",
	".mjs":   "text/javascript; charset=utf-8",
	".css":   "text/css; charset=utf-8",
	".json":  "application/json",
	".map":   "application/json",
	".txt":   "text/plain; charset=utf-8",
	".png":   "image/png",
	".jpg":   "image/jpeg",
	".jpeg":  "image/jpeg",
	".gif":   "image/gif",
	".webp":  "image/webp",
	".avif":  "image/avif",
	".ico":   "image/x-icon",
	".svg":   "image/svg+xml",
	".woff":  "font/woff",
	".woff2": "font/woff2",
	".otf":   "font/otf",
	".ttf":   "font/ttf",
	".mp4":   "video/mp4",
	".webm":  "video/webm",
	".mp3":   "audio/mpeg",
	".ogg":   "audio/ogg",
	".wav":   "audio/wav",
}

func uiBundleContentType(name string) string {
	return uiBundleContentTypes[strings.ToLower(path.Ext(name))]
}

func validUIBundlePath(name string) bool {
	if len(name) == 0 || len(name) > uiBundlePathMax || !utf8.ValidString(name) || !norm.NFC.IsNormalString(name) {
		return false
	}
	for _, part := range strings.Split(name, "/") {
		if len(part) == 0 || len(part) > 120 || strings.HasPrefix(part, ".") || strings.HasSuffix(part, ".") {
			return false
		}
		for _, char := range part {
			if !unicode.IsLetter(char) && !unicode.IsNumber(char) && !unicode.IsMark(char) && !strings.ContainsRune("._-@+", char) {
				return false
			}
		}
		base, _, _ := strings.Cut(strings.ToUpper(part), ".")
		if slices.Contains([]string{"CON", "PRN", "AUX", "NUL"}, base) ||
			(strings.HasPrefix(base, "COM") || strings.HasPrefix(base, "LPT")) &&
				slices.Contains([]string{"1", "2", "3", "4", "5", "6", "7", "8", "9", "¹", "²", "³"}, base[3:]) {
			return false
		}
	}
	return true
}

func parseUIBundleZip(ctx context.Context, body []byte) ([]uiBundleAsset, int, error) {
	if len(body) > uiBundleZipMax || !bytes.HasPrefix(body, []byte("PK\x03\x04")) {
		return nil, 0, errUIBundleInvalid
	}
	reader, err := zip.NewReader(bytes.NewReader(body), int64(len(body)))
	if err != nil || len(reader.File) == 0 || len(reader.File) > uiBundleEntryMax {
		return nil, 0, errUIBundleInvalid
	}
	// Track explicit entries separately from inferred directories. This also
	// rejects portable-filesystem collisions such as Assets and assets.
	type entry struct {
		name      string
		directory bool
		explicit  bool
	}
	entries := make(map[string]entry, len(reader.File))
	fold := cases.Fold()
	mark := func(name string, directory, explicit bool) bool {
		key := fold.String(name)
		previous, found := entries[key]
		if found && (previous.name != name || previous.directory != directory || previous.explicit && explicit) {
			return false
		}
		entries[key] = entry{name, directory, explicit || previous.explicit}
		return true
	}
	assets := make([]uiBundleAsset, 0, len(reader.File))
	total := 0
	hasHome := false
	for _, source := range reader.File {
		if err := ctx.Err(); err != nil {
			return nil, 0, err
		}
		isDirectory := strings.HasSuffix(source.Name, "/")
		name := strings.TrimSuffix(source.Name, "/")
		if !validUIBundlePath(name) || !mark(name, isDirectory, true) {
			return nil, 0, errUIBundleInvalid
		}
		for directory := path.Dir(name); directory != "."; directory = path.Dir(directory) {
			if !mark(directory, true, false) {
				return nil, 0, errUIBundleInvalid
			}
		}
		if isDirectory {
			if !source.Mode().IsDir() || source.UncompressedSize64 != 0 {
				return nil, 0, errUIBundleInvalid
			}
			continue
		}
		limit := min(uiBundleAssetMax, uiBundleExpandedMax-total)
		if len(assets) >= uiBundleFileMax || !source.Mode().IsRegular() || source.Flags&1 != 0 || uiBundleContentType(name) == "" ||
			source.UncompressedSize64 > uint64(limit) {
			return nil, 0, errUIBundleInvalid
		}
		input, err := source.Open()
		if err != nil {
			return nil, 0, errUIBundleInvalid
		}
		content, readErr := io.ReadAll(io.LimitReader(input, int64(limit)+1))
		closeErr := input.Close()
		if readErr != nil || closeErr != nil || len(content) > limit || uint64(len(content)) != source.UncompressedSize64 {
			return nil, 0, errUIBundleInvalid
		}
		total += len(content)
		if name == "index.html" && len(bytes.TrimSpace(content)) != 0 {
			hasHome = true
		}
		assets = append(assets, uiBundleAsset{Path: name, Content: content})
	}
	if !hasHome {
		return nil, 0, errUIBundleInvalid
	}
	for _, asset := range assets {
		if strings.EqualFold(path.Ext(asset.Path), ".html") && !validUIBundleHTML(asset.Path, asset.Content) {
			return nil, 0, errUIBundleInvalid
		}
	}
	return assets, total, nil
}

func validUIBundleHTML(name string, content []byte) bool {
	if !utf8.Valid(content) {
		return false
	}
	tokenizer := html.NewTokenizer(bytes.NewReader(content))
	for {
		switch tokenizer.Next() {
		case html.ErrorToken:
			return tokenizer.Err() == io.EOF
		case html.StartTagToken, html.SelfClosingTagToken:
			token := tokenizer.Token()
			if token.Data == "base" {
				return false
			}
			for _, attr := range token.Attr {
				switch {
				case attr.Key == "src", attr.Key == "poster", attr.Key == "href" && slices.Contains([]string{"link", "image", "use"}, token.Data):
					allowData := slices.Contains([]string{"img", "image", "source", "video", "audio"}, token.Data)
					if !validUIBundleResource(name, attr.Val, allowData) {
						return false
					}
				case attr.Key == "srcset" || attr.Key == "imagesrcset":
					for source := range strings.SplitSeq(attr.Val, ",") {
						if values := strings.Fields(source); len(values) > 0 && !validUIBundleResource(name, values[0], false) {
							return false
						}
					}
				}
			}
		}
	}
}

func validUIBundleResource(name, value string, allowData bool) bool {
	value = strings.TrimSpace(value)
	if allowData && strings.HasPrefix(strings.ToLower(value), "data:") {
		return true
	}
	resource, err := url.Parse(value)
	if err != nil || resource.IsAbs() || resource.Host != "" || strings.HasPrefix(resource.Path, "/") ||
		strings.ContainsRune(resource.Path, '\\') {
		return false
	}
	if resource.Path == "" {
		return true
	}
	asset := path.Join(path.Dir(name), resource.Path)
	return validUIBundlePath(asset)
}
