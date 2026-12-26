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
	servants := &webServants{
		communityLoose: &communityLooseSrv{DaoServant: ds},
		communityPriv:  &communityPrivSrv{DaoServant: ds, oss: _oss},
		columnsLoose:   &columnsLooseSrv{DaoServant: ds, oss: _oss},
		columnsPriv:    &columnsPrivSrv{DaoServant: ds, oss: _oss},
		identity:       &identitySrv{DaoServant: ds},
		admin:          newAdminSrv(ds, _wc, _siteSettings),
		audit:          newAuditSrv(ds, _oss),
		core:           newCoreSrv(ds, _oss, _wc, security),
		courseLoose:    newCourseLooseSrv(ds, _oss),
		coursePriv:     newCoursePrivSrv(ds, _oss),
		courseAdmin:    newCourseAdminSrv(ds, _oss),
		chat:           newChatSrv(ds, _ac),
		relax:          newRelaxSrv(ds, _wc),
		loose:          newLooseSrv(ds, _ac),
		priv:           newPrivSrv(ds, _oss),
		pub:            newPubSrv(ds, security),
		trends:         newTrendsSrv(ds),
		followship:     newFollowshipSrv(ds),
		site:           newSiteSrv(_siteSettings, security, githubAuth, codebergAuth, ircAuth),
	}
	servants.registerRoutes(e)
	if conf.CoursesEnabled() {
		e.PUT("/v1/course/upload/:id", putLocalCourseUpload)
	}
	registerMessageStream(e, _ds)
	registerWriteCaptcha(e)
	registerAccountSecurity(e, security, _ds)
	registerAccountOAuth(e, githubAuth)
	registerAccountOAuth(e, codebergAuth)
	registerIRCLogin(e, ircAuth)
	registerPublicMedia(e, _oss)
	registerOpsTools(e, conf.MustGormDB(), conf.MustRedisClient(), conf.OpsSQLSetting)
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
