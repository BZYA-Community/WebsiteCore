package jinzhu

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/BZYA-Community/WebsiteCore/internal/authz"
	"github.com/BZYA-Community/WebsiteCore/internal/core/ms"
	"github.com/BZYA-Community/WebsiteCore/internal/dao/jinzhu/dbr"
	"gorm.io/gorm"
)

func TestConcurrentAdminUserChanges(t *testing.T) {
	runner, _, db := newPostgresMigrationTest(t)
	if err := runner.Up(); err != nil {
		t.Fatal(err)
	}
	must := func(t *testing.T, err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	createUser := func(t *testing.T, name string) *ms.User {
		t.Helper()
		user := &ms.User{Model: &ms.Model{}, Username: name, Status: ms.UserStatusNormal}
		must(t, db.Create(user).Error)
		return user
	}
	var adminGroup dbr.IdentityGroup
	must(t, db.Where("key = ?", "admin").First(&adminGroup).Error)
	first := createUser(t, "firstadmin")
	second := createUser(t, "secondadmin")
	for _, actor := range []*ms.User{first, second} {
		must(t, db.Create(&dbr.UserIdentityGroup{UserID: actor.ID, GroupID: adminGroup.ID}).Error)
	}
	editGroup := &ms.IdentityGroup{Key: "publication", Name: "Publication"}
	must(t, db.Create(editGroup).Error)
	must(t, db.Create(&dbr.IdentityGroupPermission{GroupID: editGroup.ID, Permission: authz.PostCreate}).Error)
	service := &identitySrv{db: db}
	must(t, service.LoadUserIdentities(first, second))
	for _, actor := range []*ms.User{first, second} {
		if actor.IsOperator || !actor.HasPermission(authz.UserManage) || !actor.HasPermission(authz.IdentityManage) {
			t.Fatal("fixture must exercise normal administrators")
		}
	}

	type adminOperation struct {
		action string
		change func(*identitySrv, *ms.User, int64) error
	}
	closeUser := adminOperation{"user.status", func(s *identitySrv, actor *ms.User, target int64) error {
		return s.SetManagedUserStatus(actor, target, ms.UserStatusClosed)
	}}
	openUser := adminOperation{"user.status", func(s *identitySrv, actor *ms.User, target int64) error {
		return s.SetManagedUserStatus(actor, target, ms.UserStatusNormal)
	}}
	setGroups := adminOperation{"user.groups", func(s *identitySrv, actor *ms.User, target int64) error {
		return s.SetUserIdentityGroups(actor, target, []int64{editGroup.ID})
	}}
	deleteUser := adminOperation{"user.delete", (*identitySrv).DeleteManagedUser}

	for _, test := range []struct {
		name                  string
		first, second         adminOperation
		wantSecond            error
		status, memberships   int
		deleted               bool
		beforeLast, afterLast string
	}{
		{"reopen after ban", closeUser, openUser, nil, ms.UserStatusNormal, 0, false, "2", "1"},
		{"ban after reopen", openUser, closeUser, nil, ms.UserStatusClosed, 0, false, "1", "2"},
		{"delete after ban", closeUser, deleteUser, nil, ms.UserStatusClosed, 0, true, "false", "true"},
		{"ban after delete", deleteUser, closeUser, gorm.ErrRecordNotFound, ms.UserStatusNormal, 0, true, "false", "true"},
		{"delete after assign", setGroups, deleteUser, nil, ms.UserStatusNormal, 1, true, "false", "true"},
		{"assign after delete", deleteUser, setGroups, gorm.ErrRecordNotFound, ms.UserStatusNormal, 0, true, "false", "true"},
		{"delete after delete", deleteUser, deleteUser, gorm.ErrRecordNotFound, ms.UserStatusNormal, 0, true, "false", "true"},
	} {
		t.Run(test.name, func(t *testing.T) {
			target := createUser(t, test.name)
			err := runConflictingAdminOperations(t, db, func(s *identitySrv) error {
				return test.first.change(s, first, target.ID)
			}, func(s *identitySrv) error {
				return test.second.change(s, second, target.ID)
			})
			if !errors.Is(err, test.wantSecond) {
				t.Fatalf("second operation returned %v, want %v", err, test.wantSecond)
			}
			var stored ms.User
			must(t, db.Unscoped().First(&stored, target.ID).Error)
			if stored.Status != test.status || (stored.IsDel != 0) != test.deleted || (stored.DeletedOn > 0) != test.deleted {
				t.Fatalf("stored status=%d, deleted=%d, deletion timestamp=%d", stored.Status, stored.IsDel, stored.DeletedOn)
			}
			var memberships int64
			must(t, db.Model(&dbr.UserIdentityGroup{}).Where("user_id = ?", target.ID).Count(&memberships).Error)
			if memberships != int64(test.memberships) {
				t.Fatalf("stored %d memberships, want %d", memberships, test.memberships)
			}
			if test.deleted {
				if _, err := (&userManageSrv{db: db}).GetUserByID(target.ID); !errors.Is(err, gorm.ErrRecordNotFound) {
					t.Fatalf("deleted user can reload a login session: %v", err)
				}
			}
			must(t, service.LoadUserIdentities(&stored))
			if (test.deleted || test.status == ms.UserStatusClosed) && len(stored.PermissionList()) != 0 {
				t.Fatal("closed or deleted account retained effective permissions")
			}
			var logs []dbr.IdentityOperationLog
			must(t, db.Where("user_id = ?", target.ID).Order("id ASC").Find(&logs).Error)
			wantLogs := 1
			if test.wantSecond == nil {
				wantLogs++
			}
			if len(logs) != wantLogs || logs[0].ActorID != first.ID || logs[0].Action != test.first.action {
				t.Fatalf("wrong number, author, or action in audit log: %+v", logs)
			}
			last := logs[len(logs)-1]
			if wantLogs == 2 && (last.ActorID != second.ID || last.Action != test.second.action) {
				t.Fatalf("second administrator's committed action was not recorded: %+v", last)
			}
			if last.Before != test.beforeLast || last.After != test.afterLast {
				t.Fatalf("last audit record has stale values %q → %q", last.Before, last.After)
			}
		})
	}

	t.Run("removed administrator cannot delete with a stale session", func(t *testing.T) {
		// An operator revokes the second administrator while their request is
		// queued. The saved actor still has the previously loaded permissions.
		operator := createUser(t, "operator")
		must(t, db.Model(operator).Update("is_operator", true).Error)
		target := createUser(t, "staletarget")
		err := runConflictingAdminOperations(t, db, func(s *identitySrv) error {
			return s.SetUserIdentityGroups(operator, second.ID, nil)
		}, func(s *identitySrv) error {
			return s.DeleteManagedUser(second, target.ID)
		})
		if !errors.Is(err, authz.ErrDenied) {
			t.Fatalf("stale admin credentials returned %v, want permission denial", err)
		}
		if _, err := (&userManageSrv{db: db}).GetUserByID(target.ID); err != nil {
			t.Fatalf("stale admin credentials deleted the target: %v", err)
		}
		var logs int64
		must(t, db.Model(&dbr.IdentityOperationLog{}).Where("user_id = ?", target.ID).Count(&logs).Error)
		if logs != 0 {
			t.Fatal("denied operation produced a success audit log")
		}
	})
}

func runConflictingAdminOperations(t *testing.T, db *gorm.DB, first, second func(*identitySrv) error) error {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), 8*time.Second)
	defer cancel()
	db = db.WithContext(ctx)
	blocker := db.Begin()
	if err := blocker.Error; err != nil {
		t.Fatal(err)
	}
	defer blocker.Rollback()
	var pid int
	if err := blocker.Raw("SELECT pg_backend_pid()").Scan(&pid).Error; err != nil {
		t.Fatal(err)
	}
	// The actual service runs in a savepoint so we can retain its locks until
	// another request reaches PostgreSQL, then release them by committing.
	if err := first(&identitySrv{db: blocker}); err != nil {
		t.Fatal(err)
	}
	done := make(chan error, 1)
	go func() { done <- second(&identitySrv{db: db}) }()
	for {
		var waiting bool
		if err := db.Raw("SELECT EXISTS (SELECT 1 FROM pg_stat_activity WHERE ? = ANY(pg_blocking_pids(pid)))", pid).Scan(&waiting).Error; err != nil {
			t.Fatal(err)
		}
		if waiting {
			break
		}
		select {
		case err := <-done:
			t.Fatalf("second admin operation returned without serializing: %v", err)
		case <-ctx.Done():
			t.Fatal("second admin operation did not reach the PostgreSQL lock")
		case <-time.After(10 * time.Millisecond):
		}
	}
	if err := blocker.Commit().Error; err != nil {
		t.Fatal(err)
	}
	select {
	case err := <-done:
		return err
	case <-ctx.Done():
		t.Fatal("second admin operation did not finish after first commit")
		return ctx.Err()
	}
}

