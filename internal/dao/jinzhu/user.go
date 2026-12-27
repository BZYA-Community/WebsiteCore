// Copyright 2022 ROC. All rights reserved.
// Use of this source code is governed by a MIT style
// license that can be found in the LICENSE file.

package jinzhu

import (
	"context"
	"fmt"
	"strings"

	"github.com/BZYA-Community/WebsiteCore/internal/core"
	"github.com/BZYA-Community/WebsiteCore/internal/core/cs"
	"github.com/BZYA-Community/WebsiteCore/internal/core/ms"
	"github.com/BZYA-Community/WebsiteCore/internal/dao/jinzhu/dbr"
	"gorm.io/gorm"
)

type userManageSrv struct {
	db  *gorm.DB
	ums core.UserMetricServantA

	_userProfileJoins    string
	_userProfileWhere    string
	_userProfileColoumns []string
}

type userRelationSrv struct {
	db *gorm.DB
}

func newUserManageService(db *gorm.DB, ums core.UserMetricServantA) core.UserManageService {
	return &userManageSrv{
		db:                db,
		ums:               ums,
		_userProfileJoins: fmt.Sprintf("LEFT JOIN %s m ON %s.id=m.user_id", _userMetric_, _user_),
		_userProfileWhere: fmt.Sprintf("%s.username=? AND %s.is_del=0", _user_, _user_),
		_userProfileColoumns: []string{
			fmt.Sprintf("%s.id", _user_),
			fmt.Sprintf("%s.username", _user_),
			fmt.Sprintf("%s.nickname", _user_),
			fmt.Sprintf("%s.phone", _user_),
			fmt.Sprintf("%s.status", _user_),
			fmt.Sprintf("%s.avatar", _user_),
			fmt.Sprintf("%s.github_avatar_id", _user_),
			fmt.Sprintf("%s.is_admin", _user_),
			fmt.Sprintf("%s.roles", _user_),
			fmt.Sprintf("%s.is_operator", _user_),
			fmt.Sprintf("%s.created_on", _user_),
			"m.tweets_count",
		},
	}
}

func newUserRelationService(db *gorm.DB) core.UserRelationService {
	return &userRelationSrv{
		db: db,
	}
}

func (s *userManageSrv) GetUserByID(id int64) (*ms.User, error) {
	user := &dbr.User{
		Model: &dbr.Model{
			ID: id,
		},
	}
	return user.Get(s.db)
}

func (s *userManageSrv) GetUserByUsername(username string) (*ms.User, error) {
	user := &dbr.User{
		Username: username,
	}
	return user.Get(s.db)
}

func (s *userManageSrv) UserProfileByName(username string) (res *cs.UserProfile, err error) {
	err = s.db.Table(_user_).Joins(s._userProfileJoins).
		Where(s._userProfileWhere, username).
		Select(s._userProfileColoumns).
		First(&res).Error
	if err == nil {
		res.Avatar = dbr.AvatarReference(res.Avatar, res.GitHubAvatarID)
	}
	return
}

// PublicUserGitHubID checks the account and its GitHub binding in one uncached
// query. An active local account without a binding has GitHub ID zero.
func (s *userManageSrv) PublicUserGitHubID(ctx context.Context, username string) (int64, error) {
	users := s.db.NamingStrategy.TableName("user")
	links := s.db.NamingStrategy.TableName("account_github")
	var row struct {
		GitHubID int64 `gorm:"column:github_id"`
	}
	err := s.db.WithContext(ctx).Table(users+" AS account").Select("COALESCE(link.github_user_id, 0) AS github_id").
		Joins("LEFT JOIN "+links+" AS link ON link.user_id = account.id").
		Where("account.username = ? AND account.status = ? AND account.is_del = 0", username, ms.UserStatusNormal).
		Take(&row).Error
	return row.GitHubID, err
}

func (s *userManageSrv) GetUserByPhone(phone string) (*ms.User, error) {
	user := &dbr.User{
		Phone: phone,
	}
	return user.Get(s.db)
}

func (s *userManageSrv) GetUsersByIDs(ids []int64) ([]*ms.User, error) {
	user := &dbr.User{}
	return user.List(s.db, &dbr.ConditionsT{
		"id IN ?": ids,
	}, 0, 0)
}

func (s *userManageSrv) GetUsersByKeyword(keyword string) ([]*ms.User, error) {
	user := &dbr.User{}
	keyword = strings.Trim(keyword, " ") + "%"
	if keyword == "%" {
		return user.List(s.db, &dbr.ConditionsT{
			"ORDER": "id ASC",
		}, 0, 6)
	} else {
		return user.List(s.db, &dbr.ConditionsT{
			"username LIKE ?": keyword,
		}, 0, 6)
	}
}

func (s *userManageSrv) CreateUser(user *dbr.User) (res *ms.User, err error) {
	if res, err = user.Create(s.db); err == nil {
		// 宽松处理错误
		s.ums.AddUserMetric(res.ID)
	}
	return
}

func (s *userManageSrv) UpdateUser(user *ms.User, fields ...string) error {
	return user.Update(s.db, fields...)
}

func (s *userManageSrv) GetRegisterUserCount() (res int64, err error) {
	err = s.db.Model(&dbr.User{}).Count(&res).Error
	return
}

// CurrentFollows only reads relationships for this page. Neither a stale
// follow bitmap nor a relationship retained for a closed account grants access.
func (s *userRelationSrv) CurrentFollows(userID int64, ids []int64) (map[int64]bool, error) {
	active := s.db.Model(&dbr.User{}).Select("id").Where("status = ?", ms.UserStatusNormal)
	var followed []int64
	err := s.db.Model(&dbr.Following{}).
		Where("user_id = ? AND follow_id IN ?", userID, ids).
		Where("user_id IN (?) AND follow_id IN (?)", active, active).
		Pluck("follow_id", &followed).Error
	if err != nil {
		return nil, err
	}
	result := make(map[int64]bool, len(followed))
	for _, id := range followed {
		result[id] = true
	}
	return result, nil
}

func (s *userRelationSrv) MyFollowIds(userId int64) (res []int64, err error) {
	err = s.db.Table(_following_).Where("user_id=? AND is_del=0", userId).Select("follow_id").Find(&res).Error
	return
}

func (s *userRelationSrv) IsMyFollow(userId int64, followIds ...int64) (map[int64]bool, error) {
	size := len(followIds)
	res := make(map[int64]bool, size)
	if size == 0 {
		return res, nil
	}
	myFollowIds, err := s.MyFollowIds(userId)
	if err != nil {
		return nil, err
	}
	for _, followId := range followIds {
		res[followId] = false
		for _, myFollowId := range myFollowIds {
			if followId == myFollowId {
				res[followId] = true
				break
			}
		}
	}
	return res, nil
}
