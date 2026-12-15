// Copyright 2022 ROC. All rights reserved.
// Use of this source code is governed by a MIT style
// license that can be found in the LICENSE file.

package service

import (
	"fmt"

	"github.com/BZYA-Community/WebsiteCore/internal/accountsecurity"
	"github.com/BZYA-Community/WebsiteCore/internal/conf"
	"github.com/BZYA-Community/WebsiteCore/internal/githubnet"
	"github.com/BZYA-Community/WebsiteCore/internal/postcaptcha"
	"github.com/BZYA-Community/WebsiteCore/pkg/types"
	"github.com/Masterminds/semver/v3"
	"github.com/alimy/tryst/cfg"
	"github.com/sirupsen/logrus"
)

type Service interface {
	Name() string
	Version() *semver.Version
	OnInit() error
	OnStart() error
	OnStop() error
}

type baseService types.Empty

func (baseService) Name() string {
	return ""
}

func (baseService) Version() *semver.Version {
	return semver.MustParse("v0.0.1")
}

func (baseService) String() string {
	return ""
}

// InitService constructs and initializes the configured services before they listen.
func InitService() ([]Service, error) {
	ss, err := newService()
	if err != nil {
		return nil, err
	}
	for _, s := range ss {
		if err := s.OnInit(); err != nil {
			return nil, fmt.Errorf("initialize %s: %w", s.Name(), err)
		}
	}
	return ss, nil
}

func newService() ([]Service, error) {
	var ss []Service
	makeWebEngine := newWebEngine
	if cfg.If("Web") || cfg.If("Frontend:Web") {
		if _, err := accountsecurity.NewConfig(conf.AccountSecuritySetting); err != nil {
			return nil, err
		}
		if err := conf.GitHubOAuthSetting.LoadClientSecret(); err != nil {
			logrus.WithError(err).Warn("GitHub OAuth is unavailable")
		}
		if err := conf.CodebergOAuthSetting.LoadClientSecret(); err != nil {
			logrus.WithError(err).Warn("Codeberg OAuth is unavailable")
		}
		if err := conf.IRCLoginSetting.LoadPassword(); err != nil {
			logrus.WithError(err).Warn("Libera.Chat login is unavailable")
		}
		if err := githubnet.Configure(conf.GitHubNetworkSetting); err != nil {
			return nil, err
		}
		var err error
		makeWebEngine, err = captchaWebEngineFactory(conf.WriteCaptchaSetting, postcaptcha.Default)
		if err != nil {
			return nil, err
		}
	}
	// add all service if declared in features on config.yaml
	cfg.In(cfg.Actions{
		"Web": func() {
			ss = append(ss, newWebService(makeWebEngine))
		},
		"Frontend:Web": func() {
			ss = append(ss, newFrontendWebServiceService(makeWebEngine))
		},
		"Docs": func() {
			ss = append(ss, newDocsService())
		},
		"Pprof": func() {
			ss = append(ss, newPprofService())
		},
		"Metrics": func() {
			ss = append(ss, newMetricsService())
		},
	})
	return ss, nil
}
