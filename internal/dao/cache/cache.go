// Copyright 2022 ROC. All rights reserved.
// Use of this source code is governed by a MIT style
// license that can be found in the LICENSE file.

package cache

import (
	"sync"

	"github.com/BZYA-Community/WebsiteCore/internal/conf"
	"github.com/BZYA-Community/WebsiteCore/internal/core"
)

var _onceInit sync.Once

func NewRedisCache() core.RedisCache {
	return &redisCache{
		c: conf.MustRedisClient(),
	}
}

func NewWebCache() core.WebCache {
	lazyInitial()
	return _webCache
}

func NewAppCache() core.AppCache {
	lazyInitial()
	return _appCache
}

func lazyInitial() {
	_onceInit.Do(func() {
		_appCache = newAppCache()
		_webCache = newWebCache(_appCache)
	})
}
