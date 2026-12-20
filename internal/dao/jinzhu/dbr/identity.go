package dbr

import (
	"maps"
	"slices"

	"github.com/BZYA-Community/WebsiteCore/internal/authz"
	"github.com/BZYA-Community/WebsiteCore/internal/conf"
	"gorm.io/gorm"
)

const (
	guestIdentityGroupKey  = "guest"
	memberIdentityGroupKey = "member"
	adminIdentityGroupKey  = "admin"
)

var (
	automaticIdentityGroupKeys      = []string{guestIdentityGroupKey, memberIdentityGroupKey}
	reviewAdministrationPermissions = []string{authz.UserManage, authz.IdentityManage, authz.SiteManage}
)

// GroupBadge is a display label, independent of grants, role checks and IDs.
type GroupBadge struct {
	Label    string `json:"label"`
	Color    string `json:"color"`
	Priority int    `json:"priority"`
	Hidden   bool   `json:"hidden,omitempty"`
}

// IdentityGroup is a policy definition. Guest/member membership is automatic.
type IdentityGroup struct {
	BadgeStyle    *GroupBadge `gorm:"->;serializer:json;type:jsonb" json:"badge_style,omitempty"`
	OperatorBadge *GroupBadge `gorm:"->;serializer:json;type:jsonb" json:"operator_badge,omitempty"`
	ID            int64       `gorm:"primaryKey" json:"id"`
	Key           string      `gorm:"uniqueIndex;size:64;not null" json:"key"`
	Name          string      `gorm:"size:100;not null" json:"name"`
	Description   string      `gorm:"size:500;not null" json:"description"`
	Builtin       bool        `json:"builtin"`
	Permissions   []string    `gorm:"-" json:"permissions"`
}

type IdentityGroupPermission struct {
	GroupID    int64  `gorm:"primaryKey"`
	Permission string `gorm:"primaryKey;size:64"`
}

type UserIdentityGroup struct {
	UserID  int64 `gorm:"primaryKey"`
	GroupID int64 `gorm:"primaryKey"`
}

type IdentityOperationLog struct {
	ID        int64  `gorm:"primaryKey" json:"id"`
	ActorID   int64  `json:"actor_id"`
	Action    string `gorm:"size:32" json:"action"`
	GroupID   int64  `json:"group_id"`
	UserID    int64  `json:"user_id"`
	Before    string `gorm:"column:before_json;type:text" json:"before"`
	After     string `gorm:"column:after_json;type:text" json:"after"`
	CreatedOn int64  `json:"created_on"`
}

// The configured owner administers policy without receiving the privileges
// they delegate. Neither a mutable username nor a group can acquire this role.
func (u *User) IsIdentityOwner() bool {
	return u != nil && u.Model != nil && u.ID > 0 && u.ID == conf.IdentityOwnerID() &&
		u.Status == UserStatusNormal && u.IsDel == 0 && !u.OAuthPhonePending()
}

func (u *User) CanManageBadges() bool {
	return u.IsIdentityOwner() || (u != nil && u.IsOperator && u.HasPermission(authz.IdentityManage))
}

func (u *User) HasPermission(permission string) bool {
	if u == nil || u.Status != UserStatusNormal || (u.Model != nil && u.IsDel != 0) || !authz.Valid(permission) {
		return false
	}
	// Check before the operator shortcut. Existing memberships cannot grant
	// this capability when an exclusive owner is configured.
	if permission == authz.IdentityManage && conf.IdentityOwnerID() != 0 {
		return u.IsIdentityOwner()
	}
	if permission == authz.ContentReview && conf.AIModerationEnabled() {
		return false
	}
	if u.OAuthPhonePending() {
		return (permission == authz.PostView || permission == authz.CourseCatalog || permission == authz.CourseView) &&
			slices.Contains(u.Permissions, permission)
	}
	return u.IsOperator || (slices.Contains(u.Permissions, permission) &&
		(permission != authz.ContentReview || !u.hasReviewAdministration()))
}

func (u *User) hasReviewAdministration() bool {
	return u.IsIdentityOwner() || slices.ContainsFunc(u.Groups, func(group IdentityGroup) bool { return group.Key == adminIdentityGroupKey }) ||
		slices.ContainsFunc(reviewAdministrationPermissions, func(permission string) bool {
			return slices.Contains(u.Permissions, permission)
		})
}

