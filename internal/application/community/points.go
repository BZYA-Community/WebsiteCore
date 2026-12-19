package community

import (
	"crypto/sha256"
	"encoding/hex"
	"sort"
	"strings"

	"github.com/BZYA-Community/WebsiteCore/internal/authz"
	"github.com/BZYA-Community/WebsiteCore/internal/core"
)

const (
	LessonReward = 5
	LessonLimit  = 15
	QuizReward   = 30
	CourseReward = 60
	LikeReward   = 10
	ShareReward  = 15
	FreezeCost   = 30
	maxFreezes   = 2

	daySeconds  = 24 * 3600
	chinaOffset = 8 * 3600
)

var thresholds = [...]int64{0, 300, 1000, 3000, 8000}

// Day returns the UTC+8 day number used for check-ins and publication limits.
func Day(now int64) int { return int((now + chinaOffset) / daySeconds) }

// DayBounds returns a half-open interval in Unix seconds.
func DayBounds(now int64) (int64, int64) {
	start := int64(Day(now))*daySeconds - chinaOffset
	return start, start + daySeconds
}

// ContentHash makes the duplicate publication check insensitive to case and whitespace.
func ContentHash(text string) string {
	normalized := strings.ToLower(strings.Join(strings.Fields(text), ""))
	if normalized == "" {
		return ""
	}
	digest := sha256.Sum256([]byte(normalized))
	return hex.EncodeToString(digest[:])
}

// PublicationRule describes the kinds sharing a daily cap. A zero award
// still occupies the publication ID, preventing a later resubmission for credit.
type PublicationRule struct {
	Kinds  []string
	Limit  int64
	amount int64
}

func Publication(kind string) PublicationRule {
	switch kind {
	case "article":
		return PublicationRule{Kinds: []string{"article"}, Limit: 2, amount: 50}
	case "project", "paper":
		rule := PublicationRule{Kinds: []string{"project", "paper"}, Limit: 1, amount: 200}
		if kind == "paper" {
			rule.amount = 350
		}
		return rule
	default:
		return PublicationRule{}
	}
}

func (r PublicationRule) Award(count int64) int64 {
	if count >= r.Limit {
		return 0
	}
	return r.amount
}

// Totals takes ownership of the ledger entries. Spending affects the
// available balance but never lowers the earned total.
func Totals(entries []core.CommunityPointLine) *core.CommunityPoints {
	points := &core.CommunityPoints{Thresholds: append([]int64(nil), thresholds[:]...), Entries: entries}
	sort.Slice(points.Entries, func(i, j int) bool {
		a, b := points.Entries[i], points.Entries[j]
		if a.CreatedOn != b.CreatedOn {
			return a.CreatedOn > b.CreatedOn
		}
		if a.Reason != b.Reason {
			return a.Reason < b.Reason
		}
		if a.Kind != b.Kind {
			return a.Kind < b.Kind
		}
		return a.SourceID > b.SourceID
	})
	for _, line := range points.Entries {
		points.Earned += max(0, line.Amount)
		points.Balance += line.Amount
	}
	points.Balance = max(0, points.Balance)
	return points
}

func Level(record int64) int {
	level := 0
	for _, threshold := range thresholds {
		if record >= threshold {
			level++
		}
	}
	return level
}

func Trophy(longest int) int {
	trophy := 0
	for _, days := range [...]int{3, 7, 14, 30, 100, 365} {
		if longest >= days {
			trophy = days
		}
	}
	return trophy
}

// WalletState omits user IDs. The caller owns authorization and must lock the
// account for the entire read, decision and write sequence.
type WalletState struct {
	Last         core.CheckinDay
	Freezes      int
	Personalized bool
}

type WalletChange struct {
	WalletState
	Days  []core.CheckinDay
	Bonus int64
	Cost  int64
}

// Apply settles missed days before a purchase. A freeze preserves, but does
// not grow, a streak. A read projects the current state without writing days.
// balance is needed only when purchasing a freeze.
func (w WalletState) Apply(action string, today int, balance int64) (WalletChange, error) {
	change := WalletChange{WalletState: w}
	for change.Last.DayNo > 0 && change.Last.DayNo < today-1 && change.Freezes > 0 {
		change.Last.DayNo++
		change.Last.Frozen = true
		change.Freezes--
		if action != "" {
			change.Days = append(change.Days, change.Last)
		}
	}
	if change.Last.DayNo < today-1 {
		change.Last.Streak = 0
	}
	switch action {
	case "":
	case "checkin":
		if change.Last.DayNo < today {
			change.Last = core.CheckinDay{DayNo: today, Streak: change.Last.Streak + 1}
			change.Days = append(change.Days, change.Last)
			switch {
			case change.Last.Streak == 3:
				change.Bonus = 5
			case change.Last.Streak%7 == 0:
				change.Bonus = 10
			}
		}
	case "freeze":
		if change.Freezes >= maxFreezes || balance < FreezeCost {
			return WalletChange{}, authz.ErrDenied
		}
		change.Cost = FreezeCost
		change.Freezes++
	case "personalize", "unpersonalize":
		change.Personalized = action == "personalize"
	default:
		return WalletChange{}, authz.ErrInvalid
	}
	return change, nil
}
