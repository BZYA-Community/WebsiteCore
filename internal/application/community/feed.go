// Package community applies feed and points policies without opening a database.
package community

import (
	"math"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/BZYA-Community/WebsiteCore/internal/authz"
	"github.com/BZYA-Community/WebsiteCore/internal/core"
)

// FeedStore scopes all reads to the same request and visibility policy.
type FeedStore interface {
	ViewerID() (int64, error)
	Personalized(userID int64) (bool, error)
	Cards(userID int64, query core.CommunityQuery, window int) ([]*core.CommunityCard, error)
	FillAuthors([]*core.CommunityCard) error
}

const candidateLimit = 400

// ValidKind reports whether a card can be targeted by feedback.
func ValidKind(kind string) bool {
	return kind == "post" || kind == "article" || kind == "paper" || kind == "project"
}

// ReadFeed applies the requested view, ranks before pagination and enriches only
// the returned page. now is the request time in Unix seconds.
func ReadFeed(store FeedStore, q core.CommunityQuery, now int64) (*core.CommunityFeed, error) {
	if q.Limit == 0 {
		q.Limit = 24
	}
	if q.View == "" {
		q.View = "recommended"
	}
	q.Tag = strings.TrimSpace(q.Tag)
	if q.Tag != "" && ((q.Kind != "article" && q.View != "topics") || utf8.RuneCountInString(q.Tag) > 40) {
		return nil, authz.ErrInvalid
	}
	if q.Limit < 1 || q.Limit > 60 || q.Offset < 0 || q.Offset > 10000 || q.ID < 0 || q.AuthorID < 0 ||
		(q.Kind != "" && q.Kind != "work" && !ValidKind(q.Kind)) || (q.ID > 0 && q.Kind == "") {
		return nil, authz.ErrInvalid
	}
	uid, err := store.ViewerID()
	if err != nil {
		return nil, err
	}
	switch q.View {
	case "recommended", "all", "topics":
	case "saved", "hidden", "following", "contributed":
		if uid == 0 {
			return nil, authz.ErrDenied
		}
	default:
		return nil, authz.ErrInvalid
	}
	ranked := q.View == "recommended" && q.ID == 0 && q.AuthorID == 0
	// Trim chronological pages before expensive preview and popularity joins.
	// Ranked pages must instead be sliced after scoring the bounded pool.
	window := q.Limit + 1
	skipInMemory := 0
	var personalized bool
	if ranked {
		window = candidateLimit
		skipInMemory, q.Offset = q.Offset, 0
		if uid != 0 {
			personalized, err = store.Personalized(uid)
			if err != nil {
				return nil, err
			}
		}
	}
	rows, err := store.Cards(uid, q, window)
	if err != nil {
		return nil, err
	}
	if ranked {
		rows = rank(rows, now, personalized, uid)
	}
	if q.View == "hidden" {
		rows = slices.DeleteFunc(rows, func(r *core.CommunityCard) bool { return r.Preference != -1 })
	}
	start := min(skipInMemory, len(rows))
	end := min(start+q.Limit, len(rows))
	result := &core.CommunityFeed{Items: rows[start:end], HasMore: len(rows) > end, Personalized: personalized}
	if err := store.FillAuthors(result.Items); err != nil {
		return nil, err
	}
	return result, nil
}

// Only a reader who opted in gets inferred interests. Explicit dismissals
// always hide a card, and can be undone from the reader's hidden list.
// Bound each tag/author's influence to keep one topic from filling the feed.
func rank(rows []*core.CommunityCard, now int64, personalized bool, uid int64) []*core.CommunityCard {
	topics := map[string]float64{}
	authors := map[int64]float64{}
	key := func(s string) string { return strings.ToLower(strings.TrimSpace(s)) }
	if personalized {
		for _, r := range rows {
			if r.AuthorID == uid {
				continue
			}
			weight := float64(r.Preference) * 2
			if r.Saved {
				weight += 2
			}
			if r.Shared {
				weight += 1
			}
			if r.Preference < 0 {
				weight = -5
			}
			authors[r.AuthorID] += weight
			for _, t := range r.Tags {
				if k := key(t); k != "" {
					topics[k] += weight
				}
			}
		}
	}
	type scored struct {
		card  *core.CommunityCard
		score float64
	}
	candidates := make([]scored, 0, len(rows))
	capInterest := func(w float64) float64 { return min(4, max(-6, w)) }
	for _, r := range rows {
		if r.Preference < 0 {
			continue
		}
		ageHours := float64(max(now-r.CreatedOn, 0)) / 3600
		score := 7*math.Exp(-ageHours/96) + min(6, math.Log1p(float64(max(0, r.Likes+r.Shares*2+r.Comments))))
		r.Reason = "discovery"
		if personalized {
			affinity := 0.0
			for _, t := range r.Tags {
				affinity += topics[key(t)]
			}
			score += capInterest(affinity) + capInterest(authors[r.AuthorID])*.65
			if affinity > 0 {
				r.Reason = "topic"
			}
			if r.Following {
				score += 3
				r.Reason = "following"
			}
			if r.Preference > 0 || r.Saved || r.Shared {
				score -= 3
			}
		}
		candidates = append(candidates, scored{r, score})
	}
	// Stable ties use the deterministic SQL order. Diversify consecutive cards.
	result := make([]*core.CommunityCard, 0, len(candidates))
	for len(candidates) > 0 {
		best, bestScore := 0, math.Inf(-1)
		for i, c := range candidates {
			score := c.score
			for _, recent := range result[max(0, len(result)-3):] {
				if recent.AuthorID == c.card.AuthorID {
					score -= 3
				}
			}
			if score > bestScore {
				best, bestScore = i, score
			}
		}
		result = append(result, candidates[best].card)
		candidates = slices.Delete(candidates, best, best+1)
	}
	return result
}
