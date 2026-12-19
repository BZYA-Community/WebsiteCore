package jinzhu

import (
	"context"
	"time"

	"github.com/BZYA-Community/WebsiteCore/internal/application/community"
	"github.com/BZYA-Community/WebsiteCore/internal/authz"
	"github.com/BZYA-Community/WebsiteCore/internal/conf"
	"github.com/BZYA-Community/WebsiteCore/internal/core"
	"github.com/BZYA-Community/WebsiteCore/internal/core/ms"
	"github.com/BZYA-Community/WebsiteCore/internal/dao/jinzhu/dbr"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type readerState struct {
	UserID        int64 `gorm:"primaryKey"`
	HighestPoints int64
	Freezes       int
	Personalized  bool
}
type dailyCheckin struct {
	UserID int64 `gorm:"primaryKey"`
	DayNo  int   `gorm:"primaryKey"`
	Streak int
	Frozen bool
}
type communityReward struct {
	CourseID    int64
	ID          int64
	UserID      int64
	Reason      string
	SourceID    int64
	Title       string
	Amount      int64
	Fingerprint string
	Repository  string
	CreatedOn   int64
}

func awardOnce(tx *gorm.DB, r communityReward) error {
	return tx.Clauses(clause.OnConflict{DoNothing: true}).Create(&r).Error
}

// Called in the same transaction as AI approval. The guest policy lock
// serializes the per-day limit, while unique indexes protect against retries.
// A zero-value entry still consumes that source id, so resubmitting tomorrow
// cannot turn a duplicate or a capped publication into a new reward.
func creditPublication(tx *gorm.DB, task *ms.ReviewTask, subject *reviewSubject, now int64) error {
	if task.AIDiscussion || (!task.AIRequired && task.HandoffReason == "") {
		return nil
	}
	reward := communityReward{UserID: task.AuthorID, CreatedOn: now}
	switch task.Kind {
	case ms.ReviewPost:
		var project dbr.Project
		if err := tx.Where("post_id=? AND is_del=0", task.TargetID).First(&project).Error; err != nil {
			return err
		}
		if project.CreatorID != task.AuthorID {
			return authz.ErrDenied
		}
		reward.SourceID, reward.Reason, reward.Title = project.ID, project.Kind, project.Title
		reward.Fingerprint = community.ContentHash(project.Intro)
		reward.Repository = community.ContentHash(project.URL)
	case ms.ReviewColumn:
		if subject.Column.Kind != ms.ColumnArticle {
			return nil
		}
		reward.SourceID, reward.Reason, reward.Title = subject.Column.ID, "article", subject.ColumnSubmission.Title
		reward.Fingerprint = community.ContentHash(subject.ColumnSubmission.Body)
	default:
		return nil
	}
	var existing int64
	if err := tx.Model(&communityReward{}).Where("user_id=? AND reason=? AND source_id=?", reward.UserID, reward.Reason, reward.SourceID).Count(&existing).Error; err != nil {
		return err
	}
	if existing > 0 {
		return nil
	}
	policy := community.Publication(reward.Reason)
	dayStart, dayEnd := community.DayBounds(now)
	var count int64
	if err := tx.Model(&communityReward{}).Where("user_id=? AND reason IN ? AND amount>0 AND created_on>=? AND created_on<?", reward.UserID, policy.Kinds, dayStart, dayEnd).Count(&count).Error; err != nil {
		return err
	}
	reward.Amount = policy.Award(count)
	insert := tx.Clauses(clause.OnConflict{DoNothing: true}).Create(&reward)
	if insert.Error != nil {
		return insert.Error
	}
	if insert.RowsAffected == 0 {
		reward.ID, reward.Amount, reward.Fingerprint, reward.Repository = 0, 0, "", ""
		return awardOnce(tx, reward)
	}
	return nil
}

// Only distinct, active, non-author accounts count. Never expose the readers'
// identities in a points response. Post stars from the existing site and those
// made through the new feedback endpoints are the very same records.
const interactionPointsSQL = `
 WITH works AS (SELECT kind,id,post_id,title FROM (` + publicItemsSQL + `) c WHERE c.kind<>'post' AND c.author_id=@uid),
 events AS (
  SELECT w.kind,w.id,w.title,'like' AS reason,ps.user_id,ps.created_on
  FROM works w JOIN $.post_star ps ON ps.post_id=w.post_id AND ps.is_del=0 AND w.post_id>0
  UNION ALL
  SELECT w.kind,w.id,w.title,'like',f.user_id,f.modified_on
  FROM works w JOIN $.reader_feedback f ON f.kind=w.kind AND f.target_id=w.id AND f.preference=1
  UNION ALL
  SELECT w.kind,w.id,w.title,'share',f.user_id,f.shared_on
  FROM works w JOIN $.reader_feedback f ON f.kind=w.kind AND f.target_id=w.id AND f.shared_on>0
 )
 SELECT e.kind,e.id AS source_id,e.title,e.reason,
 count(DISTINCT e.user_id)*(CASE WHEN e.reason='like' THEN CAST(@like_reward AS bigint) ELSE CAST(@share_reward AS bigint) END) AS amount,max(e.created_on) AS created_on
 FROM events e JOIN $.user u ON u.id=e.user_id AND u.status=1 AND u.is_del=0
 WHERE e.user_id<>@uid GROUP BY e.kind,e.id,e.title,e.reason`

func pointTotals(db *gorm.DB, uid int64) (*core.CommunityPoints, error) {
	entries := []core.CommunityPointLine{}
	if err := db.Model(&communityReward{}).Select("reason,source_id,reason as kind,title,amount,created_on").Where("user_id=? AND amount<>0", uid).Scan(&entries).Error; err != nil {
		return nil, err
	}
	// Debit the immutable accepted price once. Pending and fulfilled orders
	// reserve the same points. Cancellation releases them without new earnings.
	var orders []core.CommunityPointLine
	if err := db.Model(&core.RewardOrder{}).Select("'redeem' AS reason, id AS source_id, 'redeem' AS kind, name AS title, -cost AS amount, created_on").Where("user_id=? AND state<>'cancelled'", uid).Scan(&orders).Error; err != nil {
		return nil, err
	}
	entries = append(entries, orders...)
	var interactions []core.CommunityPointLine
	if err := db.Raw(communitySQL(db, interactionPointsSQL), map[string]any{
		"uid": uid, "projects": conf.ProjectsEnabled(),
		"like_reward": community.LikeReward, "share_reward": community.ShareReward,
	}).Scan(&interactions).Error; err != nil {
		return nil, err
	}
	entries = append(entries, interactions...)
	return community.Totals(entries), nil
}

func recordEarned(tx *gorm.DB, uid, earned int64) error {
	if earned == 0 {
		return nil
	}
	row := readerState{UserID: uid, HighestPoints: earned}
	return tx.Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "user_id"}},
		DoUpdates: clause.Assignments(map[string]any{"highest_points": gorm.Expr("GREATEST(?, ?)", clause.Column{Table: clause.CurrentTable, Name: "highest_points"}, earned)}),
	}).Create(&row).Error
}

