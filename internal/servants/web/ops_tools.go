package web

import (
	"context"
	"errors"
	"slices"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/BZYA-Community/WebsiteCore/internal/conf"
	"github.com/BZYA-Community/WebsiteCore/internal/dao/cache"
	"github.com/BZYA-Community/WebsiteCore/internal/dao/jinzhu/dbr"
	"github.com/BZYA-Community/WebsiteCore/internal/servants/chain"
	"github.com/BZYA-Community/WebsiteCore/pkg/xerror"
	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/redis/rueidis"
	"gorm.io/gorm"
)

const (
	opsSQLMaxStatement = 16 << 10
	opsSQLMaxColumns   = 64
	opsSQLMaxRows      = 200
	opsSQLMaxBytes     = 256 << 10
)

var (
	errOpsRole       = errors.New("SQL operations require a separate restricted PostgreSQL role")
	errOpsSQLColumns = errors.New("SQL result has too many columns")
	errOpsSQLParams  = errors.New("SQL parameters are unsupported")
)

type opsTools struct {
	db           *gorm.DB
	redis        rueidis.Client
	sqlConfig    *pgx.ConnConfig
	appRole      string
	cacheRunning chan struct{}
	sqlRunning   chan struct{}
}

func newOpsTools(db *gorm.DB, redis rueidis.Client, settings *conf.OpsSQLConf) *opsTools {
	s := &opsTools{
		db: db, redis: redis,
		cacheRunning: make(chan struct{}, 1), sqlRunning: make(chan struct{}, 1),
	}
	if pg := conf.PostgresSetting; pg != nil {
		if cfg, err := pgx.ParseConfig(pg.Dsn()); err == nil {
			s.appRole = cfg.User
		}
	}
	if settings != nil && strings.TrimSpace(settings.DSN) != "" {
		if cfg, err := pgx.ParseConfig(settings.DSN); err == nil && cfg.User != s.appRole {
			cfg.DefaultQueryExecMode = pgx.QueryExecModeExec
			cfg.RuntimeParams["application_name"] = "websitecore-ops-sql"
			s.sqlConfig = cfg
		}
	}
	return s
}

func opsToolsRouteGroups(s *opsTools) []routeGroup {
	if s == nil {
		return nil
	}
	return []routeGroup{
		protectedGroup("opsTools", func() gin.HandlersChain {
			return gin.HandlersChain{chain.JWT()}
		}, []route{
			rawGet("/v1/admin/ops", securityHandler(s.status)),
			rawPost("/v1/admin/ops/cache/refresh", securityHandler(s.refreshCache)),
			rawPost("/v1/admin/ops/sql", securityHandler(s.runSQL)),
		}),
	}
}

func (s *opsTools) status(c *gin.Context) (any, error) {
	return gin.H{"sql_enabled": s.sqlConfig != nil}, nil
}

func (s *opsTools) refreshCache(c *gin.Context) (any, error) {
	select {
	case s.cacheRunning <- struct{}{}:
		defer func() { <-s.cacheRunning }()
	default:
		return nil, xerror.TooManyRequests
	}
	ctx, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)
	defer cancel()
	actor := currentSecurityUser(c).ID
	if err := dbr.AppendOperationLog(s.db.WithContext(ctx), actor, "ops_cache_started", "redis", 0, nil, nil); err != nil {
		return nil, xerror.ServerError
	}
	count, err := cache.RefreshDerivedRedis(ctx, s.redis)
	s.logOutcome(ctx, actor, "ops_cache_finished", "redis", gin.H{"keys_removed": count, "ok": err == nil})
	// A failed scan can leave part of the cache refreshed. Include the count
	// so the operator can tell how much work completed before retrying.
	return gin.H{"keys_removed": count, "ok": err == nil}, nil
}

func (s *opsTools) logOutcome(ctx context.Context, actor int64, action string, entity string, outcome gin.H) {
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), time.Second)
	defer cancel()
	// The operation was already recorded before it could take effect.
	_ = dbr.AppendOperationLog(s.db.WithContext(ctx), actor, action, entity, 0, nil, outcome)
}

type opsSQLInput struct {
	Mode      string `json:"mode"`
	Statement string `json:"statement"`
	Confirmed bool   `json:"confirmed"`
}

