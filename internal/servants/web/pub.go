// Copyright 2022 ROC. All rights reserved.
// Use of this source code is governed by a MIT style
// license that can be found in the LICENSE file.

package web

import (
	"bytes"
	"context"
	"encoding/base64"
	"image/color"
	"image/png"
	"regexp"
	"unicode/utf8"

	api "github.com/BZYA-Community/WebsiteCore/auto/api/v1"
	"github.com/BZYA-Community/WebsiteCore/internal/core/ms"
	"github.com/BZYA-Community/WebsiteCore/internal/infra/avatar"
	"github.com/BZYA-Community/WebsiteCore/internal/model/web"
	"github.com/BZYA-Community/WebsiteCore/internal/postcaptcha"
	"github.com/BZYA-Community/WebsiteCore/internal/servants/base"
	"github.com/BZYA-Community/WebsiteCore/internal/servants/web/assets"
	"github.com/BZYA-Community/WebsiteCore/pkg/app"
	"github.com/BZYA-Community/WebsiteCore/pkg/utils"
	"github.com/BZYA-Community/WebsiteCore/pkg/version"
	"github.com/BZYA-Community/WebsiteCore/pkg/xerror"
	"github.com/afocus/captcha"
	"github.com/gofrs/uuid/v5"
	"github.com/sirupsen/logrus"
)

const (
	_MaxLoginErrTimes = 10
)

type authCaptchaGate interface {
	captchaVerifier
	Enabled(postcaptcha.Action) bool
}

type pubSrv struct {
	api.UnimplementedPubServant
	*base.DaoServant
	captcha    authCaptchaGate
	captchaErr error
	mfa        *accountSecurity
}

func (s *pubSrv) checkAuthCaptcha(ctx context.Context, action postcaptcha.Action, proof string) error {
	if s.captchaErr != nil {
		return web.ErrWriteCaptchaUnavailable
	}
	if s.captcha == nil || !s.captcha.Enabled(action) {
		return nil
	}
	return checkWriteCaptcha(ctx, s.captcha, action, proof)
}

// Contact codes require an authenticated account, including in phone mode.
func (s *pubSrv) SendCaptcha(req *web.SendCaptchaReq) error {
	return web.ErrNoPermission
}

func (s *pubSrv) GetCaptcha() (*web.GetCaptchaResp, error) {
	cap := captcha.New()
	if err := cap.AddFontFromBytes(assets.ComicBytes); err != nil {
		logrus.Errorf("cap.AddFontFromBytes err:%s", err)
		return nil, xerror.ServerError
	}
	cap.SetSize(160, 64)
	cap.SetDisturbance(captcha.MEDIUM)
	cap.SetFrontColor(color.RGBA{0, 0, 0, 255})
	cap.SetBkgColor(color.RGBA{218, 240, 228, 255})
	img, password := cap.Create(6, captcha.NUM)
	emptyBuff := bytes.NewBuffer(nil)
	if err := png.Encode(emptyBuff, img); err != nil {
		logrus.Errorf("png.Encode err:%s", err)
		return nil, xerror.ServerError
	}
	key := utils.EncodeMD5(uuid.Must(uuid.NewV4()).String())
	// 五分钟有效期
	s.Redis.SetImgCaptcha(context.Background(), key, password)
	return &web.GetCaptchaResp{
		Id:      key,
		Content: "data:image/png;base64," + base64.StdEncoding.EncodeToString(emptyBuff.Bytes()),
	}, nil
}

