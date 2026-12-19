package jinzhu

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"sort"
	"strings"
	"time"

	"github.com/BZYA-Community/WebsiteCore/internal/authz"
	"github.com/BZYA-Community/WebsiteCore/internal/conf"
	"github.com/BZYA-Community/WebsiteCore/internal/core"
	"github.com/BZYA-Community/WebsiteCore/internal/core/ms"
	"github.com/BZYA-Community/WebsiteCore/internal/dao/jinzhu/dbr"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

const (
	lessonReward = 5
	quizReward   = 30
	courseReward = 60
	freezeCost   = 30
)

var levelThresholds = []int64{0, 300, 1000, 3000, 8000}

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

const chinaOffset = 8 * 3600

func communityDay(now int64) int { return int((now + chinaOffset) / 86400) }

func awardOnce(tx *gorm.DB, r communityReward) error {
	return tx.Clauses(clause.OnConflict{DoNothing: true}).Create(&r).Error
}

func contentHash(text string) string {
	normalized := strings.ToLower(strings.Join(strings.Fields(text), ""))
	if normalized == "" {
		return ""
	}
	digest := sha256.Sum256([]byte(normalized))
	return hex.EncodeToString(digest[:])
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
	reasons := []string{"project", "paper"}
	limit := int64(1)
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
		reward.Amount = 200
		if project.Kind == "paper" {
			reward.Amount = 350
		}
		reward.Fingerprint = contentHash(project.Intro)
		reward.Repository = contentHash(project.URL)
	case ms.ReviewColumn:
		if subject.Column.Kind != ms.ColumnArticle {
			return nil
		}
		reward.SourceID, reward.Reason, reward.Title = subject.Column.ID, "article", subject.ColumnSubmission.Title
		reward.Amount = 50
		reward.Fingerprint = contentHash(subject.ColumnSubmission.Body)
		reasons, limit = []string{"article"}, 2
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
	dayStart := int64(communityDay(now))*86400 - chinaOffset
	var count int64
	if err := tx.Model(&communityReward{}).Where("user_id=? AND reason IN ? AND amount>0 AND created_on>=? AND created_on<?", reward.UserID, reasons, dayStart, dayStart+86400).Count(&count).Error; err != nil {
		return err
	}
	if count >= limit {
		reward.Amount = 0
	}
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
 count(DISTINCT e.user_id)*(CASE WHEN e.reason='like' THEN 10 ELSE 15 END) AS amount,max(e.created_on) AS created_on
 FROM events e JOIN $.user u ON u.id=e.user_id AND u.status=1 AND u.is_del=0
 WHERE e.user_id<>@uid GROUP BY e.kind,e.id,e.title,e.reason`

func pointTotals(db *gorm.DB, uid int64) (*core.CommunityPoints, error) {
	points := &core.CommunityPoints{Thresholds: append([]int64(nil), levelThresholds...), Entries: []core.CommunityPointLine{}}
	if err := db.Model(&communityReward{}).Select("reason,source_id,reason as kind,title,amount,created_on").Where("user_id=? AND amount<>0", uid).Scan(&points.Entries).Error; err != nil {
		return nil, err
	}
	// Debit the immutable accepted price once. Pending and fulfilled orders
	// reserve the same points. Cancellation releases them without new earnings.
	var orders []core.CommunityPointLine
	if err := db.Model(&core.RewardOrder{}).Select("'redeem' AS reason, id AS source_id, 'redeem' AS kind, name AS title, -cost AS amount, created_on").Where("user_id=? AND state<>'cancelled'", uid).Scan(&orders).Error; err != nil {
		return nil, err
	}
	points.Entries = append(points.Entries, orders...)
	var interactions []core.CommunityPointLine
	if err := db.Raw(communitySQL(db, interactionPointsSQL), map[string]any{"uid": uid, "projects": conf.ProjectsEnabled()}).Scan(&interactions).Error; err != nil {
		return nil, err
	}
	points.Entries = append(points.Entries, interactions...)
	sort.Slice(points.Entries, func(i, j int) bool {
		a, b := points.Entries[i], points.Entries[j]
		if a.CreatedOn != b.CreatedOn {
			return a.CreatedOn > b.CreatedOn
		}
		if a.Reason != b.Reason {
			return a.Reason < b.Reason
		}
		if a.Kind != b.Kind {
			return a.Kind < b.Kind
		}
		return a.SourceID > b.SourceID
	})
	for _, line := range points.Entries {
		points.Earned += max(0, line.Amount)
		points.Balance += line.Amount
	}
	points.Balance = max(0, points.Balance)
	return points, nil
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
		day := communityDay(now)
		var last dailyCheckin
		if err := tx.Where("user_id=?", uid).Order("day_no DESC").Limit(1).Find(&last).Error; err != nil {
			return err
		}
		// A freeze must be owned before the missed day. Settle already missed
		// days before a new purchase. A freeze preserves, but does not grow, a run.
		if last.DayNo > 0 {
			for last.DayNo < day-1 && state.Freezes > 0 {
				last.DayNo++
				last.Frozen = true
				state.Freezes--
				if action != "" {
					if err := tx.Create(&last).Error; err != nil {
						return err
					}
				}
			}
		}
		if last.DayNo < day-1 {
			last.Streak = 0
		}
		switch action {
		case "", "checkin":
			if action == "checkin" && last.DayNo < day {
				last = dailyCheckin{UserID: uid, DayNo: day, Streak: last.Streak + 1}
				if err := tx.Create(&last).Error; err != nil {
					return err
				}
				if last.Streak == 3 || last.Streak%7 == 0 {
					amount := int64(10)
					if last.Streak == 3 {
						amount = 5
					}
					if err := awardOnce(tx, communityReward{UserID: uid, Reason: "streak", SourceID: int64(day), Amount: amount, CreatedOn: now}); err != nil {
						return err
					}
				}
			}
		case "freeze":
			points, err := pointTotals(tx, uid)
			if err != nil {
				return err
			}
			if state.Freezes >= 2 || points.Balance < freezeCost {
				return authz.ErrDenied
			}
			var purchases int64
			if err := tx.Model(&communityReward{}).Where("user_id=? AND reason='freeze'", uid).Count(&purchases).Error; err != nil {
				return err
			}
			if err := tx.Create(&communityReward{UserID: uid, Reason: "freeze", SourceID: purchases + 1, Amount: -freezeCost, CreatedOn: now}).Error; err != nil {
				return err
			}
			state.Freezes++
		case "personalize", "unpersonalize":
			state.Personalized = action == "personalize"
		default:
			return authz.ErrInvalid
		}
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
		points.Streak, points.Checked = last.Streak, last.DayNo == day && !last.Frozen
		for _, threshold := range levelThresholds {
			if points.Record >= threshold {
				points.Level++
			}
		}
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
