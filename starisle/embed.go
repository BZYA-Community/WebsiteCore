//go:build starisle && !(slim && embed)

// Package starisle contains only the four public files from the service build.
// Explicit paths prevent stale output, maps or local data entering the binary.
package starisle

import "embed"

// Assets is the same-origin client produced by npm run build.
//
//go:embed service-dist/index.html service-dist/app.js service-dist/app.css service-dist/NOTICES.txt
var Assets embed.FS
