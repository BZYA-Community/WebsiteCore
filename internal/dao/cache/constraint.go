//go:build constraint

package cache

import (
	"github.com/BZYA-Community/WebsiteCore/internal/core"
)

var (
	_ core.RedisCache = (*redisCache)(nil)
)
