//go:build starisle && !(slim && embed)

// Package starisle contains only the public files from the service build.
// Explicit paths prevent stale output, maps or local data entering the binary.
package starisle

import "embed"

// Assets is the same-origin client produced by yarn build.
//
//go:embed service-dist/index.html service-dist/app.js service-dist/app.css service-dist/NOTICES.txt
//go:embed service-dist/favicon.ico service-dist/apple-touch-icon.png
var Assets embed.FS
