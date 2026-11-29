// Copyright 2022 ROC. All rights reserved.
// Use of this source code is governed by a MIT style
// license that can be found in the LICENSE file.

//go:build !(slim && embed)
// +build !slim !embed

package statick

import (
	"net/http"

	"github.com/BZYA-Community/WebsiteCore/web"
	"github.com/gin-gonic/gin"
)

// RegisterWebStatick register web static assets route
func RegisterWebStatick(e *gin.Engine) {
	routeWebStatic(e, "/", "/index.html", "/favicon.ico", "/logo.png", "/icon.svg", "/icons/*filepath", "/sw.js", "/manifest.json", "/assets/*filepath")
}

func routeWebStatic(e *gin.Engine, paths ...string) {
	staticHandler := http.FileServer(web.NewFileSystem())
	handler := func(c *gin.Context) {
		staticHandler.ServeHTTP(c.Writer, c.Request)
	}
	for _, path := range paths {
		e.GET(path, handler)
		e.HEAD(path, handler)
	}
}
