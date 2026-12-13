package cache

import (
	"context"
	"crypto/rand"
	"os"
	"testing"
	"time"

	"github.com/BZYA-Community/WebsiteCore/internal/conf"
	"github.com/redis/rueidis"
)

func TestOpsDerivedCacheKey(t *testing.T) {
	for _, prefix := range []string{conf.PrefixUserInfo, conf.PrefixNewestTweets, conf.PrefixMessages, conf.PrefixUnreadmsg} {
		if !isDerivedCacheKey(prefix + "entry") {
			t.Errorf("missing derived cache prefix %s", prefix)
		}
	}
	for _, key := range []string{
		conf.KeySiteStatus,
		conf.PrefixOnlineUser + "1",
		avatarSnapshotsRevision,
		"websitecore:account-security:v1:session",
		"paopao:chat:dedup:1",
		"paopao:user:private:1",
		"otherproject:paopao:messages:1",
	} {
		if isDerivedCacheKey(key) {
			t.Errorf("refresh would delete %s", key)
		}
	}
}

func TestOpsRefreshWithoutRedis(t *testing.T) {
	if count, err := RefreshDerivedRedis(context.Background(), nil); count != 0 || err == nil {
		t.Fatal("refresh must report unavailable Redis")
	}
}

// This test refreshes the cache allowlist. Run it only against disposable Redis.
func TestOpsRefreshRedis(t *testing.T) {
	addr := os.Getenv("WEBSITECORE_OPS_TEST_REDIS")
	if addr == "" {
		t.Skip("disposable Redis address is not configured")
	}
	client, err := rueidis.NewClient(rueidis.ClientOption{InitAddress: []string{addr}, DisableCache: true})
	if err != nil {
		t.Fatal("cannot connect to disposable Redis")
	}
	defer client.Close()
	token := rand.Text()
	derived := conf.PrefixNewestTweets + token
	preserved := "paopao:chat:dedup:" + token
	external := "websitecore:account-security:v1:" + token
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	for _, key := range []string{derived, preserved, external} {
		if err := client.Do(ctx, client.B().Set().Key(key).Value("test").Ex(time.Minute).Build()).Error(); err != nil {
			t.Fatal("cannot insert Redis fixture")
		}
	}
	readRevision := func() string {
		value, err := client.Do(ctx, client.B().Get().Key(avatarSnapshotsRevision).Build()).ToString()
		if err != nil && !rueidis.IsRedisNil(err) {
			t.Fatal("cannot read Redis cache revision")
		}
		return value
	}
	before := readRevision()
	removed, err := RefreshDerivedRedis(ctx, client)
	if err != nil || removed < 1 {
		t.Fatalf("Redis refresh removed %d keys, error=%v", removed, err)
	}
	if after := readRevision(); after == "" || after == before {
		t.Fatal("avatar snapshot cache generation was not refreshed")
	}
	if err := client.Do(ctx, client.B().Get().Key(derived).Build()).Error(); !rueidis.IsRedisNil(err) {
		t.Fatal("derived cache survived refresh")
	}
	if err := client.Do(ctx, client.B().Set().Key(derived).Value("refilled").Build()).Error(); err != nil {
		t.Fatal("cannot refill Redis fixture")
	}
	before = readRevision()
	start := make(chan struct{})
	filtered := make(chan error, 3)
	for range 3 {
		go func() {
			<-start
			_, err := RefreshDerivedRedis(ctx, client)
			filtered <- err
		}()
	}
	close(start)
	for range 3 {
		if err := <-filtered; err != nil {
			t.Fatalf("competing cache refresh failed: %v", err)
		}
	}
	if after := readRevision(); after == "" || after == before {
		t.Fatal("competing refreshes did not invalidate the avatar cache")
	}
	if err := client.Do(ctx, client.B().Get().Key(derived).Build()).Error(); !rueidis.IsRedisNil(err) {
		t.Fatal("refilled cache survived competing refreshes")
	}
	for _, key := range []string{preserved, external} {
		value, err := client.Do(ctx, client.B().Get().Key(key).Build()).ToString()
		if err != nil || value != "test" {
			t.Fatal("Redis refresh changed state outside the cache allowlist")
		}
	}
}
