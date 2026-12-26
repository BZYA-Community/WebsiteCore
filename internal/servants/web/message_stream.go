package web

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/BZYA-Community/WebsiteCore/internal/authz"
	"github.com/BZYA-Community/WebsiteCore/internal/conf"
	"github.com/BZYA-Community/WebsiteCore/internal/core"
	"github.com/BZYA-Community/WebsiteCore/internal/core/ms"
	"github.com/BZYA-Community/WebsiteCore/pkg/app"
	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
	"github.com/jackc/pgx/v5"
	"github.com/sirupsen/logrus"
)

const messageStreamTopic = "websitecore_message_stream"

type messageSubscription struct {
	changed chan struct{}
	lost    chan struct{}
}

// messageStream is a fan-out of invalidations, not a source of message data.
// Subscription occurs before reading initial state, so a concurrent commit
// either appears in the snapshot or causes another snapshot after it.
type messageStream struct {
	mu     sync.Mutex
	ready  bool
	byUser map[int64]map[*messageSubscription]struct{}
	total  int
}

func newMessageStream() *messageStream {
	return &messageStream{byUser: make(map[int64]map[*messageSubscription]struct{})}
}

func (s *messageStream) setReady(ready bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.ready = ready
	if !ready {
		// Messages may have committed while LISTEN was disconnected. Close
		// subscriptions so the browsers reconnect and fetch fresh state.
		for _, users := range s.byUser {
			for subscriber := range users {
				close(subscriber.lost)
			}
		}
		s.byUser = make(map[int64]map[*messageSubscription]struct{})
		s.total = 0
	}
}

func (s *messageStream) subscribe(userID int64) (*messageSubscription, func(), bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.ready || s.total >= 4096 || len(s.byUser[userID]) >= 16 {
		return nil, nil, false
	}
	if s.byUser[userID] == nil {
		s.byUser[userID] = make(map[*messageSubscription]struct{})
	}
	sub := &messageSubscription{changed: make(chan struct{}, 1), lost: make(chan struct{})}
	s.byUser[userID][sub] = struct{}{}
	s.total++
	return sub, func() {
		s.mu.Lock()
		defer s.mu.Unlock()
		group := s.byUser[userID]
		if _, ok := group[sub]; !ok {
			return
		}
		delete(group, sub)
		s.total--
		if len(group) == 0 {
			delete(s.byUser, userID)
		}
	}, true
}

func (s *messageStream) notify(userID int64) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for subscriber := range s.byUser[userID] {
		select {
		case subscriber.changed <- struct{}{}:
		default: // A pending event already requires a fresh snapshot.
		}
	}
}

func (s *messageStream) listen(ctx context.Context, dsn string) {
	delay := time.Second
	for ctx.Err() == nil {
		err := s.listenOnce(ctx, dsn)
		if ctx.Err() != nil {
			return
		}
		// Log no connection parameters or database details.
		if err != nil {
			logrus.Warn("message stream database listener disconnected; reconnecting")
		}
		select {
		case <-ctx.Done():
			return
		case <-time.After(delay):
		}
		delay = min(delay*2, 15*time.Second)
	}
}

func (s *messageStream) listenOnce(ctx context.Context, dsn string) error {
	connect, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	db, err := pgx.Connect(connect, dsn)
	if err != nil {
		return err
	}
	defer func() {
		closeCtx, closeCancel := context.WithTimeout(context.Background(), time.Second)
		defer closeCancel()
		_ = db.Close(closeCtx)
	}()
	if _, err := db.Exec(connect, "LISTEN "+messageStreamTopic); err != nil {
		return err
	}
	s.setReady(true)
	defer s.setReady(false)
	for {
		// Bound the idle network wait: verify the connection on quiet sites.
		wait, stop := context.WithTimeout(ctx, 30*time.Second)
		n, err := db.WaitForNotification(wait)
		waitErr := wait.Err()
		stop()
		if err != nil {
			if ctx.Err() == nil && errors.Is(waitErr, context.DeadlineExceeded) && !db.IsClosed() {
				ping, stop := context.WithTimeout(ctx, 5*time.Second)
				pingErr := db.Ping(ping)
				stop()
				if pingErr == nil {
					continue
				}
				return pingErr
			}
			return err
		}
		if uid, err := strconv.ParseInt(n.Payload, 10, 64); err == nil && uid > 0 {
			s.notify(uid)
		}
	}
}

type messageStreamStore interface {
	GetUserByID(int64) (*ms.User, error)
	LoadUserIdentities(...*ms.User) error
	GetUnreadMessageCounts(int64) (core.UnreadMessageCounts, error)
}

func allowedMessageStreamOrigin(req *http.Request, origins []string) bool {
	if len(req.Header.Values("Origin")) != 1 {
		return false
	}
	o, err := url.Parse(req.Header.Get("Origin"))
	if err != nil || o.User != nil || o.Host == "" || o.Path != "" || o.RawQuery != "" ||
		o.ForceQuery || o.Fragment != "" ||
		(o.Scheme != "https" && !(o.Scheme == "http" && (o.Hostname() == "localhost" || o.Hostname() == "127.0.0.1" || o.Hostname() == "::1"))) {
		return false
	}
	if strings.EqualFold(o.Host, req.Host) {
		return true
	}
	// Explicit opt-in for split web/API deployments. Never honor forwarded
	// host headers or wildcard origins here.
	for _, allowed := range origins {
		if strings.EqualFold(o.Scheme+"://"+o.Host, strings.TrimSpace(allowed)) {
			return true
		}
	}
	return false
}

