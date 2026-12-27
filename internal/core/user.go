// Copyright 2022 ROC. All rights reserved.
// Use of this source code is governed by a MIT style
// license that can be found in the LICENSE file.

package core

import (
	"context"

	"github.com/BZYA-Community/WebsiteCore/internal/core/cs"
	"github.com/BZYA-Community/WebsiteCore/internal/core/ms"
)

// UserManageService 用户管理服务
type UserManageService interface {
	GetUserByID(id int64) (*ms.User, error)
	GetUserByUsername(username string) (*ms.User, error)
	GetUserByPhone(phone string) (*ms.User, error)
	GetUsersByIDs(ids []int64) ([]*ms.User, error)
	GetUsersByKeyword(keyword string) ([]*ms.User, error)
	UserProfileByName(username string) (*cs.UserProfile, error)
	PublicUserGitHubID(ctx context.Context, username string) (int64, error)
	CreateUser(user *ms.User) (*ms.User, error)
	UpdateUser(user *ms.User, fields ...string) error
	GetRegisterUserCount() (int64, error)
}

// FollowingManageService 关注管理服务
type FollowingManageService interface {
	// FollowUser reports whether this request created the relationship.
	FollowUser(userId int64, followId int64) (created bool, err error)
	UnfollowUser(userId int64, followId int64) error
	ListFollows(userId int64, limit, offset int) (*ms.ContactList, error)
	ListFollowings(userId int64, limit, offset int) (*ms.ContactList, error)
	GetFollowCount(userId int64) (int64, int64, error)
	IsFollow(userId int64, followId int64) bool
}

// UserRelationService 用户关系服务
type UserRelationService interface {
	// CurrentFollows bypasses cached indicators for access decisions.
	CurrentFollows(userID int64, ids []int64) (map[int64]bool, error)
	MyFollowIds(userId int64) ([]int64, error)
	IsMyFollow(userId int64, followIds ...int64) (map[int64]bool, error)
}
