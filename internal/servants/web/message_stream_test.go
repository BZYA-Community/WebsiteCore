package web

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/BZYA-Community/WebsiteCore/internal/conf"
	"github.com/BZYA-Community/WebsiteCore/internal/core"
	"github.com/BZYA-Community/WebsiteCore/internal/core/ms"
	"github.com/BZYA-Community/WebsiteCore/pkg/app"
	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
	"github.com/jackc/pgx/v5"
)

type streamTestUsers struct {
	mu      sync.Mutex
	counts  map[int64]core.UnreadMessageCounts
	revoked map[int64]bool
}

func (db *streamTestUsers) GetUserByID(id int64) (*ms.User, error) {
	db.mu.Lock()
	defer db.mu.Unlock()
	if db.revoked[id] {
		return nil, errors.New("user no longer available")
	}
	return &ms.User{Model: &ms.Model{ID: id}, Status: ms.UserStatusNormal, IsOperator: true, Salt: "test"}, nil
}

func (*streamTestUsers) LoadUserIdentities(...*ms.User) error { return nil }

func (db *streamTestUsers) GetUnreadMessageCounts(id int64) (core.UnreadMessageCounts, error) {
	db.mu.Lock()
	defer db.mu.Unlock()
	return db.counts[id], nil
}

func (db *streamTestUsers) setCount(id, count, whispers int64) {
	db.mu.Lock()
	defer db.mu.Unlock()
	db.counts[id] = core.UnreadMessageCounts{Count: count, WhisperCount: whispers}
}

func TestMessageStreamSocket(t *testing.T) {
	oldJWT := conf.JWTSetting
	t.Cleanup(func() { conf.JWTSetting = oldJWT })
	conf.JWTSetting = nil
	if err := json.Unmarshal([]byte(`{"Secret":"websitecore-websocket-test"}`), &conf.JWTSetting); err != nil {
		t.Fatal(err)
	}
	conf.JWTSetting.Expire = time.Hour

	s := newMessageStream()
	s.setReady(true)
	store := &streamTestUsers{counts: make(map[int64]core.UnreadMessageCounts), revoked: make(map[int64]bool)}
	store.setCount(1, 2, 1)
	store.setCount(2, 8, 0)
	router := gin.New()
	router.GET("/v1/user/messages/stream", s.handler(store, nil))
	server := httptest.NewServer(router)
	t.Cleanup(server.Close)
	endpoint := "ws" + strings.TrimPrefix(server.URL, "http") + "/v1/user/messages/stream"

	if conn, response, err := websocket.DefaultDialer.Dial(endpoint, http.Header{"Origin": {"https://other.example"}}); err == nil {
		conn.Close()
		t.Fatal("cross-origin dial succeeded")
	} else if response == nil || response.StatusCode != http.StatusForbidden {
		t.Fatalf("cross-origin dial: response %v, err %v", response, err)
	}

	dial := func(token string) *websocket.Conn {
		t.Helper()
		conn, _, err := websocket.DefaultDialer.Dial(endpoint, http.Header{"Origin": {server.URL}})
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = conn.Close() })
		if err := conn.WriteJSON(map[string]string{"token": token}); err != nil {
			t.Fatal(err)
		}
		return conn
	}
	read := func(conn *websocket.Conn, wantCount, wantWhispers int64) {
		t.Helper()
		_ = conn.SetReadDeadline(time.Now().Add(3 * time.Second))
		var got core.UnreadMessageCounts
		if err := conn.ReadJSON(&got); err != nil || got.Count != wantCount || got.WhisperCount != wantWhispers {
			t.Fatalf("message stream snapshot got %+v, want %d total and %d whispers: %v", got, wantCount, wantWhispers, err)
		}
	}
	closed := func(conn *websocket.Conn, code int) {
		t.Helper()
		_ = conn.SetReadDeadline(time.Now().Add(3 * time.Second))
		if _, _, err := conn.ReadMessage(); !websocket.IsCloseError(err, code) {
			t.Fatalf("expected WebSocket close %d, got %v", code, err)
		}
	}
	token := func(id int64) string {
		t.Helper()
		user, _ := store.GetUserByID(id)
		raw, err := app.GenerateToken(user)
		if err != nil {
			t.Fatal(err)
		}
		return raw
	}
	closed(dial("invalid"), websocket.ClosePolicyViolation)
	first, second := dial(token(1)), dial(token(2))
	read(first, 2, 1)
	read(second, 8, 0)
	store.setCount(1, 1, 0)
	s.notify(1)
	read(first, 1, 0)
	// The second account must not see the first account's update.
	store.setCount(2, 9, 1)
	s.notify(2)
	read(second, 9, 1)

	s.setReady(false)
	closed(first, websocket.CloseTryAgainLater)
	closed(second, websocket.CloseTryAgainLater)
	closed(dial(token(1)), websocket.CloseTryAgainLater)
	s.setReady(true)
	store.setCount(1, 3, 2)
	reconnected := dial(token(1))
	read(reconnected, 3, 2)

	store.mu.Lock()
	store.revoked[1] = true
	store.mu.Unlock()
	s.notify(1)
	closed(reconnected, websocket.ClosePolicyViolation)
}

