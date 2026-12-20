//go:build starisle && !(slim && embed)

package statick

import (
	"net/http"

	"github.com/BZYA-Community/WebsiteCore/starisle"
	"github.com/gin-gonic/gin"
)

// RegisterWebStatick serves the hash-routed client only at its public entry points.
// Assets use stable names, so browsers must revalidate them after every release.
func RegisterWebStatick(e *gin.Engine) {
	for _, file := range []string{
		"index.html", "app.js", "app.css", "NOTICES.txt", "manifest.json", "sw.js",
		"favicon.ico", "icon.svg", "apple-touch-icon.png", "logo.png",
		"icons/favicon-96x96.png", "icons/web-app-manifest-192x192.png", "icons/web-app-manifest-512x512.png",
	} {
		handler := func(c *gin.Context) {
			c.Header("Cache-Control", "no-cache")
			switch file {
			case "manifest.json":
				c.Header("Content-Type", "application/manifest+json")
			case "sw.js":
				c.Header("Content-Type", "text/javascript; charset=utf-8")
			}
			http.ServeFileFS(c.Writer, c.Request, starisle.Assets, "service-dist/"+file)
		}
		e.GET("/"+file, handler)
		e.HEAD("/"+file, handler)
		switch file {
		case "index.html":
			e.GET("/", handler)
			e.HEAD("/", handler)
		case "apple-touch-icon.png":
			e.GET("/icons/apple-touch-icon.png", handler)
			e.HEAD("/icons/apple-touch-icon.png", handler)
		}
	}
}
