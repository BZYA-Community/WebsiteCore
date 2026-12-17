package jinzhu

import (
	"errors"
	"time"

	"github.com/BZYA-Community/WebsiteCore/internal/authz"
	"github.com/BZYA-Community/WebsiteCore/internal/core/ms"
	"github.com/BZYA-Community/WebsiteCore/internal/dao/jinzhu/dbr"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type digestSrv struct{ db *gorm.DB }

func (s *digestSrv) ListDigests(drafts bool, offset, limit int) ([]*ms.Digest, int64, error) {
	db := s.db.Model(&dbr.Digest{})
	if !drafts {
		db = db.Where("published_on > 0")
	}
	var total int64
	if err := db.Session(&gorm.Session{}).Count(&total).Error; err != nil {
		return nil, 0, err
	}
	digests := []*ms.Digest{}
	err := db.Order("week_on DESC").Offset(offset).Limit(limit).Find(&digests).Error
	return digests, total, err
}

func (s *digestSrv) GetDigest(id int64, drafts bool) (*ms.Digest, []*ms.DigestItem, error) {
	db := s.db.Order("week_on DESC")
	if id > 0 {
		db = db.Where("id = ?", id)
	}
	if !drafts || id == 0 {
		db = db.Where("published_on > 0")
	}
	digest := &ms.Digest{}
	if err := db.First(digest).Error; err != nil {
		return nil, nil, err
	}
	items := []*ms.DigestItem{}
	err := s.db.Where("digest_id = ?", digest.ID).Order("position").Find(&items).Error
	return digest, items, err
}

func (s *digestSrv) SaveDigest(actor *ms.User, digest *ms.Digest, items []*ms.DigestItem, publish bool) error {
	return s.db.Transaction(func(tx *gorm.DB) error {
		if _, err := lockIdentityPolicy(tx, actor, authz.ContentManage); err != nil {
			return err
		}
		var before dbr.Digest
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&before, digest.ID).Error; err != nil {
			return err
		}
		now := time.Now().Unix()
		published := before.PublishedOn
		if publish && published == 0 {
			published = now
		} else if !publish {
			published = 0
		}
		if err := tx.Model(&before).Updates(map[string]any{"title": digest.Title, "intro": digest.Intro, "published_on": published, "editor_id": actor.ID, "modified_on": now}).Error; err != nil {
			return err
		}
		return storeDigestItems(tx, digest.ID, items)
	})
}

func storeDigestItems(tx *gorm.DB, id int64, items []*ms.DigestItem) error {
	if err := tx.Where("digest_id = ?", id).Delete(&dbr.DigestItem{}).Error; err != nil || len(items) == 0 {
		return err
	}
	for i, item := range items {
		item.DigestID, item.Position = id, i+1
	}
	return tx.Create(&items).Error
}

func (s *digestSrv) DraftDigest(weekOn int64) (id int64, err error) {
	prefix, end := projectTablePrefix(), time.Unix(weekOn, 0).AddDate(0, 0, 7).Unix()
	err = s.db.Transaction(func(tx *gorm.DB) error {
		var existing dbr.Digest
		if err := tx.Where("week_on = ?", weekOn).First(&existing).Error; err == nil {
			id = existing.ID
			return nil
		} else if !errors.Is(err, gorm.ErrRecordNotFound) {
			return err
		}
		items := []*ms.DigestItem{}
		pick := func(kind string, query *gorm.DB) error {
			var ids []int64
			if err := query.Scan(&ids).Error; err != nil {
				return err
			}
			for _, target := range ids {
				items = append(items, &ms.DigestItem{Kind: kind, TargetID: target})
			}
			return nil
		}
		// What people kept, answered and liked, in that order of weight. One post per author,
		// and the announcement post of a project stands under its project.
		if err := pick(ms.DigestPost, tx.Raw(`SELECT id FROM (
				SELECT DISTINCT ON (post.user_id) post.id, post.collection_count * 4 + post.comment_count * 3 + post.upvote_count * 2 AS score
				FROM `+prefix+`post post
				WHERE post.is_del = 0 AND post.audit_status = ? AND post.visibility = ? AND post.created_on >= ? AND post.created_on < ?
					AND NOT EXISTS (SELECT 1 FROM `+prefix+`project p WHERE p.post_id = post.id)
				ORDER BY post.user_id, score DESC, post.id DESC) best
			WHERE score > 0 ORDER BY score DESC, id DESC LIMIT 6`, ms.PostAuditApproved, ms.PostVisitPublic, weekOn, end)); err != nil {
			return err
		}
		if err := pick(ms.DigestProject, projectVisibleScope(tx, nil).Select("project.id").
			Where("project.created_on >= ? AND project.created_on < ?", weekOn, end).Order("project.follow_count DESC, project.id DESC").Limit(3)); err != nil {
			return err
		}
		if err := pick(ms.DigestColumn, tx.Table(prefix+"column").Select("id").
			Where("is_del = 0 AND NOT blocked AND kind = ? AND published_on >= ? AND published_on < ?", ms.ColumnArticle, weekOn, end).Order("curated DESC, published_on DESC").Limit(3)); err != nil {
			return err
		}
		if len(items) == 0 {
			return nil
		}
		now := time.Now().Unix()
		digest := &dbr.Digest{WeekOn: weekOn, CreatedOn: now, ModifiedOn: now}
		if err := tx.Clauses(clause.OnConflict{DoNothing: true}).Create(digest).Error; err != nil || digest.ID == 0 {
			return err
		}
		id = digest.ID
		return storeDigestItems(tx, id, items)
	})
	return id, err
}
