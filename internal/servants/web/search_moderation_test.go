package web

import (
	"errors"
	"reflect"
	"testing"

	"github.com/BZYA-Community/WebsiteCore/internal/application/content"
	"github.com/BZYA-Community/WebsiteCore/internal/application/searchindex"
	"github.com/BZYA-Community/WebsiteCore/internal/core"
	"github.com/BZYA-Community/WebsiteCore/internal/core/ms"
	"github.com/BZYA-Community/WebsiteCore/internal/infra/events"
	model "github.com/BZYA-Community/WebsiteCore/internal/model/web"
	"github.com/BZYA-Community/WebsiteCore/internal/servants/base"
)

type moderationSearchWriter struct {
	core.TweetSearchService
	docs    []core.TsDocItem
	deleted []string
}

func (w *moderationSearchWriter) AddDocuments(data []core.TsDocItem, _ ...string) (bool, error) {
	w.docs = append(w.docs, data...)
	return true, nil
}

func (w *moderationSearchWriter) DeleteDocuments(identifiers []string) error {
	w.deleted = append(w.deleted, identifiers...)
	return nil
}

type moderationSearchStore struct {
	contents []*ms.PostContent
}

func (s *moderationSearchStore) ListSyncSearchTweets(int, int) ([]*ms.Post, int64, error) {
	return nil, 0, nil
}
func (s *moderationSearchStore) ListUnindexableSearchTweets(int, int) ([]*ms.Post, int64, error) {
	return nil, 0, nil
}
func (s *moderationSearchStore) MergePosts(posts []*ms.Post) ([]*ms.PostFormated, error) {
	result := make([]*ms.PostFormated, 0, len(posts))
	for _, post := range posts {
		result = append(result, post.Format())
	}
	return result, nil
}
func (s *moderationSearchStore) GetPostContentsByIDs(ids []int64) ([]*ms.PostContent, error) {
	var result []*ms.PostContent
	for _, content := range s.contents {
		for _, id := range ids {
			if content.PostID == id {
				result = append(result, content)
			}
		}
	}
	return result, nil
}

type moderationAuditData struct {
	core.DataService
	post    *ms.Post
	task    *ms.ReviewTask
	comment *ms.Comment
}

func (d *moderationAuditData) ReviewTaskForTarget(*ms.User, string, int64) (*ms.ReviewTask, error) {
	return d.task, nil
}
func (d *moderationAuditData) DecideReview(*ms.User, int64, int64, string, string) (*core.ReviewDecision, error) {
	return &core.ReviewDecision{Task: d.task, ParentID: d.post.ID}, nil
}
func (d *moderationAuditData) GetPostByID(int64) (*ms.Post, error)       { return d.post, nil }
func (d *moderationAuditData) GetCommentByID(int64) (*ms.Comment, error) { return d.comment, nil }
func (d *moderationAuditData) GetUserByID(id int64) (*ms.User, error) {
	return &ms.User{Model: &ms.Model{ID: id}, Username: "author"}, nil
}
func (d *moderationAuditData) GetUserByUsername(string) (*ms.User, error) {
	return nil, errors.New("no mention")
}
func (d *moderationAuditData) GetCommentContentsByIDs([]int64) ([]*ms.CommentContent, error) {
	return nil, nil
}

// moderationEventManager executes only search push events synchronously so the
// public audit path can be observed without unrelated notification/cache work.
type moderationEventManager struct {
	errs []error
}

func (*moderationEventManager) Start() {}
func (*moderationEventManager) Stop()  {}
func (m *moderationEventManager) OnEvent(event events.Event) {
	if event.Name() == "servants.base.pushPostToSearchEvent" {
		m.errs = append(m.errs, event.Action())
	}
}

