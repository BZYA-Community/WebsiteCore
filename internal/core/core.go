// Copyright 2022 ROC. All rights reserved.
// Use of this source code is governed by a MIT style
// license that can be found in the LICENSE file.

package core

// DataService 数据服务集成
type DataService interface {
	ColumnService
	// 消息服务
	MessageService

	// 话题服务
	TopicService

	// 推文服务
	TweetService
	TweetManageService
	TweetHelpService

	// 推文指标服务
	UserMetricServantA
	TweetMetricServantA
	CommentMetricServantA

	// 动态信息相关服务
	TrendsManageServantA

	// 评论服务
	CommentService
	CommentManageService

	// 课程服务
	CourseService
	CourseManageService
	CourseUploadService

	// 项目服务
	ProjectService

	// 动态互动块: 投票/求助/招募/项目进展
	PostPanelService

	// 活动与每周精选
	EventService
	DigestService

	// 用户服务
	UserManageService
	IdentityService
	FollowingManageService
	UserRelationService

	// 站点管理服务(用户管理/内容审核)
	SiteAdminService
	ReviewService

	// 安全服务
	SecurityService
	AttachmentCheckService
}

// WebDataServantA Web数据服务集成(版本A)
type WebDataServantA interface {
	// 话题服务
	TopicServantA

	// 推文服务
	TweetServantA
	TweetManageServantA
	TweetHelpServantA
}
