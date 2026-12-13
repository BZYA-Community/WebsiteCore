package jinzhu

import (
	"errors"
	"testing"

	"gorm.io/gorm"
)

func TestGitHubPublicProfileBindingUsesFreshAccountStatus(t *testing.T) {
	runner, conn, db := newPostgresMigrationTest(t)
	if err := runner.Migrate(44); err != nil {
		t.Fatal(err)
	}
	ctx := t.Context()
	if _, err := conn.ExecContext(ctx, "INSERT INTO p_user (id, username, status) VALUES (891, 'publictest', 1)"); err != nil {
		t.Fatal(err)
	}
	s := &userManageSrv{db: db}
	if id, err := s.PublicUserGitHubID(ctx, "publictest"); id != 0 || err != nil {
		t.Fatalf("unbound active user = %d, %v", id, err)
	}
	if _, err := conn.ExecContext(ctx, "INSERT INTO p_account_github (github_user_id, user_id, github_login) VALUES (9001, 891, 'linkedtest')"); err != nil {
		t.Fatal(err)
	}
	if id, err := s.PublicUserGitHubID(ctx, "publictest"); id != 9001 || err != nil {
		t.Fatalf("linked active user = %d, %v", id, err)
	}
	for _, update := range []string{"status = 2", "status = 1, is_del = 1"} {
		if _, err := conn.ExecContext(ctx, "UPDATE p_user SET "+update+" WHERE id = 891"); err != nil {
			t.Fatal(err)
		}
		if id, err := s.PublicUserGitHubID(ctx, "publictest"); id != 0 || !errors.Is(err, gorm.ErrRecordNotFound) {
			t.Fatalf("%s exposed GitHub identity: %d, %v", update, id, err)
		}
	}
}
