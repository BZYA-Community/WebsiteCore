package jinzhu

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/BZYA-Community/WebsiteCore/internal/authz"
	"github.com/BZYA-Community/WebsiteCore/internal/core"
	"github.com/BZYA-Community/WebsiteCore/internal/core/ms"
)

func TestCommunityConcurrentRedemption(t *testing.T) {
	db := publicationTestDB(t)
	ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
	defer cancel()
	s := &communitySrv{db: db}
	ops := publicationActor(t, db, 104)
	alice, bob := publicationActor(t, db, 101), publicationActor(t, db, 102)
	for _, user := range []*ms.User{alice, bob} {
		requireReviewTest(t, awardOnce(db, communityReward{UserID: user.ID, Reason: "program", SourceID: 1, Title: "Workshop", Amount: 50, CreatedOn: time.Now().Unix()}))
	}
	create := func(name string) *core.RewardItem {
		t.Helper()
		item, err := s.SaveReward(ctx, ops, core.RewardItem{Name: name, Category: "other", Stock: 1, PerUser: 1, Cost: 40, Active: true})
		requireReviewTest(t, err)
		return item
	}
	balance := func(user *ms.User) int64 {
		t.Helper()
		wallet, err := pointTotals(db, user.ID)
		requireReviewTest(t, err)
		if wallet.Earned != 50 {
			t.Fatalf("unexpected lifetime points %d", wallet.Earned)
		}
		return wallet.Balance
	}
	type attempt struct {
		who  *ms.User
		item *core.RewardItem
		key  string
	}
	type result struct {
		order *core.RewardOrder
		err   error
	}
	run := func(a, b attempt, replay bool) *core.RewardOrder {
		t.Helper()
		start := make(chan struct{})
		done := make(chan result, 2)
		for _, op := range []attempt{a, b} {
			go func() {
				<-start
				order, err := s.ClaimReward(ctx, op.who, core.RewardClaim{ItemID: op.item.ID, Revision: op.item.Revision, RequestKey: op.key})
				done <- result{order, err}
			}()
		}
		close(start)
		first, second := <-done, <-done
		if first.err != nil {
			first, second = second, first
		}
		requireReviewTest(t, first.err)
		if first.order.ID <= 0 {
			t.Fatal("empty order")
		}
		if replay {
			requireReviewTest(t, second.err)
			if first.order.ID != second.order.ID {
				t.Fatal("simultaneous retries created two orders")
			}
		} else if !errors.Is(second.err, authz.ErrInvalid) {
			t.Fatalf("second redemption must be refused: %v", second.err)
		}
		return first.order
	}
	only, other := create("T-shirt"), create("Poster")
	a := attempt{alice, only, "claim-alice-001-unique"}
	b := attempt{bob, only, "claim-bobby-001-unique"}
	order := run(a, b, false)
	if balance(alice)+balance(bob) != 60 {
		t.Fatal("last item not charged exactly once")
	}
	_, err := s.SettleReward(ctx, ops, order.ID, "cancelled")
	requireReviewTest(t, err)
	if balance(alice) != 50 || balance(bob) != 50 {
		t.Fatal("cancellation did not free balance")
	}
	a.key = "claim-alice-002-unique"
	run(a, attempt{alice, other, "claim-alice-003-unique"}, false)
	if balance(alice) != 10 {
		t.Fatal("one wallet spent twice across two items")
	}
	retry := attempt{bob, create("Sticker"), "claim-bobby-002-unique"}
	run(retry, retry, true)
	if balance(bob) != 10 {
		t.Fatal("replay debited twice")
	}
}
