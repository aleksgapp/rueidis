package metrics

import (
	"context"
	"github.com/redis/rueidis"
	"github.com/redis/rueidis/rueidishook"
	"strconv"
	"time"
)

type metricsHook struct {
	clientName string
}

func NewMonitoringHook(clientName string) rueidishook.Hook {
	return &metricsHook{
		clientName: clientName,
	}
}

func (m metricsHook) Do(client rueidis.Client, ctx context.Context, cmd rueidis.Completed) (resp rueidis.RedisResult) {
	start := time.Now()

	ActiveRequests.WithLabelValues(m.clientName, "Do").Inc()
	defer func() {
		elapsed := time.Since(start).Seconds()
		success := strconv.FormatBool(!checkIsError(resp.Error()))

		ActiveRequests.WithLabelValues(m.clientName, "Do").Dec()
		LatencySeconds.WithLabelValues(m.clientName, "Do", success).Observe(elapsed)
	}()

	return client.Do(ctx, cmd)
}

func (m metricsHook) DoMulti(client rueidis.Client, ctx context.Context, multi ...rueidis.Completed) (resps []rueidis.RedisResult) {
	start := time.Now()

	ActiveRequests.WithLabelValues(m.clientName, "DoMulti").Inc()
	defer func() {
		elapsed := time.Since(start).Seconds()
		success := strconv.FormatBool(!checkHasError(resps))

		ActiveRequests.WithLabelValues(m.clientName, "DoMulti").Dec()
		LatencySeconds.WithLabelValues(m.clientName, "DoMulti", success).Observe(elapsed)
	}()

	return client.DoMulti(ctx, multi...)
}

func (m metricsHook) DoCache(client rueidis.Client, ctx context.Context, cmd rueidis.Cacheable, ttl time.Duration) (resp rueidis.RedisResult) {
	start := time.Now()

	ActiveRequests.WithLabelValues(m.clientName, "DoCache").Inc()
	defer func() {
		elapsed := time.Since(start).Seconds()
		success := strconv.FormatBool(!checkIsError(resp.Error()))

		ActiveRequests.WithLabelValues(m.clientName, "DoCache").Dec()
		LatencySeconds.WithLabelValues(m.clientName, "DoCache", success).Observe(elapsed)
	}()

	resp = client.DoCache(ctx, cmd, ttl)
	if resp.NonRedisError() == nil {
		if resp.IsCacheHit() {
			LocalCacheHits.WithLabelValues(m.clientName).Add(1)
		} else {
			LocalCacheMisses.WithLabelValues(m.clientName).Add(1)
		}
	}

	return resp
}

func (m metricsHook) DoMultiCache(client rueidis.Client, ctx context.Context, multi ...rueidis.CacheableTTL) (resps []rueidis.RedisResult) {
	start := time.Now()

	ActiveRequests.WithLabelValues(m.clientName, "DoMultiCache").Inc()
	defer func() {
		elapsed := time.Since(start).Seconds()
		success := strconv.FormatBool(!checkHasError(resps))

		ActiveRequests.WithLabelValues(m.clientName, "DoMultiCache").Dec()
		LatencySeconds.WithLabelValues(m.clientName, "DoMultiCache", success).Observe(elapsed)
	}()

	resps = client.DoMultiCache(ctx, multi...)
	for _, resp := range resps {
		if resp.NonRedisError() == nil {
			if resp.IsCacheHit() {
				LocalCacheHits.WithLabelValues(m.clientName).Add(1)
			} else {
				LocalCacheMisses.WithLabelValues(m.clientName).Add(1)
			}
		}
	}
	return resps
}

func (m metricsHook) Receive(client rueidis.Client, ctx context.Context, subscribe rueidis.Completed, fn func(msg rueidis.PubSubMessage)) (err error) {
	start := time.Now()

	ActiveRequests.WithLabelValues(m.clientName, "Receive").Inc()
	defer func() {
		elapsed := time.Since(start).Seconds()
		success := strconv.FormatBool(!checkIsError(err))

		ActiveRequests.WithLabelValues(m.clientName, "Receive").Dec()
		LatencySeconds.WithLabelValues(m.clientName, "Receive", success).Observe(elapsed)
	}()

	return client.Receive(ctx, subscribe, fn)
}

func (m metricsHook) DoStream(client rueidis.Client, ctx context.Context, cmd rueidis.Completed) rueidis.RedisResultStream {
	return client.DoStream(ctx, cmd)
}

func (m metricsHook) DoMultiStream(client rueidis.Client, ctx context.Context, multi ...rueidis.Completed) rueidis.MultiRedisResultStream {
	return client.DoMultiStream(ctx, multi...)
}

// checkHasError iterates results and see if any of them failed with an error other than redis.Nil (a miss)
func checkHasError(s []rueidis.RedisResult) bool {
	for _, result := range s {
		if err := result.Error(); checkIsError(err) {
			return true
		}
	}
	return false
}

// checkIsError checks an error and returns true only if it is an error and not a miss.
func checkIsError(err error) bool {
	return err != nil && !rueidis.IsRedisNil(err)
}
