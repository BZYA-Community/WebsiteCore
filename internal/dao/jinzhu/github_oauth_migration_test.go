package jinzhu

import (
	"strings"
	"testing"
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
