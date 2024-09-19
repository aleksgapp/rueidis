package metrics

import (
	"context"
	"errors"
	"github.com/redis/rueidis"
	"github.com/redis/rueidis/mock"
	"github.com/redis/rueidis/rueidishook"
	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"
	"testing"
	"time"
)

func TestMetricsHook(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mocked := mock.NewClient(ctrl)
	hooked := rueidishook.WithHook(mocked, NewMonitoringHook("test"))

	ctx := context.Background()

	t.Run("Do", func(t *testing.T) {
		t.Run("success_miss", func(t *testing.T) {
			mocked.EXPECT().Do(ctx, mock.Match("GET", "a")).Return(mock.Result(mock.RedisNil()))

			res := hooked.Do(ctx, hooked.B().Get().Key("a").Build())
			assert.True(t, rueidis.IsRedisNil(res.Error()), "mock expects a miss")
		})
		t.Run("success_result", func(t *testing.T) {
			mocked.EXPECT().Do(ctx, mock.Match("GET", "a")).Return(mock.Result(mock.RedisString("res_a")))

			res, err := hooked.Do(ctx, hooked.B().Get().Key("a").Build()).ToString()
			assert.NoError(t, err)
			assert.Equal(t, "res_a", res)
		})
		t.Run("error", func(t *testing.T) {
			mocked.EXPECT().Do(ctx, mock.Match("GET", "a")).Return(mock.ErrorResult(errors.New("test err")))

			_, err := hooked.Do(ctx, hooked.B().Get().Key("a").Build()).ToString()
			assert.ErrorContains(t, err, "test err")
		})
	})

	t.Run("DoCache", func(t *testing.T) {
		t.Run("success_miss", func(t *testing.T) {
			mocked.EXPECT().DoCache(ctx, mock.Match("GET", "a"), time.Second).Return(mock.Result(mock.RedisNil()))

			res := hooked.DoCache(ctx, hooked.B().Get().Key("a").Cache(), time.Second)
			assert.True(t, rueidis.IsRedisNil(res.Error()), "mock expects a miss")
		})
		t.Run("success_result", func(t *testing.T) {
			mocked.EXPECT().DoCache(ctx, mock.Match("GET", "a"), time.Second).Return(mock.Result(mock.RedisString("res_a")))

			res, err := hooked.DoCache(ctx, hooked.B().Get().Key("a").Cache(), time.Second).ToString()
			assert.NoError(t, err)
			assert.Equal(t, "res_a", res)
		})
		t.Run("error", func(t *testing.T) {
			mocked.EXPECT().DoCache(ctx, mock.Match("GET", "a"), time.Second).Return(mock.ErrorResult(errors.New("test err")))

			_, err := hooked.DoCache(ctx, hooked.B().Get().Key("a").Cache(), time.Second).ToString()
			assert.ErrorContains(t, err, "test err")
		})
	})

	t.Run("DoMulti", func(t *testing.T) {
		t.Run("all_cases", func(t *testing.T) {
			mocked.EXPECT().DoMulti(ctx,
				mock.Match("GET", "c"),
				mock.Match("GET", "d"),
				mock.Match("GET", "e")).Return([]rueidis.RedisResult{
				mock.Result(mock.RedisNil()),
				mock.Result(mock.RedisString("res_d")),
				mock.ErrorResult(errors.New("test err")),
			})

			res := hooked.DoMulti(ctx,
				hooked.B().Get().Key("c").Build(),
				hooked.B().Get().Key("d").Build(),
				hooked.B().Get().Key("e").Build(),
			)

			assert.Len(t, res, 3, "response length doesn't match")
			assert.True(t, rueidis.IsRedisNil(res[0].Error()), "mock returns a miss")

			resStr, err := res[1].ToString()
			assert.NoError(t, err)
			assert.Equal(t, "res_d", resStr)

			assert.ErrorContains(t, res[2].Error(), "test err")
		})
	})

	t.Run("DoMultiCache", func(t *testing.T) {
		t.Run("all_cases", func(t *testing.T) {
			mocked.EXPECT().DoMultiCache(ctx,
				mock.Match("GET", "c"),
				mock.Match("GET", "d"),
				mock.Match("GET", "e")).Return([]rueidis.RedisResult{
				mock.Result(mock.RedisNil()),
				mock.Result(mock.RedisString("res_d")),
				mock.ErrorResult(errors.New("test err")),
			})

			res := hooked.DoMultiCache(ctx,
				rueidis.CT(hooked.B().Get().Key("c").Cache(), time.Second),
				rueidis.CT(hooked.B().Get().Key("d").Cache(), time.Second),
				rueidis.CT(hooked.B().Get().Key("e").Cache(), time.Second),
			)

			assert.Len(t, res, 3, "response length doesn't match")
			assert.True(t, rueidis.IsRedisNil(res[0].Error()), "mock returns a miss")

			resStr, err := res[1].ToString()
			assert.NoError(t, err)
			assert.Equal(t, "res_d", resStr)

			assert.ErrorContains(t, res[2].Error(), "test err")
		})
	})
}
