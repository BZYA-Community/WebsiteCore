package jinzhu

import (
	"errors"
	"testing"
	"time"

	"github.com/BZYA-Community/WebsiteCore/internal/authz"
	"github.com/BZYA-Community/WebsiteCore/internal/conf"
	"github.com/BZYA-Community/WebsiteCore/internal/core"
	"github.com/BZYA-Community/WebsiteCore/internal/core/ms"
	"github.com/BZYA-Community/WebsiteCore/internal/dao/jinzhu/dbr"
	"github.com/BZYA-Community/WebsiteCore/internal/moderation"
)

func TestAIReviewPolicyAndDurableDecisions(t *testing.T) {
	conn, db := newReviewTestDatabase(t)
	oldAI, oldAudit := conf.AIModerationSetting, conf.AuditSetting
	conf.AIModerationSetting = &conf.AIModeration{Enabled: true}
	conf.AuditSetting = &conf.AuditConf{Enabled: false, DeadlineHours: 48}
	t.Cleanup(func() { conf.AIModerationSetting, conf.AuditSetting = oldAI, oldAudit })
	execReviewTestSQL(t, conn, `
		INSERT INTO p_user (id, username) VALUES (101, 'review_author'), (102, 'review_member');
		INSERT INTO p_identity_group (key, name) VALUES ('review_custom', 'review custom'), ('review_mixed', 'review mixed');
		INSERT INTO p_identity_group_permission (group_id, permission)
		SELECT id, 'content.review' FROM p_identity_group WHERE key IN ('review_custom', 'review_mixed');
		INSERT INTO p_identity_group_permission (group_id, permission)
		SELECT id, 'content.publish_unreviewed' FROM p_identity_group WHERE key = 'review_mixed';
		INSERT INTO p_user_identity_group (user_id, group_id)
		SELECT 102, id FROM p_identity_group WHERE key IN ('reviewer', 'review_custom', 'review_mixed');
		INSERT INTO p_identity_group_permission (group_id, permission)
		SELECT id, 'post.create' FROM p_identity_group WHERE key = 'guest' ON CONFLICT DO NOTHING;`)
	s := &reviewSrv{db: db}
	requireReviewTest(t, s.AdoptAIReviewPolicy())
	requireReviewTest(t, s.AdoptAIReviewPolicy())
	var memberships int64
	requireReviewTest(t, db.Model(&dbr.UserIdentityGroup{}).Where("user_id = ?", 102).Count(&memberships).Error)
	if memberships != 1 {
		t.Fatalf("remaining memberships = %d, want unrelated permission group", memberships)
	}
	var member ms.User
	requireReviewTest(t, db.First(&member, 102).Error)
	requireReviewTest(t, dbr.LoadUserIdentities(db, &member))
	if member.HasPermission(authz.ContentReview) || !member.HasPermission(authz.PublishUnreviewed) {
		t.Fatal("effective role retained review access or dropped an unrelated grant")
	}
	if (&ms.User{IsOperator: true}).HasPermission(authz.ContentReview) {
		t.Fatal("operator should not be able to decide AI moderation manually")
	}
	for _, visibility := range []ms.PostVisibleT{ms.PostVisitPublic, ms.PostVisitPrivate} {
		post, err := s.CreatePostWithContents(&ms.Post{UserID: 101, Visibility: visibility}, []*ms.PostContent{{Type: ms.ContentTypeText, Content: "ＦＵ\u200bＣＫ"}})
		if visibility == ms.PostVisitPublic {
			if !errors.Is(err, moderation.ErrForbiddenWord) {
				t.Fatalf("public term check = %v", err)
			}
		} else if err != nil || post.AuditStatus != ms.PostAuditApproved {
			t.Fatalf("private post status = %v, err = %v", post.AuditStatus, err)
		}
	}
	post, err := s.CreatePostWithContents(&ms.Post{UserID: member.ID, Visibility: ms.PostVisitPublic}, []*ms.PostContent{{Type: ms.ContentTypeText, Content: "Testing a PostgreSQL transaction"}})
	requireReviewTest(t, err)
	if post.AuditStatus != ms.PostAuditPending {
		t.Fatalf("post status = %v, want pending even with exemption", post.AuditStatus)
	}
	type claim struct {
		job *core.AIReviewJob
		err error
	}
	start := make(chan struct{})
	claims := make(chan claim, 2)
	for range 2 {
		go func() {
			<-start
			job, err := s.ClaimAIReview(t.Context(), time.Minute)
			claims <- claim{job, err}
		}()
	}
	close(start)
	var job *core.AIReviewJob
	for range 2 {
		result := <-claims
		requireReviewTest(t, result.err)
		if result.job != nil {
			if job != nil {
				t.Fatal("concurrent workers claimed the same review task")
			}
			job = result.job
		}
	}
	if job == nil || len(job.Input.Texts) != 1 {
		t.Fatalf("missing review content: %+v", job)
	}
	duplicate, err := s.ClaimAIReview(t.Context(), time.Minute)
	requireReviewTest(t, err)
	if duplicate != nil {
		t.Fatal("another worker claimed the same task during its lease")
	}
	result, err := s.FinishAIReview(t.Context(), job, moderation.Verdict{})
	requireReviewTest(t, err)
	if result != nil {
		t.Fatal("provider failure must not publish a decision")
	}
	var task ms.ReviewTask
	requireReviewTest(t, db.First(&task, job.TaskID).Error)
	if task.State != ms.ReviewPending || task.AssigneeID != 0 || task.AILeaseToken != "" || task.AIRetryOn <= time.Now().Unix() {
		t.Fatalf("failed request should remain pending with a retry time: %+v", task)
	}
	requireReviewTest(t, db.Model(&task).Update("ai_retry_on", 0).Error)
	retry, err := s.ClaimAIReview(t.Context(), time.Minute)
	requireReviewTest(t, err)
	if retry == nil || retry.Attempts != 2 || retry.Lease == job.Lease {
		t.Fatalf("retry did not get a fresh lease: %+v", retry)
	}
	approval := moderation.Verdict{Action: "approve"}
	if _, err := s.FinishAIReview(t.Context(), job, approval); !errors.Is(err, core.ErrReviewStale) {
		t.Fatalf("old worker decision = %v, want stale lease", err)
	}
	result, err = s.FinishAIReview(t.Context(), retry, approval)
	requireReviewTest(t, err)
	if result == nil || result.NewStatus != int(ms.PostAuditApproved) {
		t.Fatalf("successful retry did not publish the post: %+v", result)
	}
	var log ms.AuditLog
	requireReviewTest(t, db.Where("post_id = ? AND action = ?", post.ID, "approve").Take(&log).Error)
	if log.OperatorID != 0 {
		t.Errorf("automated verdict recorded as human operator %d", log.OperatorID)
	}
}
