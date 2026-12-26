package web

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"testing"

	"github.com/BZYA-Community/WebsiteCore/internal/application/content"
	"github.com/BZYA-Community/WebsiteCore/internal/conf"
	"github.com/BZYA-Community/WebsiteCore/internal/core"
	"github.com/BZYA-Community/WebsiteCore/internal/core/ms"
	model "github.com/BZYA-Community/WebsiteCore/internal/model/web"
	"github.com/BZYA-Community/WebsiteCore/internal/postcaptcha"
	"github.com/BZYA-Community/WebsiteCore/internal/servants/base"
	"github.com/BZYA-Community/WebsiteCore/pkg/xerror"
)

type writeCaptchaFunc func(context.Context, postcaptcha.Action, string) error

func (f writeCaptchaFunc) Verify(ctx context.Context, action postcaptcha.Action, param string) error {
	return f(ctx, action, param)
}

type captchaFixtureData struct {
	sharedAttachmentData
}

func (d *captchaFixtureData) GetCommentByID(int64) (*ms.Comment, error) {
	return &ms.Comment{Model: &ms.Model{ID: 9}, PostID: 7, UserID: d.user.ID, AuditStatus: ms.PostAuditApproved}, nil
}

func (d *captchaFixtureData) CreateCommentReply(*ms.CommentReply) (*ms.CommentReply, error) {
	d.submitted = true
	return nil, errors.New("stop at the reply write")
}

func TestWriteCaptchaGuardsPostsCommentsAndRepliesBeforeSideEffects(t *testing.T) {
	oldApp, oldAudit, oldProfile := conf.AppSetting, conf.AuditSetting, conf.WebProfileSetting
	t.Cleanup(func() { conf.AppSetting, conf.AuditSetting, conf.WebProfileSetting = oldApp, oldAudit, oldProfile })
	conf.AppSetting = nil
	if err := json.Unmarshal([]byte(`{"MaxCommentCount":100}`), &conf.AppSetting); err != nil {
		t.Fatal(err)
	}
	conf.AuditSetting = &conf.AuditConf{Enabled: true}
	conf.WebProfileSetting = &conf.WebProfileConf{DefaultTweetMaxLength: 2000}
	for _, tt := range []struct {
		name   string
		action postcaptcha.Action
	}{
		{"post", postcaptcha.Post},
		{"comment", postcaptcha.Comment},
		{"reply", postcaptcha.Comment},
	} {
		t.Run(tt.name, func(t *testing.T) {
			for _, outcome := range []struct {
				name   string
				answer error
				code   int
			}{
				{"rejected", postcaptcha.ErrRejected, http.StatusForbidden},
				{"unavailable", postcaptcha.ErrUnavailable, http.StatusServiceUnavailable},
				{"verified", nil, http.StatusInternalServerError}, // injected stop at existing DAO write
			} {
				t.Run(outcome.name, func(t *testing.T) {
					actor := permissionUser(1, "post.create", "post.view", "comment.create")
					ds := &captchaFixtureData{sharedAttachmentData{user: actor}}
					media := &sharedAttachmentStorage{}
					reqCtx := context.Background()
					calls := 0
					s := &privSrv{
						DaoServant: &base.DaoServant{Ds: ds, Views: content.New(ds)},
						oss:        media,
						captcha: writeCaptchaFunc(func(ctx context.Context, action postcaptcha.Action, proof string) error {
							calls++
							if ctx != reqCtx || action != tt.action || proof != "fixture_proof" {
								t.Fatalf("unexpected CAPTCHA inputs: %v %v %q", ctx, action, proof)
							}
							return outcome.answer
						}),
					}
					contents := []*model.PostContentItem{{Content: sharedAttachmentURL, Type: ms.ContentTypeImage}}
					var err error
					switch tt.name {
					case "post":
						_, err = s.CreateTweet(&model.CreateTweetReq{
							BaseInfo: model.BaseInfo{User: actor}, Contents: contents, Visibility: model.TweetVisitPrivate,
							RequestContext: reqCtx, CaptchaVerifyParam: "fixture_proof",
						})
					case "comment":
						_, err = s.CreateComment(&model.CreateCommentReq{
							SimpleInfo: model.SimpleInfo{Uid: actor.ID}, Contents: contents, PostID: 7,
							RequestContext: reqCtx, CaptchaVerifyParam: "fixture_proof",
						})
					case "reply":
						_, err = s.CreateCommentReply(&model.CreateCommentReplyReq{
							SimpleInfo: model.SimpleInfo{Uid: actor.ID}, CommentID: 9, Content: "reply",
							RequestContext: reqCtx, CaptchaVerifyParam: "fixture_proof",
						})
					}
					httpCode, _ := xerror.HttpStatusCode(err)
					if calls != 1 || httpCode != outcome.code {
						t.Fatalf("CAPTCHA calls/status: %d %d, error=%v", calls, httpCode, err)
					}
					if outcome.answer != nil && (ds.submitted || len(media.persisted) != 0) {
						t.Fatal("rejected verification caused a write")
					}
					if outcome.answer == nil && (!ds.submitted || (tt.name != "reply" && len(media.persisted) == 0)) {
						t.Fatal("verified submission did not reach existing write path")
					}
				})
			}
		})
	}
}

