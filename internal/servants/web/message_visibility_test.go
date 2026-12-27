package web

import (
	"bytes"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/BZYA-Community/WebsiteCore/internal/application/content"
	"github.com/BZYA-Community/WebsiteCore/internal/conf"
	"github.com/BZYA-Community/WebsiteCore/internal/core"
	"github.com/BZYA-Community/WebsiteCore/internal/core/cs"
	"github.com/BZYA-Community/WebsiteCore/internal/core/ms"
	"github.com/BZYA-Community/WebsiteCore/internal/model/joint"
	"github.com/BZYA-Community/WebsiteCore/internal/servants/base"
	"github.com/gin-gonic/gin"
)

type messageViewData struct {
	core.DataService
	post     *ms.Post
	comment  *ms.Comment
	reply    *ms.CommentReply
	follows  bool
	assignee int64
}

func newMessageViewData() *messageViewData {
	return &messageViewData{
		post:    &ms.Post{Model: &ms.Model{ID: 10}, UserID: 1, Visibility: ms.PostVisitPublic, AuditStatus: ms.PostAuditApproved},
		comment: &ms.Comment{Model: &ms.Model{ID: 11}, PostID: 10, UserID: 2, AuditStatus: ms.PostAuditApproved, IP: "192.0.2.1"},
		reply:   &ms.CommentReply{Model: &ms.Model{ID: 12}, CommentID: 11, UserID: 3, AuditStatus: ms.PostAuditApproved, Content: "reply body", IP: "192.0.2.2"},
	}
}

func (d *messageViewData) GetMessages(id int64, _ cs.MessageStyle, limit, offset int) ([]*ms.MessageFormated, int64, error) {
	if id != 20 || limit != 2 || offset != 2 {
		return nil, 0, errors.New("unexpected recipient or page")
	}
	return []*ms.MessageFormated{
		(&ms.Message{Model: &ms.Model{ID: 2}, ReceiverUserID: id, SenderUserID: 1, Type: ms.MsgTypePost, PostID: 10}).Format(),
		(&ms.Message{Model: &ms.Model{ID: 1}, ReceiverUserID: id, SenderUserID: 3, Type: ms.MsgTypeReply, PostID: 10, CommentID: 11, ReplyID: 12}).Format(),
	}, 4, nil
}

func (*messageViewData) GetUsersByIDs([]int64) ([]*ms.User, error) { return nil, nil }
func (d *messageViewData) CurrentFollows(viewer int64, _ []int64) (map[int64]bool, error) {
	return map[int64]bool{1: viewer == 20 && d.follows}, nil
}
func (d *messageViewData) GetPostsByIDs([]int64) ([]*ms.Post, error) {
	return []*ms.Post{d.post}, nil
}
func (*messageViewData) GetPostContentsByIDs([]int64) ([]*ms.PostContent, error) {
	return []*ms.PostContent{{Model: &ms.Model{ID: 13}, PostID: 10, Type: ms.ContentTypeText, Content: "post body"}}, nil
}
func (d *messageViewData) GetCommentsByIDs([]int64) ([]*ms.Comment, error) {
	return []*ms.Comment{d.comment}, nil
}
func (d *messageViewData) GetRepliesByIDs([]int64) ([]*ms.CommentReply, error) {
	return []*ms.CommentReply{d.reply}, nil
}
func (d *messageViewData) AssignedPostIDs(viewer *ms.User, _ []int64) (map[int64]bool, error) {
	if viewer.ID == d.assignee {
		return map[int64]bool{d.post.ID: true}, nil
	}
	return nil, nil
}

type messagePageCache struct {
	core.WebCache
	page []byte
}

func (c *messagePageCache) Get(key string) ([]byte, error) {
	if c.page == nil {
		return nil, errors.New("cache unavailable")
	}
	if key == conf.PrefixMessages+"20:system:2:2:avatars:initial" {
		return c.page, nil
	}
	return []byte("initial"), nil
}

func TestGetMessagesRechecksContent(t *testing.T) {
	previous := conf.AppSetting
	t.Cleanup(func() { conf.AppSetting = previous })
	conf.AppSetting = nil
	if err := json.Unmarshal([]byte(`{"MaxPageSize":100}`), &conf.AppSetting); err != nil {
		t.Fatal(err)
	}

	viewer := permissionUser(20, "profile.edit", "post.view")
	d := newMessageViewData()
	cache := &messagePageCache{}
	s := &coreSrv{
		DaoServant:     &base.DaoServant{BaseServant: base.NewBaseServant(), Ds: d, Views: content.New(d)},
		wc:             cache,
		prefixMessages: conf.PrefixMessages,
	}
	router := gin.New()
	router.Use(func(c *gin.Context) {
		c.Set("USER", viewer)
		c.Set("UID", viewer.ID)
	})
	registerRouteGroup(router, protectedGroup("core", nil, coreRoutes(s)))

	read := func(style string, visible bool) []byte {
		t.Helper()
		w := httptest.NewRecorder()
		router.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/v1/user/messages?page=2&page_size=2&style="+style, nil))
		if w.Code != http.StatusOK || w.Header().Get("Cache-Control") != "private, no-store" {
			t.Errorf("unexpected response: %d, headers %v", w.Code, w.Header())
		}
		body := w.Body.Bytes()
		var response struct {
			Data struct {
				List  []*ms.MessageFormated
				Pager joint.Pager
			}
		}
		if err := json.Unmarshal(body, &response); err != nil {
			t.Fatal(err)
		}
		items := response.Data.List
		if len(items) != 2 || response.Data.Pager.TotalRows != 4 || items[0].ID != 2 || items[1].ReplyID != 12 {
			t.Fatalf("unexpected message page: %s", body)
		}
		for _, item := range items {
			if (item.Post != nil) != visible {
				t.Errorf("message %d: post visible = %v, want %v", item.ID, item.Post != nil, visible)
			}
		}
		if (items[1].Comment != nil) != visible || (items[1].Reply != nil) != visible {
			t.Errorf("comment/reply visible = %v/%v, want both %v", items[1].Comment != nil, items[1].Reply != nil, visible)
		}
		if bytes.Contains(body, []byte("post body")) != visible || bytes.Contains(body, []byte("reply body")) != visible {
			t.Error("serialized bodies do not match access")
		}
		if bytes.Contains(body, []byte(`"ip":`)) || bytes.Contains(body, []byte("192.0.2.")) {
			t.Error("message includes a client IP")
		}
		return body
	}

	// A page rendered before the change must not bypass the current policy.
	cache.page = read("system", true)
	d.post.Visibility = ms.PostVisitPrivate
	read("system", false)
	cache.page = nil
	d.post.AuditStatus = ms.PostAuditRejected
	read("unread", false)
	d.post.Visibility, d.post.AuditStatus = ms.PostVisitPublic, ms.PostAuditPending
	read("all", false)
	viewer = permissionUser(20, "profile.edit", "post.view", "content.review")
	d.assignee = viewer.ID
	read("system", true)
	d.assignee = 99
	read("system", false)

	viewer = permissionUser(20, "profile.edit", "post.view")
	d.post.Visibility, d.post.AuditStatus = ms.PostVisitFollowing, ms.PostAuditApproved
	read("system", false)
	d.follows = true
	read("system", true)
	d.follows = false
	read("system", false)

	d.post.UserID, d.post.Visibility = viewer.ID, ms.PostVisitPrivate
	read("all", true)
	viewer = permissionUser(20, "profile.edit")
	read("all", false)
	viewer = permissionUser(20, "profile.edit", "post.view")
	d.post.IsDel = 1
	read("system", false)
}
