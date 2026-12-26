package jinzhu

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/BZYA-Community/WebsiteCore/internal/authz"
	"github.com/BZYA-Community/WebsiteCore/internal/conf"
	"github.com/BZYA-Community/WebsiteCore/internal/core"
	"github.com/BZYA-Community/WebsiteCore/internal/core/ms"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type reportEvidence struct {
	AuthorID int64
	PostID   int64
	Body     string
	Media    string
	Version  string
}

// Resolve IDs to the public version. Never allow a submitted URL or a guessed
// private/pending ID to turn the reporting form into a content reader.
func evidenceFor(tx *gorm.DB, kind string, id int64) (*reportEvidence, error) {
	if id < 1 {
		return nil, authz.ErrInvalid
	}
	const publicPost = " t.is_del=0 AND t.audit_status=1 AND t.visibility=90 "
	const publicColumn = " a.kind='article' AND a.published_on>0 AND a.public_submission_id>0 AND NOT a.blocked AND a.is_del=0 "
	const message = `coalesce((SELECT string_agg(c.content,E'\n' ORDER BY c.sort,c.id) FROM $.post_content c WHERE c.post_id=t.id AND c.is_del=0 AND c.type IN(1,2,6)),'' )`
	stmt := ""
	args := []any{id}
	switch kind {
	case "user":
		stmt = `SELECT id author_id, coalesce(nullif(nickname,''),username) body,avatar media FROM $.user WHERE id=? AND is_del=0 AND status=1`
	case "article":
		stmt = `SELECT user_id author_id,concat_ws(E'\n',title,summary,body) body,public_submission_id::text media FROM $.column a WHERE a.id=? AND ` + publicColumn
	case "post":
		stmt = `SELECT t.user_id author_id,t.id post_id,` + message + ` AS body,t.created_on::text media FROM $.post t WHERE t.id=? AND NOT EXISTS (SELECT 1 FROM $.project p WHERE p.post_id=t.id) AND ` + publicPost
	case "paper", "project":
		if !conf.ProjectsEnabled() {
			return nil, authz.ErrDenied
		}
		stmt = `SELECT p.creator_id author_id,t.id post_id,concat_ws(E'\n',p.title,p.intro,p.url) body,p.modified_on::text media FROM $.project p JOIN $.post t ON t.id=p.post_id AND t.user_id=p.creator_id WHERE p.id=? AND p.kind=? AND p.is_del=0 AND ` + publicPost
		args = append(args, kind)
	case ms.ReviewComment, ms.ReviewReply:
		from := ` FROM $.comment c JOIN $.post t ON t.id=c.post_id WHERE c.id=? AND `
		fields := `c.user_id author_id,coalesce((SELECT string_agg(v.content,E'\n' ORDER BY v.sort,v.id) FROM $.comment_content v WHERE v.comment_id=c.id AND v.is_del=0 AND v.type IN(1,2,6)),'') body`
		if kind == ms.ReviewReply {
			fields = `r.user_id author_id,r.content body`
			from = ` FROM $.comment_reply r JOIN $.comment c ON c.id=r.comment_id JOIN $.post t ON t.id=c.post_id WHERE r.id=? AND r.is_del=0 AND r.audit_status=1 AND `
		}
		stmt = "SELECT " + fields + from + " c.is_del=0 AND c.audit_status=1 AND " + publicPost
	case ms.ReviewColumnComment:
		stmt = `SELECT c.user_id author_id,c.content body,c.contents::text media FROM $.column_comment c JOIN $.column a ON c.column_id=a.id WHERE c.id=? AND c.audit_status=1 AND c.is_del=0 AND (c.parent_id=0 OR EXISTS (SELECT 1 FROM $.column_comment p WHERE p.id=c.parent_id AND p.column_id=c.column_id AND p.is_del=0 AND p.audit_status=1)) AND ` + publicColumn
	case ms.ReviewCourseQuestion, ms.ReviewCourseAnswer:
		from := ` FROM $.course_comment c JOIN $.course x ON x.id=c.course_id WHERE c.id=? AND `
		fields := `c.user_id author_id,coalesce((SELECT string_agg(v.content,E'\n' ORDER BY v.sort,v.id) FROM $.course_comment_content v WHERE v.comment_id=c.id AND v.is_del=0 AND v.type IN(1,2,6)),'') body`
		if kind == ms.ReviewCourseAnswer {
			fields = `r.user_id author_id,r.content body`
			from = ` FROM $.course_comment_reply r JOIN $.course_comment c ON c.id=r.comment_id JOIN $.course x ON x.id=c.course_id WHERE r.id=? AND r.is_del=0 AND r.audit_status=1 AND `
		}
		stmt = "SELECT " + fields + from + " c.is_del=0 AND c.audit_status=1 AND x.is_del=0"
	default:
		return nil, authz.ErrInvalid
	}
	var row reportEvidence
	q := tx.Raw(communitySQL(tx, stmt), args...).Scan(&row)
	if q.Error != nil {
		return nil, q.Error
	}
	if q.RowsAffected != 1 || row.AuthorID < 1 {
		return nil, gorm.ErrRecordNotFound
	}
	row.Version = fmt.Sprintf("%x", sha256.Sum256([]byte(fmt.Sprintf("%s/%d/%d/%d/%s\x00%s", kind, id, row.AuthorID, row.PostID, row.Body, row.Media))))
	body := []rune(strings.TrimSpace(row.Body))
	row.Body = string(body[:min(len(body), 600)])
	return &row, nil
}

