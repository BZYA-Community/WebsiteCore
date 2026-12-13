package web

import (
	"encoding/json"
	"net/http/httptest"
	"testing"

	"github.com/BZYA-Community/WebsiteCore/internal/conf"
	"github.com/gin-gonic/gin"
)

func TestTimelineBindSearchType(t *testing.T) {
	previousApp := conf.AppSetting
	t.Cleanup(func() { conf.AppSetting = previousApp })
	conf.AppSetting = nil
	if err := json.Unmarshal([]byte(`{"DefaultPageSize":10,"MaxPageSize":100}`), &conf.AppSetting); err != nil {
		t.Fatal(err)
	}
	for _, tt := range []struct{ params, query, kind string }{
		{"query=Mixed+Case&type=tag", "Mixed Case", "tag"},
		{"query=hello&type=search", "hello", "search"},
		{"query=hello", "hello", "search"},
		{"query=hello&type=other", "hello", "search"},
		{"type=tag", "", "search"},
		{"", "", "search"},
	} {
		t.Run(tt.params, func(t *testing.T) {
			ctx, _ := gin.CreateTestContext(httptest.NewRecorder())
			ctx.Request = httptest.NewRequest("GET", "/v1/posts?"+tt.params, nil)
			var req TimelineReq
			if err := req.Bind(ctx); err != nil {
				t.Fatal(err)
			}
			if req.Type != tt.kind || req.Query != tt.query {
				t.Fatalf("type=%q query=%q; want %q %q", req.Type, req.Query, tt.kind, tt.query)
			}
		})
	}
}
