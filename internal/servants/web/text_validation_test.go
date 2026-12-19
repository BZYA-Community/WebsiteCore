package web

import (
	"bytes"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	api "github.com/BZYA-Community/WebsiteCore/auto/api/v1"
	"github.com/BZYA-Community/WebsiteCore/internal/authz"
	"github.com/BZYA-Community/WebsiteCore/internal/conf"
	"github.com/BZYA-Community/WebsiteCore/internal/core"
	"github.com/BZYA-Community/WebsiteCore/internal/core/ms"
	model "github.com/BZYA-Community/WebsiteCore/internal/model/web"
	"github.com/BZYA-Community/WebsiteCore/internal/servants/base"
	"github.com/BZYA-Community/WebsiteCore/pkg/xerror"
	"github.com/gin-gonic/gin"
)

type unicodeWritePriv struct{ *privSrv }

func (s unicodeWritePriv) Chain() gin.HandlersChain { return nil }

type unicodeWriteData struct{ core.DataService }

func (unicodeWriteData) CheckAttachment(string) error {
	return errors.New("attachment does not exist")
}

func TestArticleExcerptSkipsInlineMedia(t *testing.T) {
	const body = "![栏目](#asset-1)\n\n**正文**\n\n![原图](#asset-13)\n\n第二段"
	if got := markdownSummaryText(body); got != "正文 第二段" {
		t.Errorf("unexpected article excerpt %q", got)
	}
}

func TestUnicodePostValidationThroughHTTP(t *testing.T) {
	actor := permissionUser(1, authz.PostCreate)
	profile := conf.WebProfileSetting
	t.Cleanup(func() { conf.WebProfileSetting = profile })
	conf.WebProfileSetting = &conf.WebProfileConf{DefaultTweetMaxLength: 100}

	router := gin.New()
	router.Use(func(c *gin.Context) {
		c.Set("USER", actor)
		c.Set("UID", actor.ID)
	})
	storage := &sharedAttachmentStorage{}
	write := &privSrv{DaoServant: &base.DaoServant{Ds: unicodeWriteData{}}, oss: storage}
	api.RegisterPrivServant(router, unicodeWritePriv{write})
	for _, test := range []struct {
		name     string
		contents []*model.PostContentItem
		code     int
	}{
		{"invisible paragraph", []*model.PostContentItem{{Type: ms.ContentTypeText, Content: "\u200b\u2060\u2800\ufeff", Sort: 1}}, 30016},
		{"missing media cannot stand in for visible content", []*model.PostContentItem{
			{Type: ms.ContentTypeImage, Content: "public/image/nonexistent.png", Sort: 1},
			{Type: ms.ContentTypeText, Content: "\u200b", Sort: 2},
		}, 30016},
		{"override inside markdown", []*model.PostContentItem{{Type: ms.ContentTypeMarkdown, Content: "visible \u202etest", Sort: 1}}, 30029},
		{"encoded override inside markdown", []*model.PostContentItem{{Type: ms.ContentTypeMarkdown, Content: "visible &#x202E;test", Sort: 1}}, 30029},
		{"encoded invisible markup", []*model.PostContentItem{{Type: ms.ContentTypeMarkdown, Content: "&nbsp;&#8203;", Sort: 1}}, 30016},
		{"encoded override inside paragraph", []*model.PostContentItem{{Type: ms.ContentTypeText, Content: "visible &#8238;test", Sort: 1}}, 30029},
		{"unicode line separator inside title", []*model.PostContentItem{{Type: ms.ContentTypeTitle, Content: "one\u2028two", Sort: 1}}, 30029},
	} {
		t.Run(test.name, func(t *testing.T) {
			body, err := json.Marshal(gin.H{"contents": test.contents, "tags": []string{}, "users": []string{}})
			if err != nil {
				t.Fatal(err)
			}
			request := httptest.NewRequest(http.MethodPost, "/v1/post", bytes.NewReader(body))
			request.Header.Set("Content-Type", "application/json")
			response := httptest.NewRecorder()
			router.ServeHTTP(response, request)
			var data struct{ Code int }
			if err := json.Unmarshal(response.Body.Bytes(), &data); err != nil {
				t.Fatal(err)
			}
			if response.Code != http.StatusBadRequest || data.Code != test.code || len(storage.persisted) != 0 {
				t.Fatalf("HTTP %d, code %d; persisted=%d; want HTTP 400, code %d and no writes",
					response.Code, data.Code, len(storage.persisted), test.code)
			}
		})
	}
}