func (s *communitySrv) CommunityWallet(ctx context.Context, actor *ms.User, action string) (*core.CommunityPoints, error) {
	return s.walletAt(ctx, actor, action, time.Now().Unix())
}

func (s *communitySrv) walletAt(ctx context.Context, actor *ms.User, action string, now int64) (*core.CommunityPoints, error) {
	var result *core.CommunityPoints
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		permission := authz.PostView
		if action != "" {
			permission = authz.CommunityInteract
		}
		user, err := lockCommunityActor(tx, actor, permission)
		if err != nil {
			return err
		}
		if !user.HasPermission(authz.PostView) {
			return authz.ErrDenied
		}
		uid := user.ID
		state := readerState{UserID: uid}
		if err := tx.Where("user_id=?", uid).Limit(1).Find(&state).Error; err != nil {
			return err
		}
		day := community.Day(now)
		var last dailyCheckin
		if err := tx.Where("user_id=?", uid).Order("day_no DESC").Limit(1).Find(&last).Error; err != nil {
			return err
		}
		var balance int64
		if action == "freeze" {
			points, err := pointTotals(tx, uid)
			if err != nil {
				return err
			}
			balance = points.Balance
		}
		current := community.WalletState{
			Last:    core.CheckinDay{DayNo: last.DayNo, Streak: last.Streak, Frozen: last.Frozen},
			Freezes: state.Freezes, Personalized: state.Personalized,
		}
		change, err := current.Apply(action, day, balance)
		if err != nil {
			return err
		}
		for _, d := range change.Days {
			entry := dailyCheckin{UserID: uid, DayNo: d.DayNo, Streak: d.Streak, Frozen: d.Frozen}
			if err := tx.Create(&entry).Error; err != nil {
				return err
			}
		}
		if change.Bonus > 0 {
			if err := awardOnce(tx, communityReward{UserID: uid, Reason: "streak", SourceID: int64(day), Amount: change.Bonus, CreatedOn: now}); err != nil {
				return err
			}
		}
		if change.Cost > 0 {
			var purchases int64
			if err := tx.Model(&communityReward{}).Where("user_id=? AND reason='freeze'", uid).Count(&purchases).Error; err != nil {
				return err
			}
			if err := tx.Create(&communityReward{UserID: uid, Reason: "freeze", SourceID: purchases + 1, Amount: -change.Cost, CreatedOn: now}).Error; err != nil {
				return err
			}
		}
		state.Freezes, state.Personalized = change.Freezes, change.Personalized
		points, err := pointTotals(tx, uid)
		if err != nil {
			return err
		}
		state.HighestPoints = max(state.HighestPoints, points.Earned)
		if action != "" {
			// A reader can withdraw a like while the author checks in. Never
			// replace the higher record preserved by that concurrent action.
			if err := tx.Clauses(clause.OnConflict{
				Columns: []clause.Column{{Name: "user_id"}},
				DoUpdates: clause.Assignments(map[string]any{
					"freezes": state.Freezes, "personalized": state.Personalized,
					"highest_points": gorm.Expr("GREATEST(?,?)", clause.Column{Table: clause.CurrentTable, Name: "highest_points"}, state.HighestPoints),
				}),
			}).Create(&state).Error; err != nil {
				return err
			}
		}
		points.Record, points.Freezes, points.Personalized = state.HighestPoints, state.Freezes, state.Personalized
		points.Streak, points.Checked = change.Last.Streak, change.Last.DayNo == day && !change.Last.Frozen
		points.Level = community.Level(points.Record)
		points.Activity = []core.CheckinDay{}
		if err := tx.Model(&dailyCheckin{}).Where("user_id=?", uid).Order("day_no").Scan(&points.Activity).Error; err != nil {
			return err
		}
		if err := tx.Model(&dailyCheckin{}).Where("user_id=?", uid).Select("COALESCE(MAX(streak),0)").Scan(&points.Longest).Error; err != nil {
			return err
		}
		result = points
		return nil
	})
	return result, err
}