func (u *User) PermissionList() []string {
	if u == nil || u.Status != UserStatusNormal || (u.Model != nil && u.IsDel != 0) {
		return []string{}
	}
	result := []string{}
	for _, p := range authz.All() {
		if u.HasPermission(p) {
			result = append(result, p)
		}
	}
	return result
}

func (u *User) GroupList() []IdentityGroup {
	if u == nil || u.IsOperator || u.Groups == nil {
		return []IdentityGroup{}
	}
	return slices.Clone(u.Groups)
}

// EligibleReviewers selects one row per user who can receive an automatic assignment.
func EligibleReviewers(db *gorm.DB) *gorm.DB {
	// OAuth registrations use the phone even when ordinary accounts verify email.
	phoneMode := conf.VerificationMode() == "phone"
	verified := "CASE WHEN oauth_signup THEN phone ELSE email END <> ''"
	if phoneMode {
		verified = "phone <> ''"
	}
	groups := db.Model(&IdentityGroup{}).Select("id").Session(&gorm.Session{})
	reviewGrants := func(groups *gorm.DB) *gorm.DB {
		return db.Model(&IdentityGroupPermission{}).Select("group_id").
			Where("permission = ? AND group_id IN (?)", authz.ContentReview, groups)
	}
	adminPermissions := reviewAdministrationPermissions
	if conf.IdentityOwnerID() != 0 {
		adminPermissions = []string{authz.UserManage, authz.SiteManage}
	}
	adminGrants := db.Model(&IdentityGroupPermission{}).Select("group_id").Where("permission IN ?", adminPermissions)
	adminGroups := groups.Where("key = ? OR id IN (?)", adminIdentityGroupKey, adminGrants).Session(&gorm.Session{})
	assignedAdmins := db.Model(&UserIdentityGroup{}).Select("user_id").
		Where("group_id IN (?)", adminGroups.Where("key NOT IN ?", automaticIdentityGroupKeys))
	guestAdmin := adminGroups.Where("key = ?", guestIdentityGroupKey)
	memberAdmin := adminGroups.Where("key = ?", memberIdentityGroupKey)
	eligibleUsers := func() *gorm.DB {
		return db.Model(&User{}).Select("id").Where("is_del = 0 AND status = ? AND NOT is_operator", UserStatusNormal).
			Where("(NOT oauth_signup OR phone <> '')").
			Where("NOT (EXISTS (?) AND NOT ("+verified+")) AND NOT (EXISTS (?) AND ("+verified+"))", guestAdmin, memberAdmin)
	}
	assigned := db.Model(&UserIdentityGroup{}).Distinct("user_id").
		Where("group_id IN (?)", reviewGrants(groups.Where("key NOT IN ?", automaticIdentityGroupKeys)))
	// LIMIT keeps account lookups correlated with matching memberships, so
	// PostgreSQL can use the user primary key as the account table grows.
	assignedReviewers := db.Table("(?) AS assigned", assigned).Select("eligible.id").
		Joins("JOIN LATERAL (?) AS eligible ON true", eligibleUsers().Where("id = assigned.user_id").Limit(1))
	guestGrant := reviewGrants(groups.Where("key = ?", guestIdentityGroupKey))
	memberGrant := reviewGrants(groups.Where("key = ?", memberIdentityGroupKey))

	// Automatic groups can grant review without a membership row. UNION keeps
	// overlapping grants from giving any user extra weight in random selection.
	memberPhones := eligibleUsers().Where("EXISTS (?) AND phone <> ''", memberGrant)
	memberReviewers := memberPhones
	if !phoneMode {
		// The two branches retain the partial indexes on verified contacts.
		memberReviewers = db.Raw("? UNION ALL ?",
			eligibleUsers().Where("EXISTS (?) AND NOT oauth_signup AND email <> ''", memberGrant),
			memberPhones.Where("oauth_signup"),
		)
	}
	candidates := db.Raw("? UNION ? UNION ?",
		assignedReviewers,
		eligibleUsers().Where("EXISTS (?) AND NOT ("+verified+")", guestGrant),
		memberReviewers,
	)
	result := db.Table("(?) AS reviewers", candidates).Where("id NOT IN (?)", assignedAdmins)
	if id := conf.IdentityOwnerID(); id > 0 {
		result = result.Where("id <> ?", id)
	}
	return result
}

