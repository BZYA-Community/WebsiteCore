// Copyright 2023 ROC. All rights reserved.
// Use of this source code is governed by a MIT style
// license that can be found in the LICENSE file.

package web

import (
	"context"

	api "github.com/BZYA-Community/WebsiteCore/auto/api/v1"
	"github.com/BZYA-Community/WebsiteCore/internal/model/web"
	"github.com/BZYA-Community/WebsiteCore/internal/postcaptcha"
	"github.com/BZYA-Community/WebsiteCore/internal/servants/base"
	"github.com/BZYA-Community/WebsiteCore/internal/sitesetting"
	"github.com/BZYA-Community/WebsiteCore/pkg/version"
)

type siteSrv struct {
	api.UnimplementedSiteServant
	*base.BaseServant
	settings *sitesetting.Service
	security *accountSecurity
	github   *accountOAuth
	codeberg *accountOAuth
	irc      *ircLogin
}

func (s *siteSrv) Profile() (*web.SiteProfileResp, error) {
	profile, err := s.settings.GetProfile(context.Background())
	if err != nil {
		return nil, err
	}
	gate, err := postcaptcha.Default()
	if err != nil {
		return nil, err
	}
	profile.WriteCaptcha = gate.Public()
	profile.GitHubOAuthAvailable = s.github.available()
	profile.CodebergOAuthAvailable = s.codeberg.available()
	profile.IRCLoginConfigured = s.irc.configured()
	profile.IRCLoginAvailable = s.irc.available()
	if s.security != nil {
		profile.PasskeyAvailable = s.security.config.WebAuthn != nil
		profile.TOTPAvailable = s.security.config.TOTP != nil
		profile.PasswordRecoveryAvailable = passwordRecoveryAvailable(gate)
		profile.SMSLoginAvailable = passwordRecoveryAvailable(gate)
	}
	return profile, nil
}

func (*siteSrv) Version() (*web.VersionResp, error) {
	return &web.VersionResp{
		BuildInfo: version.ReadBuildInfo(),
	}, nil
}

func newSiteSrv(settings *sitesetting.Service, security *accountSecurity, github, codeberg *accountOAuth, irc *ircLogin) api.Site {
	return &siteSrv{
		BaseServant: base.NewBaseServant(),
		settings:    settings,
		security:    security,
		github:      github,
		codeberg:    codeberg,
		irc:         irc,
	}
}
