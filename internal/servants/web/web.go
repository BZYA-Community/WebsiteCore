// Copyright 2022 ROC. All rights reserved.
// Use of this source code is governed by a MIT style
// license that can be found in the LICENSE file.

package web

import (
	"sync"

	"github.com/BZYA-Community/WebsiteCore/internal/conf"
	"github.com/BZYA-Community/WebsiteCore/internal/core"
	"github.com/BZYA-Community/WebsiteCore/internal/dao"
	"github.com/BZYA-Community/WebsiteCore/internal/dao/cache"
	"github.com/BZYA-Community/WebsiteCore/internal/servants/base"
	"github.com/BZYA-Community/WebsiteCore/internal/sitesetting"
	"github.com/alimy/tryst/cfg"
	"github.com/gin-gonic/gin"
)

var (
	_disallowUserRegister bool
	_ds                   core.DataService
	_ac                   core.AppCache
	_wc                   core.WebCache
	_oss                  core.ObjectStorageService
	_siteSettings         *sitesetting.Service
	_onceInitial          sync.Once
)

// RouteWeb register web route
func RouteWeb(e *gin.Engine) {
	routeWeb(e, newGitHubOAuth)
}

func routeWeb(e *gin.Engine, github func(*accountSecurity) *accountOAuth) {
	lazyInitial()
	ds := base.NewDaoServant()
	security := newAccountSecurity()
	githubAuth := github(security)
	codebergAuth := newCodebergOAuth(security)
	ircAuth := newIRCLogin(security)
	routes := newWebRouteGroups(webRouteDeps{
		ds:            ds,
		oss:           _oss,
		ac:            _ac,
		wc:            _wc,
		settings:      _siteSettings,
		security:      security,
		securityData:  _ds,
		recoveryCache: cache.NewRedisCache(),
		github:        githubAuth,
		codeberg:      codebergAuth,
		irc:           ircAuth,
		ops:           newOpsTools(conf.MustGormDB(), conf.MustRedisClient(), conf.OpsSQLSetting),
		messageStore:  _ds,
	})
	for _, group := range routes {
		if group.enabled != nil && !group.enabled() {
			continue
		}
		registerRouteGroup(e, group)
	}
	startMessageStreamListener()
	// shedule jobs if need
	scheduleJobs()
	scheduleReviewJobs()
}

// lazyInitial do some package lazy initialize for performance
func lazyInitial() {
	_onceInitial.Do(func() {
		_disallowUserRegister = cfg.If("Web:DisallowUserRegister")
		_oss = dao.ObjectStorageService()
		_ds = dao.DataService()
		_ac = cache.NewAppCache()
		_wc = cache.NewWebCache()
		_siteSettings = sitesetting.NewService(conf.MustGormDB())
	})
}
