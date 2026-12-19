package jinzhu

import (
	"context"
	"fmt"
	"time"

	"github.com/BZYA-Community/WebsiteCore/internal/authz"
	"github.com/BZYA-Community/WebsiteCore/internal/core"
	"github.com/BZYA-Community/WebsiteCore/internal/core/ms"
)

// A single private, bounded response drives all badges. Never share the
// global moderation event counter or message contents with a reader.
func (s *communitySrv) CommunityUpdates(ctx context.Context, actor *ms.User) (*core.CommunityUpdates, error) {
	if actor == nil || actor.Model == nil || actor.ID < 1 {
		return nil, authz.ErrDenied
	}
	db := s.db.WithContext(ctx)
	u, err := authorStub(actor.ID).Get(db)
	if err != nil {
		return nil, err
	}
	if !u.HasPermission(authz.PostView) || u.Status != ms.UserStatusNormal || u.IsDel != 0 {
		return nil, authz.ErrDenied
	}
	out := &core.CommunityUpdates{Reviews: map[string]int64{}}
	if u.HasPermission(authz.ProfileEdit) && (u.HasPermission(authz.MessageInitiate) || u.HasPermission(authz.MessageReply)) {
		counts, err := (&messageSrv{db: db}).GetUnreadMessageCounts(u.ID)
		if err != nil {
			return nil, err
		}
		out.Whispers = counts.WhisperCount
	}
	// Use one snapshot for the pending count and last outcome. Start with
	// the author's own tasks so that accounts with no submissions never scan
	// other people's event history in reverse order.
	var mine struct {
		Pending int64
		ID      int64
		Event   string
		Kind    string
	}
	if err := db.Raw(communitySQL(db, `WITH own AS (
	    SELECT id,kind,state FROM $.review_task WHERE author_id=?
	)
	SELECT n.pending, d.id, d.event, d.kind
	FROM (SELECT count(*) AS pending FROM own WHERE state=?) n
	LEFT JOIN (
	    SELECT e.id, e.event, t.kind FROM own t
	    JOIN LATERAL (
	        SELECT id,event FROM $.review_task_event
	        WHERE task_id=t.id AND event IN ('approve','reject','ai_handoff')
	        ORDER BY id DESC LIMIT 1
	    ) e ON TRUE
	    ORDER BY e.id DESC LIMIT 1
	) d ON TRUE`), u.ID, ms.ReviewPending).Scan(&mine).Error; err != nil {
		return nil, err
	}
	out.Pending = mine.Pending
	out.DecisionID, out.Decision, out.DecisionKind = mine.ID, mine.Event, mine.Kind
	if u.HasPermission(authz.ContentManage) {
		var reports struct {
			Available int64
			Own       int64
			LastID    int64
		}
		if err := db.Model(&core.CommunityReport{}).Select("count(*) FILTER (WHERE reporter_id<>?) AS available, count(*) FILTER (WHERE reporter_id=?) AS own, coalesce(max(id),0) AS last_id", u.ID, u.ID).
			Where("state='pending' AND author_id<>?", u.ID).Scan(&reports).Error; err != nil {
			return nil, err
		}
		out.Reviews["reports"] = reports.Available
		out.MyReports = reports.Own
		out.QueueVersion = fmt.Sprintf("r%d.%d.%d", reports.LastID, reports.Available, reports.Own)
	}
	if u.HasPermission(authz.ContentReview) || u.HasPermission(authz.AuditViewAll) {
		q := reviewTaskScope(db.Model(&ms.ReviewTask{}), u).Where("state=?", ms.ReviewPending)
		var rows []struct {
			Kind    string
			Count   int64
			Ready   int64
			Version int64
			Latest  int64
		}
		if err := q.Select(`kind, count(*) AS count, sum(revision) AS version, max(id) AS latest,
            count(*) FILTER (WHERE NOT ai_required AND author_id<>? AND (? OR (assignee_id=? AND deadline_on>?))) AS ready`,
			u.ID, u.IsOperator, u.ID, time.Now().Unix()).Group("kind").Order("kind").Scan(&rows).Error; err != nil {
			return nil, err
		}
		for _, row := range rows {
			tab := "comments"
			switch row.Kind {
			case ms.ReviewPost:
				tab = "posts"
			case ms.ReviewColumn, ms.ReviewColumnComment:
				tab = "columns"
			case ms.ReviewNickname:
				tab = "nicknames"
			case ms.ReviewAvatar:
				tab = "avatars"
			case ms.ReviewAbout:
				tab = "profiles"
			}
			if u.HasPermission(authz.ContentReview) {
				out.Reviews[tab] += row.Ready
			}
			out.QueueVersion += fmt.Sprintf("/%s.%d.%d.%d.%d", row.Kind, row.Count, row.Latest, row.Version, row.Ready)
		}
	}
	return out, nil
}
