package jinzhu

import (
	"strings"
	"testing"

	"github.com/BZYA-Community/WebsiteCore/internal/authz"
)

func TestGitHubOAuthMigrationPreservesExistingAccounts(t *testing.T) {
	runner, conn, _ := newPostgresMigrationTest(t)
	ctx := t.Context()
	exec := func(query string) {
		t.Helper()
		if _, err := conn.ExecContext(ctx, query); err != nil {
			t.Fatal(err)
		}
	}
	version := func(expected uint) {
		t.Helper()
		if got, dirty, err := runner.Version(); err != nil || dirty || got != expected {
			t.Fatalf("schema version=%d dirty=%v err=%v, want %d clean", got, dirty, err, expected)
		}
	}
	if err := runner.Migrate(43); err != nil {
		t.Fatal(err)
	}
	exec("INSERT INTO p_user (id, username) VALUES (944, 'existing')")
	exec("INSERT INTO p_account_webauthn_user (user_id, handle) VALUES (944, decode('02', 'hex'))")
	if err := runner.Migrate(44); err != nil {
		t.Fatal(err)
	}
	version(44)
	if err := runner.Steps(-1); err != nil {
		t.Fatal(err)
	}
	version(43)
	if err := runner.Migrate(44); err != nil {
		t.Fatal(err)
	}
	version(44)
	var handle string
	err := conn.QueryRowContext(ctx, "SELECT encode(handle, 'hex') FROM p_account_webauthn_user WHERE user_id = 944").Scan(&handle)
	if err != nil || handle != "02" {
		t.Fatalf("existing passkey identity changed: handle=%q err=%v", handle, err)
	}
	var linkCount int
	if err = conn.QueryRowContext(ctx, "SELECT count(*) FROM p_account_github").Scan(&linkCount); err != nil || linkCount != 0 {
		t.Fatalf("migration created a link for an existing account: count=%d err=%v", linkCount, err)
	}
	exec("INSERT INTO p_account_github (github_user_id, user_id, github_login) VALUES (9876, 944, 'existing')")
	if err = runner.Steps(-1); err == nil || !strings.Contains(err.Error(), "explicit rollback plan") {
		t.Fatalf("rollback must reject deleting active GitHub links, got %v", err)
	}
	if err = conn.QueryRowContext(ctx, "SELECT count(*) FROM p_account_github WHERE user_id = 944").Scan(&linkCount); err != nil || linkCount != 1 {
		t.Fatalf("linked identity changed: count=%d err=%v", linkCount, err)
	}
}

func TestOAuthPhoneMigrationPreservesExistingPasswordAccounts(t *testing.T) {
	runner, conn, db := newPostgresMigrationTest(t)
	if err := runner.Migrate(49); err != nil {
		t.Fatal(err)
	}
	if _, err := conn.ExecContext(t.Context(), `
		INSERT INTO p_user (id, username, password, email, status) VALUES
			(101, 'github-signup', '', 'github@example.test', 1),
			(102, 'codeberg-signup', '', 'codeberg@example.test', 1),
			(103, 'linked-existing', 'fixture-local-password', 'linked@example.test', 1);
		INSERT INTO p_account_github (github_user_id, user_id, github_login) VALUES
			(1001, 101, 'github-fixture'), (1003, 103, 'linked-fixture');
		INSERT INTO p_account_codeberg (codeberg_user_id, user_id, codeberg_login) VALUES (1002, 102, 'codeberg-fixture');
		INSERT INTO p_user_identity_group (user_id, group_id) SELECT 101, id FROM p_identity_group WHERE key = 'reviewer';
	`); err != nil {
		t.Fatal(err)
	}
	if err := runner.Migrate(50); err != nil {
		t.Fatal(err)
	}
	users := &userManageSrv{db: db}
	for _, id := range []int64{101, 102} {
		user, err := users.GetUserByID(id)
		if err != nil || !user.OAuthPhonePending() || user.ContactVerified() || user.HasPermission(authz.PostCreate) || user.HasPermission(authz.ContentReview) {
			t.Fatalf("OAuth account %d was not limited before phone verification: %v", id, err)
		}
	}
	user, err := users.GetUserByID(103)
	if err != nil || user.OAuthSignup || !user.ContactVerified() {
		t.Fatalf("linked password account lost its original verification mode: %v", err)
	}
	if _, err := conn.ExecContext(t.Context(), `UPDATE p_user SET phone = '13800000000', password = 'fixture-new-password' WHERE id = 101;
		DELETE FROM p_account_github WHERE user_id = 101;`); err != nil {
		t.Fatal(err)
	}
	user, err = users.GetUserByID(101)
	if err != nil || !user.OAuthSignup || user.OAuthPhonePending() || !user.ContactVerified() || !user.HasPermission(authz.PostCreate) {
		t.Fatalf("verified OAuth account did not gain member permissions or preserve its signup status: %v", err)
	}
}
