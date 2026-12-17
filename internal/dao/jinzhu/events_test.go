package jinzhu

import (
	"fmt"
	"slices"
	"sync/atomic"
	"testing"
	"time"

	"github.com/BZYA-Community/WebsiteCore/internal/authz"
	"github.com/BZYA-Community/WebsiteCore/internal/core"
	"github.com/BZYA-Community/WebsiteCore/internal/core/ms"
	"github.com/BZYA-Community/WebsiteCore/internal/dao/jinzhu/dbr"
	"gorm.io/gorm"

	"sync"
)

func TestEvents(t *testing.T) {
	f := newCommunityFixture(t)
	events := &eventSrv{db: f.db}
	admin, ann := f.user("admin", "admin"), f.user("ann")
	now := time.Now().Unix()
	event := func(title string, starts int64, capacity int) *ms.Event {
		return &ms.Event{Kind: ms.EventTalk, Title: title, StartsOn: starts, EndsOn: starts + 3600, Capacity: capacity}
	}
	_, err := events.SaveEvent(ann, event("mine", now+86400, 0))
	f.want(authz.ErrDenied, err)
	later, err := events.SaveEvent(admin, event("later", now+5*86400, 2))
	f.must(err)
	soon, err := events.SaveEvent(admin, event("soon", now+30*3600, 0))
	f.must(err)
	over, err := events.SaveEvent(admin, event("over", now-86400, 0))
	f.must(err)
	titles := func(past bool) (names []string) {
		rows, _, err := events.ListEvents(ann, past, 0, 10)
		f.must(err)
		for _, row := range rows {
			names = append(names, row.Title)
		}
		return
	}
	if !slices.Equal(titles(false), []string{"soon", "later"}) || !slices.Equal(titles(true), []string{"over"}) {
		t.Fatalf("calendar: %v, %v", titles(false), titles(true))
	}

	// Two seats, six people at once.
	var seated, full atomic.Int64
	var group sync.WaitGroup
	people := make([]*ms.User, 6)
	for i := range people {
		people[i] = f.user(fmt.Sprintf("guest%d", i))
	}
	for _, person := range people {
		group.Go(func() {
			switch err := events.SignUpEvent(person, later.ID, true); err {
			case nil:
				seated.Add(1)
			case core.ErrEventFull:
				full.Add(1)
			}
		})
	}
	group.Wait()
	if seated.Load() != 2 || full.Load() != 4 {
		t.Fatalf("%d seated, %d turned away", seated.Load(), full.Load())
	}
	f.want(core.ErrEventClosed, events.SignUpEvent(ann, over.ID, true))
	f.must(events.SignUpEvent(ann, soon.ID, true))
	f.must(events.SignUpEvent(ann, soon.ID, true))
	seen, err := events.GetEvent(ann, soon.ID)
	f.must(err)
	if seen.SignupCount != 1 || !seen.SignedUp || len(seen.People) != 1 {
		t.Fatalf("after signing up: %+v", seen)
	}
	if guest, err := events.GetEvent(nil, soon.ID); err != nil || guest.SignedUp || guest.People != nil {
		t.Fatalf("a guest sees who is coming: %+v %v", guest, err)
	}

	f.must(events.RemindEvents())
	if got := f.notices(ann); len(got) != 0 {
		t.Fatalf("reminded a day too early: %q", got)
	}
	// Moving it says so at once, and the reminder follows the new time.
	moved := *soon
	moved.StartsOn, moved.EndsOn = now+3*3600, now+4*3600
	_, err = events.SaveEvent(admin, &moved)
	f.must(err)
	f.must(events.RemindEvents())
	f.must(events.RemindEvents())
	want := []string{"你报名的活动「soon」改了时间或地点", "你报名的活动「soon」快开始了"}
	if got := f.notices(ann); !slices.Equal(got, want) {
		t.Fatalf("notices %q", got)
	}
	var link string
	f.must(f.db.Model(&dbr.Message{}).Where("receiver_user_id = ?", ann.ID).Limit(1).Pluck("link", &link).Error)
	if link != fmt.Sprintf("/event?id=%d", soon.ID) {
		t.Fatalf("notice leads to %q", link)
	}
	f.want(authz.ErrDenied, events.EventAction(ann, soon.ID, "cancel"))
	f.must(events.EventAction(admin, soon.ID, "cancel"))
	f.want(core.ErrEventClosed, events.SignUpEvent(people[0], soon.ID, true))
	f.must(events.EventAction(admin, soon.ID, "delete"))
	if _, err := events.GetEvent(ann, soon.ID); err != gorm.ErrRecordNotFound {
		t.Fatalf("deleted event: %v", err)
	}
	if got := f.notices(ann); len(got) != 3 || got[2] != "你报名的活动「soon」取消了" {
		t.Fatalf("cancelled and deleted: %q", got)
	}
}

func TestDigests(t *testing.T) {
	f := newCommunityFixture(t)
	digests := &digestSrv{db: f.db}
	admin, ann, bob := f.user("admin", "admin"), f.user("ann"), f.user("bob")
	week := time.Now().AddDate(0, 0, -9).Unix()
	if id, err := digests.DraftDigest(week); err != nil || id != 0 {
		t.Fatalf("an empty week made issue %d, %v", id, err)
	}
	write := func(author *ms.User, likes int, visibility ms.PostVisibleT, on int64) int64 {
		post := f.post(author, nil, visibility)
		f.must(f.db.Model(&ms.Post{}).Where("id = ?", post.ID).Updates(map[string]any{"upvote_count": likes, "created_on": on}).Error)
		return post.ID
	}
	best := write(ann, 5, ms.PostVisitPublic, week+10)
	write(ann, 4, ms.PostVisitPublic, week+10)                // one post per author
	second := write(bob, 2, ms.PostVisitPublic, week+10)      //
	write(admin, 0, ms.PostVisitPublic, week+10)              // nobody noticed
	write(f.user("eve"), 9, ms.PostVisitPrivate, week+10)     // not public
	write(f.user("old"), 9, ms.PostVisitPublic, week-10)      // another week
	write(f.user("new"), 9, ms.PostVisitPublic, week+8*86400) // another week
	id, err := digests.DraftDigest(week)
	f.must(err)
	again, err := digests.DraftDigest(week)
	f.must(err)
	if id == 0 || again != id {
		t.Fatalf("drafted %d, then %d", id, again)
	}
	_, items, err := digests.GetDigest(id, true)
	f.must(err)
	if len(items) != 2 || items[0].TargetID != best || items[1].TargetID != second {
		t.Fatalf("picked %+v", items)
	}
	_, _, err = digests.GetDigest(id, false)
	f.want(gorm.ErrRecordNotFound, err)
	f.want(authz.ErrDenied, digests.SaveDigest(ann, &ms.Digest{ID: id}, nil, true))
	f.must(digests.SaveDigest(admin, &ms.Digest{ID: id, Title: "Issue", Intro: "Hello"}, []*ms.DigestItem{{Kind: ms.DigestPost, TargetID: second, Note: "why"}}, true))
	latest, items, err := digests.GetDigest(0, false)
	f.must(err)
	if latest.ID != id || latest.PublishedOn == 0 || len(items) != 1 || items[0].Note != "why" {
		t.Fatalf("published %+v %+v", latest, items)
	}
	f.must(digests.SaveDigest(admin, &ms.Digest{ID: id}, nil, false))
	if rows, total, err := digests.ListDigests(false, 0, 10); err != nil || total != 0 || len(rows) != 0 {
		t.Fatalf("withdrawn issue is still listed: %d %v", total, err)
	}
}