type applicableIdentityGroup struct {
	IdentityGroup
	AssignedUserIDs []int64  `gorm:"serializer:json"`
	Grants          []string `gorm:"serializer:json"`
}

func findApplicableIdentityGroups(db *gorm.DB, baseKeys []string, userIDs []int64) ([]applicableIdentityGroup, error) {
	groups := db.Model(&IdentityGroup{}).Select("*, NULL::json AS assigned_user_ids").Where("key IN ?", baseKeys)
	if len(userIDs) > 0 {
		memberships := db.Model(&UserIdentityGroup{}).
			Select("group_id, json_agg(user_id) AS assigned_user_ids").
			Where("user_id IN ?", userIDs).Group("group_id")
		assigned := db.Table("(?) AS policy_group", db.Model(&IdentityGroup{})).
			Select("policy_group.*, memberships.assigned_user_ids").
			Joins("JOIN (?) AS memberships ON memberships.group_id = policy_group.id", memberships).
			Where("policy_group.key NOT IN ?", automaticIdentityGroupKeys)
		groups = db.Raw("? UNION ALL ?", groups, assigned)
	}

	// Aggregate only matching grants and keep one row per applicable group,
	// even when a group has no grants or is shared by several users in the batch.
	grants := db.Model(&IdentityGroupPermission{}).Select("json_agg(permission)").Where("group_id = applicable.id")
	var result []applicableIdentityGroup
	err := db.Table("(?) AS applicable", groups).
		Select("applicable.*, (?) AS grants", grants).Order("applicable.id ASC").Find(&result).Error
	return result, err
}

// LoadUserIdentities resolves current policy in bulk, without trusting old roles.
// The caller must use fresh account fields for authorization, never cached flags.
func LoadUserIdentities(db *gorm.DB, users ...*User) error {
	var operators []*User
	subjects := make(map[*User]struct{}, len(users))
	for _, u := range users {
		if u == nil {
			continue
		}
		u.Groups, u.Permissions = []IdentityGroup{}, []string{}
		u.OperatorBadge = nil
		if !u.IsOperator || u.OAuthPhonePending() {
			subjects[u] = struct{}{}
		} else {
			operators = append(operators, u)
		}
	}
	if len(subjects) == 0 {
		if len(operators) == 0 {
			return nil
		}
		// An operator needs no membership or grant lookup. Fetch only the
		// presentation setting, once even for a batch of operator profiles.
		var row IdentityGroup
		if err := db.Select("operator_badge").Where("key = ?", adminIdentityGroupKey).Limit(1).Find(&row).Error; err != nil {
			return err
		}
		for _, op := range operators {
			op.OperatorBadge = row.OperatorBadge
		}
		return nil
	}

	byBaseKey := make(map[string][]*User, 2)
	byUserID := make(map[int64][]*User, len(subjects))
	for u := range subjects {
		baseKey := guestIdentityGroupKey
		if u.ContactVerified() {
			baseKey = memberIdentityGroupKey
		}
		byBaseKey[baseKey] = append(byBaseKey[baseKey], u)
		if u.Model != nil && !u.OAuthPhonePending() {
			byUserID[u.ID] = append(byUserID[u.ID], u)
		}
	}

	// Fetch the presentation override in the existing batch. Operators
	// receive neither a membership nor any of the group's permissions.
	if len(operators) > 0 {
		byBaseKey[adminIdentityGroupKey] = nil
	}
	groups, err := findApplicableIdentityGroups(db, slices.Collect(maps.Keys(byBaseKey)), slices.Collect(maps.Keys(byUserID)))
	if err != nil {
		return err
	}
	for _, policy := range groups {
		group := policy.IdentityGroup
		if group.Key == adminIdentityGroupKey {
			for _, op := range operators {
				op.OperatorBadge = group.OperatorBadge
			}
			group.OperatorBadge = nil
		}
		group.Permissions = make([]string, 0, len(policy.Grants))
		for _, permission := range policy.Grants {
			if authz.Valid(permission) && !(permission == authz.IdentityManage && conf.IdentityOwnerID() != 0) {
				group.Permissions = append(group.Permissions, permission)
			}
		}
		slices.Sort(group.Permissions)

		recipients := byBaseKey[group.Key]
		for _, userID := range policy.AssignedUserIDs {
			recipients = append(recipients, byUserID[userID]...)
		}
		for _, u := range recipients {
			resolved := group
			resolved.Permissions = slices.Clone(group.Permissions)
			u.Groups = append(u.Groups, resolved)
			u.Permissions = append(u.Permissions, group.Permissions...)
		}
	}
	for u := range subjects {
		slices.Sort(u.Permissions)
		u.Permissions = slices.Compact(u.Permissions)
	}
	return nil
}

