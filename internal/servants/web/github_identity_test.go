package web

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"os"
	"sync"
	"testing"

	"github.com/BZYA-Community/WebsiteCore/internal/core/ms"
	"github.com/BZYA-Community/WebsiteCore/internal/dao/jinzhu/dbr"
	"github.com/golang-migrate/migrate/v4"
	migrationpostgres "github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/stdlib"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
	"gorm.io/gorm/schema"
)

func newOAuthIdentityTest(t *testing.T) *accountSecurity {
	t.Helper()
	dsn := os.Getenv("TEST_POSTGRES_DSN")
	if dsn == "" {
		t.Skip("TEST_POSTGRES_DSN not set; OAuth account integration test")
	}
	pgConfig, err := pgx.ParseConfig(dsn)
	if err != nil {
		t.Fatal(err)
	}
	var nonce [6]byte
	_, _ = rand.Read(nonce[:])
	schemaName := "ut_oauth_identity_" + hex.EncodeToString(nonce[:])
	pgConfig.RuntimeParams["search_path"] = schemaName
	pool := stdlib.OpenDB(*pgConfig)
	t.Cleanup(func() { _ = pool.Close() })
	if _, err = pool.ExecContext(t.Context(), "CREATE SCHEMA "+schemaName); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if _, err := pool.Exec("DROP SCHEMA " + schemaName + " CASCADE"); err != nil {
			t.Errorf("drop disposable schema: %v", err)
		}
	})
	conn, err := pool.Conn(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	driver, err := migrationpostgres.WithConnection(t.Context(), conn, &migrationpostgres.Config{MigrationsTable: "p_schema_migrations"})
	if err != nil {
		_ = conn.Close()
		t.Fatal(err)
	}
	runner, err := migrate.NewWithDatabaseInstance("file://../../../scripts/migration/postgres", "postgres", driver)
	if err != nil {
		_ = driver.Close()
		t.Fatal(err)
	}
	t.Cleanup(func() { _, _ = runner.Close() })
	if err = runner.Up(); err != nil {
		t.Fatal(err)
	}
	db, err := gorm.Open(postgres.New(postgres.Config{Conn: pool}), &gorm.Config{
		NamingStrategy: schema.NamingStrategy{TablePrefix: "p_", SingularTable: true},
		Logger:         logger.Default.LogMode(logger.Silent),
	})
	if err != nil {
		t.Fatal(err)
	}
	return &accountSecurity{db: db}
}

func githubTestPasswordUser(t *testing.T, s *accountSecurity, username string) *ms.User {
	t.Helper()
	password, salt := encryptPasswordAndSalt("fixture-password")
	user := &ms.User{Model: &ms.Model{}, Username: username, Status: ms.UserStatusNormal, Password: password, Salt: salt}
	if err := s.db.Create(user).Error; err != nil {
		t.Fatal(err)
	}
	return user
}