func (s *communitySrv) ReportContent(ctx context.Context, actor *ms.User, in core.ReportInput) (*core.ReportResult, error) {
	in.Details = strings.TrimSpace(in.Details)
	switch in.Category {
	case "harassment", "privacy", "spam", "unsafe", "plagiarism", "other":
	default:
		return nil, authz.ErrInvalid
	}
	if utf8.RuneCountInString(in.Details) > 800 || strings.ContainsRune(in.Details, 0) || (in.Category == "other" && in.Details == "") {
		return nil, authz.ErrInvalid
	}
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		u, err := lockCommunityActor(tx, actor, authz.PostView)
		if err != nil {
			return err
		}
		if (in.Kind == ms.ReviewCourseQuestion || in.Kind == ms.ReviewCourseAnswer) && !u.HasPermission(authz.CourseView) {
			return authz.ErrDenied
		}
		row, err := evidenceFor(tx, in.Kind, in.TargetID)
		if err != nil {
			return err
		}
		if row.AuthorID == u.ID {
			return authz.ErrDenied
		}
		now := time.Now().Unix()
		var count int64
		if err := tx.Model(&core.CommunityReport{}).Where("reporter_id=? AND created_on>?", u.ID, now-3600).Count(&count).Error; err != nil {
			return err
		}
		if count >= 30 {
			return authz.ErrDenied
		}
		report := core.CommunityReport{Kind: in.Kind, TargetID: in.TargetID, AuthorID: row.AuthorID, ReporterID: u.ID, Category: in.Category, Details: in.Details, Excerpt: row.Body, Fingerprint: row.Version, CreatedOn: now, State: "pending"}
		return tx.Clauses(clause.OnConflict{DoNothing: true}).Create(&report).Error
	})
	return &core.ReportResult{State: "pending"}, err
}

func (s *communitySrv) Reports(ctx context.Context, actor *ms.User, closed bool, offset int) (*core.ReportPage, error) {
	if offset < 0 || offset > 100000 {
		return nil, authz.ErrInvalid
	}
	out := &core.ReportPage{Items: []*core.CommunityReport{}}
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		u, err := lockCommunityActor(tx, actor, authz.ContentManage)
		if err != nil {
			return err
		}
		q := tx.Model(&core.CommunityReport{})
		if closed {
			q = q.Where("state<>'pending'")
		} else {
			q = q.Where("state='pending'")
		}
		// Moderators may track their own reports but cannot decide them. Never
		// show a report to the subject or expose another reporter's identity.
		q = q.Where("author_id<>?", u.ID)
		if err := q.Count(&out.Total).Error; err != nil {
			return err
		}
		order := "created_on,id"
		if closed {
			order = "resolved_on DESC,id DESC"
		}
		if err := q.Order(order).Offset(offset).Limit(30).Find(&out.Items).Error; err != nil {
			return err
		}
		if !closed {
			if err := linkReportedDiscussions(tx, out.Items); err != nil {
				return err
			}
		}
		for _, item := range out.Items {
			item.SubmittedByMe = item.ReporterID == u.ID
			if item.SubmittedByMe {
				item.Resolution = ""
				item.ReviewerID = 0
			}
		}
		return nil
	})
	return out, err
}

