// Copyright 2023 ROC. All rights reserved.
// Use of this source code is governed by a MIT style
// license that can be found in the LICENSE file.

package dbr

import (
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type Following struct {
	*Model
	UserId   int64 `json:"user_id"`
	FollowId int64 `json:"friend_id"`
}

func activeFollowUsers(db *gorm.DB) *gorm.DB {
	return db.Model(&User{}).Where("status = ?", UserStatusNormal)
}

// Follow rows can outlive either account. Query users directly so the same
// soft-delete and status filters apply before counting and paging contacts.
func followContacts(db *gorm.DB, ownerID int64, contactIDs *gorm.DB) *gorm.DB {
	owner := activeFollowUsers(db).Select("1").Where("id = ?", ownerID)
	return activeFollowUsers(db).Where("EXISTS (?) AND id IN (?)", owner, contactIDs)
}

func FollowedUsers(db *gorm.DB, userID int64) *gorm.DB {
	ids := db.Model(&Following{}).Select("follow_id").Where("user_id = ?", userID)
	return followContacts(db, userID, ids)
}

// FollowedUserIDs builds a subquery without inheriting the outer post query's
// joins, pagination or soft-delete scope.
func FollowedUserIDs(db *gorm.DB, userID int64) *gorm.DB {
	return FollowedUsers(db.Session(&gorm.Session{NewDB: true}), userID).Select("id")
}

func Followers(db *gorm.DB, userID int64) *gorm.DB {
	ids := db.Model(&Following{}).Select("user_id").Where("follow_id = ?", userID)
	return followContacts(db, userID, ids)
}

func (f *Following) Create(db *gorm.DB) (bool, error) {
	var created bool
	err := db.Transaction(func(tx *gorm.DB) error {
		// Keep both accounts active through the insert while allowing parallel follows.
		var ids []int64
		if err := activeFollowUsers(tx).Clauses(clause.Locking{Strength: "SHARE"}).
			Where("id IN ?", []int64{f.UserId, f.FollowId}).Order("id").Pluck("id", &ids).Error; err != nil {
			return err
		}
		if len(ids) != 2 {
			return gorm.ErrRecordNotFound
		}
		result := tx.Clauses(clause.OnConflict{DoNothing: true}).Create(f)
		created = result.RowsAffected == 1
		return result.Error
	})
	return created && err == nil, err
}

func (f *Following) DelFollowing(db *gorm.DB, userId, followId int64) error {
	return db.Unscoped().Where("user_id = ? AND follow_id = ?", userId, followId).Delete(f).Error
}
