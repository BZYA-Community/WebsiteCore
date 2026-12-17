package v1

import (
	"github.com/BZYA-Community/WebsiteCore/internal/model/web"
	. "github.com/alimy/mir/v5"
)

// Events 活动日历与每周精选
type Events struct {
	Schema `mir:"v1,chain"`

	// Events 即将开始或往期的活动
	Events func(Get, web.EventsReq) web.EventsResp `mir:"events"`
	// Event 活动详情
	Event func(Get, web.EventReq) web.EventResp `mir:"event"`
	// SignUpEvent 报名或取消报名
	SignUpEvent func(Post, web.SignUpEventReq) web.EventResp `mir:"event/signup"`
	// SaveEvent 新建或修改活动
	SaveEvent func(Post, web.SaveEventReq) web.EventResp `mir:"admin/event"`
	// EventAction 取消、恢复或删除活动
	EventAction func(Post, web.EventActionReq) `mir:"admin/event/action"`

	// Digests 各期精选
	Digests func(Get, web.DigestsReq) web.DigestsResp `mir:"digests"`
	// Digest 一期精选; 不带 id 时为最新一期
	Digest func(Get, web.DigestReq) web.DigestResp `mir:"digest"`
	// SaveDigest 编辑、发布或撤回精选
	SaveDigest func(Post, web.SaveDigestReq) web.DigestResp `mir:"admin/digest"`
	// DraftDigest 立即整理上一周
	DraftDigest func(Post, web.DraftDigestReq) web.DigestResp `mir:"admin/digest/draft"`
}
