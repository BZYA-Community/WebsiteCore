package community

import (
	"errors"
	"strings"
	"testing"

	"github.com/BZYA-Community/WebsiteCore/internal/authz"

	"github.com/BZYA-Community/WebsiteCore/internal/core"
)

func TestRecommendationAffinityAndOptOut(t *testing.T) {
	a := &core.CommunityCard{ID: 1, AuthorID: 10, Tags: []string{"Vision"}, Preference: -1}
	b := &core.CommunityCard{ID: 2, AuthorID: 11, Tags: []string{"vision"}}
	c := &core.CommunityCard{ID: 3, AuthorID: 12, Tags: []string{"NLP"}}
	rows := []*core.CommunityCard{a, b, c}
	if out := rank(rows, 1, false, 1); len(out) != 2 || out[0] != b {
		t.Fatal("opt-out used inferred interests")
	}
	if out := rank(rows, 1, true, 1); len(out) != 2 || out[0] != c {
		t.Fatal("similar item not demoted")
	}
	a.Preference = 1
	if out := rank(rows, 1, true, 1); len(out) != 3 || out[0] != b || b.Reason != "topic" {
		t.Fatal("related item not promoted")
	}
}

type inMemoryFeed struct {
	uid             int64
	rows            []*core.CommunityCard
	preferenceReads int
	query           core.CommunityQuery
	window          int
	enriched        []*core.CommunityCard
	err             error
}

func (s *inMemoryFeed) ViewerID() (int64, error) { return s.uid, nil }

func (s *inMemoryFeed) Personalized(int64) (bool, error) {
	s.preferenceReads++
	return true, nil
}

func (s *inMemoryFeed) Cards(_ int64, q core.CommunityQuery, window int) ([]*core.CommunityCard, error) {
	s.query, s.window = q, window
	start := min(q.Offset, len(s.rows))
	return s.rows[start:min(len(s.rows), start+window)], s.err
}

func (s *inMemoryFeed) FillAuthors(rows []*core.CommunityCard) error {
	s.enriched = rows
	return nil
}

func TestRankBeforePagination(t *testing.T) {
	store := &inMemoryFeed{uid: 5, rows: []*core.CommunityCard{
		{ID: 1, AuthorID: 1, Preference: -1},
		{ID: 2, AuthorID: 2},
		{ID: 3, AuthorID: 3, Following: true},
		{ID: 4, AuthorID: 4},
	}}
	page, err := ReadFeed(store, core.CommunityQuery{Limit: 1, Offset: 1}, 10)
	if err != nil {
		t.Fatal(err)
	}
	if !page.Personalized || !page.HasMore || len(page.Items) != 1 || page.Items[0].ID != 2 {
		t.Fatalf("unexpected page after hiding and ranking: %+v", page)
	}
	if store.window != candidateLimit || store.query.Offset != 0 || len(store.enriched) != 1 || store.enriched[0].ID != 2 {
		t.Fatalf("incorrect ranking window or hydration: %+v", store)
	}
	page, err = ReadFeed(store, core.CommunityQuery{View: "all", Limit: 1, Offset: 2}, 10)
	if err != nil {
		t.Fatal(err)
	}
	if store.window != 2 || store.query.Offset != 2 || store.preferenceReads != 1 || len(page.Items) != 1 || page.Items[0].ID != 3 {
		t.Fatal("chronological view should page at the store without looking up preferences")
	}
}

func TestFeedScopeAndStoreErrors(t *testing.T) {
	store := &inMemoryFeed{}
	for _, view := range []string{"hidden", "saved", "following", "contributed"} {
		if _, err := ReadFeed(store, core.CommunityQuery{View: view}, 1); !errors.Is(err, authz.ErrDenied) {
			t.Errorf("guest %s: %v", view, err)
		}
	}
	if _, err := ReadFeed(store, core.CommunityQuery{Kind: "project", Tag: "article tag"}, 1); !errors.Is(err, authz.ErrInvalid) {
		t.Errorf("invalid filter: %v", err)
	}
	if store.window != 0 {
		t.Fatal("invalid request reached the store")
	}
	store.err = errors.New("read failure")
	if _, err := ReadFeed(store, core.CommunityQuery{}, 1); !errors.Is(err, store.err) || store.preferenceReads != 0 {
		t.Fatalf("guest feed: %v", err)
	}
}

func TestStableTiesAndAuthorDiversity(t *testing.T) {
	a := &core.CommunityCard{ID: 1, AuthorID: 1}
	b := &core.CommunityCard{ID: 2, AuthorID: 1}
	c := &core.CommunityCard{ID: 3, AuthorID: 2}
	got := rank([]*core.CommunityCard{a, b, c}, 10, false, 0)
	if len(got) != 3 || got[0] != a || got[1] != c || got[2] != b {
		t.Fatal("tied items must retain SQL order after diversity penalty")
	}
}

func TestTopicFilterPrecedesPagination(t *testing.T) {
	store := &inMemoryFeed{uid: 42}
	_, err := ReadFeed(store, core.CommunityQuery{View: "topics", Tag: " AI ", Limit: 5, Offset: 25}, 10)
	if err != nil || store.window != 6 || store.query.Offset != 25 || store.query.Tag != "AI" ||
		store.query.Kind != "" || store.preferenceReads != 0 {
		t.Fatalf("expected a chronological page across all publication kinds: %+v, %v", store.query, err)
	}
	if _, err := ReadFeed(store, core.CommunityQuery{View: "topics", Tag: strings.Repeat("字", 41)}, 10); !errors.Is(err, authz.ErrInvalid) {
		t.Fatalf("oversize tag: %v", err)
	}
}
