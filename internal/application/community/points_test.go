package community_test

import (
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/BZYA-Community/WebsiteCore/internal/application/community"
	"github.com/BZYA-Community/WebsiteCore/internal/authz"
	"github.com/BZYA-Community/WebsiteCore/internal/core"
)

func TestDailyPublicationPolicy(t *testing.T) {
	midnight := time.Date(2026, 12, 18, 16, 0, 0, 0, time.UTC).Unix()
	start, end := community.DayBounds(midnight + 20)
	if start != midnight || end != midnight+86400 || community.Day(midnight-1)+1 != community.Day(midnight) {
		t.Fatalf("UTC+8 boundary %d, %d", start, end)
	}
	for _, tc := range []struct {
		kind         string
		award, limit int64
		shared       []string
	}{
		{"article", 50, 2, []string{"article"}},
		{"project", 200, 1, []string{"project", "paper"}},
		{"paper", 350, 1, []string{"project", "paper"}},
	} {
		rule := community.Publication(tc.kind)
		if rule.Award(tc.limit-1) != tc.award || rule.Award(tc.limit) != 0 || !slices.Equal(rule.Kinds, tc.shared) {
			t.Errorf("unexpected %s policy: %+v", tc.kind, rule)
		}
	}
	if community.Publication("post").Award(0) != 0 || community.ContentHash("My article") != community.ContentHash(" MY  Article ") || community.ContentHash(" ") != "" {
		t.Fatal("unexpected credit or duplicate check")
	}
}

func TestLedgerLevelsAndDebits(t *testing.T) {
	entries := []core.CommunityPointLine{
		{CreatedOn: 1, Amount: 350, Reason: "paper"},
		{CreatedOn: 3, Amount: -400, Reason: "redeem"},
		{CreatedOn: 2, Amount: community.LikeReward, Reason: "like"},
		{CreatedOn: 2, Amount: community.ShareReward, Reason: "share"},
	}
	p := community.Totals(entries)
	if p.Balance != 0 || p.Earned != 375 || community.Level(p.Earned) != 2 || p.Entries[0].Reason != "redeem" || p.Entries[1].Reason != "like" {
		t.Fatalf("bad ledger: %+v", p)
	}
	p.Thresholds[1] = 1
	if community.Level(299) != 1 || community.Level(300) != 2 || community.Level(8000) != 5 || community.Trophy(29) != 14 || community.Trophy(30) != 30 {
		t.Fatal("level or trophy boundary changed")
	}
}

func TestWalletCheckinAndFreeze(t *testing.T) {
	state := community.WalletState{Last: core.CheckinDay{DayNo: 10, Streak: 2}, Freezes: 1}
	view, err := state.Apply("", 12, 0)
	if err != nil || view.Freezes != 0 || len(view.Days) != 0 || view.Last.Streak != 2 {
		t.Fatalf("read should only project: %+v %v", view, err)
	}
	next, err := state.Apply("checkin", 12, 0)
	if err != nil || next.Bonus != 5 || len(next.Days) != 2 || !next.Days[0].Frozen || next.Last.Frozen || next.Last.Streak != 3 || next.Freezes != 0 {
		t.Fatalf("freeze and resume: %+v %v", next, err)
	}
	repeat, err := next.Apply("checkin", 12, 0)
	if err != nil || repeat.Bonus != 0 || len(repeat.Days) != 0 {
		t.Fatalf("duplicate credit: %+v %v", repeat, err)
	}
	state.Last.Streak = 6
	weekly, err := state.Apply("checkin", 11, 0)
	if err != nil || weekly.Bonus != 10 {
		t.Fatal("missing weekly bonus")
	}
	missed, err := state.Apply("freeze", 13, community.FreezeCost)
	if err != nil || missed.Cost != 30 || missed.Last.Streak != 0 || missed.Freezes != 1 || len(missed.Days) != 1 {
		t.Fatalf("purchase covered a previously missed day: %+v %v", missed, err)
	}
	if _, err := state.Apply("freeze", 11, 29); !errors.Is(err, authz.ErrDenied) {
		t.Fatal("insufficient balance")
	}
	state.Freezes = 2
	if _, err := state.Apply("freeze", 11, 300); !errors.Is(err, authz.ErrDenied) {
		t.Fatal("excess inventory")
	}
	if _, err := state.Apply("credit", 11, 300); !errors.Is(err, authz.ErrInvalid) {
		t.Fatal("unknown action")
	}
}
