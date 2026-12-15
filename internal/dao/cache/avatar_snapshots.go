package cache

import (
	"crypto/rand"

	"github.com/BZYA-Community/WebsiteCore/internal/core"
	"github.com/redis/rueidis"
)

const avatarSnapshotsRevision = "paopao:avatar-snapshots:revision"

// GetAvatarSnapshot reads a rendered page in the current avatar revision and
// returns the key to use if the caller rebuilds it. Cache writes queued before
// an avatar change retain the old key, so they cannot restore a stale page.
func GetAvatarSnapshot(ac core.AppCache, pageKey string) (string, []byte) {
	revision, err := ac.Get(avatarSnapshotsRevision)
	if rueidis.IsRedisNil(err) {
		revision = []byte("initial")
	} else if err != nil || len(revision) == 0 {
		return "", nil
	}
	key := pageKey + ":avatars:" + string(revision)
	data, err := ac.Get(key)
	if err != nil {
		return key, nil
	}
	return key, data
}

func ExpireAvatarSnapshots(ac core.AppCache) error {
	return ac.Set(avatarSnapshotsRevision, []byte(rand.Text()), 0)
}