// Fetch only the parent identifiers for the visible page. A URL supplied by a
// reporter is never used. Removed and unpublished threads have no destination.
func linkReportedDiscussions(tx *gorm.DB, rows []*core.CommunityReport) error {
	byID := map[int64]*core.CommunityReport{}
	var ids []int64
	for _, row := range rows {
		switch row.Kind {
		case ms.ReviewComment, ms.ReviewReply, ms.ReviewColumnComment, ms.ReviewCourseQuestion, ms.ReviewCourseAnswer:
			ids = append(ids, row.ID)
			byID[row.ID] = row
		}
	}
	if len(ids) == 0 {
		return nil
	}
	const query = `WITH reports AS (
 SELECT id,kind,target_id FROM $.community_report WHERE id IN ? AND state='pending'
)
SELECT r.id,coalesce(p.id,t.id) AS reference_id,coalesce(p.kind,'post') AS reference_kind,(r.kind='reply') AS child
FROM reports r
LEFT JOIN $.comment_reply cr ON r.kind='reply' AND cr.id=r.target_id AND cr.is_del=0 AND cr.audit_status=1
JOIN $.comment c ON c.id=CASE WHEN r.kind='comment' THEN r.target_id ELSE cr.comment_id END AND c.is_del=0 AND c.audit_status=1
JOIN $.post t ON t.id=c.post_id AND t.is_del=0 AND t.visibility=90 AND t.audit_status=1
LEFT JOIN $.project p ON p.post_id=t.id
WHERE r.kind IN ('comment','reply') AND (p.id IS NULL OR p.is_del=0)
UNION ALL
SELECT r.id,a.id,'article',c.parent_id<>0 FROM reports r
JOIN $.column_comment c ON r.kind='column_comment' AND c.id=r.target_id AND c.is_del=0 AND c.audit_status=1
JOIN $.column a ON a.id=c.column_id AND a.kind='article' AND a.published_on>0 AND a.public_submission_id>0 AND NOT a.blocked AND a.is_del=0
WHERE c.parent_id=0 OR EXISTS (SELECT 1 FROM $.column_comment parent WHERE parent.id=c.parent_id AND parent.column_id=a.id AND parent.is_del=0 AND parent.audit_status=1)
UNION ALL
SELECT r.id,x.id,'course',r.kind='course_answer' FROM reports r
LEFT JOIN $.course_comment_reply cr ON r.kind='course_answer' AND cr.id=r.target_id AND cr.is_del=0 AND cr.audit_status=1
JOIN $.course_comment c ON c.id=CASE WHEN r.kind='course_question' THEN r.target_id ELSE cr.comment_id END AND c.is_del=0 AND c.audit_status=1
JOIN $.course x ON x.id=c.course_id AND x.is_del=0
WHERE r.kind IN ('course_question','course_answer')`
	var links []struct {
		ID, ReferenceID int64
		ReferenceKind   string
		Child           bool
	}
	if err := tx.Raw(communitySQL(tx, query), ids).Scan(&links).Error; err != nil {
		return err
	}
	for _, ref := range links {
		if (ref.ReferenceKind == "project" || ref.ReferenceKind == "paper") && !conf.ProjectsEnabled() {
			continue
		}
		row := byID[ref.ID]
		row.ReferenceID, row.ReferenceKind, row.Child = ref.ReferenceID, ref.ReferenceKind, ref.Child
	}
	return nil
}

