package web

// This test-only driver runs the actual Gin routes over httptest. Browser
// requests and test controls travel on a pipe, never on a listening port.
import (
	"bufio"
	"bytes"
	"context"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/BZYA-Community/WebsiteCore/internal/conf"
	"github.com/BZYA-Community/WebsiteCore/internal/infra/events"
	"github.com/BZYA-Community/WebsiteCore/internal/moderation"
	"github.com/BZYA-Community/WebsiteCore/internal/servants/base"
	"github.com/BZYA-Community/WebsiteCore/internal/servants/localoss"
	"github.com/gin-gonic/gin"
	"github.com/golang-migrate/migrate/v4"
	migrationpostgres "github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"
	"github.com/sirupsen/logrus"
	"gorm.io/gorm"
)

type smokeTransport struct {
	verdict string
	calls   int
	images  int
}

func (p *smokeTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	if req.Method != "POST" || req.URL.String() != "https://review.invalid/v1/chat/completions" {
		return nil, errors.New("external HTTP disabled during smoke tests")
	}
	defer req.Body.Close()
	var request struct {
		Model    string
		Messages []struct {
			Role    string
			Content json.RawMessage
		}
	}
	if err := json.NewDecoder(req.Body).Decode(&request); err != nil || request.Model != "fixture" || len(request.Messages) != 2 || request.Messages[1].Role != "user" {
		return nil, errors.New("review request missing evidence")
	}
	p.calls++
	p.images += bytes.Count(request.Messages[1].Content, []byte(`"url":"data:image/`))
	if len(request.Messages[1].Content) < 8 {
		return nil, errors.New("empty evidence")
	}
	result := `{"action":"approve","category":"none"}`
	status := 200
	switch p.verdict {
	case "approve":
	case "reject":
		result = `{"action":"reject","category":"privacy"}`
	case "uncertain":
		result = `{"action":"uncertain","category":"none"}`
	case "malformed":
		result = `{"action":"approve","category":"none","unexpected":"invalid"}`
	default:
		status = 503
	}
	body, err := json.Marshal(map[string]any{"choices": []any{map[string]any{"finish_reason": "stop", "message": map[string]string{"content": result}}}})
	if err != nil {
		return nil, err
	}
	return &http.Response{StatusCode: status, Header: make(http.Header), Request: req, Body: io.NopCloser(bytes.NewReader(body))}, nil
}

