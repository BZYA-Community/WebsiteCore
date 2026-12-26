package web

import (
	"net/http"
	"net/url"
	"path"
	"strings"

	"github.com/BZYA-Community/WebsiteCore/internal/conf"
	"github.com/BZYA-Community/WebsiteCore/internal/core"
	"github.com/gin-gonic/gin"
)

func publicMediaRouteGroups(storage core.ObjectStorageService) []routeGroup {
	if !conf.PrivateMediaEnabled() {
		return nil
	}
	return []routeGroup{
		publicGroup("publicMedia", []route{
			rawGet(conf.PublicMediaPath+":token", publicMediaRedirect(storage, conf.PublicMediaTokenKey)),
		}),
	}
}

func publicMediaRedirect(storage core.ObjectStorageService, tokenKey func(string) (string, bool)) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Header("Cache-Control", "private, no-store")
		c.Header("Referrer-Policy", "no-referrer")
		key, ok := tokenKey(c.Param("token"))
		if !ok || !conf.PublicMediaKey(key) {
			c.Status(http.StatusNotFound)
			return
		}
		// Limit this path to assets already exposed to the client by the app.
		// Never sign a key in the attachment/ namespace from this route.
		signed, err := storage.SignURL(key, 300)
		u, parseErr := url.Parse(signed)
		if err != nil || parseErr != nil || u.Scheme != "https" || u.Hostname() == "" || u.User != nil {
			c.Status(http.StatusBadGateway)
			return
		}
		c.Redirect(http.StatusTemporaryRedirect, signed)
	}
}

func communityDownloadKey(key string) bool {
	return strings.HasPrefix(key, "attachment/") && len(key) > len("attachment/") &&
		!strings.HasPrefix(key, courseVideoPrefix) && path.Clean(key) == key &&
		!strings.ContainsAny(key, "%?#\\")
}
