package jinzhu

import (
	"encoding/json"
	"regexp"
	"strings"
	"unicode/utf8"

	"github.com/BZYA-Community/WebsiteCore/internal/authz"
	"github.com/BZYA-Community/WebsiteCore/internal/core/ms"
	"gorm.io/gorm"
)

var sealHex = regexp.MustCompile(`^#[A-Fa-f0-9]{6}$`)

// This write deliberately cannot update a group's name, permissions or
// memberships. The operator override lives on the permanent admin row, not
// in a new, assignable group. Compare the previous value under the policy lock.
func (s *identitySrv) SaveGroupBadge(actor *ms.User, target int64, operator bool, expected, next *ms.GroupBadge) (*ms.IdentityGroup, error) {
	if target <= 0 {
		return nil, authz.ErrInvalid
	}
	if next != nil {
		b := *next
		b.Label = strings.TrimSpace(b.Label)
		if b.Priority < 1 || b.Priority > 100 {
			return nil, authz.ErrInvalid
		}
		if b.Hidden {
			b.Label, b.Color = "", ""
		} else {
			if b.Label == "" || utf8.RuneCountInString(b.Label) > 24 || !sealHex.MatchString(b.Color) || strings.ContainsAny(b.Label, "\r\n\t") {
				return nil, authz.ErrInvalid
			}
			b.Color = strings.ToUpper(b.Color)
		}
		next = &b
	}
	var row *ms.IdentityGroup
	err := s.db.Transaction(func(tx *gorm.DB) error {
		fresh, err := lockIdentityPolicy(tx, actor, authz.IdentityManage)
		if err != nil {
			return err
		}
		if !fresh.IsOperator {
			return authz.ErrDenied
		}
		groups, err := listIdentityGroups(tx)
		if err != nil {
			return err
		}
		for _, g := range groups {
			if g.ID == target {
				row = g
				break
			}
		}
		if row == nil {
			return gorm.ErrRecordNotFound
		}
		old, field, action := row.BadgeStyle, "badge_style", "group.badge"
		if operator {
			if row.Key != "admin" || !row.Builtin {
				return authz.ErrInvalid
			}
			old, field, action = row.OperatorBadge, "operator_badge", "operator.badge"
		}
		if (old == nil) != (expected == nil) || (old != nil && *old != *expected) {
			return authz.ErrPolicyStale
		}
		var encoded any
		if next != nil {
			data, err := json.Marshal(next)
			if err != nil {
				return err
			}
			encoded = string(data)
		}
		if err := tx.Exec(communitySQL(tx, "UPDATE $.identity_group SET "+field+"=?::jsonb WHERE id=?"), encoded, target).Error; err != nil {
			return err
		}
		if operator {
			row.OperatorBadge = next
		} else {
			row.BadgeStyle = next
		}
		return identityLog(tx, fresh.ID, action, target, 0, old, next)
	})
	if err != nil {
		return nil, err
	}
	return row, nil
}
