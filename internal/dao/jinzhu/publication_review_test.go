package jinzhu

import (
	"encoding/json"
	"errors"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/BZYA-Community/WebsiteCore/internal/authz"
	"github.com/BZYA-Community/WebsiteCore/internal/conf"
	"github.com/BZYA-Community/WebsiteCore/internal/core"
	"github.com/BZYA-Community/WebsiteCore/internal/core/ms"
	"github.com/BZYA-Community/WebsiteCore/internal/dao/jinzhu/dbr"
	"github.com/BZYA-Community/WebsiteCore/internal/moderation"
	"gorm.io/gorm"
)

func publicationTestDB(t *testing.T) *gorm.DB {
	t.Helper()
	conn, db := newReviewTestDatabase(t)
	oldAI, oldAudit, oldDatabase := conf.AIModerationSetting, conf.AuditSetting, conf.DatabaseSetting
	conf.AIModerationSetting = &conf.AIModeration{Publications: "auto"}
	conf.AuditSetting = &conf.AuditConf{Enabled: true, DeadlineHours: 24}
	conf.DatabaseSetting = nil
	t.Cleanup(func() {
		conf.AIModerationSetting, conf.AuditSetting, conf.DatabaseSetting = oldAI, oldAudit, oldDatabase
	})
	requireReviewTest(t, json.Unmarshal([]byte(`{"TablePrefix":"`+strings.TrimSuffix(db.NamingStrategy.TableName("project"), "project")+`"}`), &conf.DatabaseSetting))
	execReviewTestSQL(t, conn, `
  INSERT INTO p_user (id,username,is_operator) VALUES (101,'writer',false),(102,'reader',false),(103,'manual',false),(104,'ops',true),(105,'limited',false);
  INSERT INTO p_identity_group (key,name) VALUES ('writer_test','Writer'),('read_test','Read'),('limited_test','Limited');
  INSERT INTO p_identity_group_permission(group_id,permission)
    SELECT id,perm FROM p_identity_group CROSS JOIN unnest(ARRAY['post.view','post.create','content.upload','column.publish','content.publish_unreviewed','community.interact']) AS perm WHERE key='writer_test';
  INSERT INTO p_identity_group_permission(group_id,permission)
    SELECT id,perm FROM p_identity_group CROSS JOIN unnest(ARRAY['post.view','post.create','community.interact','column.publish','content.upload']) AS perm WHERE key='read_test';
  INSERT INTO p_identity_group_permission(group_id,permission)
    SELECT id,perm FROM p_identity_group CROSS JOIN unnest(ARRAY['post.view','post.create','content.upload','column.publish']) AS perm WHERE key='limited_test';
  INSERT INTO p_user_identity_group(user_id,group_id)
    SELECT CASE key WHEN 'writer_test' THEN 101 WHEN 'read_test' THEN 102 WHEN 'reviewer' THEN 103 ELSE 105 END,id FROM p_identity_group WHERE key IN ('writer_test','read_test','reviewer','limited_test');
 `)
	return db
}

func publicationActor(t *testing.T, db *gorm.DB, id int64) *ms.User {
	t.Helper()
	actor, err := authorStub(id).Get(db)
	requireReviewTest(t, err)
	return actor
}

func publicationInput(actor *ms.User, kind string) *core.ProjectCreateInput {
	return &core.ProjectCreateInput{
		Project:  &ms.Project{CreatorID: actor.ID, Kind: kind, Title: "Research diary", Intro: "## Evaluation\nA reproducible experiment."},
		Post:     &ms.Post{UserID: actor.ID, Visibility: ms.PostVisitPublic, Tags: "项目"},
		Contents: []*ms.PostContent{{Content: "Research diary", Type: ms.ContentTypeTitle, Sort: 100}, {Content: "project:pending", Type: ms.ContentTypeLink, Sort: 102}},
		Tags:     []*ms.ProjectTag{{Name: "Vision"}},
	}
}

