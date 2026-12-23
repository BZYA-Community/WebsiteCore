package search

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/BZYA-Community/WebsiteCore/internal/conf"
	"github.com/BZYA-Community/WebsiteCore/internal/core"
	"github.com/BZYA-Community/WebsiteCore/internal/core/ms"
	"github.com/meilisearch/meilisearch-go"
)

func TestSearchFiltersGateEligibleHitsThroughService(t *testing.T) {
	var requestFilter string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/indexes/post/search" {
			t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
			w.WriteHeader(http.StatusNotFound)
			return
		}
		var request struct {
			Filter string `json:"filter"`
		}
		if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
			t.Errorf("decode search request: %v", err)
		}
		requestFilter = request.Filter
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"hits":[
			{"id":1,"user_id":2,"visibility":90,"audit_status":1,"tags":["ok",""]},
			{"id":2,"user_id":2,"visibility":90,"audit_status":0},
			{"id":3,"user_id":2,"visibility":90,"audit_status":2},
			{"id":4,"user_id":2,"visibility":0,"audit_status":1},
			{"id":5,"user_id":2,"visibility":50,"audit_status":1},
			{"id":6,"user_id":2,"visibility":60,"audit_status":1},
			{"id":7,"user_id":2,"visibility":70,"audit_status":1},
			{"id":8,"user_id":2,"visibility":90}
		],"estimatedTotalHits":8}`))
	}))
	defer server.Close()
	client := meilisearch.NewClient(meilisearch.ClientConfig{Host: server.URL})
	servant := &meiliTweetSearchServant{index: client.Index("post"), publicFilter: "visibility=90"}

	for _, tc := range []struct {
		name       string
		user       *ms.User
		wantIDs    []int64
		wantFilter []string
		denyFilter []string
	}{
		{
			name:       "guest",
			wantIDs:    []int64{1},
			wantFilter: []string{"audit_status=1", "visibility=90", "visibility=60"},
			denyFilter: []string{"visibility=0", "visibility=50"},
		},
		{
			name:       "revoked",
			user:       &ms.User{Model: &ms.Model{ID: 1}, Status: ms.UserStatusNormal},
			wantIDs:    []int64{},
			wantFilter: []string{"audit_status=1", "visibility=-1"},
		},
		{
			name:       "post viewer",
			user:       &ms.User{Model: &ms.Model{ID: 1}, Status: ms.UserStatusNormal, Permissions: []string{"post.view"}},
			wantIDs:    []int64{1, 6},
			wantFilter: []string{"audit_status=1", "visibility=90"},
			denyFilter: []string{"visibility=0", "visibility=50"},
		},
		{
			name:       "private viewer",
			user:       &ms.User{Model: &ms.Model{ID: 1}, Status: ms.UserStatusNormal, Permissions: []string{"post.view", "content.view_private"}},
			wantIDs:    []int64{1, 6},
			wantFilter: []string{"audit_status=1", "visibility=90", "visibility=60"},
			denyFilter: []string{"visibility=0", "visibility=50"},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			requestFilter = ""
			resp, err := servant.Search(tc.user, &core.QueryReq{Type: core.SearchTypeDefault, Query: "keyword"}, 0, 10)
			if err != nil {
				t.Fatal(err)
			}
			gotIDs := make([]int64, 0, len(resp.Items))
			for _, item := range resp.Items {
				gotIDs = append(gotIDs, item.ID)
			}
			if !reflect.DeepEqual(gotIDs, tc.wantIDs) || resp.Total != int64(len(tc.wantIDs)) {
				t.Fatalf("hits=%v total=%d, want %v", gotIDs, resp.Total, tc.wantIDs)
			}
			if len(resp.Items) > 0 && resp.Items[0].ID == 1 {
				if tags := resp.Items[0].Tags; tags["ok"] != 1 || len(tags) != 1 {
					t.Fatalf("unexpected tags: %v", tags)
				}
			}
			for _, want := range tc.wantFilter {
				if !strings.Contains(requestFilter, want) {
					t.Fatalf("filter %q lacks %q", requestFilter, want)
				}
			}
			for _, deny := range tc.denyFilter {
				if strings.Contains(requestFilter, deny) {
					t.Fatalf("filter %q unexpectedly contains %q", requestFilter, deny)
				}
			}
		})
	}
}

func TestMeiliAddDocumentsWritesAuditStatusThroughService(t *testing.T) {
	var docs []map[string]any
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/indexes/post/documents" {
			t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
			w.WriteHeader(http.StatusNotFound)
			return
		}
		if err := json.NewDecoder(r.Body).Decode(&docs); err != nil {
			t.Errorf("decode documents: %v", err)
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusAccepted)
		_, _ = w.Write([]byte(`{"taskUid":1,"indexUid":"post","status":"enqueued","type":"documentAdditionOrUpdate","enqueuedAt":"2024-01-01T00:00:00Z"}`))
	}))
	defer server.Close()
	client := meilisearch.NewClient(meilisearch.ClientConfig{Host: server.URL})
	var service core.TweetSearchService = &meiliTweetSearchServant{index: client.Index("post"), publicFilter: "visibility=90"}
	ok, err := service.AddDocuments([]core.TsDocItem{{
		Post:    &ms.Post{Model: &ms.Model{ID: 9}, UserID: 2, Visibility: ms.PostVisitPublic, AuditStatus: ms.PostAuditApproved},
		Content: "body",
	}})
	if err != nil || !ok {
		t.Fatalf("AddDocuments() ok=%v err=%v", ok, err)
	}
	if len(docs) != 1 || docs[0]["audit_status"] != float64(ms.PostAuditApproved) || docs[0]["id"] != float64(9) {
		t.Fatalf("documents missing audit_status: %+v", docs)
	}
}

func withMeiliConfig(t *testing.T, host string) {
	t.Helper()
	oldDir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	if err := os.Chdir(dir); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chdir(oldDir) })
	config := `JWT:
  Secret: search-test-secret
