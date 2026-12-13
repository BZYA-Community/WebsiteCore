package cache

import (
	"context"
	"crypto/rand"
	"errors"
	"strings"

	"github.com/BZYA-Community/WebsiteCore/internal/conf"
	"github.com/redis/rueidis"
)

var derivedCachePrefixes = []string{
	conf.PrefixNewestTweets,
	conf.PrefixHotsTweets,
	conf.PrefixFollowingTweets,
	conf.PrefixUserTweets,
	conf.PrefixIdxTweetsNewest,
	conf.PrefixIdxTweetsHots,
	conf.PrefixIdxTweetsFollowing,
	conf.PrefixIdxTrends,
	conf.PrefixMessages,
	conf.PrefixUserInfo,
	conf.PrefixUserProfile,
	conf.PrefixMyFollowIds,
	conf.PrefixTweetComment,
	conf.PrefixUnreadmsg,
}

func isDerivedCacheKey(key string) bool {
	for _, prefix := range derivedCachePrefixes {
		if strings.HasPrefix(key, prefix) {
			return true
		}
	}
	return false
}

// RefreshDerivedRedis invalidates rendered page snapshots and removes cache
// entries that can be rebuilt from site data. Other Redis state is independent.
func RefreshDerivedRedis(ctx context.Context, client rueidis.Client) (int64, error) {
	if client == nil {
		return 0, errors.New("redis cache client is unavailable")
	}
	var removed int64
	for _, node := range client.Nodes() {
		var cursor uint64
		for {
			page, err := node.Do(ctx, node.B().Scan().Cursor(cursor).Match("paopao:*").Count(128).Build()).AsScanEntry()
			if err != nil {
				return removed, err
			}
			var commands []rueidis.Completed
			for _, key := range page.Elements {
				if isDerivedCacheKey(key) {
					commands = append(commands, client.B().Unlink().Key(key).Build())
				}
			}
			if len(commands) != 0 {
				var batchErr error
				for _, reply := range client.DoMulti(ctx, commands...) {
					count, err := reply.AsInt64()
					if err != nil {
						batchErr = err
						continue
					}
					removed += count
				}
				if batchErr != nil {
					return removed, batchErr
				}
			}
			cursor = page.Cursor
			if cursor == 0 {
				break
			}
		}
	}
	// Rotate after scanning so requests that repopulate a page during the scan
	// cannot leave a rendered page in the current generation.
	err := client.Do(ctx, client.B().Set().Key(avatarSnapshotsRevision).Value(rand.Text()).Build()).Error()
	return removed, err
}
