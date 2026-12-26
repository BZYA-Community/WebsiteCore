// Copyright 2022 ROC. All rights reserved.
// Use of this source code is governed by a MIT style
// license that can be found in the LICENSE file.

package app

import (
	"github.com/BZYA-Community/WebsiteCore/internal/conf"
	"github.com/BZYA-Community/WebsiteCore/pkg/convert"
	"github.com/gin-gonic/gin"
)

func GetPageInfo(c *gin.Context) (page, pageSize int) {
	page = convert.StrTo(c.Query("page")).MustInt()
	if page <= 0 {
		page = 1
	}
	pageSize = convert.StrTo(c.Query("page_size")).MustInt()
	if pageSize <= 0 {
		pageSize = conf.AppSetting.DefaultPageSize
	} else if pageSize > conf.AppSetting.MaxPageSize {
		pageSize = conf.AppSetting.MaxPageSize
	}
	return
}