func TestPublicationAIAndManualCoexist(t *testing.T) {
	db := publicationTestDB(t)
	writer, reader, reviewer, ops := publicationActor(t, db, 101), publicationActor(t, db, 102), publicationActor(t, db, 103), publicationActor(t, db, 104)
	s, projects, columns := &reviewSrv{db: db}, &projectSrv{db: db}, &columnSrv{db: db}
	if !writer.HasPermission(authz.PublishUnreviewed) || !reviewer.HasPermission(authz.ContentReview) || !ops.IsOperator {
		t.Fatal("unexpected grants")
	}
	ordinary, err := s.CreatePostWithContents(&ms.Post{UserID: reader.ID, Visibility: ms.PostVisitPublic}, []*ms.PostContent{{Type: ms.ContentTypeText, Content: "regular discussion"}})
	requireReviewTest(t, err)
	var manual ms.ReviewTask
	requireReviewTest(t, db.Where("kind=? AND target_id=?", ms.ReviewPost, ordinary.ID).First(&manual).Error)
	paper, post, err := projects.CreateProject(writer, publicationInput(writer, "paper"))
	requireReviewTest(t, err)
	if post.AuditStatus != ms.PostAuditPending {
		t.Fatal("publish_unreviewed bypassed AI")
	}
	if _, err := projects.GetProject(reader, paper.ID); !errors.Is(err, gorm.ErrRecordNotFound) {
		t.Fatalf("reader saw pending paper: %v", err)
	}
	own, err := projects.GetProject(writer, paper.ID)
	requireReviewTest(t, err)
	if own.Kind != "paper" || own.AuditStatus != ms.PostAuditPending {
		t.Fatal("author lost review state")
	}
	article, err := columns.SubmitColumn(ops, 0, 0, ms.ColumnArticle, &ms.ColumnSubmission{Title: "Field notes", Body: "## Data"})
	requireReviewTest(t, err)
	if _, err := columns.GetColumn(nil, article.ID, false); !errors.Is(err, gorm.ErrRecordNotFound) {
		t.Fatalf("pending article leaked: %v", err)
	}
	for range 2 {
		requireReviewTest(t, s.AdoptAIReviewPolicy())
		requireReviewTest(t, s.ReconcileReviewTasks(time.Minute))
	}
	if !publicationActor(t, db, 103).HasPermission(authz.ContentReview) {
		t.Fatal("scoped AI removed reviewer grant")
	}
	requireReviewTest(t, db.First(&manual, manual.ID).Error)
	if manual.AIRequired || manual.AssigneeID != reviewer.ID {
		t.Fatalf("manual task moved to AI: %+v", manual)
	}
	for _, target := range []core.ReviewTarget{{Kind: ms.ReviewPost, ID: post.ID}, {Kind: ms.ReviewColumn, ID: article.SubmissionID}} {
		var task ms.ReviewTask
		requireReviewTest(t, db.Where("kind=? AND target_id=?", target.Kind, target.ID).First(&task).Error)
		if !task.AIRequired || task.AssigneeID != 0 {
			t.Fatalf("unexpected AI assignment: %+v", task)
		}
		for _, actor := range []*ms.User{reviewer, ops, writer} {
			if _, err := s.DecideReview(actor, task.ID, task.Revision, "approve", ""); !errors.Is(err, authz.ErrDenied) {
				t.Fatalf("manual AI override by %d: %v", actor.ID, err)
			}
		}
	}
	job, err := s.ClaimAIReview(t.Context(), time.Minute)
	requireReviewTest(t, err)
	if job == nil || job.Input.Kind != "paper" || !slices.Contains(job.Input.Texts, paper.Intro) || !slices.Contains(job.Input.Texts, "Vision") {
		t.Fatalf("bad paper evidence: %+v", job)
	}
	_, err = s.FinishAIReview(t.Context(), job, moderation.Verdict{Action: "approve"})
	requireReviewTest(t, err)
	public, err := projects.GetProject(reader, paper.ID)
	requireReviewTest(t, err)
	if public.AuditStatus != ms.PostAuditApproved {
		t.Fatal("not published")
	}
	job, err = s.ClaimAIReview(t.Context(), time.Minute)
	requireReviewTest(t, err)
	if job == nil || job.Input.Kind != ms.ReviewColumn || !slices.Contains(job.Input.Texts, "## Data") {
		t.Fatalf("bad article evidence: %+v", job)
	}
	_, err = s.FinishAIReview(t.Context(), job, moderation.Verdict{Action: "reject", Reason: "Revise text"})
	requireReviewTest(t, err)
	if _, err := columns.GetColumn(reader, article.ID, false); !errors.Is(err, gorm.ErrRecordNotFound) {
		t.Fatal("rejected article became public")
	}
	if next, err := s.ClaimAIReview(t.Context(), time.Minute); err != nil || next != nil {
		t.Fatalf("AI picked human review %v %v", next, err)
	}
	_, err = s.DecideReview(reviewer, manual.ID, manual.Revision, "approve", "")
	requireReviewTest(t, err)
}

