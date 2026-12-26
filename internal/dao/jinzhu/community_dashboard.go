package jinzhu

import (
	"context"

	"github.com/BZYA-Community/WebsiteCore/internal/authz"
	"github.com/BZYA-Community/WebsiteCore/internal/conf"
	"github.com/BZYA-Community/WebsiteCore/internal/core"
	"github.com/BZYA-Community/WebsiteCore/internal/core/ms"
)

// Use the feed's visibility predicate for every total. Each source is one
// publication: a project never counts as an extra discussion post.
const dashboardCounts = `WITH items AS (` + publicItemsSQL + `)
SELECT count(*) FILTER(WHERE kind IN ('project','paper') AND (author_id=@uid OR EXISTS
 (SELECT 1 FROM $.project_member pm WHERE pm.user_id=@uid AND pm.project_id=i.id AND pm.is_del=0))) AS projects,
 count(*) FILTER(WHERE kind='article' AND author_id=@uid) AS articles,
 count(*) FILTER(WHERE author_id=@uid) AS published,
 count(*) FILTER(WHERE EXISTS(SELECT 1 FROM $.reader_feedback f WHERE f.user_id=@uid AND f.target_id=i.id AND f.kind=i.kind AND f.saved)
 OR EXISTS(SELECT 1 FROM $.post_collection c WHERE c.user_id=@uid AND c.post_id=i.post_id AND c.is_del=0)) AS saved,
 count(*) FILTER(WHERE EXISTS(SELECT 1 FROM $.following f WHERE f.user_id=@uid AND f.follow_id=i.author_id AND f.is_del=0)) AS following
 FROM items i WHERE author_id=@uid OR
 (kind IN ('project','paper') AND id IN (SELECT project_id FROM $.project_member WHERE user_id=@uid AND is_del=0)) OR
 (kind,id) IN (SELECT kind,target_id FROM $.reader_feedback WHERE user_id=@uid AND saved) OR
 post_id IN (SELECT post_id FROM $.post_collection WHERE user_id=@uid AND is_del=0) OR
 author_id IN (SELECT follow_id FROM $.following WHERE user_id=@uid AND is_del=0)`

// Private activity never includes messages, review queues or a comment whose
// parent discussion is hidden. Only return a small text excerpt for the card.
const dashboardActivity = `WITH public_items AS NOT MATERIALIZED (` + publicItemsSQL + `),
post_activity AS (
 SELECT c.post_id,c.id AS comment_id,false AS reply,c.created_on,
 (SELECT left(v.content,360) FROM $.comment_content v WHERE v.comment_id=c.id AND v.is_del=0 AND v.type=2 ORDER BY v.sort,v.id LIMIT 1) AS content
 FROM $.comment c WHERE c.user_id=@uid AND c.audit_status=1 AND c.is_del=0
 UNION ALL
 SELECT c.post_id,r.id,true,r.created_on,left(r.content,360)
 FROM $.comment_reply r JOIN $.comment c ON c.id=r.comment_id AND c.audit_status=1 AND c.is_del=0
 WHERE r.user_id=@uid AND r.audit_status=1 AND r.is_del=0
), activity AS (
 SELECT i.kind,i.id,d.comment_id,d.reply,d.created_on,d.content,
 COALESCE(NULLIF(i.title,''),(SELECT left(v.content,76) FROM $.post_content v WHERE v.post_id=i.post_id AND v.is_del=0 AND v.type IN (1,2,9) ORDER BY v.sort,v.id LIMIT 1),'') AS title
 FROM post_activity d JOIN public_items i ON d.post_id=i.post_id AND i.post_id>0
 UNION ALL
 SELECT i.kind,i.id,c.id,c.parent_id<>0,c.created_on,left(c.content,360),i.title
 FROM $.column_comment c JOIN public_items i ON i.kind='article' AND i.id=c.column_id
 WHERE c.user_id=@uid AND c.audit_status=1 AND c.is_del=0 AND (c.parent_id=0 OR EXISTS(
 SELECT 1 FROM $.column_comment parent WHERE parent.id=c.parent_id AND parent.column_id=c.column_id AND parent.audit_status=1 AND parent.is_del=0))
 UNION ALL
 SELECT 'course',l.id,c.id,false,c.created_on,
 (SELECT left(v.content,360) FROM $.course_comment_content v WHERE v.comment_id=c.id AND v.is_del=0 AND v.type IN (1,2) ORDER BY v.sort,v.id LIMIT 1),l.title
 FROM $.course_comment c JOIN $.course l ON l.id=c.course_id AND l.is_del=0
 WHERE @courses AND c.user_id=@uid AND c.audit_status=1 AND c.is_del=0
 UNION ALL
 SELECT 'course',l.id,r.id,true,r.created_on,left(r.content,360),l.title
 FROM $.course_comment_reply r JOIN $.course_comment c ON c.id=r.comment_id AND c.is_del=0 AND c.audit_status=1
 JOIN $.course l ON l.id=c.course_id AND l.is_del=0
 WHERE @courses AND r.user_id=@uid AND r.audit_status=1 AND r.is_del=0
)
SELECT *,count(*) OVER() AS total FROM activity ORDER BY created_on DESC,kind,reply,comment_id DESC LIMIT 24 OFFSET @skip`