func TestGitHubBindingUsesStableIdentityAndProtectsTheLocalAccount(t *testing.T) {
	s := newOAuthIdentityTest(t)
	ctx := t.Context()
	local := githubTestPasswordUser(t, s, "localuser")
	other := githubTestPasswordUser(t, s, "otheruser")
	identity := githubIdentity{ID: 1000, Login: local.Username}
	proof := securityProof{Password: "fixture-password"}
	if _, err := s.resolveOAuthUser(ctx, githubProvider, identity); !errors.Is(err, errGitHubNotLinked) {
		t.Fatalf("OAuth login matched an unlinked username: %v", err)
	}
	if err := s.confirmOAuthLink(ctx, githubProvider, local, securityProof{Password: "wrong"}); !errors.Is(err, errSecurityInvalid) {
		t.Fatalf("link intent accepted wrong password: %v", err)
	}
	if err := s.confirmOAuthLink(ctx, githubProvider, local, proof); err != nil {
		t.Fatal(err)
	}
	if err := s.bindOAuth(ctx, githubProvider, local.ID, "stale", identity); !errors.Is(err, errSecurityInvalid) {
		t.Fatalf("binding survived a stale session: %v", err)
	}
	if err := s.bindOAuth(ctx, githubProvider, local.ID, local.Salt, identity); err != nil {
		t.Fatal(err)
	}
	if err := s.bindOAuth(ctx, githubProvider, other.ID, other.Salt, identity); !errors.Is(err, errGitHubConflict) {
		t.Fatalf("same GitHub user linked to a second local account: %v", err)
	}
	if err := s.bindOAuth(ctx, githubProvider, local.ID, local.Salt, githubIdentity{ID: 1001, Login: "another"}); !errors.Is(err, errGitHubConflict) {
		t.Fatalf("second GitHub user linked to one local account: %v", err)
	}
	identity.Login = "renamed"
	if user, err := s.resolveOAuthUser(ctx, githubProvider, identity); err != nil || user.ID != local.ID {
		t.Fatalf("renamed GitHub account did not resolve by stable ID: id=%d err=%v", user.ID, err)
	}
	if status, err := s.githubLinkStatus(ctx, local); err != nil || !status.Linked || !status.CanUnlink || !status.HasPassword || status.Login != "renamed" {
		t.Fatalf("linked account status=%+v, err=%v", status, err)
	}
	if _, err := s.resolveOAuthUser(ctx, githubProvider, githubIdentity{ID: 999, Login: identity.Login}); !errors.Is(err, errGitHubNotLinked) {
		t.Fatalf("OAuth login accepted another GitHub user with the same display login: %v", err)
	}
	if err := s.db.Table("p_user").Where("id = ?", local.ID).Update("status", ms.UserStatusClosed).Error; err != nil {
		t.Fatal(err)
	}
	if _, err := s.resolveOAuthUser(ctx, githubProvider, identity); !errors.Is(err, errSecurityInvalid) {
		t.Fatalf("disabled user could log in: %v", err)
	}
	if err := s.db.Table("p_user").Where("id = ?", local.ID).Update("status", ms.UserStatusNormal).Error; err != nil {
		t.Fatal(err)
	}
	if err := s.db.Exec("INSERT INTO p_account_totp (user_id, encrypted_seed, last_step, recovery_hashes) VALUES (?, decode('01','hex'), 0, '[]')", local.ID).Error; err != nil {
		t.Fatal(err)
	}
	if _, err := s.oauthSignIn(ctx, githubProvider, identity); !errors.Is(err, errSecurityUnavailable) {
		t.Fatalf("GitHub first factor bypassed unavailable enrolled TOTP: %v", err)
	}
	if err := s.unlinkOAuth(ctx, githubProvider, local, proof); !errors.Is(err, errSecurityUnavailable) {
		t.Fatalf("unlink bypassed unavailable enrolled TOTP: %v", err)
	}
	if err := s.db.Exec("DELETE FROM p_account_totp WHERE user_id = ?", local.ID).Error; err != nil {
		t.Fatal(err)
	}
	if err := s.unlinkOAuth(ctx, githubProvider, local, proof); err != nil {
		t.Fatal(err)
	}
	if _, err := s.githubLinkStatus(ctx, local); !errors.Is(err, errSecurityInvalid) {
		t.Fatalf("unlink did not invalidate existing JWTs: %v", err)
	}
	if _, err := s.resolveOAuthUser(ctx, githubProvider, identity); !errors.Is(err, errGitHubNotLinked) {
		t.Fatalf("removed link remained usable: %v", err)
	}
}

func TestGitHubRegistrationIsAtomicAndCannotLoseItsOnlyCredential(t *testing.T) {
	s := newOAuthIdentityTest(t)
	ctx := t.Context()
	identity := githubIdentity{ID: 2000, Login: "localuser"}
	occupied := oauthUsername(githubProvider, identity.ID, 0)
	_ = githubTestPasswordUser(t, s, occupied)
	if user, err := s.createOAuthUser(ctx, githubProvider, identity, occupied, "fixture-avatar"); user != nil || err != nil {
		t.Fatalf("generated username collision overwrote account: user=%v err=%v", user, err)
	}
	var wg sync.WaitGroup
	var users [2]*ms.User
	var failures [2]error
	for i := range users {
		wg.Go(func() {
			users[i], failures[i] = s.createOAuthUser(ctx, githubProvider, identity, oauthUsername(githubProvider, identity.ID, i+1), "fixture-avatar")
		})
	}
	wg.Wait()
	var registered *ms.User
	for i, user := range users {
		if failures[i] == nil && user != nil && registered == nil {
			registered = user
		} else if !errors.Is(failures[i], errGitHubConflict) || user != nil {
			t.Fatalf("unexpected concurrent registration result %d: user=%v err=%v", i, user, failures[i])
		}
	}
	if registered == nil || registered.Password != "" || registered.Email != "" || registered.Phone != "" || registered.IsOperator {
		t.Fatalf("registration did not create a standard GitHub-only account: %v", registered)
	}
	var userCount int64
	if err := s.db.Model(&dbr.User{}).Count(&userCount).Error; err != nil || userCount != 2 {
		t.Fatalf("conflicting registration left an orphan account: count=%d err=%v", userCount, err)
	}
	if status, err := s.githubLinkStatus(ctx, registered); err != nil || !status.Linked || status.HasPassword || status.CanUnlink {
		t.Fatalf("GitHub-only account status=%+v, err=%v", status, err)
	}
	if err := s.unlinkOAuth(ctx, githubProvider, registered, securityProof{}); !errors.Is(err, errGitHubCannotUnlink) {
		t.Fatalf("GitHub-only user lost its only credential: %v", err)
	}
	if err := s.db.Table("p_user").Where("id = ?", registered.ID).Update("is_del", 1).Error; err != nil {
		t.Fatal(err)
	}
	if _, err := s.resolveOAuthUser(ctx, githubProvider, identity); !errors.Is(err, errSecurityInvalid) {
		t.Fatalf("deleted user could log in: %v", err)
	}
}
