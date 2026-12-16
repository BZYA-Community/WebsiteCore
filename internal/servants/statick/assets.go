// Copyright 2022 ROC. All rights reserved.
// Use of this source code is governed by a MIT style
// license that can be found in the LICENSE file.

package statick

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"io"
	"io/fs"
	"mime"
	"net/http"
	"path"
	"strconv"
	"strings"
	"sync"
	"time"
)

// assetHandler serves the built frontend from an embedded file system.
//
// Embedded files carry no modification time, so the standard file server sends
// neither validators nor cache headers and every visit downloads everything
// again, uncompressed. Here hashed files under /assets are cached for good, the
// rest is revalidated by ETag, and the .br/.gz files written next to each text
// asset at build time are used when the browser accepts them.
type assetHandler struct {
	files http.FileSystem
	// path (including encoding suffix) -> *asset; the files never change while running.
	cache sync.Map
}

type asset struct {
	body []byte
	etag string
}

func (h *assetHandler) load(name string) (*asset, error) {
	if hit, ok := h.cache.Load(name); ok {
		return hit.(*asset), nil
	}
	file, err := h.files.Open(name)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	info, err := file.Stat()
	if err != nil {
		return nil, err
	}
	if info.IsDir() {
		return nil, fs.ErrNotExist
	}
	body, err := io.ReadAll(file)
	if err != nil {
		return nil, err
	}
	sum := sha256.Sum256(body)
	loaded := &asset{body: body, etag: `"` + hex.EncodeToString(sum[:12]) + `"`}
	h.cache.Store(name, loaded)
	return loaded, nil
}

func (h *assetHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	name := path.Clean("/" + r.URL.Path)
	if name == "/" {
		name = "/index.html"
	}
	// Compressed twins are an encoding of their asset, not addresses of their own.
	if strings.HasSuffix(name, ".br") || strings.HasSuffix(name, ".gz") {
		http.NotFound(w, r)
		return
	}
	found, err := h.load(name)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	header := w.Header()
	if strings.HasPrefix(name, "/assets/") {
		header.Set("Cache-Control", "public, max-age=31536000, immutable")
	} else {
		header.Set("Cache-Control", "no-cache")
	}
	if kind := mime.TypeByExtension(path.Ext(name)); kind != "" {
		header.Set("Content-Type", kind)
	}
	for _, encoding := range []struct{ token, suffix string }{{"br", ".br"}, {"gzip", ".gz"}} {
		packed, err := h.load(name + encoding.suffix)
		if err != nil {
			continue
		}
		header.Set("Vary", "Accept-Encoding")
		if accepts(r.Header.Values("Accept-Encoding"), encoding.token) {
			header.Set("Content-Encoding", encoding.token)
			found = packed
			break
		}
	}
	header.Set("ETag", found.etag)
	http.ServeContent(w, r, "", time.Time{}, bytes.NewReader(found.body))
}

// accepts reports whether an Accept-Encoding header allows the given coding.
func accepts(values []string, coding string) bool {
	wildcard := false
	for _, part := range strings.Split(strings.Join(values, ","), ",") {
		token, params, _ := strings.Cut(part, ";")
		allowed := true
		if key, value, ok := strings.Cut(strings.TrimSpace(params), "="); ok && strings.EqualFold(strings.TrimSpace(key), "q") {
			weight, err := strconv.ParseFloat(strings.TrimSpace(value), 64)
			allowed = err == nil && weight > 0
		}
		switch token = strings.ToLower(strings.TrimSpace(token)); token {
		case coding:
			return allowed
		case "*":
			wildcard = allowed
		}
	}
	return wildcard
}
