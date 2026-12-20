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
	for _, file := range []string{"index.html", "app.js", "app.css", "NOTICES.txt", "favicon.ico", "apple-touch-icon.png"} {
		handler := func(c *gin.Context) {
			c.Header("Cache-Control", "no-cache")
			http.ServeFileFS(c.Writer, c.Request, starisle.Assets, "service-dist/"+file)
		}
		e.GET("/"+file, handler)
		e.HEAD("/"+file, handler)
		if file == "index.html" {
			e.GET("/", handler)
			e.HEAD("/", handler)
		}
	}
}
