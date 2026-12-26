package search

import (
	"crypto/rand"
	"encoding/hex"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"github.com/BZYA-Community/WebsiteCore/internal/core"
	"github.com/BZYA-Community/WebsiteCore/internal/dao/jinzhu/dbr"
	"github.com/meilisearch/meilisearch-go"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/schema"
)

func TestMeiliKeywordSearchReturnsPostTags(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/indexes/post/search" {
			t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"hits":[{"id":1,"visibility":90,"audit_status":1,"tags":["项目","Mixed Case",""]},{"id":2,"visibility":90,"audit_status":1}],"estimatedTotalHits":2}`))
	}))
	defer server.Close()
	client := meilisearch.NewClient(meilisearch.ClientConfig{Host: server.URL})
	s := &meiliTweetSearchServant{index: client.Index("post"), publicFilter: "visibility=90"}
	resp, err := s.Search(nil, &core.QueryReq{Type: core.SearchTypeDefault, Query: "keyword"}, 0, 10)
	if err != nil {
		t.Fatal(err)
	}
	if resp.Total != 2 || len(resp.Items) != 2 {
		t.Fatalf("unexpected results: %+v", resp)
	}
	if tags := resp.Items[0].Tags; tags["项目"] != 1 || tags["Mixed Case"] != 1 || len(tags) != 2 {
		t.Fatalf("incorrect project tags: %v", tags)
	}
	if tags := resp.Items[1].Tags; len(tags) != 0 {
		t.Fatalf("ordinary post acquired tags: %v", tags)
	}
}

func TestTopicSearchUsesExactVisibleMembership(t *testing.T) {
	dsn := os.Getenv("TEST_POSTGRES_DSN")
	if dsn == "" {
		t.Skip("TEST_POSTGRES_DSN not set")
	}
	var suffix [8]byte
	if _, err := rand.Read(suffix[:]); err != nil {
		t.Fatal(err)
	}
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{
		NamingStrategy: schema.NamingStrategy{TablePrefix: "ut_search_" + hex.EncodeToString(suffix[:]) + "_", SingularTable: true},
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := db.Migrator().DropTable(&dbr.PostContent{}, &dbr.Post{}); err != nil {
			t.Error(err)
		}
	})
	if err := db.AutoMigrate(&dbr.Post{}, &dbr.PostContent{}); err != nil {
		t.Fatal(err)
	}
	topic := "Mixed Case"
	matched := &dbr.Post{Model: &dbr.Model{}, Tags: topic + ",项目", Visibility: dbr.PostVisitPublic, AuditStatus: dbr.PostAuditApproved}
	keywordOnly := &dbr.Post{Model: &dbr.Model{}, Tags: "other", Visibility: dbr.PostVisitPublic, AuditStatus: dbr.PostAuditApproved}
	posts := []*dbr.Post{
		matched, keywordOnly,
		{Model: &dbr.Model{}, Tags: "mixed case", Visibility: dbr.PostVisitPublic, AuditStatus: dbr.PostAuditApproved},
		{Model: &dbr.Model{}, Tags: topic, Visibility: dbr.PostVisitPrivate, AuditStatus: dbr.PostAuditApproved},
		{Model: &dbr.Model{}, Tags: topic, Visibility: dbr.PostVisitPublic, AuditStatus: dbr.PostAuditPending},
	}
	if err := db.Create(posts).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&dbr.PostContent{Model: &dbr.Model{}, PostID: keywordOnly.ID, Content: topic}).Error; err != nil {
		t.Fatal(err)
	}
	sqlSearch := &sqlTweetSearchServant{db: db}
	// Deliberately omit a Meili index: tag reads must not depend on it.
	for _, s := range []core.TweetSearchService{sqlSearch, &meiliTweetSearchServant{topicSearch: sqlSearch}} {
		resp, err := s.Search(nil, &core.QueryReq{Type: core.SearchTypeTag, Query: topic}, 0, 10)
		if err != nil {
			t.Fatal(err)
		}
		if resp.Total != 1 || len(resp.Items) != 1 || resp.Items[0].ID != matched.ID || resp.Items[0].Tags["项目"] != 1 {
			t.Fatalf("%T: incorrect topic results: %+v", s, resp)
		}
	}
	resp, err := sqlSearch.Search(nil, &core.QueryReq{Type: core.SearchTypeDefault, Query: topic}, 0, 10)
	if err != nil {
		t.Fatal(err)
	}
	if resp.Total != 1 || len(resp.Items) != 1 || resp.Items[0].ID != keywordOnly.ID {
		t.Fatalf("incorrect keyword results: %+v", resp)
	}
}
