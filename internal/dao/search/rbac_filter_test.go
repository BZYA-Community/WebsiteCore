package search

import (
	"strings"
	"testing"

	"github.com/BZYA-Community/WebsiteCore/internal/core"
	"github.com/BZYA-Community/WebsiteCore/internal/core/ms"
	"github.com/meilisearch/meilisearch-go"
)

func TestSearchFiltersUsePermissions(t *testing.T) {
	for _, tt := range []struct {
		name        string
		permissions []string
		want        int
	}{
		{"revoked", nil, 0},
		{"legacy admin", []string{"post.view"}, 1},
		{"reviewer", []string{"post.view", "content.review"}, 1},
		{"private viewer", []string{"post.view", "content.view_private"}, 2},
	} {
		t.Run(tt.name, func(t *testing.T) {
			user := &ms.User{Model: &ms.Model{ID: 1}, Status: ms.UserStatusNormal, Roles: "admin", IsAdmin: true, Permissions: tt.permissions}
			resp := &core.QueryResp{Total: 2, Items: []*ms.PostFormated{{ID: 3, UserID: 2, Visibility: core.PostVisitPrivate, AuditStatus: ms.PostAuditApproved}, {ID: 4, UserID: 2, Visibility: core.PostVisitPublic, AuditStatus: ms.PostAuditApproved}}}
			(&tweetSearchFilter{}).filterResp(user, resp)
			if len(resp.Items) != tt.want || int(resp.Total) != tt.want {
				t.Fatalf("hits=%d total=%d, want %d", len(resp.Items), resp.Total, tt.want)
			}
			filter := (&meiliTweetSearchServant{publicFilter: "visibility=90"}).filterList(user)
			if !strings.Contains(filter, "audit_status=1") {
				t.Fatalf("meili filter lacks approved audit gate: %q", filter)
			}
			if (filter == "audit_status=1") != (tt.want == 2) {
				t.Fatalf("unexpected privileged filter: %q", filter)
			}
		})
	}
}

func TestSearchFiltersDropUnapprovedHitsForEveryViewer(t *testing.T) {
	viewers := []*ms.User{
		nil,
		{Model: &ms.Model{ID: 1}, Status: ms.UserStatusNormal, Permissions: []string{"post.view"}},
		{Model: &ms.Model{ID: 1}, Status: ms.UserStatusNormal, Permissions: []string{"post.view", "content.view_private"}},
	}
	for _, user := range viewers {
		resp := &core.QueryResp{Total: 3, Items: []*ms.PostFormated{
			{ID: 1, UserID: 1, Visibility: core.PostVisitPublic, AuditStatus: ms.PostAuditApproved},
			{ID: 2, UserID: 1, Visibility: core.PostVisitPublic, AuditStatus: ms.PostAuditPending},
			{ID: 3, UserID: 1, Visibility: core.PostVisitPublic, AuditStatus: ms.PostAuditRejected},
		}}
		(&tweetSearchFilter{}).filterResp(user, resp)
		if len(resp.Items) != 1 || resp.Items[0].ID != 1 || resp.Total != 1 {
			t.Fatalf("user=%+v hits=%+v total=%d", user, resp.Items, resp.Total)
		}
	}
}

func TestMeiliDocumentsCarryAuditStatusAndHitsRequireApproval(t *testing.T) {
	mts := &meiliTweetSearchServant{}
	docs := mts.toDocs([]core.TsDocItem{{
		Post:    &ms.Post{Model: &ms.Model{ID: 9}, UserID: 2, Visibility: ms.PostVisitPublic, AuditStatus: ms.PostAuditApproved},
		Content: "body",
	}})
	if len(docs) != 1 || docs[0]["audit_status"] != ms.PostAuditApproved {
		t.Fatalf("document missing audit_status: %+v", docs)
	}
	resp, err := mts.postsFrom(&meilisearch.SearchResponse{
		EstimatedTotalHits: 4,
		Hits: []any{
			map[string]any{"id": 1, "user_id": 1, "visibility": 90, "audit_status": 1},
			map[string]any{"id": 2, "user_id": 1, "visibility": 90, "audit_status": 0},
			map[string]any{"id": 3, "user_id": 1, "visibility": 90, "audit_status": 2},
			// Legacy documents without audit_status must not be trusted.
			map[string]any{"id": 4, "user_id": 1, "visibility": 90},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(resp.Items) != 1 || resp.Items[0].ID != 1 || resp.Items[0].AuditStatus != ms.PostAuditApproved || resp.Total != 1 {
		t.Fatalf("unexpected hits=%+v total=%d", resp.Items, resp.Total)
	}
}

func TestMeiliSettingsFilterByAuditStatus(t *testing.T) {
	settings := meiliSettings()
	if !hasAttributes(settings.FilterableAttributes, []string{"tags", "visibility", "user_id", "audit_status"}) {
		t.Fatalf("filterable attributes = %v", settings.FilterableAttributes)
	}
	if hasAttributes(settings.FilterableAttributes, []string{"audit_status", "missing"}) {
		t.Fatal("missing filterable attribute reported as present")
	}
}