func (s *messageStream) handler(store messageStreamStore, origins []string) gin.HandlerFunc {
	upgrader := websocket.Upgrader{
		HandshakeTimeout: 3 * time.Second,
		CheckOrigin:      func(req *http.Request) bool { return allowedMessageStreamOrigin(req, origins) },
	}
	// Bound the pre-authentication sockets separately from subscriptions.
	authenticating := make(chan struct{}, 128)
	return func(c *gin.Context) {
		select {
		case authenticating <- struct{}{}:
		default:
			c.AbortWithStatus(http.StatusServiceUnavailable)
			return
		}
		releaseAuth := sync.OnceFunc(func() { <-authenticating })
		defer releaseAuth()
		conn, err := upgrader.Upgrade(c.Writer, c.Request, nil)
		if err != nil {
			return
		}
		defer conn.Close()
		closeWith := func(code int, reason string) {
			_ = conn.WriteControl(websocket.CloseMessage, websocket.FormatCloseMessage(code, reason),
				time.Now().Add(time.Second))
		}
		conn.SetReadLimit(4096)
		_ = conn.SetReadDeadline(time.Now().Add(5 * time.Second))
		var hello struct {
			Token string `json:"token"`
		}
		if err := conn.ReadJSON(&hello); err != nil {
			closeWith(websocket.ClosePolicyViolation, "authentication required")
			return
		}
		claims, err := app.ParseToken(hello.Token)
		if err != nil || claims.UID <= 0 {
			closeWith(websocket.ClosePolicyViolation, "authentication required")
			return
		}
		valid := func() bool {
			if claims.ExpiresAt == nil || !time.Now().Before(claims.ExpiresAt.Time) {
				return false
			}
			user, err := store.GetUserByID(claims.UID)
			return err == nil && user != nil && user.Model != nil &&
				user.ID == claims.UID && user.Status == ms.UserStatusNormal &&
				app.IssuerFrom(user.Salt) == claims.Issuer &&
				store.LoadUserIdentities(user) == nil && user.HasPermission(authz.ProfileEdit)
		}
		if !valid() {
			closeWith(websocket.ClosePolicyViolation, "authentication required")
			return
		}
		sub, cleanup, ok := s.subscribe(claims.UID)
		releaseAuth()
		if !ok {
			closeWith(websocket.CloseTryAgainLater, "message stream temporarily unavailable")
			return
		}
		defer cleanup()

		_ = conn.SetReadDeadline(time.Now().Add(45 * time.Second))
		conn.SetPongHandler(func(string) error {
			return conn.SetReadDeadline(time.Now().Add(45 * time.Second))
		})
		done := make(chan struct{})
		go func() {
			defer close(done)
			// After authentication, the protocol is server-push only. Reading
			// keeps control frames (including pongs and browser close) flowing.
			_, _, _ = conn.ReadMessage()
		}()
		push := func() bool {
			counts, err := store.GetUnreadMessageCounts(claims.UID)
			if err != nil {
				closeWith(websocket.CloseTryAgainLater, "message stream temporarily unavailable")
				return false
			}
			_ = conn.SetWriteDeadline(time.Now().Add(5 * time.Second))
			return conn.WriteJSON(counts) == nil
		}
		if !push() {
			return
		}
		ping := time.NewTicker(20 * time.Second)
		defer ping.Stop()
		expire := time.NewTimer(time.Until(claims.ExpiresAt.Time))
		defer expire.Stop()
		for {
			select {
			case <-done:
				return
			case <-sub.lost:
				closeWith(websocket.CloseTryAgainLater, "message stream temporarily unavailable")
				return
			case <-expire.C:
				closeWith(websocket.ClosePolicyViolation, "session expired")
				return
			case <-sub.changed:
				if !valid() {
					closeWith(websocket.ClosePolicyViolation, "authentication required")
					return
				}
				if !push() {
					return
				}
			case <-ping.C:
				if !valid() {
					closeWith(websocket.ClosePolicyViolation, "authentication required")
					return
				}
				if err := conn.WriteControl(websocket.PingMessage, nil, time.Now().Add(5*time.Second)); err != nil {
					return
				}
			}
		}
	}
}

var messageStreamOnce sync.Once
var messagesStream = newMessageStream()

func startMessageStreamListener() {
	messageStreamOnce.Do(func() {
		go messagesStream.listen(context.Background(), conf.PostgresSetting.Dsn())
	})
}

func messageStreamRouteGroups(store messageStreamStore) []routeGroup {
	var origins []string
	if conf.WebServerSetting != nil {
		origins = conf.WebServerSetting.MessageStreamOrigins
	}
	return []routeGroup{
		publicGroup("messageStream", []route{
			rawGet("/v1/user/messages/stream", messagesStream.handler(store, origins)),
		}),
	}
}
