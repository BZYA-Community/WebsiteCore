// Copyright 2023 ROC. All rights reserved.
// Use of this source code is governed by a MIT style
// license that can be found in the LICENSE file.

package cs

const (
	// 推文可见性
	TweetVisitPublic    TweetVisibleType = 90
	TweetVisitPrivate   TweetVisibleType = 0
	TweetVisitFriend    TweetVisibleType = 50
	TweetVisitFollowing TweetVisibleType = 60

	// 用户推文列表样式
	StyleUserTweetsGuest uint8 = iota
	StyleUserTweetsSelf
	StyleUserTweetsAdmin
	StyleUserTweetsFriend
	StyleUserTweetsFollowing
)

type (
	// TweetVisibleType 推文可见性: 0私密 10充电可见 20订阅可见 30保留 40保留 50好友可见 60关注可见 70保留 80保留 90公开',
	TweetVisibleType uint8
)