func (u *User) ContactVerified() bool {
	if u == nil {
		return false
	}
	if u.OAuthSignup || conf.VerificationMode() == "phone" {
		return u.Phone != ""
	}
	return u.Email != ""
}

// Only explicit trusted grants qualify. A display name, a project invitation,
// an audit-only group or a permission accidentally set on all members cannot
// turn a student into a teacher. The legacy teacher.contact grant now
// qualifies only for trusted messaging, independently of course authorship.
func (u *User) IsCommunityTeacher() bool {
	if u == nil || u.Status != UserStatusNormal || u.IsOperator || u.OAuthPhonePending() || (u.Model != nil && u.IsDel != 0) {
		return false
	}
	return slices.ContainsFunc(u.Groups, func(g IdentityGroup) bool {
		return !slices.Contains(automaticIdentityGroupKeys, g.Key) && g.Key != adminIdentityGroupKey && slices.Contains(g.Permissions, authz.CourseManageOwn)
	})
}

// A visual badge is never a credential. In particular a creator badge or
// catalog permission must not give a student access to private conversations.
func (u *User) BadgePresentation() *GroupBadge {
	if u == nil || u.Status != UserStatusNormal || u.OAuthPhonePending() || (u.Model != nil && u.IsDel != 0) {
		return nil
	}
	if u.IsOperator {
		return u.OperatorBadge
	}
	var best *GroupBadge
	var selectedID int64
	for _, g := range u.Groups {
		b := g.BadgeStyle
		if b != nil && (best == nil || b.Priority > best.Priority || (b.Priority == best.Priority && g.ID < selectedID)) {
			best = b
			selectedID = g.ID
		}
	}
	return best
}

func (u *User) PublicBadge() string {
	role := u.CommunityRole()
	if role == "admin" || u.HasPermission(authz.RewardManage) || u.HasPermission(authz.TaxonomyManage) || u.HasPermission(authz.ContentManage) || u.HasPermission(authz.CourseManage) {
		return "admin"
	}
	if role == "teacher" {
		return "teacher"
	}
	if u.HasPermission(authz.VerifiedCreator) {
		return "verified"
	}
	return ""
}

func (u *User) CommunityRole() string {
	if u == nil || u.Status != UserStatusNormal || u.OAuthPhonePending() || (u.Model != nil && u.IsDel != 0) {
		return ""
	}
	if u.IsOperator || slices.ContainsFunc(u.Groups, func(g IdentityGroup) bool {
		return g.Key == adminIdentityGroupKey || (!slices.Contains(automaticIdentityGroupKeys, g.Key) && slices.ContainsFunc(g.Permissions, func(p string) bool { return slices.Contains(reviewAdministrationPermissions, p) }))
	}) {
		return "admin"
	}
	if u.IsCommunityTeacher() {
		return "teacher"
	}
	if u.HasPermission(authz.TeacherContact) {
		return "contact"
	}
	return ""
}

// Both endpoints and the transaction enforce this rule, including replies.
// Groups and co-authorship are never a way to unlock peer conversations.
func (u *User) CanChatWith(peer *User) bool {
	return u != nil && peer != nil && u.Model != nil && peer.Model != nil && u.ID > 0 && peer.ID > 0 && u.ID != peer.ID &&
		u.Status == UserStatusNormal && peer.Status == UserStatusNormal && u.IsDel == 0 && peer.IsDel == 0 && !u.OAuthPhonePending() && !peer.OAuthPhonePending() &&
		(u.CommunityRole() != "" || peer.CommunityRole() != "")
}
