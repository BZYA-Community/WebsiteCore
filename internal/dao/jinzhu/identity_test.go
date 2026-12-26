package jinzhu

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/BZYA-Community/WebsiteCore/internal/authz"
	"github.com/BZYA-Community/WebsiteCore/internal/core/ms"
	"github.com/BZYA-Community/WebsiteCore/internal/dao/jinzhu/dbr"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/schema"
)

func TestIdentityGroupValidation(t *testing.T) {
	for _, key := range []string{"", "operator", "UPPER", "a/b"} {
		if err := normalizeIdentityGroup(&ms.IdentityGroup{Key: key, Name: "Group"}); !errors.Is(err, authz.ErrInvalid) {
			t.Fatalf("accepted key %q", key)
		}
	}
	group := &ms.IdentityGroup{Key: "reviewer", Name: " Reviewer ", Permissions: []string{authz.PostView, authz.PostView}}
	if err := normalizeIdentityGroup(group); err != nil || group.Name != "Reviewer" || len(group.Permissions) != 1 {
		t.Fatalf("normalize = %+v, %v", group, err)
	}
	group.Permissions = []string{"unknown"}
	if !errors.Is(normalizeIdentityGroup(group), authz.ErrInvalid) {
		t.Fatal("accepted unknown permission")
	}
}

func TestIdentityLookupsReadOnlyApplicableGroups(t *testing.T) {
	runner, conn, db := newPostgresMigrationTest(t)
	if err := runner.Up(); err != nil {
		t.Fatal(err)
	}
	if _, err := conn.ExecContext(t.Context(), `
		INSERT INTO p_user (id, username, email, phone, is_operator) VALUES
			(1, 'member', 'member@example.test', '1111111111', false),
			(2, 'operator', '', '', true),
			(3, 'unverified', '', '', false);
		INSERT INTO p_identity_group (key, name) VALUES ('empty', 'No grants');
		INSERT INTO p_user_identity_group (user_id, group_id)
		SELECT 1, id FROM p_identity_group WHERE key IN ('guest', 'reviewer', 'empty');
		INSERT INTO p_user_identity_group (user_id, group_id)
		SELECT 3, id FROM p_identity_group WHERE key = 'admin';
		INSERT INTO p_identity_group_permission (group_id, permission)
		SELECT id, 'legacy.unknown' FROM p_identity_group WHERE key = 'reviewer';
	`); err != nil {
		t.Fatal(err)
	}

	for _, test := range []struct {
		name         string
		id           int64
		groups       []string
		granted      string
		denied       string
		rowsPerQuery []int64
	}{
		{"authenticated", 1, []string{"member", "reviewer", "empty"}, authz.ContentReview, authz.UserManage, []int64{1, 3}},
		{"unverified", 3, []string{"guest", "admin"}, authz.UserManage, authz.PublishUnreviewed, []int64{1, 2}},
		{"visitor", 0, []string{"guest"}, authz.PostView, authz.PostCreate, []int64{1}},
		{"operator", 2, nil, authz.UserManage, "legacy.unknown", []int64{1, 1}},
	} {
		t.Run(test.name, func(t *testing.T) {
			var rowsPerQuery []int64
			trace := queryTrace{Interface: db.Logger, trace: func(sql string, rows int64) {
				if test.id == 2 && len(rowsPerQuery) > 0 &&
					(!strings.Contains(sql, "operator_badge") || strings.Contains(sql, "identity_group_permission") || strings.Contains(sql, "user_identity_group")) {
					t.Error("operator lookup should read only the badge, no grants or memberships")
				}
				rowsPerQuery = append(rowsPerQuery, rows)
			}}
			tracedDB := db.Session(&gorm.Session{Logger: trace})
			var user *ms.User
			var err error
			if test.id == 0 {
				user = &ms.User{Status: ms.UserStatusNormal}
				err = (&identitySrv{db: tracedDB}).LoadUserIdentities(user)
			} else {
				user, err = (&userManageSrv{db: tracedDB}).GetUserByID(test.id)
			}
			if err != nil {
				t.Fatal(err)
			}
			if test.id == 2 {
				if b := user.BadgePresentation(); b == nil || b.Label != "运维" || b.Color != "#6242A0" {
					t.Error("missing operator badge")
				}
			} else if user.OperatorBadge != nil {
				t.Error("non-operator received the operator badge")
			}
			var keys []string
			for _, group := range user.Groups {
				keys = append(keys, group.Key)
				if group.Permissions == nil || slices.Contains(group.Permissions, "legacy.unknown") {
					t.Errorf("group %q has invalid permissions %v", group.Key, group.Permissions)
				}
			}
			if !slices.Equal(keys, test.groups) || !user.HasPermission(test.granted) || user.HasPermission(test.denied) {
				t.Errorf("groups %v and permissions %v, want groups %v, allow %q and deny %q", keys, user.PermissionList(), test.groups, test.granted, test.denied)
			}
			if !slices.Equal(rowsPerQuery, test.rowsPerQuery) {
				t.Errorf("rows from %d queries %v, want %v", len(rowsPerQuery), rowsPerQuery, test.rowsPerQuery)
			}
		})
	}
}