// Isolated, hard-coded loopback services. Never consult a developer's config
// or accept a remote DSN or SQL. The optional live reviewer has a separate client.
func setupCommunitySmoke(t *testing.T, provider *smokeTransport) *gorm.DB {
	t.Helper()
	ctx := t.Context()
	dbname := os.Getenv("STARISLE_SMOKE_DB")
	password := os.Getenv("STARISLE_SMOKE_PG_PASSWORD")
	if !regexp.MustCompile(`^starisle_service_smoke_[a-z0-9_]+$`).MatchString(dbname) || !regexp.MustCompile(`^[^[:space:]'\\]+$`).MatchString(password) {
		t.Fatal("dedicated local smoke database required")
	}
	root, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	schemaName := "smoke_" + strings.ToLower(rand.Text())
	signingKey := rand.Text() + rand.Text()
	temp := t.TempDir()
	media := filepath.Join(temp, "media")
	t.Chdir(temp)
	old := http.DefaultTransport
	http.DefaultTransport = provider
	t.Cleanup(func() { http.DefaultTransport = old })
	gin.SetMode(gin.TestMode)
	// Merge only the built-in public defaults and an ephemeral configuration.
	cfg := `
Database:
  TablePrefix: p_
  LogLevel: silent
Redis:
  InitAddress: ["127.0.0.1:6379"]
  SelectDB: 15
  Password: ""
  Username: ""
  ConnWriteTimeout: 2
LocalOSS:
  SavePath: ./media
  Domain: starisle.test
  Bucket: smoke
  Secure: true
App:
  RunMode: release
JWT:
  Secret: ` + signingKey + `
  Expire: 3600
  Issuer: local-smoke
Audit:
  Enabled: true
  DeadlineHours: 24
ai_moderation:
  enabled: false
  publications: auto
  api_url: https://review.invalid/v1/chat/completions
  api_key: smoke-stub
  api_key_env: ""
  api_key_file: ""
  models: [fixture]
account_verify:
  mode: email
account_security:
  passkey_origin: https://starisle.test
  passkey_rp_id: starisle.test
write_captcha:
  provider: "off"
projects:
  enabled: true
courses:
  enabled: true
`
	if os.Getenv("STARISLE_SMOKE_IDENTITY_OWNER") == "1" {
		// The synthetic teacher is distinct from both operator and groupadmin.
		cfg += "Operator:\n  IdentityOwnerID: 103\n"
	}
	// Only this isolated test process can opt into the existing development
	// delivery stub. No SMS or email leaves the browser smoke.
	if mode := os.Getenv("STARISLE_SMOKE_CONTACT"); mode == "phone" || mode == "email" {
		cfg = strings.Replace(cfg, "RunMode: release", "RunMode: debug", 1)
		cfg = strings.Replace(cfg, "mode: email", "mode: "+mode+"\n  dev_skip_code: true", 1)
	}
	if os.Getenv("STARISLE_SMOKE_AUTH") == "1" {
		if os.Getenv("STARISLE_SMOKE_CONTACT") != "phone" {
			t.Fatal("isolated phone verification required")
		}
		// Generated per test, never read a site's authenticator key.
		key := make([]byte, 32)
		if _, err := rand.Read(key); err != nil {
			t.Fatal(err)
		}
		cfg = strings.Replace(cfg, "account_security:", "account_security:\n  totp_encryption_key: "+base64.StdEncoding.EncodeToString(key), 1)
	}
	if os.Getenv("STARISLE_SOCIAL_CHECK") == "1" {
		cfg = strings.Replace(cfg, "publications: auto", "publications: auto\n  conversations: true", 1)
	}
	if err := os.WriteFile("config.yaml", []byte(cfg), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := conf.Initial([]string{"LocalOSS", "DisableJobManager"}, true); err != nil {
		t.Fatal(err)
	}
	conf.LocalOSSSetting.SavePath = media
	// Replace the whole map; no fallback connection parameters are retained.
	*conf.PostgresSetting = map[string]string{"host": "127.0.0.1", "port": "5432", "user": "paopao", "dbname": dbname, "password": password, "sslmode": "disable", "schema": schemaName}
	logrus.SetLevel(logrus.ErrorLevel)
	db, err := conf.GormDB()
	if err != nil {
		t.Fatal("local PostgreSQL unavailable")
	}
	pool, err := db.DB()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = pool.Close() })
	if err := db.Exec("CREATE SCHEMA " + schemaName).Error; err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := db.Exec("DROP SCHEMA " + schemaName + " CASCADE").Error; err != nil {
			t.Error(err)
		}
	})
	var active string
	if err := db.Raw("SELECT current_schema()").Scan(&active).Error; err != nil || active != schemaName {
		t.Fatal("wrong local schema, refusing to migrate")
	}
	conn, err := pool.Conn(ctx)
	if err != nil {
		t.Fatal(err)
	}
	driver, err := migrationpostgres.WithConnection(ctx, conn, &migrationpostgres.Config{MigrationsTable: "p_schema_migrations"})
	if err != nil {
		t.Fatal(err)
	}
	t.Chdir(root)
	migration, err := migrate.NewWithDatabaseInstance("file://../../../scripts/migration/postgres", "postgres", driver)
	if err != nil {
		t.Fatal(err)
	}
	if err := migration.Up(); err != nil && !errors.Is(err, migrate.ErrNoChange) {
		t.Fatal(err)
	}
	if srcErr, dbErr := migration.Close(); srcErr != nil || dbErr != nil {
		t.Fatal("closing smoke migration")
	}
	t.Chdir(temp)
	cache, err := conf.RedisClient()
	if err != nil {
		t.Fatal("loopback Redis unavailable")
	}
	t.Cleanup(cache.Close)
	const key = "websitecore:local-smoke:owner"
	n, err := cache.Do(ctx, cache.B().Dbsize().Build()).AsInt64()
	if err != nil {
		t.Fatal("could not check local cache")
	}
	if n == 0 {
		if err := cache.Do(ctx, cache.B().Set().Key(key).Value(dbname).Nx().Build()).Error(); err != nil {
			t.Fatal("cannot reserve local Redis database")
		}
	}
	if name, err := cache.Do(ctx, cache.B().Get().Key(key).Build()).ToString(); err != nil || name != dbname {
		t.Fatal("Redis database is not the dedicated smoke cache")
	}
	events.Initial()
	events.StartEventManager()
	t.Cleanup(events.StopEventManager)
	return db
}

