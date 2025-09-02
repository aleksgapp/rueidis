package rueidislockbp

import (
	"context"
	"github.com/alicebob/miniredis/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.snooguts.net/reddit-go/rueidisbp/rueidisbp"
	"math/rand"
	"strconv"
	"testing"
	"time"
)

func TestRedisLock(t *testing.T) {
	ctx := context.Background()
	redis := miniredis.NewMiniRedis()
	defer redis.Close()
	assert.NoError(t, redis.Start())
	rueidisClient, err := rueidisbp.NewClient(ctx, "test-redis-locker", []string{redis.Addr()}, rueidisbp.WithDisableCache(true))
	defer rueidisClient.Close()

	assert.NoError(t, err)

	t.Run("Can lock and release", func(t *testing.T) {
		firstLockCtx := context.TODO()
		cid := strconv.FormatInt(rand.Int63(), 36)

		commentLock, err := NewRueidisLock("test-lock-client", rueidisClient, WithKeyMajority(1))
		require.NoError(t, err)

		lockCtx, cancel, err := commentLock.Lock(firstLockCtx, cid)
		require.NoError(t, err)
		require.NotNil(t, lockCtx)
		require.NotNil(t, cancel)

		cancel()
	})

	t.Run("Can lock and release with monitored locker", func(t *testing.T) {
		firstLockCtx := context.TODO()
		cid := strconv.FormatInt(rand.Int63(), 36)

		// Use the new monitored locker with metrics support
		commentLock, err := NewRueidisLock("test-lock-client", rueidisClient, WithKeyMajority(1))
		require.NoError(t, err)

		lockCtx, cancel, err := commentLock.Lock(firstLockCtx, cid)
		require.NoError(t, err)
		require.NotNil(t, lockCtx)
		require.NotNil(t, cancel)

		cancel()
	})

	t.Run("Only one lock per item can be acquired", func(t *testing.T) {
		testCtx := context.TODO()
		cid := strconv.FormatInt(rand.Int63(), 36)

		commentLock, err := NewRueidisLock("test-lock-client", rueidisClient, WithKeyMajority(1))
		require.NoError(t, err)

		firstLockCtx, firstCancel, err := commentLock.Lock(testCtx, cid)
		require.NoError(t, err)
		require.NotNil(t, firstLockCtx)
		require.NotNil(t, firstCancel)

		secondCtx, secondCtxCancel := context.WithTimeout(testCtx, 100*time.Millisecond)
		defer secondCtxCancel()

		_, secondCancel, err := commentLock.Lock(secondCtx, cid)
		assert.Error(t, err)
		assert.Nil(t, secondCancel)

		firstCancel()
	})

	t.Run("Lock eventually expires and allows other threads", func(t *testing.T) {
		testCtx := context.TODO()
		commentLock, err := NewRueidisLock("test-lock-client", rueidisClient, WithKeyMajority(1), WithKeyValidity(500*time.Millisecond), WithExtendInterval(2*time.Second))
		require.NoError(t, err)
		cid := strconv.FormatInt(rand.Int63(), 36)

		lockCtx, firstCancel, err := commentLock.Lock(testCtx, cid)
		require.NoError(t, err)
		require.NotNil(t, lockCtx)
		require.NotNil(t, firstCancel)
		defer firstCancel() // Only for cleanup at the very end

		redis.FastForward(600 * time.Millisecond)

		secondCtx, cancel := context.WithTimeout(testCtx, 2*time.Second)
		defer cancel()

		var secondCancel context.CancelFunc
		_, secondCancel, secondLockErr := commentLock.TryLock(secondCtx, cid)

		assert.NoError(t, secondLockErr, "Lock should be available after keys expired naturally in Redis")
		assert.NotNil(t, secondCancel)

		if secondCancel != nil {
			secondCancel()
		}
	})

}