func TestUnicodeValidationPrecedesDiscussionAndProfileWrites(t *testing.T) {
	actor := permissionUser(1, authz.CommentCreate, authz.ColumnPublish, authz.PostCreate, authz.ContentUpload)
	baseInfo := model.BaseInfo{User: actor}
	priv := &privSrv{}
	columns := &columnsPrivSrv{}
	course := &coursePrivSrv{}
	admin := &courseAdminSrv{}
	for _, test := range []struct {
		name string
		call func() error
		code int
	}{
		{"direct message is only invisible characters", func() error {
			_, err := (&chatSrv{}).SendChatMessage(&model.SendChatMessageReq{BaseInfo: baseInfo, UserID: 2, Content: "\u3164\u200d"})
			return err
		}, 30016},
		{"comment has a direction isolate", func() error {
			_, err := priv.CreateComment(&model.CreateCommentReq{Contents: []*model.PostContentItem{{Type: ms.ContentTypeText, Content: "text\u2066"}}})
			return err
		}, 30029},
		{"reply is only a combining mark", func() error {
			_, err := priv.CreateCommentReply(&model.CreateCommentReplyReq{Content: "\u0301"})
			return err
		}, 30016},
		{"course comment is empty", func() error {
			_, err := course.CreateCourseComment(&model.CreateCourseCommentReq{Contents: []*model.PostContentItem{{Type: ms.ContentTypeText, Content: "\u200b"}}})
			return err
		}, 30016},
		{"course reply contains a bidi override", func() error {
			_, err := course.CreateCourseCommentReply(&model.CreateCourseCommentReplyReq{Content: "a\u202eb"})
			return err
		}, 30029},
		{"course lesson title breaks one-line layout", func() error {
			_, err := admin.CreateCourseLesson(&model.CourseLessonReq{Title: "one\ntwo"})
			return err
		}, 30029},
		{"column has a visible title but an invisible body", func() error {
			_, err := columns.SubmitColumn(&model.ColumnSubmitReq{BaseInfo: baseInfo, Kind: ms.ColumnArticle, Title: "Visible", Body: "\u200d"})
			return err
		}, 30016},
		{"column reply contains a bidi mark", func() error {
			_, err := columns.CreateColumnComment(&model.ColumnCommentReq{BaseInfo: baseInfo, ParentID: 1, Content: "body\u200e"})
			return err
		}, 30029},
		{"nickname has an embedded newline", func() error {
			return (&coreSrv{}).ChangeNickname(&model.ChangeNicknameReq{BaseInfo: baseInfo, Nickname: "one\ntwo"})
		}, 30029},
		{"project title contains a direction override", func() error {
			_, err := priv.CreateProject(&model.CreateProjectReq{BaseInfo: baseInfo, URL: "https://github.com/example/project", Title: "title\u202e"})
			return err
		}, 30029},
		{"project edit title is entirely invisible", func() error {
			_, err := priv.UpdateProject(&model.UpdateProjectReq{BaseInfo: baseInfo, ID: 1, URL: "https://github.com/example/project", Title: "\u200b"})
			return err
		}, 30016},
	} {
		t.Run(test.name, func(t *testing.T) {
			err := test.call()
			status, code := xerror.HttpStatusCode(err)
			if status != http.StatusBadRequest || code != test.code {
				t.Fatalf("HTTP %d, code %d, err %v; want HTTP 400, code %d", status, code, err, test.code)
			}
		})
	}
}

func TestVisibleDiscussionTextPreservesNormalMultilineAndUnicode(t *testing.T) {
	text := "مرحبا\nשָׁלוֹם\t👩\u200d💻"
	if err := requireVisibleText(text); err != nil {
		t.Fatalf("ordinary multilingual formatted body rejected: %v", err)
	}
	if err := requireVisibleName("עברית 👩\u200d💻"); err != nil {
		t.Fatalf("ordinary multilingual name rejected: %v", err)
	}
	if err := requireVisibleText("The literal entity is &#x202E;"); err != nil {
		t.Fatalf("literal text that is not rendered as markup was rejected: %v", err)
	}
}
