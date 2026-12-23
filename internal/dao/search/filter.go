// Copyright 2022 ROC. All rights reserved.
// Use of this source code is governed by a MIT style
// license that can be found in the LICENSE file.

package search

import (
	"github.com/BZYA-Community/WebsiteCore/internal/application/searchindex"
	"github.com/BZYA-Community/WebsiteCore/internal/core"
	"github.com/BZYA-Community/WebsiteCore/internal/core/ms"
)

type tweetSearchFilter struct{}

func (s *tweetSearchFilter) filterResp(user *ms.User, resp *core.QueryResp) {
	if user != nil && !user.HasPermission("post.view") {
		resp.Items, resp.Total = []*ms.PostFormated{}, 0
		return
	}
	// Search only returns approved content, regardless of viewer privilege.
	canViewPrivate := user != nil && user.HasPermission("content.view_private")
	items := make([]*ms.PostFormated, 0, len(resp.Items))
	for _, item := range resp.Items {
		if !searchindex.SearchResultAllowed(item) {
			continue
		}
		// Only explicit private-content access bypasses visibility filtering.
		if !canViewPrivate {
			if user == nil {
				if item.Visibility != core.PostVisitPublic {
					continue
				}
			} else if (item.Visibility == core.PostVisitPrivate || item.Visibility == core.PostVisitFriend) && user.ID != item.UserID {
				// 好友功能已移除: 好友可见与私密同口径(仅作者本人可见)
				continue
			}
		}
		items = append(items, item)
	}
	if removed := len(resp.Items) - len(items); removed > 0 {
		resp.Total -= int64(removed)
		if resp.Total < 0 {
			resp.Total = 0
		}
	}
	resp.Items = items
}