type opsSQLResult struct {
	Columns      []string    `json:"columns"`
	Rows         [][]*string `json:"rows"`
	RowsAffected int64       `json:"rows_affected"`
	Truncated    bool        `json:"truncated"`
}

func (s *opsTools) runSQL(c *gin.Context) (any, error) {
	if s.sqlConfig == nil {
		return gin.H{"error": "unavailable"}, nil
	}
	var input opsSQLInput
	if err := c.ShouldBindJSON(&input); err != nil {
		return nil, xerror.InvalidParams
	}
	keyword, accepted := checkOpsSQLInput(input)
	if !accepted {
		return gin.H{"error": "statement"}, nil
	}
	select {
	case s.sqlRunning <- struct{}{}:
		defer func() { <-s.sqlRunning }()
	default:
		return nil, xerror.TooManyRequests
	}
	ctx, cancel := context.WithTimeout(c.Request.Context(), 7*time.Second)
	defer cancel()
	actor := currentSecurityUser(c).ID
	audit := gin.H{"mode": input.Mode, "command": keyword}
	if err := dbr.AppendOperationLog(s.db.WithContext(ctx), actor, "ops_sql_started", "postgres", 0, nil, audit); err != nil {
		return nil, xerror.ServerError
	}
	result, err := runOpsSQL(ctx, s.sqlConfig, s.appRole, input)
	audit["ok"] = err == nil
	if err != nil {
		failure := describeOpsSQLError(err)
		if failure["sqlstate"] != nil {
			audit["sqlstate"] = failure["sqlstate"]
		}
		s.logOutcome(ctx, actor, "ops_sql_finished", "postgres", audit)
		return failure, nil
	}
	audit["rows_affected"] = result.RowsAffected
	s.logOutcome(ctx, actor, "ops_sql_finished", "postgres", audit)
	return result, nil
}

func describeOpsSQLError(err error) gin.H {
	var pgErr *pgconn.PgError
	switch {
	case errors.Is(err, errOpsRole):
		return gin.H{"error": "role"}
	case errors.Is(err, errOpsSQLColumns):
		return gin.H{"error": "columns"}
	case errors.Is(err, errOpsSQLParams):
		return gin.H{"error": "parameters"}
	case errors.Is(err, context.DeadlineExceeded), errors.Is(err, context.Canceled):
		return gin.H{"error": "timeout"}
	case errors.As(err, &pgErr):
		// PostgreSQL error messages can contain values from the queried table.
		return gin.H{"error": "postgres", "sqlstate": pgErr.Code, "position": pgErr.Position}
	default:
		return gin.H{"error": "unavailable"}
	}
}

