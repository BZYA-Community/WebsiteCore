package jinzhu

import (
	"errors"
	"slices"
	"testing"

	"github.com/BZYA-Community/WebsiteCore/internal/dao/jinzhu/dbr"
	"gorm.io/gorm"
)

func TestFollowActiveAccounts(t *testing.T) {
	runner, conn, db := newPostgresMigrationTest(t)
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	must(runner.Up())
	_, err := conn.ExecContext(t.Context(), `
		INSERT INTO p_user (id, username, nickname, status) VALUES
			(1, 'owner', 'Owner', 1), (2, 'deleted', 'Deleted', 1), (3, 'closed', 'Closed', 2),
			(5, 'zoe', 'Zoe', 1), (6, 'amy', 'Amy', 1), (7, 'former', 'Former', 1);
		INSERT INTO p_following (user_id, follow_id, is_del) VALUES
			(1, 2, 0), (1, 3, 0), (1, 4, 0), (1, 5, 0), (1, 6, 0), (1, 7, 1),
			(2, 1, 0), (3, 1, 0), (4, 1, 0), (5, 1, 0), (7, 1, 1);`)
	must(err)
	deleted := &dbr.User{Model: &dbr.Model{ID: 2}}
	must(deleted.Delete(db))
	follows := newFollowingManageService(db)

	for _, id := range []int64{2, 3, 4} {
		if created, err := follows.FollowUser(6, id); created || !errors.Is(err, gorm.ErrRecordNotFound) {
			t.Errorf("follow user %d: created=%t err=%v, want false and record not found", id, created, err)
		}
		if follows.IsFollow(1, id) || follows.IsFollow(id, 1) {
			t.Errorf("unavailable user %d still has an active follow", id)
		}
	}
	var count int64
	must(db.Unscoped().Model(&dbr.Following{}).Where("user_id = 6").Count(&count).Error)
	if count != 0 {
		t.Errorf("rejected follows created %d rows", count)
	}
	ids, err := newUserRelationService(db).MyFollowIds(1)
	must(err)
	slices.Sort(ids)
	if !slices.Equal(ids, []int64{5, 6}) || !follows.IsFollow(1, 5) {
		t.Errorf("active follow IDs = %v, want [5 6] including Zoe", ids)
	}

	outgoing, incoming, err := follows.GetFollowCount(1)
	must(err)
	if outgoing != 2 || incoming != 1 {
		t.Errorf("profile counts = (%d, %d), want (2, 1)", outgoing, incoming)
	}
	fans, err := follows.ListFollowings(1, 1, 0)
	must(err)
	if fans.Total != 1 || len(fans.Contacts) != 1 || fans.Contacts[0].UserId != 5 {
		t.Errorf("first follower page = %+v, want only Zoe", fans)
	}
	for offset, want := range []string{"amy", "zoe"} {
		page, err := follows.ListFollows(1, 1, offset)
		must(err)
		if page.Total != 2 || len(page.Contacts) != 1 || page.Contacts[0].Username != want {
			t.Errorf("follows offset %d = %+v, want %s of 2", offset, page, want)
		}
	}
	empty, err := follows.ListFollows(1, 10, 2)
	must(err)
	if empty.Total != 2 || len(empty.Contacts) != 0 {
		t.Errorf("page after last follow = %+v, want no contacts and total 2", empty)
	}
}

func TestUserFollowingUniqueness(t *testing.T) {
	runner, conn, db := newPostgresMigrationTest(t)
	ctx := t.Context()
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}

	must(runner.Migrate(36))
	_, err := conn.ExecContext(ctx, `INSERT INTO p_user (id, username) VALUES (1, 'one'), (2, 'two'), (3, 'three')`)
	must(err)
	_, err = conn.ExecContext(ctx, `INSERT INTO p_following (user_id, follow_id, is_del) VALUES
		(1, 2, 1), (1, 2, 0), (1, 2, 0), (2, 1, 0), (3, 2, 1)`)
	must(err)
	must(runner.Migrate(37))
	var ids []int64
	must(db.Unscoped().Model(&dbr.Following{}).Order("id").Pluck("id", &ids).Error)
	if !slices.Equal(ids, []int64{1, 2, 4, 5}) {
		t.Fatalf("migration retained follow IDs %v, want [1 2 4 5]", ids)
	}

	follows := newFollowingManageService(db)
	if follows.IsFollow(3, 2) {
		t.Fatal("soft-deleted follow was reported as active")
	}
	const requests = 8
	start := make(chan struct{})
	type result struct {
		created bool
		err     error
	}
	results := make(chan result, requests)
	for range requests {
		go func() {
			<-start
			created, err := follows.FollowUser(3, 2)
			results <- result{created, err}
		}()
	}
	close(start)
	var createdCount int
	for range requests {
		r := <-results
		if r.err != nil {
			t.Errorf("concurrent follow failed: %v", r.err)
		}
		if r.created {
			createdCount++
		}
	}
	if createdCount != 1 {
		t.Fatalf("%d concurrent requests reported creating a follow, want 1", createdCount)
	}
	assertCounts := func(want int64) {
		t.Helper()
		var rows int64
		must(db.Model(&dbr.Following{}).Where("user_id = 3 AND follow_id = 2").Count(&rows).Error)
		if rows != want {
			t.Fatalf("active follow rows = %d, want %d", rows, want)
		}
		followingCount, _, err := follows.GetFollowCount(3)
		must(err)
		_, followerCount, err := follows.GetFollowCount(2)
		must(err)
		if followingCount != want || followerCount != want+1 {
			t.Fatalf("following count = %d, follower count = %d, want %d and %d", followingCount, followerCount, want, want+1)
		}
	}
	assertCounts(1)
	created, err := follows.FollowUser(3, 2)
	must(err)
	if created {
		t.Fatal("a repeat follow reported a new relationship")
	}
	assertCounts(1)
	must(follows.UnfollowUser(3, 2))
	assertCounts(0)
	created, err = follows.FollowUser(3, 2)
	must(err)
	if !created {
		t.Fatal("following again after unfollow did not report a new relationship")
	}
	assertCounts(1)

	must(runner.Migrate(36))
	_, err = conn.ExecContext(ctx, "INSERT INTO p_following (user_id, follow_id) VALUES (1, 2)")
	must(err)
}
