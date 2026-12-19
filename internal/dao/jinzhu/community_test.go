package jinzhu

import (
	"errors"
	"testing"
	"time"

	"github.com/BZYA-Community/WebsiteCore/internal/authz"
	"github.com/BZYA-Community/WebsiteCore/internal/core"
	"github.com/BZYA-Community/WebsiteCore/internal/core/ms"
	"github.com/BZYA-Community/WebsiteCore/internal/dao/jinzhu/dbr"
	"github.com/BZYA-Community/WebsiteCore/internal/moderation"
)

func TestCommunityFeedbackVisibilityAndWallet(t *testing.T) {
	db := publicationTestDB(t)
	s, projects, review := &communitySrv{db: db}, &projectSrv{db: db}, &reviewSrv{db: db}
	author, viewer, ops := publicationActor(t, db, 101), publicationActor(t, db, 102), publicationActor(t, db, 104)
	ctx := t.Context()
	must := func(err error) { t.Helper(); requireReviewTest(t, err) }
	project, post, err := projects.CreateProject(author, publicationInput(author, "paper"))
	must(err)
	article, err := (&columnSrv{db: db}).SubmitColumn(author, 0, 0, ms.ColumnArticle, &ms.ColumnSubmission{Title: "Notes", Body: "About a model", Tags: []string{"NLP", "nlp"}})
	must(err)
	feed := func(user *ms.User, view string) []*core.CommunityCard {
		t.Helper()
		page, err := s.CommunityFeed(ctx, user, core.CommunityQuery{View: view})
		must(err)
		return page.Items
	}
	feedback := func(user *ms.User, kind string, id int64, action string) (*core.CommunityCard, error) {
		return s.SetCommunityFeedback(ctx, user, core.CommunityFeedback{Kind: kind, ID: id, Action: action})
	}
	wallet := func(user *ms.User, want int64) {
		t.Helper()
		p, err := s.CommunityWallet(ctx, user, "")
		must(err)
		if p.Balance != want {
			t.Fatalf("wallet for %d = %+v, want %d", user.ID, p, want)
		}
	}
	for _, user := range []*ms.User{author, viewer, ops} {
		if rows := feed(user, "all"); len(rows) != 0 {
			t.Fatalf("pending publication exposed to %d: %v", user.ID, rows)
		}
		if _, err := feedback(user, "paper", project.ID, "like"); !errors.Is(err, authz.ErrDenied) {
			t.Fatalf("pending reaction %v", err)
		}
	}
	wallet(author, 0)
	for range 2 {
		job, err := review.ClaimAIReview(ctx, time.Minute)
		must(err)
		if job == nil {
			t.Fatal("missing claim")
		}
		_, err = review.FinishAIReview(ctx, job, moderation.Verdict{Action: "approve"})
		must(err)
	}
	wallet(author, 400)
	if _, err := feedback(viewer, "post", post.ID, "like"); !errors.Is(err, authz.ErrDenied) {
		t.Fatalf("post alias reaction %v", err)
	}
	if _, err := feedback(viewer, "project", project.ID, "like"); !errors.Is(err, authz.ErrDenied) {
		t.Fatalf("wrong type reaction %v", err)
	}
	if _, err := feedback(viewer, "paper", project.ID, "earn"); !errors.Is(err, authz.ErrInvalid) {
		t.Fatal("invalid action accepted")
	}
	if len(feed(viewer, "recommended")) != 2 {
		t.Fatal("wrong number of public items")
	}
	for _, kind := range []string{"paper", "article"} {
		id := project.ID
		if kind == "article" {
			id = article.ID
		}
		for _, action := range []string{"like", "like", "share", "share", "save", "save"} {
			row, err := feedback(viewer, kind, id, action)
			must(err)
			if row.Preference != 1 || row.Likes != 1 {
				t.Fatalf("%s %s: %+v", kind, action, row)
			}
			if row.Author.ID != author.ID || len(row.Tags) != 1 {
				t.Fatalf("card data: %+v", row)
			}
		}
		for _, action := range []string{"like", "share"} {
			_, err := feedback(author, kind, id, action)
			must(err)
		}
	}
	wallet(viewer, 0)
	wallet(author, 450)
	if len(feed(viewer, "saved")) != 2 {
		t.Fatal("saved list")
	}
	for _, action := range []string{"dislike", "dislike"} {
		row, err := feedback(viewer, "paper", project.ID, action)
		must(err)
		if row.Preference != -1 || row.Likes != 1 || !row.Saved || row.Shares != 2 {
			t.Fatalf("vote: %+v", row)
		}
	}
	wallet(author, 440)
	if len(feed(viewer, "recommended")) != 1 || len(feed(viewer, "hidden")) != 1 || len(feed(author, "recommended")) != 2 {
		t.Fatal("dislike escaped reader scope")
	}
	_, err = feedback(viewer, "paper", project.ID, "neutral")
	must(err)
	if len(feed(viewer, "recommended")) != 2 || len(feed(viewer, "hidden")) != 0 {
		t.Fatal("undo dislike")
	}
	_, err = feedback(viewer, "article", article.ID, "neutral")
	must(err)
	wallet(author, 430)
	p, err := s.CommunityWallet(ctx, author, "")
	must(err)
	if p.Record != 450 || p.Level != 2 {
		t.Fatalf("rank regressed %+v", p)
	}
	_, err = s.CommunityWallet(ctx, viewer, "personalize")
	must(err)
	ranked, err := s.CommunityFeed(ctx, viewer, core.CommunityQuery{})
	must(err)
	if !ranked.Personalized {
		t.Fatal("preference ignored")
	}
	// Legacy post stars use the same attribution. Concurrent duplicate shares
	// all acknowledge one underlying relationship.
	_, err = (&tweetManageSrv{db: db}).CreatePostStar(post.ID, viewer.ID)
	must(err)
	wallet(author, 440)
	done := make(chan error, 5)
	for range 5 {
		go func() { _, err := feedback(ops, "article", article.ID, "share"); done <- err }()
	}
	for range 5 {
		must(<-done)
	}
	wallet(author, 455)
	must(db.Model(&ms.Column{}).Where("id=?", article.ID).Update("blocked", true).Error)
	must(db.Model(&ms.Post{}).Where("id=?", post.ID).Update("visibility", ms.PostVisitPrivate).Error)
	if len(feed(ops, "all")) != 0 || len(feed(viewer, "saved")) != 0 {
		t.Fatal("non-public items leaked")
	}
	if _, err := feedback(ops, "article", article.ID, "share"); !errors.Is(err, authz.ErrDenied) {
		t.Fatal("blocked article share")
	}
	must(db.Where("user_id=?", viewer.ID).Delete(&dbr.UserIdentityGroup{}).Error)
	if _, err := feedback(viewer, "paper", project.ID, "like"); !errors.Is(err, authz.ErrDenied) {
		t.Fatal("revoked interaction")
	}
}

