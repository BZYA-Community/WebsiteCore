package jinzhu

import (
	"strings"
	"testing"
)

func TestAccountSecurityMigrationAfterObjectKeys(t *testing.T) {
	runner, conn, _ := newPostgresMigrationTest(t)
	ctx := t.Context()
	exec := func(query string) {
		t.Helper()
		if _, err := conn.ExecContext(ctx, query); err != nil {
			t.Fatal(err)
		}
	}
	if err := runner.Migrate(41); err != nil {
		t.Fatal(err)
	}
	exec("INSERT INTO p_user (id,username,avatar) VALUES (943,'legacyuser','public/image/avatar.png')")
	if err := runner.Migrate(42); err != nil {
		t.Fatal(err)
	}
	if version, dirty, err := runner.Version(); err != nil || dirty || version != 42 {
		t.Fatalf("version=%d dirty=%v err=%v", version, dirty, err)
	}
	var avatar string
	if err := conn.QueryRowContext(ctx, "SELECT avatar FROM p_user WHERE id = 943").Scan(&avatar); err != nil || avatar != "public/image/avatar.png" {
		t.Fatalf("legacy user changed: avatar=%q err=%v", avatar, err)
	}
	exec("INSERT INTO p_account_totp (user_id,encrypted_seed,last_step,recovery_hashes) VALUES (943,decode('01','hex'),1,'[]')")
	exec("INSERT INTO p_account_webauthn_user (user_id,handle) VALUES (943,decode('02','hex'))")
	exec("INSERT INTO p_account_passkey (credential_id,user_id,label,credential) VALUES (decode('03','hex'),943,'test key','{}')")
	if err := runner.Steps(-1); err == nil || !strings.Contains(err.Error(), "requires an explicit rollback plan") {
		t.Fatalf("unsafe rollback should be rejected, got %v", err)
	}
	for _, table := range []string{"p_account_totp", "p_account_webauthn_user", "p_account_passkey"} {
		var count int
		if err := conn.QueryRowContext(ctx, "SELECT COUNT(*) FROM "+table+" WHERE user_id = 943").Scan(&count); err != nil || count != 1 {
			t.Fatalf("%s: account security state not preserved after rejected rollback: count=%d err=%v", table, count, err)
		}
	}
}
