package web

import (
	"bytes"
	"encoding/json"
	"image"
	"image/png"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"net/textproto"
	"strings"
	"testing"

	"github.com/BZYA-Community/WebsiteCore/internal/authz"
	"github.com/BZYA-Community/WebsiteCore/internal/core"
	"github.com/BZYA-Community/WebsiteCore/internal/core/ms"
	"github.com/BZYA-Community/WebsiteCore/internal/dao/jinzhu/dbr"
	model "github.com/BZYA-Community/WebsiteCore/internal/model/web"
	"github.com/BZYA-Community/WebsiteCore/internal/servants/base"
	"github.com/BZYA-Community/WebsiteCore/internal/servants/chain"
	"github.com/gin-gonic/gin"
)

type imageHostTestPriv struct {
	*privSrv
	user *ms.User
}

func (s *imageHostTestPriv) Chain() gin.HandlersChain {
	return gin.HandlersChain{func(c *gin.Context) {
		c.Set("USER", s.user)
		c.Set("UID", s.user.ID)
	}, chain.Authorize(), chain.UploadBodyLimit()}
}

type imageHostTestStorage struct {
	sharedAttachmentStorage
	persistent bool
	body       []byte
}

func (s *imageHostTestStorage) PutObject(key string, r io.Reader, _ int64, _ string, persistent bool) (string, error) {
	s.putKey, s.persistent = key, persistent
	body, err := io.ReadAll(r)
	s.body = body
	return s.ObjectURL(key), err
}

type imageHostTestData struct {
	core.DataService
	attachment *ms.Attachment
	err        error
}

func (d *imageHostTestData) CreateAttachment(a *ms.Attachment) (int64, error) {
	d.attachment = a
	return 1, d.err
}

func TestImageHostUpload(t *testing.T) {
	var encoded bytes.Buffer
	if err := png.Encode(&encoded, image.NewRGBA(image.Rect(0, 0, 3, 2))); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name, permission string
		payload          []byte
		writeErr         error
		status           int
	}{
		{"community grant", authz.ContentUpload, encoded.Bytes(), nil, http.StatusForbidden},
		{"spoofed image", authz.ImageHostUpload, []byte("<script>bad()</script>"), nil, http.StatusBadRequest},
		{"truncated image", authz.ImageHostUpload, encoded.Bytes()[:8], nil, http.StatusBadRequest},
		{"valid header without image data", authz.ImageHostUpload, encoded.Bytes()[:33], nil, http.StatusBadRequest},
		{"grant revoked during upload", authz.ImageHostUpload, encoded.Bytes(), authz.ErrDenied, http.StatusForbidden},
		{"image host grant", authz.ImageHostUpload, encoded.Bytes(), nil, http.StatusOK},
	} {
		t.Run(tc.name, func(t *testing.T) {
			storage, data := &imageHostTestStorage{}, &imageHostTestData{err: tc.writeErr}
			router := gin.New()
			srv := &imageHostTestPriv{
				privSrv: &privSrv{DaoServant: &base.DaoServant{BaseServant: base.NewBaseServant(), Ds: data}, oss: storage},
				user:    permissionUser(7, tc.permission),
			}
			registerRouteGroup(router, routeGroup{
				name:   "priv",
				policy: true,
				chain:  srv.Chain,
				routes: privRoutes(srv.privSrv),
			})
			var body bytes.Buffer
			writer := multipart.NewWriter(&body)
			if err := writer.WriteField("type", "attachment"); err != nil {
				t.Fatal(err)
			}
			part, err := writer.CreatePart(textproto.MIMEHeader{
				"Content-Disposition": {`form-data; name="file"; filename="fixture.png"`},
				"Content-Type":        {"image/png"},
			})
			if err != nil {
				t.Fatal(err)
			}
			if _, err := part.Write(tc.payload); err != nil {
				t.Fatal(err)
			}
			if err := writer.Close(); err != nil {
				t.Fatal(err)
			}
			request := httptest.NewRequest(http.MethodPost, "/v1/image-host", &body)
			request.Header.Set("Content-Type", writer.FormDataContentType())
			res := httptest.NewRecorder()
			router.ServeHTTP(res, request)
			if res.Code != tc.status {
				t.Fatalf("status=%d, body=%s", res.Code, res.Body)
			}
			if tc.writeErr != nil {
				if len(storage.deleted) != 1 || storage.deleted[0] != storage.putKey {
					t.Fatalf("did not clean up unrecorded object: %v", storage.deleted)
				}
				return
			}
			if tc.status != http.StatusOK {
				if storage.putKey != "" || data.attachment != nil {
					t.Fatal("stored a rejected upload")
				}
				return
			}
			if !strings.HasPrefix(storage.putKey, "public/image/hosted/") || !storage.persistent ||
				!bytes.Equal(storage.body, encoded.Bytes()) || len(storage.deleted) != 0 {
				t.Fatal("expected the original image to be published permanently")
			}
			if a := data.attachment; a == nil || a.Content != storage.putKey || a.UserID != 7 ||
				a.Purpose != dbr.AttachmentPurposeImageHost || a.Type != ms.AttachmentTypeImage || !a.Verified {
				t.Fatalf("incorrect attachment record: %+v", a)
			}
			var result struct{ Data model.UploadImageHostResp }
			if err := json.Unmarshal(res.Body.Bytes(), &result); err != nil ||
				result.Data.URL != storage.ObjectURL(storage.putKey) || result.Data.Width != 3 || result.Data.Height != 2 {
				t.Fatalf("incorrect upload response: %+v, %v", result.Data, err)
			}
		})
	}
}