Meili:
  Host: ` + host + `
  Index: post
  ApiKey: test-key
  Secure: false
`
	if err := os.WriteFile("config.yaml", []byte(config), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := conf.Initial([]string{"LocalOSS", "DisableJobManager"}, true); err != nil {
		t.Fatalf("init config: %v", err)
	}
}

func TestMeiliStartupUpgradesOnlyFilterableAttributes(t *testing.T) {
	for _, tc := range []struct {
		name           string
		settings       string
		wantPatch      bool
		wantFilterable []string
	}{
		{
			name:           "adds missing audit status without resetting custom settings",
			settings:       `{"searchableAttributes":["custom"],"sortableAttributes":["custom_sort"],"filterableAttributes":["tags","visibility","user_id","custom_filter"]}`,
			wantPatch:      true,
			wantFilterable: []string{"tags", "visibility", "user_id", "custom_filter", "audit_status"},
		},
		{
			name:      "leaves complete custom settings untouched",
			settings:  `{"searchableAttributes":["custom"],"sortableAttributes":["custom_sort"],"filterableAttributes":["tags","visibility","user_id","custom_filter","audit_status"]}`,
			wantPatch: false,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var patched map[string][]string
			var requests []string
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				requests = append(requests, r.Method+" "+r.URL.Path)
				w.Header().Set("Content-Type", "application/json")
				switch {
				case r.Method == http.MethodGet && r.URL.Path == "/indexes/post":
					_, _ = w.Write([]byte(`{"uid":"post","primaryKey":"id","createdAt":"2024-01-01T00:00:00Z","updatedAt":"2024-01-01T00:00:00Z"}`))
				case r.Method == http.MethodGet && r.URL.Path == "/indexes/post/settings":
					_, _ = w.Write([]byte(tc.settings))
				case r.Method == http.MethodPatch && r.URL.Path == "/indexes/post/settings":
					if err := json.NewDecoder(r.Body).Decode(&patched); err != nil {
						t.Errorf("decode settings patch: %v", err)
					}
					w.WriteHeader(http.StatusAccepted)
					_, _ = w.Write([]byte(`{"taskUid":1,"indexUid":"post","status":"enqueued","type":"settingsUpdate","enqueuedAt":"2024-01-01T00:00:00Z"}`))
				default:
					t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
					w.WriteHeader(http.StatusNotFound)
				}
			}))
			defer server.Close()
			withMeiliConfig(t, strings.TrimPrefix(server.URL, "http://"))
			service, _ := NewMeiliTweetSearchService()
			if service == nil {
				t.Fatal("nil search service")
			}
			hasPatch := slices.Contains(requests, "PATCH /indexes/post/settings")
			if hasPatch != tc.wantPatch {
				t.Fatalf("requests=%v, want patch=%v", requests, tc.wantPatch)
			}
			if !tc.wantPatch {
				return
			}
			if _, ok := patched["searchableAttributes"]; ok {
				t.Fatalf("upgrade reset custom searchable attributes: %v", patched)
			}
			if _, ok := patched["sortableAttributes"]; ok {
				t.Fatalf("upgrade reset custom sortable attributes: %v", patched)
			}
			if !reflect.DeepEqual(patched["filterableAttributes"], tc.wantFilterable) {
				t.Fatalf("filterable attributes=%v, want %v", patched["filterableAttributes"], tc.wantFilterable)
			}
		})
	}
}
