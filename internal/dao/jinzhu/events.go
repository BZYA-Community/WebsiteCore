package jinzhu

import (
	"fmt"
	"time"

	"github.com/BZYA-Community/WebsiteCore/internal/authz"
	"github.com/BZYA-Community/WebsiteCore/internal/core"
	"github.com/BZYA-Community/WebsiteCore/internal/core/ms"
	"github.com/BZYA-Community/WebsiteCore/internal/dao/jinzhu/dbr"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

const eventReminder = 24 * 3600

type eventSrv struct{ db *gorm.DB }

func (s *eventSrv) ListEvents(viewer *ms.User, past bool, offset, limit int) ([]*ms.Event, int64, error) {
	now := time.Now().Unix()
	db := s.db.Model(&dbr.Event{}).Where("is_del = 0")
	order := "starts_on, id"
	if past {
		db, order = db.Where("ends_on < ?", now), "starts_on DESC, id DESC"
	} else {
		db = db.Where("ends_on >= ?", now)
	}
	var total int64
	if err := db.Session(&gorm.Session{}).Count(&total).Error; err != nil {
		return nil, 0, err
	}
	events := []*ms.Event{}
	if err := db.Omit("body").Order(order).Offset(offset).Limit(limit).Find(&events).Error; err != nil {
		return nil, 0, err
	}
	return events, total, s.attachSignups(viewer, events)
}

func (s *eventSrv) attachSignups(viewer *ms.User, events []*ms.Event) error {
	if len(events) == 0 {
		return nil
	}
	ids := make([]int64, 0, len(events))
	for _, event := range events {
		ids = append(ids, event.ID)
	}
	viewerID := int64(0)
	if viewer != nil {
		viewerID = viewer.ID
	}
	var counts []struct {
		EventID, Total int64
		Mine           bool
	}
	if err := s.db.Model(&dbr.EventSignup{}).Select("event_id, COUNT(*) AS total, BOOL_OR(user_id = ?) AS mine", viewerID).
		Where("event_id IN ?", ids).Group("event_id").Scan(&counts).Error; err != nil {
		return err
	}
	for _, event := range events {
		for _, count := range counts {
			if count.EventID == event.ID {
				event.SignupCount, event.SignedUp = count.Total, count.Mine
			}
		}
	}
	return nil
}

func (s *eventSrv) GetEvent(viewer *ms.User, id int64) (*ms.Event, error) {
	event := &ms.Event{}
	if err := s.db.Where("id = ? AND is_del = 0", id).First(event).Error; err != nil {
		return nil, err
	}
	if err := s.attachSignups(viewer, []*ms.Event{event}); err != nil {
		return nil, err
	}
	// Members see some of the people who are coming; whoever runs it sees all.
	if viewer == nil {
		return event, nil
	}
	limit := 12
	if viewer.HasPermission(authz.ContentManage) {
		limit = 500
	}
	var people []int64
	if err := s.db.Model(&dbr.EventSignup{}).Where("event_id = ?", id).Order("created_on, user_id").Limit(limit).Pluck("user_id", &people).Error; err != nil {
		return nil, err
	}
	users, err := getUsersByIDs(s.db, people)
	if err != nil {
		return nil, err
	}
	for _, user := range users {
		event.People = append(event.People, user.Format())
	}
	return event, nil
}

func (s *eventSrv) SaveEvent(actor *ms.User, event *ms.Event) (*ms.Event, error) {
	err := columnTransaction(s.db, func(tx *gorm.DB) error {
		if _, err := lockIdentityPolicy(tx, actor, authz.ContentManage); err != nil {
			return err
		}
		now := time.Now().Unix()
		event.ModifiedOn = now
		if event.ID == 0 {
			event.CreatorID, event.CreatedOn = actor.ID, now
			return tx.Create(event).Error
		}
		var before ms.Event
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("id = ? AND is_del = 0", event.ID).First(&before).Error; err != nil {
			return err
		}
		if err := tx.Model(event).Select("kind", "title", "summary", "body", "cover", "location", "url", "starts_on", "ends_on", "signup_until", "capacity", "modified_on").Updates(event).Error; err != nil {
			return err
		}
		if before.Cancelled || before.EndsOn < now || (before.StartsOn == event.StartsOn && before.Location == event.Location) {
			return nil
		}
		// People planned around the old time or place.
		if before.StartsOn != event.StartsOn {
			if err := tx.Model(&dbr.EventSignup{}).Where("event_id = ?", event.ID).Update("reminded_on", 0).Error; err != nil {
				return err
			}
		}
		return tellSignups(tx, event, "你报名的活动「"+event.Title+"」改了时间或地点")
	})
	return event, err
}

func tellSignups(tx *gorm.DB, event *ms.Event, brief string) error {
	var people []int64
	if err := tx.Model(&dbr.EventSignup{}).Where("event_id = ?", event.ID).Pluck("user_id", &people).Error; err != nil {
		return err
	}
	return notify(tx, eventNotices(event, people, brief)...)
}

func eventNotices(event *ms.Event, people []int64, brief string) []*ms.Message {
	notices := make([]*ms.Message, 0, len(people))
	for _, id := range people {
		notices = append(notices, &ms.Message{ReceiverUserID: id, Type: ms.MsgTypeSystem, Brief: brief, Link: fmt.Sprintf("/event?id=%d", event.ID)})
	}
	return notices
}

func (s *eventSrv) EventAction(actor *ms.User, id int64, action string) error {
	return columnTransaction(s.db, func(tx *gorm.DB) error {
		if _, err := lockIdentityPolicy(tx, actor, authz.ContentManage); err != nil {
			return err
		}
		event := &ms.Event{}
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("id = ? AND is_del = 0", id).First(event).Error; err != nil {
			return err
		}
		changes := map[string]any{"modified_on": time.Now().Unix()}
		brief := ""
		switch action {
		case "cancel":
			if event.Cancelled {
				return nil
			}
			changes["cancelled"], brief = true, "你报名的活动「"+event.Title+"」取消了"
		case "restore":
			if !event.Cancelled {
				return nil
			}
			changes["cancelled"], brief = false, "你报名的活动「"+event.Title+"」照常举行"
		case "delete":
			changes["is_del"] = 1
			if !event.Cancelled {
				brief = "你报名的活动「" + event.Title + "」取消了"
			}
		default:
			return authz.ErrInvalid
		}
		if err := tx.Model(event).Updates(changes).Error; err != nil {
			return err
		}
		if brief == "" || event.EndsOn < time.Now().Unix() {
			return nil
		}
		return tellSignups(tx, event, brief)
	})
}

func (s *eventSrv) SignUpEvent(actor *ms.User, id int64, join bool) error {
	if actor == nil || actor.Model == nil {
		return authz.ErrDenied
	}
	return s.db.Transaction(func(tx *gorm.DB) error {
		event := &ms.Event{}
		// The row lock makes the last seat go to one person.
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("id = ? AND is_del = 0", id).First(event).Error; err != nil {
			return err
		}
		now := time.Now().Unix()
		if !join {
			if event.StartsOn <= now {
				return core.ErrEventClosed
			}
			return tx.Where("event_id = ? AND user_id = ?", id, actor.ID).Delete(&dbr.EventSignup{}).Error
		}
		if event.Cancelled || event.EndsOn <= now || (event.SignupUntil > 0 && event.SignupUntil <= now) {
			return core.ErrEventClosed
		}
		var mine, total int64
		if err := tx.Model(&dbr.EventSignup{}).Where("event_id = ? AND user_id = ?", id, actor.ID).Count(&mine).Error; err != nil || mine > 0 {
			return err
		}
		if event.Capacity > 0 {
			if err := tx.Model(&dbr.EventSignup{}).Where("event_id = ?", id).Count(&total).Error; err != nil {
				return err
			}
			if total >= int64(event.Capacity) {
				return core.ErrEventFull
			}
		}
		signup := &dbr.EventSignup{EventID: id, UserID: actor.ID, CreatedOn: now}
		if event.StartsOn-now <= eventReminder {
			// It is about to start; a reminder right after signing up says nothing new.
			signup.RemindedOn = now
		}
		return tx.Create(signup).Error
	})
}

func (s *eventSrv) RemindEvents() error {
	prefix, now := projectTablePrefix(), time.Now().Unix()
	return columnTransaction(s.db, func(tx *gorm.DB) error {
		events := []*ms.Event{}
		if err := tx.Where("is_del = 0 AND NOT cancelled AND starts_on > ? AND starts_on <= ?", now, now+eventReminder).
			Where("EXISTS (SELECT 1 FROM " + prefix + "event_signup s WHERE s.event_id = " + prefix + "event.id AND s.reminded_on = 0)").
			Order("starts_on").Limit(20).Clauses(clause.Locking{Strength: "UPDATE", Options: "SKIP LOCKED"}).Find(&events).Error; err != nil {
			return err
		}
		for _, event := range events {
			var people []int64
			if err := tx.Raw("UPDATE "+prefix+"event_signup SET reminded_on = ? WHERE event_id = ? AND reminded_on = 0 RETURNING user_id", now, event.ID).Scan(&people).Error; err != nil {
				return err
			}
			if err := notify(tx, eventNotices(event, people, "你报名的活动「"+event.Title+"」快开始了")...); err != nil {
				return err
			}
		}
		return nil
	})
}
