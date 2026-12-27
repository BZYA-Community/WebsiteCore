package web

import (
	"bytes"
	"testing"

	"github.com/BZYA-Community/WebsiteCore/internal/conf"
	"github.com/BZYA-Community/WebsiteCore/internal/core"
	"github.com/BZYA-Community/WebsiteCore/internal/core/ms"
	"github.com/BZYA-Community/WebsiteCore/internal/dao/cache"
	model "github.com/BZYA-Community/WebsiteCore/internal/model/web"
	"github.com/redis/rueidis"
)

type avatarSnapshotTestCache struct {
	core.AppCache
	entries map[string][]byte
}

func (c *avatarSnapshotTestCache) Get(key string) ([]byte, error) {
	if body, found := c.entries[key]; found {
		return body, nil
	}
	return nil, rueidis.Nil
}

func (c *avatarSnapshotTestCache) Set(key string, body []byte, _ int64) error {
	c.entries[key] = bytes.Clone(body)
	return nil
}

func TestAvatarChangeSkipsCachedAuthorAvatarsForAllViewers(t *testing.T) {
	ac := &avatarSnapshotTestCache{entries: make(map[string][]byte)}
	servant := &looseSrv{
		ac:                    ac,
		prefixIdxTweetsNewest: conf.PrefixIdxTweetsNewest,
		prefixIdxTweetsHots:   conf.PrefixIdxTweetsHots,
		prefixTweetComment:    conf.PrefixTweetComment,
	}
	const unrelatedKey = conf.KeySiteStatus
	const unversionedGuestKey = conf.PrefixIdxTweetsNewest + "_:0:20"
	unrelated := []byte(`{"online":2}`)
	const originalAvatar = `{"data":{"list":[{"user":{"id":7,"avatar":"https://example.test/approved.png"}}]}}`
	const currentAvatar = `{"data":{"list":[{"user":{"id":7,"avatar":"https://avatars.githubusercontent.com/u/9217"}}]}}`
	if err := ac.Set(unrelatedKey, unrelated, 120); err != nil {
		t.Fatal(err)
	}
	// A deployment may start with rendered pages from the previous implementation.
	if err := ac.Set(unversionedGuestKey, []byte(originalAvatar), 120); err != nil {
		t.Fatal(err)
	}
	otherUser := &ms.User{Model: &ms.Model{ID: 8}, Username: "another-viewer"}
	timeline := func(style string, user *ms.User) func() ([]byte, string, bool) {
		return func() ([]byte, string, bool) {
			req := &model.TimelineReq{BaseInfo: model.BaseInfo{User: user}, Style: style}
			resp, key, ok := servant.indexTweetsFromCache(req, 20, 0)
			if !ok {
				return nil, key, false
			}
			return resp.JsonResp, key, true
		}
	}
	routes := []struct {
		name   string
		lookup func() ([]byte, string, bool)
	}{
		{name: "guest timeline", lookup: timeline(model.StyleTweetsNewest, nil)},
		{name: "other viewer timeline", lookup: timeline(model.StyleTweetsHots, otherUser)},
		{name: "cached replies", lookup: func() ([]byte, string, bool) {
			resp, key, ok := servant.tweetCommentsFromCache(&model.TweetCommentsReq{TweetId: 11, Style: "newest"}, 20, 0)
			if !ok {
				return nil, key, false
			}
			return resp.JsonResp, key, true
		}},
	}
	oldKeys := make([]string, len(routes))
	for index, route := range routes {
		_, key, hit := route.lookup()
		if hit || key == "" {
			t.Fatalf("%s: expected cache miss with a writable key, got key=%q hit=%v", route.name, key, hit)
		}
		oldKeys[index] = key
		if err := ac.Set(key, []byte(originalAvatar), 120); err != nil {
			t.Fatal(err)
		}
		if body, _, ok := route.lookup(); !ok || string(body) != originalAvatar {
			t.Fatalf("%s: initial response was not cached", route.name)
		}
	}

	if err := cache.ExpireAvatarSnapshots(ac); err != nil {
		t.Fatal(err)
	}

	for index, route := range routes {
		t.Run(route.name, func(t *testing.T) {
			// A request begun before the avatar change can finish writing afterward.
			if err := ac.Set(oldKeys[index], []byte(originalAvatar), 120); err != nil {
				t.Fatal(err)
			}
			_, key, hit := route.lookup()
			if hit || key == "" || key == oldKeys[index] {
				t.Fatalf("stale response remains selectable after changing the avatar, key=%q hit=%v", key, hit)
			}
			if err := ac.Set(key, []byte(currentAvatar), 120); err != nil {
				t.Fatal(err)
			}
			if body, _, ok := route.lookup(); !ok || string(body) != currentAvatar {
				t.Fatal("updated author avatar was not cached")
			}
		})
	}
	if body, err := ac.Get(unrelatedKey); err != nil || !bytes.Equal(body, unrelated) {
		t.Fatal("changing an avatar invalidated an unrelated cache entry")
	}
}

func TestFollowingTimelineBypassesRenderedPages(t *testing.T) {
	ac := &avatarSnapshotTestCache{entries: map[string][]byte{
		conf.PrefixIdxTweetsFollowing + "viewer:0:20:avatars:initial": []byte("old followers-only post"),
	}}
	servant := &looseSrv{ac: ac}
	req := &model.TimelineReq{Style: model.StyleTweetsFollowing}
	req.User = &ms.User{Model: &ms.Model{ID: 8}, Username: "viewer"}
	if resp, key, hit := servant.indexTweetsFromCache(req, 20, 0); hit || resp != nil || key != "" {
		t.Fatalf("following timeline reused or could write a cached page: key=%q hit=%v", key, hit)
	}
}
