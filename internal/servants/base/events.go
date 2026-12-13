// Copyright 2023 ROC. All rights reserved.
// Use of this source code is governed by a MIT style
// license that can be found in the LICENSE file.

package base

import (
	"context"
	"fmt"

	"github.com/BZYA-Community/WebsiteCore/internal/core"
	"github.com/BZYA-Community/WebsiteCore/internal/core/ms"
	"github.com/BZYA-Community/WebsiteCore/internal/infra/events"
	"github.com/BZYA-Community/WebsiteCore/internal/model/joint"
	"github.com/BZYA-Community/WebsiteCore/pkg/json"
	"github.com/alimy/tryst/event"
)

type CacheRespEvent struct {
	event.UnimplementedEvent
	ac     core.AppCache
	key    string
	data   any
	expire int64
}

type ExpireRespEvent struct {
	event.UnimplementedEvent
	ac   core.AppCache
	keys []string
}

type ExpireAnyRespEvent struct {
	event.UnimplementedEvent
	ac      core.AppCache
	pattern string
}

type pushPostToSearchEvent struct {
	event.UnimplementedEvent
	fn   func(*ms.Post) error
	post *ms.Post
}

type pushAllPostToSearchEvent struct {
	event.UnimplementedEvent
	fn func() error
}

func OnCacheRespEvent(ac core.AppCache, key string, data any, expire int64) {
	if key == "" {
		return
	}
	events.OnEvent(&CacheRespEvent{
		ac:     ac,
		key:    key,
		data:   data,
		expire: expire,
	})
}

func OnExpireRespEvent(ac core.AppCache, keys ...string) {
	if len(keys) != 0 {
		events.OnEvent(&ExpireRespEvent{
			ac:   ac,
			keys: keys,
		})
	}
}

func OnExpireAnyRespEvent(ac core.AppCache, pattern string) {
	events.OnEvent(&ExpireAnyRespEvent{
		ac:      ac,
		pattern: pattern,
	})
}

func (p *CacheRespEvent) Name() string {
	return "servants.base.CacheRespEvent"
}

func (p *CacheRespEvent) Action() error {
	if p.ac.Exist(p.key) {
		// do nothing
		return nil
	}
	resp := &joint.JsonResp{
		Code: 0,
		Msg:  "success",
		Data: p.data,
	}
	data, err := json.Marshal(resp)
	if err != nil {
		return fmt.Errorf("CacheRespEvent action marshal resp occurs error: %w", err)
	}
	if err = p.ac.Set(p.key, data, p.expire); err != nil {
		return fmt.Errorf("CacheRespEvent action put resp data to redis cache occurs error: %w", err)
	}
	return nil
}

func (p *ExpireRespEvent) Name() string {
	return "servants.base.ExpireRespEvent"
}

func (p *ExpireRespEvent) Action() error {
	return p.ac.Delete(p.keys...)
}

func (p *ExpireAnyRespEvent) Name() string {
	return "servants.base.ExpireAnyRespEvent"
}

func (p *ExpireAnyRespEvent) Action() error {
	return p.ac.DelAny(p.pattern)
}

func (p *pushPostToSearchEvent) Name() string {
	return "servants.base.pushPostToSearchEvent"
}

func (p *pushPostToSearchEvent) Action() error {
	return p.fn(p.post)
}

func (p *pushAllPostToSearchEvent) Name() string {
	return "servants.base.pushAllPostToSearchEvent"
}

func (p *pushAllPostToSearchEvent) Action() error {
	return p.fn()
}

// Search writes stay asynchronous for HTTP callers; the application module
// returns errors to the existing event manager for reporting.
func (s *DaoServant) PushAllPostToSearch() {
	events.OnEvent(&pushAllPostToSearchEvent{fn: func() error { return s.Index.Sync(context.Background()) }})
}
func (s *DaoServant) PushPostToSearch(post *ms.Post) {
	events.OnEvent(&pushPostToSearchEvent{fn: s.Index.Put, post: post})
}
func (s *DaoServant) DeleteSearchPost(post *ms.Post) error { return s.Index.Delete(post) }
