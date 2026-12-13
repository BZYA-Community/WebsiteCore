package web

import (
	"context"
	"crypto/rand"
	"errors"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

func TestOpsCheckSQLInput(t *testing.T) {
	tests := []struct {
		name      string
		mode      string
		sql       string
		confirmed bool
		command   string
		allowed   bool
	}{
		{name: "read with nested comments", mode: "read", sql: " /* x /* nested */ y */ -- skipped\r\nselect ';'", command: "SELECT", allowed: true},
		{name: "only comments", mode: "read", sql: " /* unterminated"},
		{name: "effective read only", mode: "read", sql: "UPDATE table1 SET x=1", command: "UPDATE"},
		{name: "unsupported mode", mode: "auto", sql: "SELECT 1"},
		{name: "unconfirmed write", mode: "write", sql: "ALTER TABLE a ADD b int"},
		{name: "table edit", mode: "write", sql: "ALTER /* note */ TABLE a ADD b int", confirmed: true, command: "ALTER", allowed: true},
		{name: "index", mode: "write", sql: "CREATE UNIQUE INDEX a ON b(c)", confirmed: true, command: "CREATE", allowed: true},
		{name: "non-table alteration", mode: "write", sql: "ALTER ROLE a", confirmed: true, command: "ALTER"},
		{name: "session control", mode: "write", sql: "SET ROLE a", confirmed: true},
		{name: "unterminated SQL text", mode: "read", sql: "SELECT \x00"},
		{name: "size bound", mode: "read", sql: "SELECT '" + strings.Repeat("a", opsSQLMaxStatement) + "'"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			command, allowed := checkOpsSQLInput(opsSQLInput{Mode: test.mode, Statement: test.sql, Confirmed: test.confirmed})
			if allowed != test.allowed || test.command != "" && command != test.command {
				t.Errorf("got command %q, allowed %v", command, allowed)
			}
		})
	}
}

func TestOpsSQLErrorDoesNotExposeDatabaseText(t *testing.T) {
	err := &pgconn.PgError{Code: "42601", Position: 6, Message: "private query", Detail: "private row"}
	out := describeOpsSQLError(err)
	if len(out) != 3 || out["sqlstate"] != "42601" || out["position"] != int32(6) {
		t.Fatal("expected only safe PostgreSQL diagnostics")
	}
}

// Run with a role authorized to create and edit tables in a disposable schema.
func TestOpsSQLPostgres(t *testing.T) {
	dsn := os.Getenv("WEBSITECORE_OPS_TEST_POSTGRES")
	if dsn == "" {
		t.Skip("disposable PostgreSQL DSN is not configured")
	}
	config, err := pgx.ParseConfig(dsn)
	if err != nil {
		t.Fatal("cannot parse disposable PostgreSQL DSN")
	}
	config.DefaultQueryExecMode = pgx.QueryExecModeExec
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	table := pgx.Identifier{"ops_bvt_" + strings.ToLower(rand.Text())}.Sanitize()
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()
		conn, err := pgx.ConnectConfig(ctx, config.Copy())
		if err != nil {
			t.Error("failed to connect for SQL workbench cleanup")
			return
		}
		defer conn.Close(ctx)
		if _, err := conn.Exec(ctx, "DROP TABLE IF EXISTS "+table); err != nil {
			t.Error("failed to remove the disposable SQL workbench fixture")
		}
	})
	run := func(mode, statement string) (opsSQLResult, error) {
		return runOpsSQL(ctx, config, "websitecore_runtime_test", opsSQLInput{
			Mode: mode, Statement: statement, Confirmed: mode == "write",
		})
	}
	mustRun := func(mode, statement string) opsSQLResult {
		t.Helper()
		result, err := run(mode, statement)
		if err != nil {
			t.Fatalf("SQL workbench reported %v", describeOpsSQLError(err))
		}
		return result
	}
	mustRun("write", "CREATE TABLE "+table+" (body text)")
	mustRun("write", "ALTER TABLE "+table+" ADD COLUMN extra integer")
	inserted := mustRun("write", "INSERT INTO "+table+" (body) VALUES ('a;b') RETURNING body, extra")
	if inserted.RowsAffected != 1 || len(inserted.Rows) != 1 || inserted.Rows[0][0] == nil ||
		*inserted.Rows[0][0] != "a;b" || inserted.Rows[0][1] != nil {
		t.Fatalf("unexpected insert result: %+v", inserted)
	}
	if _, err = run("read", "WITH changed AS (DELETE FROM "+table+" RETURNING body) SELECT * FROM changed"); err == nil {
		t.Fatal("read mode unexpectedly accepted a data change")
	}
	if _, err = run("write", "DELETE FROM "+table+"; SELECT 1"); err == nil {
		t.Fatal("prepared execution accepted two statements")
	}
	rows := mustRun("read", "SELECT body FROM "+table)
	if len(rows.Rows) != 1 {
		t.Fatal("failed executions changed the table")
	}
	blocker, err := pgx.ConnectConfig(ctx, config.Copy())
	if err != nil {
		t.Fatal("cannot open a competing database connection")
	}
	defer blocker.Close(ctx)
	locked, err := blocker.Begin(ctx)
	if err != nil {
		t.Fatal("cannot start the competing transaction")
	}
	defer locked.Rollback(ctx)
	if _, err := locked.Exec(ctx, "UPDATE "+table+" SET extra = 7"); err != nil {
		t.Fatal("cannot lock the workbench fixture row")
	}
	_, err = run("write", "UPDATE "+table+" SET extra = 8")
	var conflict *pgconn.PgError
	if !errors.As(err, &conflict) || conflict.Code != "55P03" {
		t.Fatalf("competing write should time out on the row lock, got %v", describeOpsSQLError(err))
	}
	if err := locked.Rollback(ctx); err != nil {
		t.Fatal("cannot release the workbench fixture lock")
	}
	rolledBack := mustRun("read", "SELECT extra FROM "+table)
	if len(rolledBack.Rows) != 1 || rolledBack.Rows[0][0] != nil {
		t.Fatal("competing or rolled-back write changed the existing row")
	}
	if retried := mustRun("write", "UPDATE "+table+" SET extra = 8"); retried.RowsAffected != 1 {
		t.Fatal("retry after resolving a conflicting lock did not update the row")
	}
	capped := mustRun("read", "SELECT generate_series(1, 201) AS num")
	if len(capped.Rows) != opsSQLMaxRows || !capped.Truncated {
		t.Fatalf("expected bounded results, got %d rows, truncated=%t", len(capped.Rows), capped.Truncated)
	}
	_, err = runOpsSQL(ctx, config, config.User, opsSQLInput{Mode: "read", Statement: "SELECT 1"})
	if !errors.Is(err, errOpsRole) {
		t.Fatal("workbench accepted the runtime PostgreSQL role")
	}
}
