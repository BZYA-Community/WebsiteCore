package web

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"

	"github.com/BZYA-Community/WebsiteCore/internal/core"
	"github.com/BZYA-Community/WebsiteCore/internal/core/ms"
	"github.com/BZYA-Community/WebsiteCore/internal/servants/base"
	"github.com/BZYA-Community/WebsiteCore/internal/transport/httpx"
	"github.com/gin-gonic/gin"
)

type columnEntryStore struct {
	core.DataService
	expected, articles []int64
	err                error
}

func (d *columnEntryStore) SetColumnEntries(_ *ms.User, _ int64, expected, articles []int64) error {
	d.expected, d.articles = expected, articles
	return d.err
}

func TestColumnEntryReplacementRequiresVisibleOrder(t *testing.T) {
	store := &columnEntryStore{}
	s := &columnsPrivSrv{DaoServant: &base.DaoServant{BaseServant: httpx.New(false), Ds: store}}
	router := gin.New()
	router.POST("/v1/column/entries", handleErr(s, s.SetColumnEntries))
	post := func(body string, status int) {
		t.Helper()
		req := httptest.NewRequest(http.MethodPost, "/v1/column/entries", strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		res := httptest.NewRecorder()
		router.ServeHTTP(res, req)
		if res.Code != status {
			t.Fatalf("got HTTP %d, want %d: %s", res.Code, status, res.Body)
		}
		if status == http.StatusConflict {
			var reply struct{ Code int }
			if err := json.Unmarshal(res.Body.Bytes(), &reply); err != nil || reply.Code != 30030 {
				t.Fatalf("unexpected conflict response: %s", res.Body)
			}
		}
	}
	post(`{"id":1,"articles":[]}`, http.StatusBadRequest)
	post(`{"id":1,"expected_articles":null,"articles":[]}`, http.StatusBadRequest)
	post(`{"id":1,"expected_articles":[11]}`, http.StatusBadRequest)
	post(`{"id":1,"expected_articles":[],"articles":[11]}`, http.StatusOK)
	post(`{"id":1,"expected_articles":[11],"articles":[]}`, http.StatusOK)
	store.err = core.ErrColumnEntriesStale
	post(`{"id":1,"expected_articles":[11,13],"articles":[13,11]}`, http.StatusConflict)
	if !slices.Equal(store.expected, []int64{11, 13}) || !slices.Equal(store.articles, []int64{13, 11}) {
		t.Fatalf("expected=%v articles=%v", store.expected, store.articles)
	}
}
