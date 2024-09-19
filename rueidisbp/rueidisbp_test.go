package rueidisbp

import (
	"context"
	"github.com/alicebob/miniredis/v2"
	"github.com/stretchr/testify/assert"
	"testing"
)

func TestNewClient(t *testing.T) {
	t.Run("default", func(t *testing.T) {
		mr := miniredis.NewMiniRedis()
		defer mr.Close()

		assert.NoError(t, mr.Start())

		cli, err := NewClient(context.TODO(),
			"test",
			[]string{mr.Addr()},
			WithDisableCache(true))
		defer cli.Close()

		assert.NoError(t, err)
	})

	t.Run("with auth", func(t *testing.T) {
		mr := miniredis.NewMiniRedis()
		defer mr.Close()

		mr.RequireUserAuth("test", "test")
		assert.NoError(t, mr.Start())

		t.Run("success", func(t *testing.T) {
			cli, err := NewClient(context.TODO(),
				"test",
				[]string{mr.Addr()},
				WithDisableCache(true),
				WithAuthCredentials("test", "test"))
			defer cli.Close()

			assert.NoError(t, err)
		})

		t.Run("failure", func(t *testing.T) {
			_, err := NewClient(context.TODO(),
				"test",
				[]string{mr.Addr()},
				WithDisableCache(true))

			assert.ErrorContains(t, err, "NOAUTH Authentication required")
		})
	})

}