func TestCommentDecisionRefreshesParentSearchThroughAuditAction(t *testing.T) {
	manager := &moderationEventManager{}
	previous := events.SetEventManager(manager)
	t.Cleanup(func() { events.SetEventManager(previous) })

	for _, tc := range []struct {
		name       string
		audit      ms.PostAuditT
		visibility ms.PostVisibleT
		wantDocs   int
		wantDelete bool
	}{
		{"approved public", ms.PostAuditApproved, ms.PostVisitPublic, 1, false},
		{"approved following", ms.PostAuditApproved, ms.PostVisitFollowing, 1, false},
		{"pending public", ms.PostAuditPending, ms.PostVisitPublic, 0, true},
		{"rejected public", ms.PostAuditRejected, ms.PostVisitPublic, 0, true},
		{"approved private", ms.PostAuditApproved, ms.PostVisitPrivate, 0, true},
		{"approved friend", ms.PostAuditApproved, ms.PostVisitFriend, 0, true},
		{"approved reserved", ms.PostAuditApproved, ms.PostVisibleT(70), 0, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			manager.errs = nil
			writer := &moderationSearchWriter{}
			store := &moderationSearchStore{contents: []*ms.PostContent{
				{Model: &ms.Model{ID: 1}, PostID: 42, Content: "body", Type: ms.ContentTypeText},
			}}
			task := &ms.ReviewTask{ID: 7, Kind: ms.ReviewComment, TargetID: 5, AuthorID: 3, Revision: 1}
			data := &moderationAuditData{
				post: &ms.Post{
					Model:       &ms.Model{ID: 42},
					UserID:      2,
					AuditStatus: tc.audit,
					Visibility:  tc.visibility,
				},
				task:    task,
				comment: &ms.Comment{Model: &ms.Model{ID: 5}, PostID: 42, UserID: 3, AuditStatus: ms.PostAuditApproved},
			}
			s := &auditSrv{DaoServant: &base.DaoServant{
				Ds:    data,
				Index: searchindex.New(store, writer, nil),
			}}
			actor := permissionUser(1, "content.review")
			if err := s.AuditCommentAction(&model.AdminAuditCommentReq{
				BaseInfo:    model.BaseInfo{User: actor},
				CommentType: 0,
				ID:          5,
				TaskID:      7,
				Revision:    1,
				Action:      "approve",
			}); err != nil {
				t.Fatal(err)
			}
			if len(manager.errs) != 1 || manager.errs[0] != nil {
				t.Fatalf("search event errors: %v", manager.errs)
			}
			if len(writer.docs) != tc.wantDocs {
				t.Fatalf("indexed docs = %+v, want %d", writer.docs, tc.wantDocs)
			}
			if tc.wantDelete {
				if !reflect.DeepEqual(writer.deleted, []string{"42"}) {
					t.Fatalf("stale document not removed: %v", writer.deleted)
				}
			} else if len(writer.deleted) != 0 {
				t.Fatalf("unexpected deletion: %v", writer.deleted)
			}
		})
	}
}

type timelineSearchService struct {
	core.TweetSearchService
	resp *core.QueryResp
}

func (s *timelineSearchService) Search(*ms.User, *core.QueryReq, int, int) (*core.QueryResp, error) {
	return s.resp, nil
}

type timelineData struct {
	core.DataService
	revamped []int64
}

func (d *timelineData) RevampPosts(posts []*ms.PostFormated) ([]*ms.PostFormated, error) {
	d.revamped = d.revamped[:0]
	for _, post := range posts {
		d.revamped = append(d.revamped, post.ID)
	}
	return posts, nil
}

func TestTimelineDropsUnapprovedAndInvisibleSearchHitsBeforeEnrichment(t *testing.T) {
	ds := &timelineData{}
	ts := &timelineSearchService{resp: &core.QueryResp{
		Total: 6,
		Items: []*ms.PostFormated{
			{ID: 1, UserID: 1, Visibility: ms.PostVisitPublic, AuditStatus: ms.PostAuditApproved},
			{ID: 2, UserID: 1, Visibility: ms.PostVisitPublic, AuditStatus: ms.PostAuditPending},
			{ID: 3, UserID: 1, Visibility: ms.PostVisitPrivate, AuditStatus: ms.PostAuditApproved},
			{ID: 4, UserID: 1, Visibility: ms.PostVisitFollowing, AuditStatus: ms.PostAuditApproved},
			{ID: 5, UserID: 1, Visibility: ms.PostVisitFriend, AuditStatus: ms.PostAuditApproved},
			{ID: 6, UserID: 1, Visibility: ms.PostVisibleT(70), AuditStatus: ms.PostAuditApproved},
		},
	}}
	s := &looseSrv{DaoServant: &base.DaoServant{Ds: ds, Ts: ts, Views: content.New(ds)}}
	resp, err := s.Timeline(&model.TimelineReq{
		BaseInfo: model.BaseInfo{},
		Query:    "marker",
		Type:     "search",
		Page:     1,
		PageSize: 10,
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(ds.revamped) != 1 || ds.revamped[0] != 1 {
		t.Fatalf("enriched ids = %v, want only approved visible post 1", ds.revamped)
	}
	items, ok := resp.Data.List.([]*ms.PostFormated)
	if !ok || len(items) != 1 || items[0].ID != 1 || items[0].AuditStatus != ms.PostAuditApproved {
		t.Fatalf("timeline items = %#v", resp.Data.List)
	}
	if resp.Data.Pager.TotalRows != 1 {
		t.Fatalf("total rows = %d, want 1", resp.Data.Pager.TotalRows)
	}
}
