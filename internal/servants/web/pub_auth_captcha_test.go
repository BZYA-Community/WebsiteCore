package web

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	api "github.com/BZYA-Community/WebsiteCore/auto/api/v1"
	"github.com/BZYA-Community/WebsiteCore/internal/conf"
	"github.com/BZYA-Community/WebsiteCore/internal/core"
	"github.com/BZYA-Community/WebsiteCore/internal/core/ms"
	model "github.com/BZYA-Community/WebsiteCore/internal/model/web"
	"github.com/BZYA-Community/WebsiteCore/internal/postcaptcha"
	"github.com/BZYA-Community/WebsiteCore/internal/servants/base"
	"github.com/BZYA-Community/WebsiteCore/pkg/app"
	"github.com/gin-gonic/gin"
)

type pubCaptchaFixture struct {
	writeCaptchaFunc
	action postcaptcha.Action
}

func (g pubCaptchaFixture) Enabled(action postcaptcha.Action) bool { return g.action == action }

type pubDataFixture struct {
	core.DataService
	user    *ms.User
	lookups int
}

func (d *pubDataFixture) GetUserByUsername(string) (*ms.User, error) {
	d.lookups++
	if d.user == nil {
		return &ms.User{}, errors.New("unknown account")
	}
	return d.user, nil
}

type pubRedisFixture struct{ core.RedisCache }

func (pubRedisFixture) GetCountLoginErr(context.Context, int64) (int64, error) { return 0, nil }
func (pubRedisFixture) DelCountLoginErr(context.Context, int64) error          { return nil }

type requestContextKey struct{}

func TestAuthCaptchaRunsBeforeAccountAccess(t *testing.T) {
	oldRegistration := _disallowUserRegister
	_disallowUserRegister = false
	t.Cleanup(func() { _disallowUserRegister = oldRegistration })

	for _, endpoint := range []struct {
		path   string
		action postcaptcha.Action
	}{{"/v1/auth/login", postcaptcha.Login}, {"/v1/auth/register", postcaptcha.Register}} {
		t.Run(endpoint.path, func(t *testing.T) {
			for _, tc := range []struct {
				name          string
				proof         string
				configured    bool
				configErr     error
				wantStatus    int
				wantLookups   int
				wantGateCalls int
			}{
				{"missing", "", true, nil, http.StatusForbidden, 0, 1},
				{"wrong scene", "other-scene", true, nil, http.StatusForbidden, 0, 1},
				{"provider down", "unavailable", true, nil, http.StatusServiceUnavailable, 0, 1},
				{"bad startup configuration", "", false, errors.New("captcha config"), http.StatusServiceUnavailable, 0, 0},
				{"verified", "valid-proof", true, nil, 0, 1, 1},
				{"scene not configured", "", false, nil, 0, 1, 0},
			} {
				t.Run(tc.name, func(t *testing.T) {
					ds := &pubDataFixture{}
					srv := &pubSrv{DaoServant: &base.DaoServant{BaseServant: base.NewBaseServant(), Ds: ds}, captchaErr: tc.configErr}
					calls := 0
					fixture := pubCaptchaFixture{writeCaptchaFunc: func(ctx context.Context, action postcaptcha.Action, proof string) error {
						calls++
						if ctx.Value(requestContextKey{}) != "from HTTP" || action != endpoint.action || proof != tc.proof {
							t.Fatalf("wrong context, action or proof: action=%v, proof=%q", action, proof)
						}
						switch proof {
						case "valid-proof":
							return nil
						case "unavailable":
							return postcaptcha.ErrUnavailable
						default:
							return postcaptcha.ErrRejected
						}
					}}
					if tc.configured {
						fixture.action = endpoint.action
					}
					srv.captcha = fixture

					r := gin.New()
					api.RegisterPubServant(r, srv)
					// For allowed registration, deliberately stop at normal password
					// validation after the account lookup; no storage is required.
					body := `{"username":"testuser","password":"short","captcha_verify_param":"` + tc.proof + `"}`
					req := httptest.NewRequest(http.MethodPost, endpoint.path, strings.NewReader(body))
					req.Header.Set("Content-Type", "application/json")
					req = req.WithContext(context.WithValue(req.Context(), requestContextKey{}, "from HTTP"))
					w := httptest.NewRecorder()
					r.ServeHTTP(w, req)
					if (tc.wantStatus != 0 && w.Code != tc.wantStatus) || ds.lookups != tc.wantLookups || calls != tc.wantGateCalls {
						t.Fatalf("response %d %s; account lookups=%d; gate calls=%d", w.Code, w.Body, ds.lookups, calls)
					}
				})
			}
		})
	}
}

func TestVerifiedLoginIssuesSessionFromExistingAuthFlow(t *testing.T) {
	oldJWT := conf.JWTSetting
	t.Cleanup(func() { conf.JWTSetting = oldJWT })
	conf.JWTSetting = nil
	if err := json.Unmarshal([]byte(`{"Secret":"unit-test-only-secret","Issuer":"unit-fixture","Expire":3600000000000}`), &conf.JWTSetting); err != nil {
		t.Fatal(err)
	}
	hash, salt := encryptPasswordAndSalt("ValidTest42")
	user := &ms.User{Model: &ms.Model{ID: 24}, Username: "testuser", Password: hash, Salt: salt, Status: ms.UserStatusNormal}
	srv := &pubSrv{
		DaoServant: &base.DaoServant{Ds: &pubDataFixture{user: user}, Redis: pubRedisFixture{}},
		captcha: pubCaptchaFixture{action: postcaptcha.Login, writeCaptchaFunc: func(_ context.Context, action postcaptcha.Action, proof string) error {
			if action != postcaptcha.Login || proof != "fixture-proof" {
				return postcaptcha.ErrRejected
			}
			return nil
		}},
	}
	got, err := srv.Login(&model.LoginReq{Username: user.Username, Password: "ValidTest42", CaptchaVerifyParam: "fixture-proof"})
	if err != nil {
		t.Fatal(err)
	}
	claims, err := app.ParseToken(got.Token)
	if err != nil || claims.UID != user.ID || claims.Username != user.Username {
		t.Fatalf("invalid signed session: %+v; err=%v", claims, err)
	}
}