func TestCommunityStreakFreezeAndLimits(t *testing.T) {
	db := publicationTestDB(t)
	s := &communitySrv{db: db}
	actor := publicationActor(t, db, 101)
	start := int64(1797500000)
	call := func(action string, d int) *core.CommunityPoints {
		t.Helper()
		state, err := s.walletAt(t.Context(), actor, action, start+int64(d)*86400)
		requireReviewTest(t, err)
		return state
	}
	if _, err := s.walletAt(t.Context(), actor, "freeze", start); !errors.Is(err, authz.ErrDenied) {
		t.Fatal("freeze without balance")
	}
	requireReviewTest(t, awardOnce(db, communityReward{UserID: actor.ID, Reason: "project", SourceID: 51, CreatedOn: start, Amount: 200}))
	call("checkin", 0)
	call("checkin", 0)
	call("freeze", 0)
	day := call("freeze", 0)
	if day.Balance != 140 || day.Freezes != 2 || day.Streak != 1 || !day.Checked {
		t.Fatalf("day one %+v", day)
	}
	if _, err := s.walletAt(t.Context(), actor, "freeze", start); !errors.Is(err, authz.ErrDenied) {
		t.Fatal("inventory limit")
	}
	day = call("checkin", 3)
	if day.Streak != 2 || day.Freezes != 0 || len(day.Activity) != 4 || !day.Activity[1].Frozen || !day.Activity[2].Frozen {
		t.Fatalf("bad freeze %+v", day)
	}
	day = call("checkin", 4)
	if day.Streak != 3 || day.Balance != 145 {
		t.Fatalf("unexpected bonus %+v", day)
	}
	day = call("checkin", 6)
	if day.Streak != 1 || day.Longest != 3 || day.Balance != 145 {
		t.Fatalf("streak not reset %+v", day)
	}
	if _, err := s.walletAt(t.Context(), actor, "add_points", start); !errors.Is(err, authz.ErrInvalid) {
		t.Fatal("arbitrary credit")
	}
}

func TestRecommendationAffinityAndOptOut(t *testing.T) {
	a := &core.CommunityCard{ID: 1, AuthorID: 10, Tags: []string{"Vision"}, Preference: -1}
	b := &core.CommunityCard{ID: 2, AuthorID: 11, Tags: []string{"vision"}}
	c := &core.CommunityCard{ID: 3, AuthorID: 12, Tags: []string{"NLP"}}
	rows := []*core.CommunityCard{a, b, c}
	if out := rankCommunity(rows, 1, false, 1); len(out) != 2 || out[0] != b {
		t.Fatal("opt-out used inferred interests")
	}
	if out := rankCommunity(rows, 1, true, 1); len(out) != 2 || out[0] != c {
		t.Fatal("similar item not demoted")
	}
	a.Preference = 1
	if out := rankCommunity(rows, 1, true, 1); len(out) != 3 || out[0] != b || b.Reason != "topic" {
		t.Fatal("related item not promoted")
	}
}