func TestMessageStreamOrigin(t *testing.T) {
	origins := []string{"https://split.example:444", "*"}
	for _, test := range []struct {
		origin string
		want   bool
	}{
		{"https://api.example", true},
		{"https://split.example:444", true},
		{"http://api.example", false},
		{"https://split.example", false},
		{"https://api.example/", false},
		{"https://api.example?", false},
		{"https://api.example.evil", false},
		{"https://callback@api.example", false},
		{"null", false},
		{"", false},
	} {
		r := &http.Request{Host: "api.example", Header: http.Header{"Origin": {test.origin}}}
		if got := allowedMessageStreamOrigin(r, origins); got != test.want {
			t.Errorf("origin %q: got %v; want %v", test.origin, got, test.want)
		}
	}
}

func TestPostgresMessageStreamMigration(t *testing.T) {
	dsn := os.Getenv("TEST_POSTGRES_DSN")
	if dsn == "" {
		t.Skip("TEST_POSTGRES_DSN not set")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	db, err := pgx.Connect(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close(context.Background())
	nonce := time.Now().UnixNano()
	schema := pgx.Identifier{fmt.Sprintf("message_stream_%d", nonce)}.Sanitize()
	mustExec := func(statement string, args ...any) {
		t.Helper()
		if _, err := db.Exec(ctx, statement, args...); err != nil {
			t.Fatal(err)
		}
	}
	mustExec("CREATE SCHEMA " + schema)
	defer func() { _, _ = db.Exec(context.Background(), "DROP SCHEMA "+schema+" CASCADE") }()
	mustExec("SET search_path TO " + schema)
	mustExec("CREATE TABLE p_message (id bigserial PRIMARY KEY, receiver_user_id bigint NOT NULL, sender_user_id bigint NOT NULL, type integer NOT NULL, is_read integer NOT NULL DEFAULT 0, is_del integer NOT NULL DEFAULT 0)")
	migrate := func(direction string) {
		t.Helper()
		name := filepath.Join("..", "..", "..", "scripts", "migration", "postgres", "0040_message_stream."+direction+".sql")
		sql, err := os.ReadFile(name)
		if err != nil {
			t.Fatal(err)
		}
		mustExec(string(sql))
	}
	migrate("up")

	stream := newMessageStream()
	listenCtx, stopListen := context.WithCancel(ctx)
	defer stopListen()
	go stream.listen(listenCtx, dsn)
	var recv, sender, outsider *messageSubscription
	for ctx.Err() == nil {
		sub, clean, ok := stream.subscribe(nonce)
		if ok {
			defer clean()
			recv = sub
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	if recv == nil {
		t.Fatal("listener did not become ready")
	}
	sender, cleanSender, _ := stream.subscribe(nonce + 1)
	defer cleanSender()
	outsider, cleanOutsider, _ := stream.subscribe(nonce + 2)
	defer cleanOutsider()
	expect := func(sub *messageSubscription, want bool) {
		t.Helper()
		delay := 100 * time.Millisecond
		if want {
			delay = 2 * time.Second
		}
		select {
		case <-sub.changed:
			if !want {
				t.Fatal("unexpected message invalidation")
			}
		case <-time.After(delay):
			if want {
				t.Fatal("notification timed out")
			}
		}
	}
	insert := "INSERT INTO p_message(receiver_user_id, sender_user_id, type) VALUES($1,$2,4)"
	tx, err := db.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := tx.Exec(ctx, insert, nonce, nonce+1); err != nil {
		t.Fatal(err)
	}
	expect(recv, false)
	if err := tx.Rollback(ctx); err != nil {
		t.Fatal(err)
	}
	expect(recv, false)
	mustExec(insert, nonce, nonce+1)
	expect(recv, true)
	expect(sender, true)
	expect(outsider, false)
	mustExec("UPDATE p_message SET is_read=1")
	expect(recv, true)
	expect(sender, true)
	mustExec("UPDATE p_message SET is_read=1")
	expect(recv, false)
	mustExec("INSERT INTO p_message(receiver_user_id, sender_user_id, type) VALUES($1,$2,99)", nonce, nonce+1)
	expect(recv, true)
	expect(sender, false)
	migrate("down")
	mustExec(insert, nonce, nonce+1)
	expect(recv, false)
	migrate("up")
	mustExec(insert, nonce, nonce+1)
	expect(recv, true)
	expect(sender, true)
}

func TestStreamOriginExplicitPort(t *testing.T) {
	host, _ := url.Parse("http://127.0.0.1:8008")
	req := &http.Request{Host: host.Host, Header: http.Header{"Origin": {host.String()}}}
	if !allowedMessageStreamOrigin(req, nil) {
		t.Fatal("loopback development should allow exact origin")
	}
}
