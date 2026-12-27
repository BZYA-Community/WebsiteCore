// Copyright 2023 ROC. All rights reserved.
// Use of this source code is governed by a MIT style
// license that can be found in the LICENSE file.

package jinzhu

import (
	"github.com/BZYA-Community/WebsiteCore/internal/core"
	"github.com/BZYA-Community/WebsiteCore/internal/core/ms"
	"github.com/BZYA-Community/WebsiteCore/internal/dao/jinzhu/dbr"
	"gorm.io/gorm"
)

type followingManageSrv struct {
	db *gorm.DB
}

func newFollowingManageService(db *gorm.DB) core.FollowingManageService {
	return &followingManageSrv{db: db}
}

func (s *followingManageSrv) FollowUser(userId int64, followId int64) (bool, error) {
	following := &dbr.Following{UserId: userId, FollowId: followId}
	return following.Create(s.db)
}

func (s *followingManageSrv) UnfollowUser(userId int64, followId int64) error {
	return (&dbr.Following{}).DelFollowing(s.db, userId, followId)
}

func (s *followingManageSrv) ListFollows(userId int64, limit, offset int) (*ms.ContactList, error) {
	return s.listContacts(dbr.FollowedUsers(s.db, userId), limit, offset)
}

func (s *followingManageSrv) ListFollowings(userId int64, limit, offset int) (*ms.ContactList, error) {
	return s.listContacts(dbr.Followers(s.db, userId), limit, offset)
}

func (s *followingManageSrv) listContacts(query *gorm.DB, limit, offset int) (*ms.ContactList, error) {
	res := &ms.ContactList{}
	if err := query.Count(&res.Total).Error; err != nil {
		return nil, err
	}
	if offset >= 0 && limit > 0 {
		query = query.Offset(offset).Limit(limit)
	}
	var users []*dbr.User
	if err := query.Order("nickname, id").Find(&users).Error; err != nil {
		return nil, err
	}
	if err := dbr.LoadUserIdentities(s.db, users...); err != nil {
		return nil, err
	}
	for _, user := range users {
		res.Contacts = append(res.Contacts, ms.ContactItem{
			UserId:    user.ID,
			Username:  user.Username,
			Nickname:  user.Nickname,
			Avatar:    user.AvatarURL(),
			Roles:     user.RoleList(),
			Identity:  user.DisplayIdentity(),
			CreatedOn: user.CreatedOn,
		})
	}
	return res, nil
}

func (s *followingManageSrv) GetFollowCount(userId int64) (int64, int64, error) {
	var follows, followers int64
	if err := dbr.FollowedUsers(s.db, userId).Count(&follows).Error; err != nil {
		return 0, 0, err
	}
	if err := dbr.Followers(s.db, userId).Count(&followers).Error; err != nil {
		return 0, 0, err
	}
	return follows, followers, nil
}

func (s *followingManageSrv) IsFollow(userId int64, followId int64) bool {
	var count int64
	err := dbr.FollowedUsers(s.db, userId).Where("id = ?", followId).Count(&count).Error
	return err == nil && count > 0
}
