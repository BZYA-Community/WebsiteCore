// Copyright 2022 ROC. All rights reserved.
// Use of this source code is governed by a MIT style
// license that can be found in the LICENSE file.

package dbr

import (
	"strings"

	"github.com/BZYA-Community/WebsiteCore/internal/conf"
)

// ObjectURL 把存储对象键展开为对外可访问地址。
// 导出供没有 Format() 的类型（如 Column）在读取处调用。
//
// 持久化只保存对象键（或外部 http(s) 地址），完整 OSS 直链不再落库，见 #227。
// 读取时按 conf.GetOssDomain() 展开，因此 Bucket/Endpoint 只由服务端配置决定。
//
// 兼容历史数据: 已是完整 URL 的记录原样返回, 等迁移 0041 转换。
// 本函数保持无 error 签名以适配既有 Format() 调用方; 测试环境可能未初始化
// conf, 此时 GetOssDomain 会解引用 nil 配置, 用 recover 退化为原值。
func ObjectURL(value string) string {
	if key := ObjectKey(value); key != "" {
		if link := conf.PublicMediaURL(key); link != "" {
			return link
		}
	}
	if value == "" || hasURLScheme(value) {
		return value
	}
	domain, ok := ossDomain()
	if !ok {
		return value
	}
	return domain + value
}

func hasURLScheme(v string) bool {
	return strings.HasPrefix(v, "http://") || strings.HasPrefix(v, "https://")
}

// ObjectKey 把完整直链还原为对象键, 已是键时原样返回。
// 写入路径用它把客户端回传的地址归一化后再落库 (#227)。
func ObjectKey(value string) string {
	if value == "" {
		return value
	}
	if key, ok := conf.PrivateMediaObjectKey(value); ok {
		return key
	}
	domain, ok := ossDomain()
	if !ok || !strings.HasPrefix(value, domain) {
		return value
	}
	return strings.TrimPrefix(value, domain)
}

func ossDomain() (domain string, ok bool) {
	defer func() {
		if recover() != nil {
			domain, ok = "", false
		}
	}()
	d := conf.GetOssDomain()
	return d, d != ""
}
