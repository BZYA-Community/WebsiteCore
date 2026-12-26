// Copyright 2023 ROC. All rights reserved.
// Use of this source code is governed by a MIT style
// license that can be found in the LICENSE file.

package jinzhu

import (
	"github.com/BZYA-Community/WebsiteCore/internal/conf"
)

// 数据库表名，统一使用 _<table name>_ 的形式命名， 比如tag表 => _tag_
var (
	_comment_         string
	_commentMetric_   string
	_following_       string
	_message_         string
	_post_            string
	_post_metric_     string
	_post_by_comment_ string
	_post_by_media_   string
	_user_            string
	_userRelation_    string
	_userMetric_      string
)

func initTableName() {
	m := conf.DatabaseSetting.TableNames()
	_comment_ = m[conf.TableComment]
	_commentMetric_ = m[conf.TableCommentMetric]
	_following_ = m[conf.TableFollowing]
	_message_ = m[conf.TableMessage]
	_post_ = m[conf.TablePost]
	_post_metric_ = m[conf.TablePostMetric]
	_post_by_comment_ = m[conf.TablePostByComment]
	_post_by_media_ = m[conf.TablePostByMedia]
	_user_ = m[conf.TableUser]
	_userRelation_ = m[conf.TableUserRelation]
	_userMetric_ = m[conf.TableUserMetric]
}