type smsGateData struct {
	core.DataService
	sent int
}

func (d *smsGateData) SendContactCode(_ context.Context, _ int64, _, _, _ string) error {
	d.sent++
	return nil
}

func TestSMSCaptchaGuardsProviderAndLeavesEmailUnchanged(t *testing.T) {
	oldMode, oldApp := conf.AccountVerifySetting, conf.AppSetting
	t.Cleanup(func() { conf.AccountVerifySetting, conf.AppSetting = oldMode, oldApp })
	conf.AppSetting = nil
	if err := json.Unmarshal([]byte(`{"RunMode":"debug"}`), &conf.AppSetting); err != nil {
		t.Fatal(err)
	}
	conf.AccountVerifySetting = &conf.AccountVerifyConf{Mode: "phone", DevSkipCode: true}
	ds := &smsGateData{}
	actor := permissionUser(15)
	calls := 0
	s := &coreSrv{DaoServant: &base.DaoServant{Ds: ds}}
	s.captcha = writeCaptchaFunc(func(_ context.Context, action postcaptcha.Action, proof string) error {
		calls++
		if action != postcaptcha.SMS {
			t.Fatal("wrong verification scene")
		}
		switch proof {
		case "accepted":
			return nil
		case "provider-down":
			return postcaptcha.ErrUnavailable
		default:
			return postcaptcha.ErrRejected
		}
	})
	req := &model.SendContactCodeReq{Mode: "phone", Address: "13800000000", BaseInfo: model.BaseInfo{User: actor}}
	for _, pair := range []struct {
		proof string
		code  int
	}{{"", 403}, {"provider-down", 503}, {"accepted", 200}} {
		req.CaptchaVerifyParam = pair.proof
		err := s.SendContactCode(req)
		status, _ := xerror.HttpStatusCode(err)
		if err == nil {
			status = 200
		}
		if status != pair.code {
			t.Fatalf("expected HTTP %d, got %d", pair.code, status)
		}
		if pair.code != 200 && ds.sent != 0 {
			t.Fatal("rejected verification started SMS delivery")
		}
	}
	if calls != 3 || ds.sent != 1 {
		t.Fatal("valid SMS was not handed to the existing send path")
	}
	conf.AccountVerifySetting.Mode = "email"
	if err := s.SendContactCode(req); err == nil || calls != 3 || ds.sent != 1 {
		t.Fatal("inactive phone channel reached CAPTCHA or delivery")
	}
	req.Mode = "email"
	if err := s.SendContactCode(req); err != nil || calls != 3 || ds.sent != 2 {
		t.Fatal("email flow changed")
	}
}
