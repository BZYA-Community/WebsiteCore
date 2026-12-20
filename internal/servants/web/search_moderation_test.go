package web

import (
	"testing"

	"github.com/BZYA-Community/WebsiteCore/internal/application/content"
	"github.com/BZYA-Community/WebsiteCore/internal/application/searchindex"
	"github.com/BZYA-Community/WebsiteCore/internal/core"
	"github.com/BZYA-Community/WebsiteCore/internal/core/ms"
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

func TestCommentDecisionRemovesUnapprovedParentFromSearch(t *testing.T) {
	for _, tc := range []struct {
		name       string
		audit      ms.PostAuditT
		visibility ms.PostVisibleT
	}{
		{"pending public", ms.PostAuditPending, ms.PostVisitPublic},
		{"rejected public", ms.PostAuditRejected, ms.PostVisitPublic},
		{"approved private", ms.PostAuditApproved, ms.PostVisitPrivate},
		{"approved hidden", ms.PostAuditApproved, ms.PostVisibleT(40)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			writer := &moderationSearchWriter{}
			s := &auditSrv{DaoServant: &base.DaoServant{Index: searchindex.New(nil, writer, nil)}}
			s.syncCommentParentSearch(&ms.Post{
				Model:       &ms.Model{ID: 42},
				AuditStatus: tc.audit,
				Visibility:  tc.visibility,
			})
			if len(writer.docs) != 0 {
				t.Fatalf("unapproved parent was indexed: %+v", writer.docs)
			}
			if len(writer.deleted) != 1 || writer.deleted[0] != "42" {
				t.Fatalf("stale parent document was not removed: %v", writer.deleted)
			}
		})
	}
	s := &auditSrv{DaoServant: &base.DaoServant{}}
	s.syncCommentParentSearch(nil)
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
		Total: 4,
		Items: []*ms.PostFormated{
			{ID: 1, UserID: 1, Visibility: ms.PostVisitPublic, AuditStatus: ms.PostAuditApproved},
			{ID: 2, UserID: 1, Visibility: ms.PostVisitPublic, AuditStatus: ms.PostAuditPending},
			{ID: 3, UserID: 1, Visibility: ms.PostVisitPrivate, AuditStatus: ms.PostAuditApproved},
			{ID: 4, UserID: 1, Visibility: ms.PostVisitFollowing, AuditStatus: ms.PostAuditApproved},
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
