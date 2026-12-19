package jinzhu

import (
	"context"
	"errors"
	"math"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/BZYA-Community/WebsiteCore/internal/application/columnindex"
	"github.com/BZYA-Community/WebsiteCore/internal/authz"
	"github.com/BZYA-Community/WebsiteCore/internal/conf"
	"github.com/BZYA-Community/WebsiteCore/internal/core"
	"github.com/BZYA-Community/WebsiteCore/internal/core/ms"
	"github.com/BZYA-Community/WebsiteCore/internal/dao/jinzhu/dbr"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type communitySrv struct {
	db          *gorm.DB
	reportIndex *columnindex.Index
	reportCache core.CacheIndexService
}

type readerFeedback struct {
	UserID     int64  `gorm:"primaryKey"`
	Kind       string `gorm:"primaryKey"`
	TargetID   int64  `gorm:"primaryKey"`
	Preference int
	Saved      bool
	SharedOn   int64
	ModifiedOn int64
}

func communitySQL(db *gorm.DB, query string) string {
	// Only the configured naming strategy supplies identifiers. All user data is bound.
	return strings.ReplaceAll(query, "$.", strings.TrimSuffix(db.NamingStrategy.TableName("post"), "post"))
}

// Deliberately narrower than a moderator's direct URL permissions. Profiles,
// ranking, totals and feedback all operate on this same public projection.
// No IP addresses, pending versions, school details or negative votes leave it.
const publicItemsSQL = `
 SELECT COALESCE(p.kind,'post') AS kind, COALESCE(p.id,t.id) AS id,
        t.id AS post_id,t.user_id AS author_id,t.created_on,
        COALESCE(p.title,'') AS title, left(COALESCE(p.intro,''),400) AS summary,
        t.tags, t.upvote_count AS likes, t.comment_count AS comments, COALESCE(p.subject,0) AS subject, COALESCE(p.url,'') AS project_url, '' AS category
 FROM $.post t
 JOIN $.user u ON u.id=t.user_id AND u.status=1 AND u.is_del=0
 LEFT JOIN $.project p ON p.post_id=t.id
 WHERE t.visibility=90 AND t.audit_status=1 AND t.is_del=0
 AND (p.id IS NULL OR (p.is_del=0 AND p.creator_id=t.user_id AND @projects))
 UNION ALL
 SELECT c.kind,c.id,0 AS post_id,c.user_id,c.published_on,c.title,left(COALESCE(NULLIF(c.summary,''),c.body),400),
        c.tags::text,0,0,0,'',c.category
 FROM $.column c JOIN $.user u ON u.id=c.user_id AND u.status=1 AND u.is_del=0
 WHERE c.kind='article' AND c.published_on>0 AND c.public_submission_id>0
 AND NOT c.blocked AND c.is_del=0
`

const cardsSQL = `
 WITH candidates AS (
 SELECT src.* FROM (` + publicItemsSQL + `) src
 WHERE (@kind = '' OR src.kind = @kind OR (@kind = 'work' AND src.kind IN ('project','paper'))) AND (@target = 0 OR src.id = @target)
 AND (@author = 0 OR src.author_id = @author)
 AND (@tag = '' OR CASE WHEN src.kind='article' THEN EXISTS (
    SELECT 1 FROM jsonb_array_elements_text(coalesce(NULLIF(src.tags::jsonb, 'null'::jsonb),'[]'::jsonb)) AS names(tag)
    WHERE lower(tag)=lower(@tag)) ELSE false END)
 AND (@view <> 'contributed' OR (src.kind IN ('project','paper') AND
   (src.author_id=@uid OR EXISTS (SELECT 1 FROM $.project_member m WHERE m.project_id=src.id AND m.user_id=@uid AND m.is_del=0))))
 AND (@view <> 'following' OR EXISTS (SELECT 1 FROM $.following fl WHERE fl.user_id=@uid AND fl.follow_id=src.author_id AND fl.is_del=0))
 AND (@view <> 'saved' OR EXISTS (SELECT 1 FROM $.reader_feedback fb WHERE fb.user_id=@uid AND fb.kind=src.kind AND fb.target_id=src.id AND fb.saved)
       OR EXISTS (SELECT 1 FROM $.post_collection pc WHERE pc.post_id=src.post_id AND pc.user_id=@uid AND pc.is_del=0))
 AND (@view <> 'hidden' OR EXISTS (SELECT 1 FROM $.reader_feedback fb WHERE fb.user_id=@uid AND fb.kind=src.kind AND fb.target_id=src.id AND fb.preference=-1))
 ORDER BY src.created_on DESC,src.kind,src.id DESC LIMIT @window OFFSET @skip
 )
 SELECT c.id,c.kind,c.post_id,c.author_id,c.created_on,c.subject,c.category,c.project_url,
 CASE WHEN c.kind='post' THEN COALESCE(preview.title,'') ELSE c.title END AS title,
 CASE WHEN c.kind='post' THEN COALESCE(preview.summary,'') ELSE c.summary END AS summary,
 CASE WHEN c.kind='post' THEN COALESCE(preview.linked_url,'') ELSE '' END AS linked_url,
 CASE WHEN c.kind='article' THEN COALESCE((
   SELECT att->>'content' FROM $.column a CROSS JOIN LATERAL jsonb_array_elements(a.attachments) WITH ORDINALITY AS j(att,ord)
   WHERE a.id=c.id AND att->>'type'='3' ORDER BY ord LIMIT 1
 ),'') ELSE COALESCE(preview.cover,'') END AS cover,
 CASE WHEN c.kind='article' THEN c.tags::jsonb
      WHEN c.kind='post' THEN to_jsonb(string_to_array(c.tags,','))
      ELSE COALESCE((SELECT jsonb_agg(name ORDER BY id) FROM $.project_tag WHERE project_id=c.id AND is_del=0),'[]'::jsonb) END AS tags,
 CASE WHEN c.kind='article' THEN counts.likes ELSE c.likes END AS likes,counts.shares,
 CASE WHEN c.kind='article' THEN (SELECT count(*) FROM $.column_comment cc WHERE cc.column_id=c.id AND cc.is_del=0 AND cc.audit_status=1) ELSE c.comments END AS comments,
 CASE WHEN c.post_id>0 AND EXISTS (SELECT 1 FROM $.post_star ps WHERE ps.post_id=c.post_id AND ps.user_id=@uid AND ps.is_del=0) THEN 1 ELSE COALESCE(f.preference,0) END AS preference,
 (COALESCE(f.saved,false) OR EXISTS (SELECT 1 FROM $.post_collection pc WHERE pc.user_id=@uid AND pc.post_id=c.post_id AND pc.is_del=0)) AS saved,
 COALESCE(f.shared_on>0,false) AS shared,
 EXISTS (SELECT 1 FROM $.following fl WHERE fl.user_id=@uid AND fl.follow_id=c.author_id AND fl.is_del=0) AS following
 FROM candidates c
 LEFT JOIN $.reader_feedback f ON f.kind=c.kind AND f.target_id=c.id AND f.user_id=@uid
 CROSS JOIN LATERAL (
  SELECT count(*) FILTER (WHERE preference=1) AS likes,count(*) FILTER (WHERE shared_on>0) AS shares
  FROM $.reader_feedback WHERE kind=c.kind AND target_id=c.id
 ) counts
 LEFT JOIN LATERAL (
  SELECT (array_agg(left(content,120) ORDER BY sort,id) FILTER (WHERE type=1))[1] AS title,
   (array_agg(left(content,400) ORDER BY sort,id) FILTER (WHERE type IN (2,9)))[1] AS summary,
   (array_agg(left(content,2048) ORDER BY sort,id) FILTER (WHERE type=6))[1] AS linked_url,
   (array_agg(content ORDER BY sort,id) FILTER (WHERE type=3))[1] AS cover
  FROM $.post_content WHERE post_id=c.post_id AND is_del=0
 ) preview ON c.post_id>0
 ORDER BY c.created_on DESC,c.kind,c.id DESC`

// This private status list is scoped to the authenticated author even for staff.
// The public feed always uses the last approved version instead.
func (s *communitySrv) MySubmissions(ctx context.Context, actor *ms.User, offset int) (*core.MySubmissions, error) {
	db := s.db.WithContext(ctx)
	uid, err := communityViewer(db, actor, authz.PostView)
	if err != nil || uid == 0 {
		return nil, authz.ErrDenied
	}
	if offset < 0 || offset > 10000 {
		return nil, authz.ErrInvalid
	}
	const query = `SELECT p.id,p.kind,p.title,
 CASE WHEN t.audit_status=2 AND rt.state='cancelled' THEN 3 ELSE t.audit_status END AS audit_status,
 GREATEST(p.created_on,p.modified_on,t.modified_on) AS updated_on,
 t.audit_status=1 AND t.visibility=90 AS has_public,
 COALESCE(rt.state='pending' AND NOT rt.ai_required,false) AS manual,
 COALESCE((SELECT e.reason FROM $.review_task_event e WHERE rt.state='completed' AND rt.author_id=p.creator_id
     AND e.task_id=rt.id AND e.revision=rt.revision AND e.event IN ('reject','approve') AND (e.event='reject' OR e.actor_id>0)
     ORDER BY e.id DESC LIMIT 1),'') AS feedback
 FROM $.project p JOIN $.post t ON t.id=p.post_id AND t.user_id=p.creator_id AND t.is_del=0
 LEFT JOIN $.review_task rt ON rt.kind='post' AND rt.target_id=p.post_id
 WHERE p.creator_id=? AND p.is_del=0 AND ?
 UNION ALL
 SELECT c.id,c.kind,s.title,s.audit_status,GREATEST(s.created_on,COALESCE(rt.completed_on,0)),c.public_submission_id>0 AND NOT c.blocked,
 COALESCE(rt.state='pending' AND NOT rt.ai_required,false),
 CASE WHEN s.audit_status=2 OR (s.audit_status=1 AND EXISTS(SELECT 1 FROM $.review_task_event e
   WHERE e.task_id=rt.id AND e.revision=rt.revision AND e.event='approve' AND e.actor_id>0)) THEN s.reason ELSE '' END
 FROM $.column c JOIN $.column_submission s ON s.id=c.submission_id AND s.column_id=c.id AND s.user_id=c.user_id
 LEFT JOIN $.review_task rt ON rt.kind='column' AND rt.target_id=s.id AND rt.author_id=c.user_id
 WHERE c.user_id=? AND c.kind='article' AND c.is_del=0
 ORDER BY updated_on DESC,kind,id DESC OFFSET ? LIMIT 61`
	out := &core.MySubmissions{Items: []core.SubmissionSummary{}}
	if err := db.Raw(communitySQL(db, query), uid, conf.ProjectsEnabled(), uid, offset).Scan(&out.Items).Error; err != nil {
		return nil, err
	}
	if len(out.Items) > 60 {
		out.Items = out.Items[:60]
		out.HasMore = true
	}
	return out, nil
}
func validCommunityKind(kind string) bool {
	return kind == "post" || kind == "article" || kind == "paper" || kind == "project"
}

func communityCards(db *gorm.DB, userID int64, q core.CommunityQuery, window int) ([]*core.CommunityCard, error) {
	rows := []*core.CommunityCard{}
	err := db.Raw(communitySQL(db, cardsSQL), map[string]any{
		"tag": q.Tag, "kind": q.Kind, "target": q.ID, "author": q.AuthorID, "view": q.View, "uid": userID,
		"window": window, "skip": q.Offset, "projects": conf.ProjectsEnabled(),
	}).Scan(&rows).Error
	return rows, err
}

func fillCardAuthors(db *gorm.DB, rows []*core.CommunityCard) error {
	if len(rows) == 0 {
		return nil
	}
	ids := make([]int64, 0, len(rows))
	for _, row := range rows {
		ids = append(ids, row.AuthorID)
	}
	users, err := getUsersByIDs(db, ids)
	if err != nil {
		return err
	}
	byID := map[int64]*ms.UserFormated{}
	for _, user := range users {
		byID[user.ID] = user.Format()
	}
	for _, row := range rows {
		row.Author = byID[row.AuthorID]
		if row.Author == nil {
			row.Author = ms.GhostUserFormated
		}
		if row.Cover != "" {
			row.Cover = dbr.ObjectURL(row.Cover)
		}
	}
	return nil
}

func (s *communitySrv) CommunityFeed(ctx context.Context, actor *ms.User, q core.CommunityQuery) (*core.CommunityFeed, error) {
	if q.Limit == 0 {
		q.Limit = 24
	}
	if q.View == "" {
		q.View = "recommended"
	}
	q.Tag = strings.TrimSpace(q.Tag)
	if (q.Tag != "" && (q.Kind != "article" || utf8.RuneCountInString(q.Tag) > 40)) || q.Limit < 1 || q.Limit > 60 || q.Offset < 0 || q.Offset > 10000 || q.ID < 0 || q.AuthorID < 0 ||
		(q.Kind != "" && q.Kind != "work" && !validCommunityKind(q.Kind)) || (q.ID > 0 && q.Kind == "") {
		return nil, authz.ErrInvalid
	}
	db := s.db.WithContext(ctx)
	uid, err := communityViewer(db, actor, authz.PostView)
	if err != nil {
		return nil, err
	}
	switch q.View {
	case "recommended", "all":
	case "saved", "hidden", "following", "contributed":
		if uid == 0 {
			return nil, authz.ErrDenied
		}
	default:
		return nil, authz.ErrInvalid
	}
	ranked := q.View == "recommended" && q.ID == 0 && q.AuthorID == 0
	// Trim chronological pages before expensive preview and popularity joins.
	// Ranked pages must instead be sliced after scoring the bounded pool.
	window := q.Limit + 1
	skipInMemory := 0
	var settings readerState
	if ranked {
		window = 400
		skipInMemory, q.Offset = q.Offset, 0
		if uid != 0 {
			if err := db.Where("user_id=?", uid).Limit(1).Find(&settings).Error; err != nil {
				return nil, err
			}
		}
	}
	rows, err := communityCards(db, uid, q, window)
	if err != nil {
		return nil, err
	}
	if ranked {
		rows = rankCommunity(rows, time.Now().Unix(), settings.Personalized, uid)
	}
	if q.View == "hidden" {
		rows = slices.DeleteFunc(rows, func(r *core.CommunityCard) bool { return r.Preference != -1 })
	}
	start := min(skipInMemory, len(rows))
	end := min(start+q.Limit, len(rows))
	result := &core.CommunityFeed{Items: rows[start:end], HasMore: len(rows) > end, Personalized: settings.Personalized}
	if err := fillCardAuthors(db, result.Items); err != nil {
		return nil, err
	}
	return result, nil
}

// Only a reader who opted in gets inferred interests. Explicit dismissals
// always hide a card, and can be undone from the reader's hidden list.
// Bound each tag/author's influence to keep one topic from filling the feed.
func rankCommunity(rows []*core.CommunityCard, now int64, personalized bool, uid int64) []*core.CommunityCard {
	topics := map[string]float64{}
	authors := map[int64]float64{}
	key := func(s string) string { return strings.ToLower(strings.TrimSpace(s)) }
	if personalized {
		for _, r := range rows {
			if r.AuthorID == uid {
				continue
			}
			weight := float64(r.Preference) * 2
			if r.Saved {
				weight += 2
			}
			if r.Shared {
				weight += 1
			}
			if r.Preference < 0 {
				weight = -5
			}
			authors[r.AuthorID] += weight
			for _, t := range r.Tags {
				if k := key(t); k != "" {
					topics[k] += weight
				}
			}
		}
	}
	type scored struct {
		card  *core.CommunityCard
		score float64
	}
	candidates := make([]scored, 0, len(rows))
	capInterest := func(w float64) float64 { return min(4, max(-6, w)) }
	for _, r := range rows {
		if r.Preference < 0 {
			continue
		}
		ageHours := float64(max(now-r.CreatedOn, 0)) / 3600
		score := 7*math.Exp(-ageHours/96) + min(6, math.Log1p(float64(max(0, r.Likes+r.Shares*2+r.Comments))))
		r.Reason = "discovery"
		if personalized {
			affinity := 0.0
			for _, t := range r.Tags {
				affinity += topics[key(t)]
			}
			score += capInterest(affinity) + capInterest(authors[r.AuthorID])*.65
			if affinity > 0 {
				r.Reason = "topic"
			}
			if r.Following {
				score += 3
				r.Reason = "following"
			}
			if r.Preference > 0 || r.Saved || r.Shared {
				score -= 3
			}
		}
		candidates = append(candidates, scored{r, score})
	}
	// Stable ties use the deterministic SQL order. Diversify consecutive cards.
	result := make([]*core.CommunityCard, 0, len(candidates))
	for len(candidates) > 0 {
		best, bestScore := 0, math.Inf(-1)
		for i, c := range candidates {
			score := c.score
			for _, recent := range result[max(0, len(result)-3):] {
				if recent.AuthorID == c.card.AuthorID {
					score -= 3
				}
			}
			if score > bestScore {
				best, bestScore = i, score
			}
		}
		result = append(result, candidates[best].card)
		candidates = slices.Delete(candidates, best, best+1)
	}
	return result
}

// Each request sets a desired state. Replaying a request after a timeout must
// never toggle the user's vote, double-credit an author or attribute the vote
// to an ID sent by the browser.
func (s *communitySrv) SetCommunityFeedback(ctx context.Context, actor *ms.User, in core.CommunityFeedback) (*core.CommunityCard, error) {
	if in.ID <= 0 || !validCommunityKind(in.Kind) {
		return nil, authz.ErrInvalid
	}
	var result *core.CommunityCard
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		user, err := lockCommunityActor(tx, actor, authz.CommunityInteract)
		if err != nil {
			return err
		}
		if !user.HasPermission(authz.PostView) {
			return authz.ErrDenied
		}
		q := core.CommunityQuery{Kind: in.Kind, ID: in.ID}
		rows, err := communityCards(tx, user.ID, q, 1)
		if err != nil {
			return err
		}
		if len(rows) != 1 {
			return authz.ErrDenied
		}
		item := rows[0]
		// Keep an earned level on unlike, even if the author did not open the wallet.
		if item.Kind != "post" && item.AuthorID != user.ID && item.Preference > 0 && (in.Action == "dislike" || in.Action == "neutral") {
			points, err := pointTotals(tx, item.AuthorID)
			if err != nil {
				return err
			}
			if err := recordEarned(tx, item.AuthorID, points.Earned); err != nil {
				return err
			}
		}
		if item.PostID > 0 {
			var post ms.Post
			if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("id=? AND audit_status=? AND visibility=? AND is_del=0", item.PostID, ms.PostAuditApproved, ms.PostVisitPublic).Take(&post).Error; err != nil {
				return err
			}
		} else {
			if err := publicColumns(tx).Clauses(clause.Locking{Strength: "UPDATE"}).Where("id=?", item.ID).Take(&ms.Column{}).Error; err != nil {
				return err
			}
		}
		f := readerFeedback{UserID: user.ID, Kind: in.Kind, TargetID: in.ID}
		if err := tx.Where(&f).Take(&f).Error; err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
			return err
		}
		now := time.Now().Unix()
		switch in.Action {
		case "like", "dislike", "neutral":
			f.Preference = 0
			if item.PostID > 0 {
				star := &ms.PostStar{PostID: item.PostID, UserID: user.ID}
				if err := setPostReaction(tx, item.PostID, user.ID, star, "upvote_count", in.Action == "like"); err != nil {
					return err
				}
			} else if in.Action == "like" {
				f.Preference = 1
			}
			if in.Action == "dislike" {
				f.Preference = -1
			}
		case "save", "unsave":
			if item.PostID > 0 {
				saved := &ms.PostCollection{PostID: item.PostID, UserID: user.ID}
				if err := setPostReaction(tx, item.PostID, user.ID, saved, "collection_count", in.Action == "save"); err != nil {
					return err
				}
			} else {
				f.Saved = in.Action == "save"
			}
		case "share":
			if f.SharedOn == 0 {
				f.SharedOn = now
			}
		default:
			return authz.ErrInvalid
		}
		f.ModifiedOn = now
		if f.Preference == 0 && !f.Saved && f.SharedOn == 0 {
			if err := tx.Delete(&f).Error; err != nil {
				return err
			}
		} else if err := tx.Clauses(clause.OnConflict{UpdateAll: true}).Create(&f).Error; err != nil {
			return err
		}
		rows, err = communityCards(tx, user.ID, q, 1)
		if err != nil {
			return err
		}
		if len(rows) != 1 {
			return authz.ErrDenied
		}
		if err := fillCardAuthors(tx, rows); err != nil {
			return err
		}
		result = rows[0]
		return nil
	})
	return result, err
}