func smokeUsers(t *testing.T, db *gorm.DB) {
	t.Helper()
	password := os.Getenv("STARISLE_SMOKE_PASSWORD")
	if len(password) < 10 || len(password) > 16 {
		t.Fatal("ephemeral login password required")
	}
	hash, salt := encryptPasswordAndSalt(password)
	for i, name := range []string{"writer", "reader", "teacher", "reviewer", "siteadmin", "groupadmin", "operator", "restricted", "authoradmin", "observer", "memberadmin", "admin", "visitor", "member"} {
		user := map[string]any{"id": 101 + i, "username": name, "nickname": name, "email": name + "@example.invalid", "password": hash, "salt": salt, "is_operator": name == "operator", "status": 1}
		if name == "writer" || name == "reader" || name == "visitor" {
			user["email"] = ""
		}
		if os.Getenv("STARISLE_SMOKE_AUTH") == "1" && (name == "writer" || name == "reader" || name == "member") {
			// Redis rate limits outlive the temporary PostgreSQL schema. Give
			// each run distinct factor owners without relaxing those limits.
			user["id"] = gorm.Expr("'p_user'::regclass::oid::bigint * 100 + ?", i)
			user["phone"] = fmt.Sprintf("1380000%04d", 101+i)
		}
		if err := db.Table("p_user").Create(user).Error; err != nil {
			t.Fatal("could not seed temporary users")
		}
	}
	if err := db.Exec(`
 INSERT INTO p_identity_group(key,name) VALUES
 ('smoke_writer','Author'),('smoke_creator','Certified creator'),('smoke_review','Review'),('smoke_site','Site'),('smoke_group','Group'),('smoke_teacher','Teacher'),('smoke_exempt','Exempt'),('smoke_read','Member'),('smoke_observer','Observer'),('smoke_manager','Account admin');
 INSERT INTO p_identity_group_permission(group_id,permission)
 SELECT g.id, p.permission FROM p_identity_group g JOIN (VALUES
 ('smoke_writer','post.create'),('smoke_writer','column.publish'),('smoke_writer','content.upload'),
 ('smoke_read','message.initiate'), ('smoke_read','message.reply'),
 ('smoke_review','content.review'),('smoke_site','site.manage'),('smoke_group','identity.manage'),('smoke_teacher','course.manage_own'),('smoke_teacher','course.upload'),('smoke_teacher','content.upload'),('smoke_creator','creator.verified'),
 ('smoke_exempt','content.publish_unreviewed'),('smoke_read','course.view'),('smoke_read','course.catalog'),('smoke_read','post.view'),('smoke_read','comment.create'),('smoke_read','community.interact'),('smoke_read','profile.edit'),
 ('smoke_observer','audit.view_all'),('smoke_manager','user.manage')
 ) p(key,permission) ON g.key=p.key;
 INSERT INTO p_user_identity_group(user_id,group_id)
 SELECT u.id,g.id FROM p_user u CROSS JOIN p_identity_group g WHERE (u.id BETWEEN 101 AND 111 OR u.username IN ('writer','reader')) AND (
 g.key='smoke_read' OR (g.key='smoke_creator' AND u.username='writer') OR (g.key='smoke_writer' AND u.username IN ('writer','authoradmin')) OR
 (g.key='smoke_review' AND u.id IN (104,105,106,111)) OR (g.key='smoke_site' AND u.id=105)
 OR (g.key='smoke_group' AND u.id=106) OR (g.key='smoke_teacher' AND u.id=103)
 OR (g.key='smoke_exempt' AND u.id=109) OR (g.key='smoke_observer' AND u.id=110)
 OR (g.key='smoke_manager' AND u.id=111));
 INSERT INTO p_user_identity_group(user_id,group_id) SELECT 112,id FROM p_identity_group WHERE key='admin';
 UPDATE p_user SET status=2 WHERE id=108;
 INSERT INTO p_course_group(id,name) VALUES (801,'AI 工程');
 INSERT INTO p_course(id,teacher_id,group_id,title,intro) VALUES
 (901,103,801,'视觉模型评估','在独立测试集上比较不同的视觉模型。'),(902,109,801,'项目设计','设计可验证的目标。');
 INSERT INTO p_course_lesson(id,course_id,title,intro,sort) VALUES
 (911,901,'拆分数据集','测试集应独立于训练样本。',1),(912,902,'确定目标','先明确验证目标。',1);
 `).Error; err != nil {
		t.Fatal(err)
	}
}

