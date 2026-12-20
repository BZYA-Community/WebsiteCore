// Copyright 2022 ROC. All rights reserved.
// Use of this source code is governed by a MIT style
// license that can be found in the LICENSE file.

package jinzhu

import (
	"fmt"

	"github.com/BZYA-Community/WebsiteCore/internal/authz"
	"github.com/BZYA-Community/WebsiteCore/internal/conf"
	"github.com/BZYA-Community/WebsiteCore/internal/core"
	"github.com/BZYA-Community/WebsiteCore/internal/core/cs"
	"github.com/BZYA-Community/WebsiteCore/internal/core/ms"
	"github.com/BZYA-Community/WebsiteCore/internal/dao/jinzhu/dbr"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type messageSrv struct {
	db *gorm.DB
}

func newMessageService(db *gorm.DB) core.MessageService {
	return &messageSrv{
		db: db,
	}
}

func (s *messageSrv) CreateMessage(msg *ms.Message) (*ms.Message, error) {
	if msg == nil {
		return nil, authz.ErrInvalid
	}
	if msg.Type != ms.MsgTypeWhisper {
		return msg.Create(s.db)
	}
	if msg.SenderUserID <= 0 || msg.ReceiverUserID <= 0 || msg.SenderUserID == msg.ReceiverUserID {
		return nil, authz.ErrDenied
	}
	err := s.db.Transaction(func(tx *gorm.DB) error {
		// Both directions share one transaction lock across server processes.
		pair := fmt.Sprintf("whisper:%d:%d", min(msg.SenderUserID, msg.ReceiverUserID), max(msg.SenderUserID, msg.ReceiverUserID))
		if err := tx.Exec("SELECT pg_advisory_xact_lock(hashtextextended(?, 0))", pair).Error; err != nil {
			return err
		}
		// Identity mutations take this policy row exclusively. Keep policy and
		// account status stable until the message commits, in the same lock order.
		var policy dbr.IdentityGroup
		if err := tx.Clauses(clause.Locking{Strength: "SHARE"}).Where("key = ?", "guest").First(&policy).Error; err != nil {
			return err
		}
		var users []*ms.User
		if err := tx.Clauses(clause.Locking{Strength: "SHARE"}).
			Where("id IN ? AND is_del = 0", []int64{msg.SenderUserID, msg.ReceiverUserID}).Order("id ASC").Find(&users).Error; err != nil {
			return err
		}
		if len(users) != 2 {
			return authz.ErrDenied
		}
		if err := dbr.LoadUserIdentities(tx, users...); err != nil {
			return err
		}
		sender, receiver := users[0], users[1]
		if sender.ID != msg.SenderUserID {
			sender, receiver = receiver, sender
		}
		if !sender.CanChatWith(receiver) {
			return authz.ErrDenied
		}
		messages := &messageSrv{db: tx}
		hasReply, err := messages.HasWhispered(receiver.ID, sender.ID)
		if err != nil {
			return err
		}
		if hasReply {
			if !sender.HasPermission(authz.MessageReply) {
				return authz.ErrDenied
			}
		} else {
			if !sender.HasPermission(authz.MessageInitiate) {
				return authz.ErrDenied
			}
			if sender.CommunityRole() == "" {
				hasPending, err := messages.HasWhispered(sender.ID, receiver.ID)
				if err != nil {
					return err
				}
				if hasPending {
					return core.ErrWhisperOnePending
				}
			}
		}
		_, err = msg.Create(tx)
		return err
	})
	if err != nil {
		return nil, err
	}
	return msg, nil
}

// Keep the legacy notification feed, chat history and unread counts in sync
// with User.CanChatWith, even after a role change. Apply this before pagination.
// The short branch avoids looking up participants for ordinary notifications.
func staffContactSQL() string {
	identity := ""
	if conf.IdentityOwnerID() == 0 {
		identity = " OR perm.permission='identity.manage'"
	}
	return `(u.is_operator OR EXISTS(SELECT 1 FROM $.user_identity_group x JOIN $.identity_group g ON g.id=x.group_id
   LEFT JOIN $.identity_group_permission perm ON perm.group_id=g.id
   WHERE x.user_id=u.id AND g.key NOT IN ('guest','member') AND (g.key='admin' OR perm.permission IN ('teacher.contact','course.manage_own','user.manage','site.manage')` + identity + `)))`
}

func (s *messageSrv) visibleMessages() *gorm.DB {
	return s.db.Model(&dbr.Message{}).Where(communitySQL(s.db, `is_del=0 AND (type <> 4 OR
      (SELECT count(*)=2 AND bool_or(`+staffContactSQL()+`) FROM $.user u
       WHERE u.id IN (sender_user_id, receiver_user_id) AND u.status=1 AND u.is_del=0
         AND (NOT u.oauth_signup OR u.phone<>'')))`))
}

func (s *messageSrv) GetUnreadCount(userID int64) (int64, error) {
	var total int64
	err := s.visibleMessages().Where("receiver_user_id=? AND is_read=0", userID).Count(&total).Error
	return total, err
}

func (s *messageSrv) GetUnreadMessageCounts(userID int64) (core.UnreadMessageCounts, error) {
	var counts core.UnreadMessageCounts
	err := s.visibleMessages().
		Select("COUNT(*) AS count, COUNT(*) FILTER (WHERE type = ? AND is_del = 0) AS whisper_count", ms.MsgTypeWhisper).
		Where("receiver_user_id = ? AND is_read = 0", userID).Scan(&counts).Error
	return counts, err
}

func (s *messageSrv) GetMessageByID(id int64) (*ms.Message, error) {
	return (&dbr.Message{
		Model: &dbr.Model{
			ID: id,
		},
	}).Get(s.db)
}

func (s *messageSrv) ReadMessage(message *ms.Message) error {
	message.IsRead = 1
	return message.Update(s.db)
}

func (s *messageSrv) ReadAllMessage(userId int64) error {
	return s.db.Table(_message_).Where("receiver_user_id=? AND is_del=0", userId).Update("is_read", 1).Error
}

func (s *messageSrv) GetMessages(userId int64, style cs.MessageStyle, limit int, offset int) (res []*ms.MessageFormated, total int64, err error) {
	var messages []*dbr.Message
	db := s.visibleMessages()
	// 1动态，2评论，3回复，4私信，5好友申请，99系统通知'
	switch style {
	case cs.StyleMsgSystem:
		db = db.Where("receiver_user_id=? AND type IN (1, 2, 3, 99)", userId)
	case cs.StyleMsgWhisper:
		db = db.Where("(receiver_user_id=? OR sender_user_id=?) AND type=4", userId, userId)
	case cs.StyleMsgRequesting:
		db = db.Where("receiver_user_id=? AND type=5", userId)
	case cs.StyleMsgUnread:
		db = db.Where("receiver_user_id=? AND is_read=0", userId)
	case cs.StyleMsgAll:
		fallthrough
	default:
		db = db.Where("(receiver_user_id=? OR (sender_user_id=? AND type=4))", userId, userId)
	}
	if err = db.Count(&total).Error; err != nil || total == 0 {
		return
	}
	if offset >= 0 && limit > 0 {
		db = db.Limit(limit).Offset(offset)
	}
	if err = db.Order("id DESC").Find(&messages).Error; err != nil {
		return
	}
	for _, message := range messages {
		res = append(res, message.Format())
	}
	return
}

// GetRecentWhispers 我参与的全部私信最近limit行(会话列表分组用)
func (s *messageSrv) GetRecentWhispers(userID int64, limit int) (res []*ms.Message, err error) {
	err = s.visibleMessages().
		Where("(receiver_user_id=? OR sender_user_id=?) AND type=4 AND is_del=0", userID, userID).
		Order("id DESC").Limit(limit).Find(&res).Error
	return
}

// CountWhisperUnreadBySender 按发送方统计我的私信未读数(会话角标)
func (s *messageSrv) CountWhisperUnreadBySender(userID int64) (map[int64]int64, error) {
	type row struct {
		SenderUserID int64 `gorm:"column:sender_user_id"`
		Count        int64 `gorm:"column:count"`
	}
	var rows []row
	if err := s.visibleMessages().
		Select("sender_user_id, COUNT(*) AS count").
		Where("receiver_user_id=? AND type=4 AND is_read=0 AND is_del=0", userID).
		Group("sender_user_id").Find(&rows).Error; err != nil {
		return nil, err
	}
	res := make(map[int64]int64, len(rows))
	for _, r := range rows {
		res[r.SenderUserID] = r.Count
	}
	return res, nil
}

// GetWhisperHistory 与某人的私信双向历史(id倒序分页, servant层翻转为正序)
func (s *messageSrv) GetWhisperHistory(userID, otherID int64, limit, offset int) (res []*ms.Message, total int64, err error) {
	db := s.visibleMessages().
		Where("((sender_user_id=? AND receiver_user_id=?) OR (sender_user_id=? AND receiver_user_id=?)) AND type=4 AND is_del=0",
			userID, otherID, otherID, userID)
	if err = db.Count(&total).Error; err != nil || total == 0 {
		return
	}
	if offset >= 0 && limit > 0 {
		db = db.Limit(limit).Offset(offset)
	}
	err = db.Order("id DESC").Find(&res).Error
	return
}

// HasWhispered sender是否曾给receiver发过私信(首条限制判定)
func (s *messageSrv) HasWhispered(senderID, receiverID int64) (bool, error) {
	var count int64
	err := s.db.Model(&dbr.Message{}).
		Where("sender_user_id=? AND receiver_user_id=? AND type=4 AND is_del=0", senderID, receiverID).
		Limit(1).Count(&count).Error
	return count > 0, err
}

// ReadWhispersFrom 把某人发给我的私信全部标记已读(打开会话即读)
func (s *messageSrv) ReadWhispersFrom(userID, senderID int64) error {
	return s.db.Table(_message_).
		Where("receiver_user_id=? AND sender_user_id=? AND type=4 AND is_read=0 AND is_del=0", userID, senderID).
		Update("is_read", 1).Error
}

// ReadSystemMessages 系统会话全部标记已读(type 1动态/2评论/3回复/99系统)
func (s *messageSrv) ReadSystemMessages(userID int64) error {
	return s.db.Table(_message_).
		Where("receiver_user_id=? AND type IN (1, 2, 3, 99) AND is_read=0 AND is_del=0", userID).
		Update("is_read", 1).Error
}

// CountSystemUnread 系统会话未读数(系统联系人角标)
func (s *messageSrv) CountSystemUnread(userID int64) (count int64, err error) {
	err = s.db.Table(_message_).
		Where("receiver_user_id=? AND type IN (1, 2, 3, 99) AND is_read=0 AND is_del=0", userID).
		Count(&count).Error
	return
}