func (s *pubSrv) Register(req *web.RegisterReq) (*web.RegisterResp, error) {
	if _disallowUserRegister {
		return nil, web.ErrDisallowUserRegister
	}
	if err := s.checkAuthCaptcha(req.RequestContext, postcaptcha.Register, req.CaptchaVerifyParam); err != nil {
		return nil, err
	}
	// 用户名检查
	if err := s.validUsername(req.Username); err != nil {
		return nil, err
	}
	// 密码检查
	if err := checkPassword(req.Password); err != nil {
		logrus.Errorf("scheckPassword err: %v", err)
		return nil, web.ErrUserRegisterFailed
	}
	password, salt := encryptPasswordAndSalt(req.Password)
	// 默认头像: 按用户名生成 GitHub 风格 identicon 存本站 OSS(不使用外链)
	avatarURL, err := avatar.Generate(req.Username)
	if err != nil {
		logrus.Errorf("avatar.Generate err: %s", err)
		return nil, web.ErrUserRegisterFailed
	}
	user := &ms.User{
		Nickname: req.Username,
		Username: req.Username,
		Password: password,
		Avatar:   avatarURL,
		Salt:     salt,
		Status:   ms.UserStatusNormal,
	}
	user, err = s.Ds.CreateUser(user)
	if err != nil {
		logrus.Errorf("Ds.CreateUser err: %s", err)
		return nil, web.ErrUserRegisterFailed
	}
	// A successful signup can start the session directly; do not ask the
	// browser to submit another CAPTCHA immediately after signup.
	token, err := app.GenerateToken(user)
	if err != nil {
		// The account already exists; keep registration successful and let the
		// browser offer sign-in if the initial session could not be issued.
		logrus.Errorf("registration token generation failed: %v", err)
	}
	return &web.RegisterResp{
		UserId:   user.ID,
		Username: user.Username,
		Token:    token,
	}, nil
}

func (s *pubSrv) Login(req *web.LoginReq) (*web.LoginResp, error) {
	ctx := req.RequestContext
	if ctx == nil {
		ctx = context.Background()
	}
	if err := s.checkAuthCaptcha(ctx, postcaptcha.Login, req.CaptchaVerifyParam); err != nil {
		return nil, err
	}
	user, err := s.Ds.GetUserByUsername(req.Username)
	if err != nil {
		logrus.Errorf("Ds.GetUserByUsername err:%s", err)
		return nil, xerror.UnauthorizedAuthNotExist
	}

	if user.Model != nil && user.ID > 0 {
		if count, err := s.Redis.GetCountLoginErr(ctx, user.ID); err == nil && count >= _MaxLoginErrTimes {
			return nil, web.ErrTooManyLoginError
		}
		// 对比密码是否正确
		if validPassword(user.Password, req.Password) {
			if user.Status == ms.UserStatusClosed {
				return nil, web.ErrUserHasBeenBanned
			}
			// 清空登录计数
			s.Redis.DelCountLoginErr(ctx, user.ID)
		} else {
			// 登录错误计数
			s.Redis.IncrCountLoginErr(ctx, user.ID)
			return nil, xerror.UnauthorizedAuthFailed
		}
	} else {
		return nil, xerror.UnauthorizedAuthNotExist
	}

	if s.mfa != nil {
		return s.mfa.afterFirstFactor(ctx, user)
	}
	token, err := app.GenerateToken(user)
	if err != nil {
		logrus.Errorf("app.GenerateToken err: %v", err)
		return nil, xerror.UnauthorizedTokenGenerate
	}
	return &web.LoginResp{
		Token: token,
	}, nil
}

func (s *pubSrv) Version() (*web.VersionResp, error) {
	return &web.VersionResp{
		BuildInfo: version.ReadBuildInfo(),
	}, nil
}

// validUsername 验证用户
func (s *pubSrv) validUsername(username string) error {
	// 检测用户是否合规
	if utf8.RuneCountInString(username) < 3 || utf8.RuneCountInString(username) > 12 {
		return web.ErrUsernameLengthLimit
	}

	if !regexp.MustCompile(`^[a-zA-Z0-9]+$`).MatchString(username) {
		return web.ErrUsernameCharLimit
	}

	// 重复检查
	user, _ := s.Ds.GetUserByUsername(username)
	if user.Model != nil && user.ID > 0 {
		return web.ErrUsernameHasExisted
	}
	return nil
}

func newPubSrv(s *base.DaoServant, mfa *accountSecurity) api.Pub {
	gate, err := postcaptcha.Default()
	srv := &pubSrv{DaoServant: s, captchaErr: err, mfa: mfa}
	if gate != nil {
		srv.captcha = gate
	}
	return srv
}
