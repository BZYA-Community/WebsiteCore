// Copyright 2022 ROC. All rights reserved.
// Use of this source code is governed by a MIT style
// license that can be found in the LICENSE file.

package web

import (
	"sync"

	api "github.com/BZYA-Community/WebsiteCore/auto/api/v1"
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
	api.RegisterCommunityLooseServant(e, &communityLooseSrv{DaoServant: ds})
	api.RegisterCommunityPrivServant(e, &communityPrivSrv{DaoServant: ds, oss: _oss})
	api.RegisterColumnsLooseServant(e, &columnsLooseSrv{DaoServant: ds, oss: _oss})
	api.RegisterColumnsPrivServant(e, &columnsPrivSrv{DaoServant: ds, oss: _oss})
	api.RegisterIdentityServant(e, &identitySrv{DaoServant: ds})
	// aways register servants
	api.RegisterAdminServant(e, newAdminSrv(ds, _wc, _siteSettings))
	api.RegisterAuditServant(e, newAuditSrv(ds, _oss))
	api.RegisterCoreServant(e, newCoreSrv(ds, _oss, _wc, security))
	if conf.CoursesEnabled() {
		api.RegisterCourseLooseServant(e, newCourseLooseSrv(ds, _oss))
		api.RegisterCoursePrivServant(e, newCoursePrivSrv(ds, _oss))
		api.RegisterCourseAdminServant(e, newCourseAdminSrv(ds, _oss))
		e.PUT("/v1/course/upload/:id", putLocalCourseUpload)
	}
	api.RegisterChatServant(e, newChatSrv(ds, _ac))
	registerMessageStream(e, _ds)
	registerWriteCaptcha(e)
	registerAccountSecurity(e, security, _ds)
	registerBrowserSession(e)
	githubAuth := github(security)
	registerAccountOAuth(e, githubAuth)
	codebergAuth := newCodebergOAuth(security)
	registerAccountOAuth(e, codebergAuth)
	ircAuth := newIRCLogin(security)
	registerIRCLogin(e, ircAuth)
	registerPublicMedia(e, _oss)
	registerOpsTools(e, conf.MustGormDB(), conf.MustRedisClient(), conf.OpsSQLSetting)
	api.RegisterRelaxServant(e, newRelaxSrv(ds, _wc), newRelaxChain())
	api.RegisterLooseServant(e, newLooseSrv(ds, _ac))
	api.RegisterPrivServant(e, newPrivSrv(ds, _oss), newPrivChain())
	api.RegisterPubServant(e, newPubSrv(ds, security))
	api.RegisterTrendsServant(e, newTrendsSrv(ds))
	api.RegisterFollowshipServant(e, newFollowshipSrv(ds))
	api.RegisterSiteServant(e, newSiteSrv(_siteSettings, security, githubAuth, codebergAuth, ircAuth))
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