func TestPublicationPolicyChangesAndRevisions(t *testing.T) {
	db := publicationTestDB(t)
	writer, reader, ops := publicationActor(t, db, 101), publicationActor(t, db, 102), publicationActor(t, db, 104)
	s, projects := &reviewSrv{db: db}, &projectSrv{db: db}
	conf.AIModerationSetting.Publications = "legacy"
	project, post, err := projects.CreateProject(reader, publicationInput(reader, "project"))
	requireReviewTest(t, err)
	var task ms.ReviewTask
	requireReviewTest(t, db.Where("kind=? AND target_id=?", ms.ReviewPost, post.ID).First(&task).Error)
	if task.AIRequired || task.AssigneeID == 0 {
		t.Fatal("legacy manual fixture not assigned")
	}
	conf.AIModerationSetting.Publications = "queue"
	if _, err := s.DecideReview(ops, task.ID, task.Revision, "approve", ""); !errors.Is(err, authz.ErrDenied) {
		t.Fatalf("manual decision before adoption: %v", err)
	}
	requireReviewTest(t, s.AdoptAIReviewPolicy())
	if _, err := s.ClaimAIReview(t.Context(), time.Minute); !errors.Is(err, authz.ErrDenied) {
		t.Fatal("queue-only mode must not send content")
	}
	conf.AIModerationSetting.Publications = "legacy"
	requireReviewTest(t, s.ReconcileReviewTasks(time.Minute))
	if _, err := s.DecideReview(ops, task.ID, task.Revision, "approve", ""); !errors.Is(err, authz.ErrDenied) {
		t.Fatal("downgrade bypass")
	}
	conf.AIModerationSetting.Publications = "auto"
	job, err := s.ClaimAIReview(t.Context(), time.Minute)
	requireReviewTest(t, err)
	if job == nil || job.TaskID != task.ID {
		t.Fatal("failed to transfer pending review")
	}
	_, err = projects.UpdateProject(reader, &core.ProjectUpdateInput{Project: &ms.Project{Model: &ms.Model{ID: project.ID}, Kind: "project", Title: "Updated study", Intro: "Revised body"}})
	requireReviewTest(t, err)
	if _, err := s.FinishAIReview(t.Context(), job, moderation.Verdict{Action: "approve"}); !errors.Is(err, core.ErrReviewStale) {
		t.Fatalf("stale decision: %v", err)
	}
	next, err := s.ClaimAIReview(t.Context(), time.Minute)
	requireReviewTest(t, err)
	if next == nil || next.Revision <= job.Revision || !slices.Contains(next.Input.Texts, "Revised body") {
		t.Fatalf("stale input: %+v", next)
	}
	_, err = s.FinishAIReview(t.Context(), next, moderation.Verdict{Action: "reject", Reason: "Please revise"})
	requireReviewTest(t, err)
	retry, err := s.SetPostVisibilityForReview(ops, post.ID, ms.PostVisitPublic)
	requireReviewTest(t, err)
	if retry.AuditStatus != ms.PostAuditPending {
		t.Fatal("changing visibility bypassed AI")
	}
	// A request that passed the HTTP guard before revocation still loses at commit.
	limited := publicationActor(t, db, 105)
	requireReviewTest(t, db.Where("user_id=?", limited.ID).Delete(&dbr.UserIdentityGroup{}).Error)
	if _, _, err := projects.CreateProject(limited, publicationInput(limited, "project")); !errors.Is(err, authz.ErrDenied) {
		t.Fatalf("stale create: %v", err)
	}
	if _, err := (&columnSrv{db: db}).SubmitColumn(limited, 0, 0, ms.ColumnArticle, &ms.ColumnSubmission{Title: "New", Body: "Example"}); !errors.Is(err, authz.ErrDenied) {
		t.Fatalf("stale submit: %v", err)
	}
	if _, err := projects.GetProject(writer, project.ID); !errors.Is(err, gorm.ErrRecordNotFound) {
		t.Fatal("writer unexpectedly saw rejected work")
	}
}