// Same revision and prerequisite semantics as CourseChecks. If a lesson or
// assessment changes, a previously earned completion is not advertised as current.
const courseResume = `WITH recent_courses AS (
 SELECT k.course_id,greatest(a.passed_on,a.window_start) AS recent
 FROM $.checkpoint_attempt a JOIN $.course_checkpoint k ON k.id=a.checkpoint_id
 WHERE a.user_id=@uid
 UNION ALL SELECT course_id,greatest(enrolled_on,opened_on) FROM $.course_library WHERE user_id=@uid AND enrolled_on>0
), active AS (
 SELECT course_id,max(recent) AS recent FROM recent_courses GROUP BY course_id ORDER BY recent DESC,course_id LIMIT 50
)
 SELECT c.id,c.title,count(*) AS lessons,count(*) FILTER(WHERE coalesce(a.passed_on,d.completed_on,0)>0) AS passed,
 (array_agg(l.id ORDER BY l.sort,l.id) FILTER(WHERE coalesce(a.passed_on,d.completed_on,0)=0))[1] AS next_id,
 (array_agg(l.title ORDER BY l.sort,l.id) FILTER(WHERE coalesce(a.passed_on,d.completed_on,0)=0))[1] AS next_title,
 q.id IS NOT NULL AS has_final,
 CASE WHEN bool_and(coalesce(a.passed_on,d.completed_on,0)>0) AND (q.id IS NULL OR f.passed_on>0) THEN coalesce(q.certificate,c.completion_certificate) ELSE '' END AS certificate,
 CASE WHEN bool_and(coalesce(a.passed_on,d.completed_on,0)>0) THEN CASE WHEN q.id IS NULL AND c.completion_certificate<>''
       THEN max(coalesce(a.passed_on,d.completed_on,0)) ELSE coalesce(f.passed_on,0) END ELSE 0 END AS awarded_on
 FROM active b JOIN $.course c ON c.id=b.course_id AND c.is_del=0
 JOIN $.course_lesson l ON l.course_id=c.id AND l.is_del=0
 LEFT JOIN $.course_checkpoint p ON p.course_id=c.id AND p.lesson_id=l.id
       LEFT JOIN $.lesson_completion d ON p.id IS NULL AND d.lesson_id=l.id AND d.revision=l.learning_revision AND d.user_id=@uid
 LEFT JOIN $.checkpoint_attempt a ON a.user_id=@uid AND a.checkpoint_id=p.id AND a.revision=p.revision
 LEFT JOIN $.course_checkpoint q ON q.course_id=c.id AND q.lesson_id IS NULL
 LEFT JOIN $.checkpoint_attempt f ON f.user_id=@uid AND f.checkpoint_id=q.id AND f.revision=q.revision
 GROUP BY c.id,c.title,q.id,q.certificate,f.passed_on,b.recent ORDER BY b.recent DESC,c.id`

// The authenticated author alone can see pending text and the decision
// explanation. Do not include assignment history, reviewer IDs or AI logs.
const dashboardOwnPosts = `SELECT p.id,p.created_on,p.audit_status,count(*) OVER() AS total,
  COALESCE((SELECT left(string_agg(c.content,' ' ORDER BY c.sort,c.id),400) FROM $.post_content c
     WHERE c.post_id=p.id AND c.type IN (1,2,9) AND c.is_del=0),'') AS title,
  CASE WHEN p.audit_status=2 THEN COALESCE((SELECT e.reason FROM $.review_task t
      JOIN $.review_task_event e ON e.task_id=t.id AND e.event='reject'
      WHERE t.kind='post' AND t.target_id=p.id AND t.author_id=p.user_id AND t.state='completed'
      ORDER BY e.id DESC LIMIT 1),'') ELSE '' END AS reason
 FROM $.post p
 WHERE p.user_id=@uid AND p.audit_status IN (0,2) AND p.is_del=0
  AND NOT EXISTS (SELECT 1 FROM $.project a WHERE a.post_id=p.id)
 ORDER BY p.created_on DESC,p.id DESC OFFSET @skip LIMIT 60`

func (s *communitySrv) MyDashboard(ctx context.Context, actor *ms.User, offset int) (*core.Dashboard, error) {
	if actor == nil || actor.Model == nil || actor.ID <= 0 {
		return nil, authz.ErrDenied
	}
	if offset < 0 || offset > 10000 {
		return nil, authz.ErrInvalid
	}
	db := s.db.WithContext(ctx)
	current, err := authorStub(actor.ID).Get(db)
	if err != nil || !current.HasPermission(authz.PostView) {
		return nil, authz.ErrDenied
	}
	out := &core.Dashboard{Activity: []*core.DashboardActivity{}, Courses: []*core.CourseResume{}}
	courses := conf.CoursesEnabled() && current.HasPermission(authz.CourseView)
	args := map[string]any{"uid": current.ID, "projects": conf.ProjectsEnabled(), "courses": courses, "skip": offset}
	if offset == 0 {
		if err := db.Raw(communitySQL(db, dashboardCounts), args).Scan(out).Error; err != nil {
			return nil, err
		}
		if courses {
			if err := db.Raw(communitySQL(db, courseResume), args).Scan(&out.Courses).Error; err != nil {
				return nil, err
			}
		}
	}
	if err := db.Raw(communitySQL(db, dashboardOwnPosts), args).Scan(&out.OwnPosts).Error; err != nil {
		return nil, err
	}
	if len(out.OwnPosts) > 0 {
		out.OwnTotal = out.OwnPosts[0].Total
	} else {
		out.OwnPosts = []*core.OwnPost{}
	}
	if err := db.Raw(communitySQL(db, dashboardActivity), args).Scan(&out.Activity).Error; err != nil {
		return nil, err
	}
	if len(out.Activity) > 0 {
		out.Comments = out.Activity[0].Total
	}
	if out.Courses == nil {
		out.Courses = []*core.CourseResume{}
	}
	if out.Activity == nil {
		out.Activity = []*core.DashboardActivity{}
	}
	return out, nil
}