func TestDeleteIdentityGroupAfterOnlyMemberIsDeleted(t *testing.T) {
	runner, conn, db := newPostgresMigrationTest(t)
	if err := runner.Up(); err != nil {
		t.Fatal(err)
	}
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	service := &identitySrv{db: db}
	operator := &ms.User{Model: &ms.Model{}, Username: "operator", Status: ms.UserStatusNormal, IsOperator: true}
	member := &ms.User{Model: &ms.Model{}, Username: "member", Status: ms.UserStatusNormal}
	must(db.Create(operator).Error)
	must(db.Create(member).Error)
	group := &ms.IdentityGroup{Key: "temporary", Name: "Temporary"}
	must(db.Create(group).Error)
	must(service.SetUserIdentityGroups(operator, member.ID, []int64{group.ID}))
	if err := service.DeleteIdentityGroup(operator, group.ID); !errors.Is(err, authz.ErrGroupInUse) {
		t.Fatalf("group with an active member was deletable: %v", err)
	}
	must(service.SetManagedUserStatus(operator, member.ID, ms.UserStatusClosed))
	if err := service.DeleteIdentityGroup(operator, group.ID); !errors.Is(err, authz.ErrGroupInUse) {
		t.Fatalf("group with a temporarily closed member was deletable: %v", err)
	}
	must(service.DeleteManagedUser(operator, member.ID))
	var count int64
	_, err := conn.ExecContext(t.Context(), `ALTER TABLE p_identity_operation_log
		ADD CONSTRAINT reject_group_delete CHECK (action <> 'group.delete') NOT VALID`)
	must(err)
	if err := service.DeleteIdentityGroup(operator, group.ID); err == nil || errors.Is(err, authz.ErrGroupInUse) {
		t.Fatalf("group removal did not reach the audit write: %v", err)
	}
	must(db.First(&ms.IdentityGroup{}, group.ID).Error)
	must(db.Model(&dbr.UserIdentityGroup{}).Where("group_id = ?", group.ID).Count(&count).Error)
	if count != 1 {
		t.Fatal("failure to record the deletion removed a historical membership")
	}
	_, err = conn.ExecContext(t.Context(), "ALTER TABLE p_identity_operation_log DROP CONSTRAINT reject_group_delete")
	must(err)
	must(service.DeleteIdentityGroup(operator, group.ID))
	must(db.Model(&dbr.UserIdentityGroup{}).Where("group_id = ?", group.ID).Count(&count).Error)
	if count != 0 {
		t.Fatalf("deleted group retained %d historical memberships", count)
	}
	must(db.Model(&dbr.IdentityOperationLog{}).Where("group_id = ? AND actor_id = ? AND action = ?", group.ID, operator.ID, "group.delete").Count(&count).Error)
	if count != 1 {
		t.Fatalf("group deletion wrote %d matching audit records, want 1", count)
	}
}