func TestPublicationWithdrawsRevokedAuthor(t *testing.T) {
	for _, test := range []string{"membership", "between-claim-and-verdict", "before-claim"} {
		t.Run(test, func(t *testing.T) {
			db := publicationTestDB(t)
			writer, ops := publicationActor(t, db, 101), publicationActor(t, db, 104)
			projects, reviews := &projectSrv{db: db}, &reviewSrv{db: db}
			paper, post, err := projects.CreateProject(writer, publicationInput(writer, "paper"))
			requireReviewTest(t, err)
			var job *core.AIReviewJob
			if test != "before-claim" {
				job, err = reviews.ClaimAIReview(t.Context(), time.Minute)
				requireReviewTest(t, err)
				if job == nil {
					t.Fatal("missing lease")
				}
			}
			var group dbr.IdentityGroup
			requireReviewTest(t, db.Where("key=?", "writer_test").First(&group).Error)
			if test == "membership" {
				requireReviewTest(t, (&identitySrv{db: db}).SetUserIdentityGroups(ops, writer.ID, []int64{}))
			} else {
				// Simulate an out-of-band policy change, without relying on the
				// group service's proactive queue reconciliation.
				requireReviewTest(t, db.Where("group_id=? AND permission=?", group.ID, authz.ContentUpload).Delete(&dbr.IdentityGroupPermission{}).Error)
			}
			if job != nil {
				_, err = reviews.FinishAIReview(t.Context(), job, moderation.Verdict{Action: "approve"})
				if !errors.Is(err, core.ErrReviewStale) {
					t.Fatalf("revoked author published: %v", err)
				}
			} else {
				job, err = reviews.ClaimAIReview(t.Context(), time.Minute)
				requireReviewTest(t, err)
				if job != nil {
					t.Fatal("revoked work left the service")
				}
			}
			var task ms.ReviewTask
			requireReviewTest(t, db.Where("kind=? AND target_id=?", ms.ReviewPost, post.ID).First(&task).Error)
			if task.State != ms.ReviewCancelled || task.AILeaseToken != "" {
				t.Fatalf("not withdrawn: %s", task.State)
			}
			if _, err = reviews.SetPostVisibilityForReview(ops, post.ID, ms.PostVisitPublic); !errors.Is(err, authz.ErrDenied) {
				t.Fatalf("operator approved revoked content: %v", err)
			}
			if test == "membership" {
				requireReviewTest(t, (&identitySrv{db: db}).SetUserIdentityGroups(ops, writer.ID, []int64{group.ID}))
			}
			community := &communitySrv{db: db}
			own, err := community.MySubmissions(t.Context(), writer, 0)
			requireReviewTest(t, err)
			if len(own.Items) != 1 || own.Items[0].ID != paper.ID || own.Items[0].AuditStatus != 3 || own.Items[0].HasPublic {
				t.Fatalf("wrong withdrawal: %#v", own)
			}
			wallet, err := community.CommunityWallet(t.Context(), writer, "")
			requireReviewTest(t, err)
			if wallet.Earned != 0 {
				t.Fatal("revoked author received points")
			}
		})
	}
}