// Direct moderation uses a separate read/confirm step. A report decision is
// bound to the original public version, not an unreviewed replacement.
func (s *communitySrv) ResolveReport(ctx context.Context, actor *ms.User, in core.ReportInput) (*core.ReportResult, error) {
	in.Resolution = strings.TrimSpace(in.Resolution)
	if in.ID < 0 || utf8.RuneCountInString(in.Resolution) > 240 || strings.ContainsRune(in.Resolution, 0) || (in.Action != "inspect" && in.Resolution == "") {
		return nil, authz.ErrInvalid
	}
	var result core.ReportResult
	var removed *ms.Post
	var columnID int64
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		fresh, err := lockIdentityPolicy(tx, actor, authz.ContentManage)
		if err != nil {
			return err
		}
		report := core.CommunityReport{Kind: in.Kind, TargetID: in.TargetID, Category: "moderator"}
		if in.ID > 0 {
			report = core.CommunityReport{}
			if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("id=? AND state='pending'", in.ID).First(&report).Error; err != nil {
				return err
			}
			if report.AuthorID == fresh.ID || report.ReporterID == fresh.ID {
				return authz.ErrDenied
			}
		} else if in.Action != "inspect" && in.Action != "remove" {
			return authz.ErrInvalid
		}
		now := time.Now().Unix()
		evidence, err := evidenceFor(tx, report.Kind, report.TargetID)
		if err != nil && (!errors.Is(err, gorm.ErrRecordNotFound) || in.ID == 0) {
			return err
		}
		if evidence != nil && evidence.AuthorID == fresh.ID {
			return authz.ErrDenied
		}
		if in.Action == "inspect" && in.ID == 0 {
			if report.Kind == "user" {
				return authz.ErrInvalid
			}
			result = core.ReportResult{State: "confirm", Version: evidence.Version, Excerpt: evidence.Body}
			return nil
		}
		if in.ID == 0 {
			if evidence.Version != in.Version {
				return core.ErrReviewStale
			}
			report.AuthorID, report.Excerpt, report.Fingerprint, report.CreatedOn = evidence.AuthorID, evidence.Body, evidence.Version, now
		}
		if evidence == nil || evidence.Version != report.Fingerprint {
			result.State = "stale"
		} else {
			switch in.Action {
			case "dismiss":
				result.State = "dismissed"
			case "handle":
				if report.Kind != "user" {
					return authz.ErrInvalid
				}
				result.State = "handled"
			case "remove":
				if report.Kind == "user" {
					return authz.ErrInvalid
				}
				switch report.Kind {
				case "project", "paper", "post":
					removed = &ms.Post{Model: &ms.Model{ID: evidence.PostID}}
					if _, err := (&tweetManageSrv{db: tx}).deletePostData(removed); err != nil {
						return err
					}
				case "article":
					row, err := loadColumn(tx.Clauses(clause.Locking{Strength: "UPDATE"}), report.TargetID)
					if err != nil {
						return err
					}
					if err := columnActionTx(tx, fresh, row, "delete", in.Resolution); err != nil {
						return err
					}
					columnID = report.TargetID
					if err := tx.Create(&ms.AuditLog{Model: &ms.Model{}, ColumnID: columnID, OperatorID: fresh.ID, Action: "column_delete", Reason: in.Resolution}).Error; err != nil {
						return err
					}
				case ms.ReviewColumnComment:
					if err := (&columnSrv{db: tx}).ColumnCommentAction(fresh, report.TargetID, "delete"); err != nil {
						return err
					}
				case ms.ReviewComment, ms.ReviewReply, ms.ReviewCourseQuestion, ms.ReviewCourseAnswer:
					if err := deleteReviewedComment(tx, report.Kind, report.TargetID); err != nil {
						return err
					}
				default:
					return authz.ErrInvalid
				}
				result.State = "removed"
			default:
				return authz.ErrInvalid
			}
		}
		report.State, report.ReviewerID, report.ResolvedOn, report.Resolution = result.State, fresh.ID, now, in.Resolution
		if in.ID == 0 {
			if err := tx.Create(&report).Error; err != nil {
				return err
			}
		} else if err := tx.Save(&report).Error; err != nil {
			return err
		}
		if report.State == "removed" {
			return tx.Model(&core.CommunityReport{}).Where("kind=? AND target_id=? AND state='pending' AND fingerprint=?", report.Kind, report.TargetID, report.Fingerprint).Updates(map[string]any{"state": "removed", "reviewer_id": fresh.ID, "resolved_on": now, "resolution": in.Resolution}).Error
		}
		return nil
	})
	if err == nil {
		if removed != nil && s.reportCache != nil {
			s.reportCache.SendAction(core.IdxActDeletePost, removed)
		}
		if columnID > 0 {
			syncColumnIndex(s.reportIndex, columnID)
		}
	}
	return &result, err
}
