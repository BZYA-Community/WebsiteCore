package dbr

import (
	"testing"

	"github.com/BZYA-Community/WebsiteCore/internal/authz"
	"github.com/BZYA-Community/WebsiteCore/internal/conf"
)

func TestUserPermissionsFailClosed(t *testing.T) {
	tests := []struct {
		name       string
		user       *User
		permission string
		want       bool
	}{
		{"missing user", nil, authz.PostView, false},
		{"legacy admin grants nothing", &User{Status: UserStatusNormal, IsAdmin: true, Roles: "admin,operator"}, authz.UserManage, false},
		{"explicit grant", &User{Status: UserStatusNormal, Permissions: []string{authz.PostView}}, authz.PostView, true},
		{"missing grant", &User{Status: UserStatusNormal, Permissions: []string{authz.PostView}}, authz.UserManage, false},
		{"operator", &User{Status: UserStatusNormal, IsOperator: true}, authz.UserManage, true},
		{"unknown operator permission", &User{Status: UserStatusNormal, IsOperator: true}, "made.up", false},
		{"banned operator", &User{Status: UserStatusClosed, IsOperator: true}, authz.PostView, false},
		{"deleted operator", &User{Model: &Model{IsDel: 1}, Status: UserStatusNormal, IsOperator: true}, authz.PostView, false},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := test.user.HasPermission(test.permission); got != test.want {
				t.Fatalf("HasPermission() = %v, want %v", got, test.want)
			}
		})
	}
	u := &User{Status: UserStatusNormal, Permissions: []string{authz.PostView, authz.PostView, "unknown"}}
	if got := u.PermissionList(); len(got) != 1 || got[0] != authz.PostView {
		t.Fatalf("effective permissions: %v", got)
	}
	u.IsOperator = true
	u.Groups = []IdentityGroup{{Key: "admin"}}
	if len(u.GroupList()) != 0 {
		t.Fatal("operator must have no identity membership")
	}
	if len(u.PermissionList()) != len(authz.All()) {
		t.Fatal("operator must resolve the known catalog")
	}
}

func TestExclusiveIdentityOwner(t *testing.T) {
	previous := conf.OperatorSetting
	t.Cleanup(func() { conf.OperatorSetting = previous })
	op := &User{Model: &Model{ID: 42}, Status: UserStatusNormal, IsOperator: true}
	delegate := &User{Model: &Model{ID: 43}, Status: UserStatusNormal, Permissions: []string{authz.IdentityManage}}
	owner := &User{Model: &Model{ID: 44}, Status: UserStatusNormal}
	conf.OperatorSetting = &conf.OperatorConf{}
	if !op.CanManageBadges() || !delegate.HasPermission(authz.IdentityManage) || delegate.CanManageBadges() {
		t.Fatal("unconfigured mode should preserve the existing delegation policy")
	}
	conf.OperatorSetting.IdentityOwnerID = owner.ID
	if !op.HasPermission(authz.SiteManage) || owner.HasPermission(authz.SiteManage) || owner.HasPermission(authz.UserManage) {
		t.Fatal("policy ownership must stay independent of site and account administration")
	}
	if !owner.CanManageBadges() || !owner.HasPermission(authz.IdentityManage) {
		t.Fatal("configured owner cannot manage policy")
	}
	for _, u := range []*User{nil, op, delegate,
		{Model: &Model{ID: owner.ID}, Status: UserStatusClosed},
		{Model: &Model{ID: owner.ID, IsDel: 1}, Status: UserStatusNormal},
		{Model: &Model{ID: owner.ID}, Status: UserStatusNormal, OAuthSignup: true},
	} {
		if u.IsIdentityOwner() || u.CanManageBadges() || u.HasPermission(authz.IdentityManage) {
			t.Fatal("non-owner or inactive account granted policy rights")
		}
	}
}
