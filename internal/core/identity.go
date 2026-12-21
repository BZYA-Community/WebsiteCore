package core

import "github.com/BZYA-Community/WebsiteCore/internal/core/ms"

// ManagedAccess is restricted to staff who may already inspect policy. Only
// explicit memberships are editable. Effective permissions also include
// automatic groups and the separation between reviewers and administrators.
type ManagedAccess struct {
	User          *ms.UserFormated    `json:"user"`
	Permissions   []string            `json:"permissions"`
	GroupIDs      []int64             `json:"group_ids"`
	AssignableIDs []int64             `json:"assignable_ids"`
	Groups        []*ms.IdentityGroup `json:"groups"`
	Revision      string              `json:"revision"`
	Editable      bool                `json:"editable"`
}

// GroupBadgeChange is optional. A nil Next restores the role default.
// The expected value guards against concurrent edits in the badge-only form.
type GroupBadgeChange struct {
	Expected *ms.GroupBadge
	Next     *ms.GroupBadge
}

type IdentityService interface {
	LoadUserIdentities(users ...*ms.User) error
	ListIdentityGroups() ([]*ms.IdentityGroup, error)
	SaveGroupBadge(actor *ms.User, target int64, operator bool, expected, badge *ms.GroupBadge) (*ms.IdentityGroup, error)
	SaveIdentityGroup(actor *ms.User, group *ms.IdentityGroup, badge *GroupBadgeChange) (*ms.IdentityGroup, error)
	DeleteIdentityGroup(actor *ms.User, id int64) error
	SetUserIdentityGroups(actor *ms.User, userID int64, groupIDs []int64) error
	SetUsersIdentityGroups(actor *ms.User, userIDs, groupIDs []int64) error
	ManagedAccess(actor *ms.User, userID int64) (*ManagedAccess, error)
	SetCheckedIdentityGroups(actor *ms.User, userID int64, groupIDs []int64, revision string) error
	SetManagedUserStatus(actor *ms.User, userID int64, status int) error
	DeleteManagedUser(actor *ms.User, userID int64) error
	ListIdentityLogs(offset, limit int) ([]*ms.IdentityOperationLog, int64, error)
}