func TestIdentityPolicyTransactions(t *testing.T) {
	dsn := os.Getenv("TEST_POSTGRES_DSN")
	if dsn == "" {
		t.Skip("TEST_POSTGRES_DSN not set; PostgreSQL identity integration test")
	}
	buf := make([]byte, 6)
	if _, err := rand.Read(buf); err != nil {
		t.Fatal(err)
	}
	prefix := "ut_identity_" + hex.EncodeToString(buf) + "_"
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{NamingStrategy: schema.NamingStrategy{TablePrefix: prefix, SingularTable: true}})
	if err != nil {
		t.Fatal(err)
	}
	models := []any{&dbr.User{}, &dbr.IdentityGroup{}, &dbr.IdentityGroupPermission{}, &dbr.UserIdentityGroup{}, &dbr.IdentityOperationLog{}}
	if err := db.AutoMigrate(models...); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		for i := len(models) - 1; i >= 0; i-- {
			if err := db.Migrator().DropTable(models[i]); err != nil {
				t.Log(err)
			}
		}
	})
	s := &identitySrv{db: db}
	seedGroup := func(key string, permissions ...string) *ms.IdentityGroup {
		t.Helper()
		group := &ms.IdentityGroup{Key: key, Name: key, Builtin: true}
		if err := db.Create(group).Error; err != nil {
			t.Fatal(err)
		}
		for _, permission := range permissions {
			if err := db.Create(&dbr.IdentityGroupPermission{GroupID: group.ID, Permission: permission}).Error; err != nil {
				t.Fatal(err)
			}
		}
		return group
	}
	guest := seedGroup("guest", authz.PostView, authz.CourseCatalog, authz.ProfileEdit)
	seedGroup("member", authz.PostView, authz.CourseCatalog, authz.CourseView, authz.PostCreate)
	adminPermissions := slices.DeleteFunc(authz.All(), func(p string) bool { return p == authz.PublishUnreviewed || p == authz.ContentReview })
	adminGroup := seedGroup("admin", adminPermissions...)
	createUser := func(name, phone string, operator bool) *ms.User {
		t.Helper()
		user := &ms.User{Model: &ms.Model{}, Username: name, Phone: phone, Status: ms.UserStatusNormal, IsOperator: operator}
		if phone != "" {
			user.Email = name + "@example.test"
		}
		if err := db.Create(user).Error; err != nil {
			t.Fatal(err)
		}
		return user
	}
	operator := createUser("operator", "", true)
	admin := createUser("admin", "", false)
	member := createUser("member", "verified", false)
	if err := s.SetUserIdentityGroups(operator, admin.ID, []int64{adminGroup.ID}); err != nil {
		t.Fatal(err)
	}
	if err := s.LoadUserIdentities(admin, member); err != nil {
		t.Fatal(err)
	}
	if admin.HasPermission(authz.PublishUnreviewed) || admin.HasPermission(authz.ContentReview) || !admin.HasPermission(authz.UserManage) {
		t.Fatal("admin default boundary")
	}
	if !member.HasPermission(authz.CourseView) {
		t.Fatal("verified member missing view permission")
	}
	second := createUser("second", "verified", false)
	migrationSQL := strings.NewReplacer(
		"p_identity_group_permission", prefix+"identity_group_permission",
		"p_identity_group", prefix+"identity_group",
		"p_user_identity_group", prefix+"user_identity_group",
		"p_user", prefix+"user",
		"idx_user_created_on_active", prefix+"created_on_active",
	).Replace
	migrationUp, err := os.ReadFile("../../../scripts/migration/postgres/0033_reviewer_identity.up.sql")
	if err != nil {
		t.Fatal(err)
	}
	if err := db.Exec(migrationSQL(string(migrationUp))).Error; err != nil {
		t.Fatal(err)
	}
	var reviewer ms.IdentityGroup
	if err := db.Where("key = ?", "reviewer").First(&reviewer).Error; err != nil || !reviewer.Builtin || reviewer.Name != "审核员" {
		t.Fatalf("reviewer migration: %+v %v", reviewer, err)
	}
	if err := s.SetUserIdentityGroups(operator, second.ID, []int64{reviewer.ID}); err != nil {
		t.Fatal(err)
	}
	if err := s.LoadUserIdentities(second); err != nil || !second.HasPermission(authz.ContentReview) || second.HasPermission(authz.UserManage) || second.HasPermission(authz.AuditViewAll) {
		t.Fatalf("reviewer permissions exceeded assigned content review: %v", err)
	}
	migrationDown, err := os.ReadFile("../../../scripts/migration/postgres/0033_reviewer_identity.down.sql")
	if err != nil {
		t.Fatal(err)
	}
	if err := db.Exec(migrationSQL(string(migrationDown))).Error; err != nil {
		t.Fatal(err)
	}
	if err := s.LoadUserIdentities(second); err != nil || !second.HasPermission(authz.ContentReview) {
		t.Fatalf("rollback deleted an assigned reviewer identity: %v", err)
	}
	if err := db.Exec(migrationSQL(string(migrationUp))).Error; err != nil {
		t.Fatal(err)
	}
	if err := s.SetUsersIdentityGroups(operator, []int64{member.ID, second.ID, member.ID}, []int64{adminGroup.ID}); err != nil {
		t.Fatal(err)
	}
	if err := s.LoadUserIdentities(member, second); err != nil || !member.HasPermission(authz.IdentityManage) || !second.HasPermission(authz.IdentityManage) {
		t.Fatalf("batch memberships were not applied: %v", err)
	}
	if err := s.SetUsersIdentityGroups(operator, []int64{member.ID, second.ID + 100000}, nil); !errors.Is(err, gorm.ErrRecordNotFound) {
		t.Fatalf("batch containing missing user: %v", err)
	}
	if err := s.LoadUserIdentities(member); err != nil || !member.HasPermission(authz.IdentityManage) {
		t.Fatalf("failed batch partially committed: %v", err)
	}
	if err := s.SetUsersIdentityGroups(operator, []int64{member.ID, operator.ID}, nil); !errors.Is(err, authz.ErrDenied) {
		t.Fatalf("batch accepted own/operator account: %v", err)
	}
	if err := s.SetUsersIdentityGroups(admin, []int64{member.ID, second.ID}, nil); err != nil {
		t.Fatal(err)
	}
	if err := s.LoadUserIdentities(member, second); err != nil || member.HasPermission(authz.IdentityManage) || second.HasPermission(authz.IdentityManage) {
		t.Fatalf("bulk removal retained extra grants: %v", err)
	}
	if err := db.Model(member).Update("created_on", 100).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Model(second).Update("created_on", 200).Error; err != nil {
		t.Fatal(err)
	}
	for _, query := range []struct {
		keyword  string
		from, to int64
		want     int64
	}{
		{"", 100, 200, 2},
		{"", 100, 100, 1},
		{"second", 100, 200, 1},
		{"second", 100, 199, 0},
		{"", 0, 100, 1},
	} {
		rows, total, err := (&auditSrv{db: db}).GetUsersByAdminQuery(query.keyword, query.from, query.to, 0, 1)
		if err != nil || total != query.want || len(rows) > 1 {
			t.Fatalf("registration query %+v: total=%d rows=%d err=%v", query, total, len(rows), err)
		}
	}
	anonymous := &ms.User{Status: ms.UserStatusNormal}
	if err := s.LoadUserIdentities(anonymous); err != nil {
		t.Fatal(err)
	}
	if !anonymous.HasPermission(authz.CourseCatalog) || anonymous.HasPermission(authz.CourseView) {
		t.Fatal("anonymous catalog/view boundary")
	}
	group, err := s.SaveIdentityGroup(operator, &ms.IdentityGroup{Key: "publisher", Name: "Publisher", Permissions: []string{authz.PublishUnreviewed}}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.SaveIdentityGroup(admin, group, nil); !errors.Is(err, authz.ErrDenied) {
		t.Fatalf("admin modified elevated group: %v", err)
	}
	if err := s.SetUserIdentityGroups(admin, admin.ID, []int64{adminGroup.ID}); !errors.Is(err, authz.ErrDenied) {
		t.Fatalf("admin changed own memberships: %v", err)
	}
	if err := s.SetUserIdentityGroups(admin, admin.ID, []int64{group.ID}); !errors.Is(err, authz.ErrDenied) {
		t.Fatalf("self escalation: %v", err)
	}
	if err := s.SetUserIdentityGroups(operator, operator.ID, []int64{adminGroup.ID}); !errors.Is(err, authz.ErrDenied) {
		t.Fatalf("operator membership: %v", err)
	}
	if err := s.SetUserIdentityGroups(operator, member.ID, []int64{guest.ID}); !errors.Is(err, authz.ErrInvalid) {
		t.Fatalf("explicit automatic group: %v", err)
	}
	if err := s.DeleteIdentityGroup(operator, guest.ID); !errors.Is(err, authz.ErrInvalid) {
		t.Fatalf("deleted builtin: %v", err)
	}
	if err := s.SetUserIdentityGroups(operator, member.ID, []int64{group.ID}); err != nil {
		t.Fatal(err)
	}
	if err := s.LoadUserIdentities(member); err != nil {
		t.Fatal(err)
	}
	if !member.HasPermission(authz.PublishUnreviewed) || !member.HasPermission(authz.CourseView) {
		t.Fatal("membership union lost permissions")
	}
	if err := s.DeleteIdentityGroup(operator, group.ID); !errors.Is(err, authz.ErrGroupInUse) {
		t.Fatalf("deleted assigned group: %v", err)
	}

	// An audit failure must roll back both policy and account changes.
	logTable := prefix + "identity_operation_log"
	// Only future writes are checked, keeping prior audit evidence intact.
	if err := db.Exec("ALTER TABLE " + logTable + " ADD CONSTRAINT reject_log CHECK (action NOT IN ('group.save', 'user.groups', 'user.status', 'user.delete')) NOT VALID").Error; err != nil {
		t.Fatal(err)
	}
	group.Name = "Changed"
	if _, err := s.SaveIdentityGroup(operator, group, nil); err == nil {
		t.Fatal("group save succeeded despite failed audit")
	}
	var saved dbr.IdentityGroup
	if err := db.First(&saved, group.ID).Error; err != nil || saved.Name != "Publisher" {
		t.Fatalf("group did not roll back: %+v %v", saved, err)
	}
	if err := s.SetUserIdentityGroups(operator, member.ID, nil); err == nil {
		t.Fatal("membership change succeeded despite failed audit")
	}
	if err := s.LoadUserIdentities(member); err != nil || !member.HasPermission(authz.PublishUnreviewed) {
		t.Fatalf("membership did not roll back: %v", err)
	}
	if err := s.SetManagedUserStatus(operator, member.ID, ms.UserStatusClosed); err == nil {
		t.Fatal("status changed despite failed audit")
	}
	if err := s.DeleteManagedUser(operator, member.ID); err == nil {
		t.Fatal("deleted despite failed audit")
	}
	var unchanged ms.User
	if err := db.First(&unchanged, member.ID).Error; err != nil || unchanged.Status != ms.UserStatusNormal || unchanged.IsDel != 0 {
		t.Fatalf("account did not roll back: %+v %v", unchanged, err)
	}
	if err := db.Exec("ALTER TABLE " + logTable + " DROP CONSTRAINT reject_log").Error; err != nil {
		t.Fatal(err)
	}

	if err := s.SetManagedUserStatus(admin, operator.ID, ms.UserStatusClosed); !errors.Is(err, authz.ErrDenied) {
		t.Fatalf("admin banned operator: %v", err)
	}
	if err := s.DeleteManagedUser(operator, operator.ID); !errors.Is(err, authz.ErrDenied) {
		t.Fatalf("operator self deletion: %v", err)
	}
	if err := s.SetUserIdentityGroups(operator, admin.ID, nil); err != nil {
		t.Fatal(err)
	}
	// admin still has a stale in-memory grant: service must recheck in the transaction.
	if _, err := s.SaveIdentityGroup(admin, &ms.IdentityGroup{Key: "stale", Name: "Stale"}, nil); !errors.Is(err, authz.ErrDenied) {
		t.Fatalf("stale authority accepted: %v", err)
	}
	if err := db.Model(member).Updates(map[string]any{"password": "new credential", "salt": "new salt"}).Error; err != nil {
		t.Fatal(err)
	}
	member.Password, member.Salt = "stale credential", "stale salt"
	member.Nickname = "Updated profile"
	if err := member.Update(db, "nickname"); err != nil {
		t.Fatal(err)
	}
	var current ms.User
	if err := db.First(&current, member.ID).Error; err != nil || current.Password != "new credential" || current.Salt != "new salt" {
		t.Fatalf("profile update replaced current credentials: %v", err)
	}
	if err := member.Update(db, "is_operator"); err == nil {
		t.Fatal("profile updater accepted authority field")
	}
	if err := s.SetManagedUserStatus(operator, member.ID, ms.UserStatusClosed); err != nil {
		t.Fatal(err)
	}
	member.Nickname = "Old request completes"
	member.IsOperator = true
	if err := member.Update(db, "nickname"); err != nil {
		t.Fatal(err)
	}
	loaded, err := (&dbr.User{Model: &dbr.Model{ID: member.ID}}).Get(db)
	if err != nil || loaded.HasPermission(authz.PostView) || loaded.IsOperator {
		t.Fatalf("banned account granted permission: %v", err)
	}
	if err := s.DeleteManagedUser(operator, member.ID); err != nil {
		t.Fatal(err)
	}
	if err := member.Update(db, "nickname"); err != nil {
		t.Fatal(err)
	}
	if err := db.Unscoped().First(&unchanged, member.ID).Error; err != nil || unchanged.IsDel == 0 {
		t.Fatalf("stale profile update restored deleted account: %v", err)
	}
}