const smokeClip = "attachment/course/lesson-smoke.webm"

func smokeVideo(t *testing.T, db *gorm.DB, clip []byte) {
	t.Helper()
	if len(clip) < 512 || len(clip) > 2<<20 || !bytes.HasPrefix(clip, []byte{0x1a, 0x45, 0xdf, 0xa3}) {
		t.Fatal("expected a small WebM test clip")
	}
	target := filepath.Join(conf.LocalOSSSetting.SavePath, "smoke", smokeClip)
	if err := os.MkdirAll(filepath.Dir(target), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(target, clip, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := db.Exec(`INSERT INTO p_course(id,teacher_id,group_id,title,intro) VALUES
	(903,103,801,'神经网络入门 · 视频测试','一盏夜灯，两个输入。');
	INSERT INTO p_course_lesson(id,course_id,title,intro,sort) VALUES
	(913,903,'沿着网络追踪一次预测','观察光线和行人信号怎样影响一盏夜灯。',1)`).Error; err != nil {
		t.Fatal(err)
	}
	// A pre-lesson catalog uses a single private recording and no checkpoint.
	if err := db.Exec(`INSERT INTO p_course(id,teacher_id,group_id,title,video_url)
	VALUES (904,103,801,'课程录像',?)`, smokeClip).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Exec(`INSERT INTO p_attachment(id,user_id,file_size,type,content,purpose,mime_type,verified,name)
	VALUES(923,103,?,2,?,'course_resource','video/webm',true,'lesson-smoke.webm')`, len(clip), smokeClip).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Exec(`INSERT INTO p_course_lesson_attachment(id,lesson_id,attachment_id,name,kind)
	VALUES(933,913,923,'播放短片 · 24 秒','resource')`).Error; err != nil {
		t.Fatal(err)
	}
}

type smokeRequest struct {
	Control string            `json:"control"`
	Verdict string            `json:"verdict"`
	Method  string            `json:"method"`
	URL     string            `json:"url"`
	Headers map[string]string `json:"headers"`
	Body    []byte            `json:"body"`
}

// The bridge has already received and bounded the entire body in memory.
// ResponseRecorder lacks the deadline methods used by the signed PUT handler.
type bufferedSmokeResponse struct{ *httptest.ResponseRecorder }

func (bufferedSmokeResponse) SetReadDeadline(at time.Time) error {
	if !at.IsZero() && time.Now().After(at) {
		return os.ErrDeadlineExceeded
	}
	return nil
}

func (w bufferedSmokeResponse) SetWriteDeadline(at time.Time) error {
	return w.SetReadDeadline(at)
}

func TestCommunityBrowserPipe(t *testing.T) {
	if os.Getenv("STARISLE_SMOKE") != "1" || os.Getenv("STARISLE_LOOPBACK") != "" {
		t.Skip("opt-in isolated browser smoke only")
	}
	provider := &smokeTransport{}
	db := setupCommunitySmoke(t, provider)
	smokeUsers(t, db)
	if conf.ContactVerificationDevBypass() {
		// A new schema gets its own signup ID so separate runs do not share
		// a Redis credential-rate bucket. Preserve the real rate limits.
		if err := db.Exec(`
 SELECT setval(pg_get_serial_sequence('p_user', 'id'), 'p_user'::regclass::oid::bigint);
 DELETE FROM p_identity_group_permission
 WHERE group_id=(SELECT id FROM p_identity_group WHERE key='guest') AND permission <> 'post.view';
 INSERT INTO p_identity_group_permission(group_id,permission)
 SELECT id,'message.initiate' FROM p_identity_group WHERE key='member' ON CONFLICT DO NOTHING;`).Error; err != nil {
			t.Fatal(err)
		}
	}
	engine := gin.New()
	_ = engine.SetTrustedProxies(nil)
	if os.Getenv("STARISLE_SMOKE_GITHUB") == "1" {
		if !conf.ContactVerificationDevBypass() || !conf.PhoneVerificationAvailable() {
			t.Fatal("GitHub browser fixture requires isolated phone verification")
		}
		routeWeb(engine, smokeGitHub)
	} else {
		RouteWeb(engine)
	}
	localoss.RouteLocalOSS(engine)
	// Drive the same worker synchronously so that each browser assertion can
	// observe the pending state and deterministically exercise provider failure.
	StopReviewJobs()
	workers := newAIReviewWorkers(context.Background(), moderation.NewReviewer(conf.AIModerationSetting), &auditSrv{DaoServant: base.NewDaoServant(), oss: _oss})
	workers.adoptPolicy()
	emit := func(v any) {
		b, err := json.Marshal(v)
		if err != nil {
			t.Fatal(err)
		}
		fmt.Printf("SMOKE %s\n", b)
	}
	emit(map[string]any{"ready": true, "review_mode": "fixture"})
	clientIP := "127.0.0.1:51001"
	if os.Getenv("STARISLE_SMOKE_AUTH") == "1" {
		var oid uint32
		if err := db.Raw("SELECT 'p_user'::regclass::oid").Scan(&oid).Error; err != nil {
			t.Fatal(err)
		}
		clientIP = fmt.Sprintf("127.%d.%d.%d:51001", oid>>16&255, oid>>8&255, oid&255)
	}
	reader := bufio.NewScanner(os.Stdin)
	reader.Buffer(make([]byte, 65536), 20<<20)
	for reader.Scan() {
		var r smokeRequest
		if err := json.Unmarshal(reader.Bytes(), &r); err != nil {
			t.Fatal("invalid bridge frame")
		}
		switch r.Control {
		case "lesson-clip":
			smokeVideo(t, db, r.Body)
			emit(map[string]bool{"ready": true})
		case "stop":
			emit(map[string]bool{"stopped": true})
			return
		case "waiting":
			var pending []struct {
				ID    int64  `json:"id"`
				Kind  string `json:"kind"`
				Retry int64  `json:"retry_at"`
			}
			if err := db.Table("p_review_task").Select("id,kind,ai_retry_on AS retry").Where("state='pending' AND ai_required").Order("ai_retry_on, id").Find(&pending).Error; err != nil {
				t.Fatal(err)
			}
			emit(map[string]any{"queue": pending})
		case "review":
			if r.Verdict == "retry" {
				if err := db.Exec("UPDATE p_review_task SET ai_retry_on=0 WHERE state='pending' AND ai_required AND ai_lease_token=''").Error; err != nil {
					t.Fatal(err)
				}
				r.Verdict = "approve"
			}
			before, images := provider.calls, provider.images
			provider.verdict = r.Verdict
			workers.run()
			var waiting int64
			if err := db.Table("p_review_task").Where("state='pending' AND ai_required").Count(&waiting).Error; err != nil {
				t.Fatal(err)
			}
			emit(map[string]any{"calls": provider.calls - before, "pending": waiting, "images": provider.images - images})
		case "":
			if !strings.HasPrefix(r.URL, "/v1/") && !(r.Method == "GET" && (strings.HasPrefix(r.URL, "/oss/smoke/public/") || strings.HasPrefix(r.URL, "/oss/smoke/"+smokeClip+"?") || (strings.HasPrefix(r.URL, "/oss/smoke/attachment/course/resources/") && strings.Contains(r.URL, "?")))) {
				t.Fatal("bridge only accepts API and designated local smoke objects")
			}
			origin := "https://starisle.test"
			req := httptest.NewRequest(r.Method, origin+r.URL, bytes.NewReader(r.Body))
			req.RemoteAddr = clientIP
			for key, value := range r.Headers {
				req.Header.Set(key, value)
			}
			res := httptest.NewRecorder()
			engine.ServeHTTP(bufferedSmokeResponse{res}, req)
			emit(map[string]any{"status": res.Code, "location": res.Header().Get("Location"), "cookie": res.Header().Get("Set-Cookie"), "type": res.Header().Get("Content-Type"), "cache": res.Header().Get("Cache-Control"), "range": res.Header().Get("Content-Range"), "accept": res.Header().Get("Accept-Ranges"), "disposition": res.Header().Get("Content-Disposition"), "body": res.Body.Bytes()})
		default:
			t.Fatal("unknown test control")
		}
	}
	if err := reader.Err(); err != nil {
		t.Fatal(err)
	}
}