func runOpsSQL(ctx context.Context, cfg *pgx.ConnConfig, appRole string, input opsSQLInput) (opsSQLResult, error) {
	result := opsSQLResult{Columns: []string{}, Rows: [][]*string{}}
	conn, err := pgx.ConnectConfig(ctx, cfg.Copy())
	if err != nil {
		return result, err
	}
	defer func() {
		ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), time.Second)
		defer cancel()
		_ = conn.Close(ctx)
	}()
	options := pgx.TxOptions{AccessMode: pgx.ReadOnly}
	if input.Mode == "write" {
		options.AccessMode = pgx.ReadWrite
	}
	tx, err := conn.BeginTx(ctx, options)
	if err != nil {
		return result, err
	}
	// Closing the dedicated connection rolls back any unfinished transaction.
	for _, setting := range []string{
		"SET LOCAL statement_timeout = '5s'",
		"SET LOCAL lock_timeout = '1s'",
		"SET LOCAL idle_in_transaction_session_timeout = '6s'",
	} {
		if _, err = tx.Exec(ctx, setting); err != nil {
			return result, err
		}
	}
	var privileged bool
	err = tx.QueryRow(ctx, `
		SELECT EXISTS (
			SELECT 1 FROM pg_catalog.pg_roles AS role
			WHERE pg_catalog.pg_has_role(current_user, role.oid, 'MEMBER') AND
				(rolsuper OR rolcreaterole OR rolcreatedb OR rolreplication OR rolbypassrls
				 OR rolname = $1
				 OR rolname IN ('pg_database_owner', 'pg_read_all_data', 'pg_write_all_data',
				                'pg_read_server_files', 'pg_write_server_files', 'pg_execute_server_program',
				                'pg_create_subscription', 'pg_signal_backend', 'pg_checkpoint'))
		)`, appRole).Scan(&privileged)
	if err != nil {
		return result, err
	}
	if privileged {
		return result, errOpsRole
	}

	// PostgreSQL's extended protocol parses the complete statement before
	// executing anything. It disallows multiple statements in a Parse message.
	const name = "websitecore_ops_statement"
	description, err := tx.Prepare(ctx, name, input.Statement)
	if err != nil {
		return result, err
	}
	if len(description.Fields) > opsSQLMaxColumns {
		return result, errOpsSQLColumns
	}
	if len(description.ParamOIDs) != 0 {
		return result, errOpsSQLParams
	}
	size := 0
	for _, field := range description.Fields {
		result.Columns = append(result.Columns, field.Name)
		size += len(field.Name)
	}
	rows, err := tx.Query(ctx, name, pgx.QueryResultFormats{0})
	if err != nil {
		return result, err
	}
	for rows.Next() {
		values := rows.RawValues()
		rowSize := 0
		for _, value := range values {
			rowSize += len(value) + 4
		}
		if len(result.Rows) >= opsSQLMaxRows || size+rowSize > opsSQLMaxBytes {
			result.Truncated = true
			break
		}
		row := make([]*string, len(values))
		for i, value := range values {
			if value != nil {
				text := string(value)
				row[i] = &text
			}
		}
		result.Rows = append(result.Rows, row)
		size += rowSize
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return opsSQLResult{}, err
	}
	result.RowsAffected = rows.CommandTag().RowsAffected()
	if err := tx.Commit(ctx); err != nil {
		return opsSQLResult{}, err
	}
	return result, nil
}

func checkOpsSQLInput(input opsSQLInput) (string, bool) {
	statement := strings.TrimSpace(input.Statement)
	if len(statement) == 0 || len(input.Statement) > opsSQLMaxStatement ||
		!utf8.ValidString(statement) || strings.ContainsRune(statement, 0) {
		return "", false
	}
	first, rest := nextOpsSQLKeyword(statement)
	if input.Mode == "read" {
		return first, slices.Contains([]string{"SELECT", "WITH", "VALUES", "TABLE", "SHOW", "EXPLAIN"}, first)
	}
	if input.Mode != "write" || !input.Confirmed {
		return "", false
	}
	second, rest := nextOpsSQLKeyword(rest)
	switch first {
	case "INSERT", "UPDATE", "DELETE", "MERGE", "WITH":
		return first, true
	case "ALTER":
		return first, second == "TABLE" || second == "INDEX"
	case "CREATE":
		if second == "UNIQUE" {
			second, _ = nextOpsSQLKeyword(rest)
			return first, second == "INDEX"
		}
		return first, second == "TABLE" || second == "INDEX"
	default:
		return "", false
	}
}

func nextOpsSQLKeyword(statement string) (string, string) {
	for {
		statement = strings.TrimLeftFunc(statement, unicode.IsSpace)
		if strings.HasPrefix(statement, "--") {
			index := strings.IndexAny(statement, "\r\n")
			if index < 0 {
				return "", ""
			}
			statement = statement[index+1:]
		} else if strings.HasPrefix(statement, "/*") {
			depth := 1
			statement = statement[2:]
			for depth > 0 && len(statement) > 0 {
				switch {
				case strings.HasPrefix(statement, "/*"):
					depth++
					statement = statement[2:]
				case strings.HasPrefix(statement, "*/"):
					depth--
					statement = statement[2:]
				default:
					statement = statement[1:]
				}
			}
		} else {
			break
		}
	}
	var n int
	for n < len(statement) {
		b := statement[n]
		if !(b >= 'a' && b <= 'z' || b >= 'A' && b <= 'Z' || b >= '0' && b <= '9' || b == '_' || b == '$' || b >= utf8.RuneSelf) {
			break
		}
		n++
	}
	return strings.ToUpper(statement[:n]), statement[n:]
}
