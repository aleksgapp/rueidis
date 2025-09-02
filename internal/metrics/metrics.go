package metrics

import (
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
	"github.snooguts.net/reddit-go/baseplate/v2/metricsbp"
)

const (
	ClientNameLabel = "redis_client_name"
	SuccessLabel    = "redis_success"
	CommandLabel    = "redis_command"
)

var (
	// GlobalRegistry should be used to register all metrics from rueidisbp
	// to ensure they do not conflict with similarly named metrics
	GlobalRegistry = prometheus.WrapRegistererWith(prometheus.Labels{
		"baseplate_go": "reddit-go/rueidisbp",
	}, prometheus.DefaultRegisterer)

	LatencySeconds = promauto.With(GlobalRegistry).NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "rueidis_client_latency_seconds",
			Help:    "latency histogram",
			Buckets: metricsbp.DefaultLatencyBuckets,
		},
		[]string{ClientNameLabel, CommandLabel, SuccessLabel},
	)

	ActiveRequests = promauto.With(GlobalRegistry).NewGaugeVec(
		prometheus.GaugeOpts{
			Name: "rueidis_client_active_requests",
			Help: "total requests that are in-flight",
		},
		[]string{ClientNameLabel, CommandLabel},
	)

	RequestsTotal = promauto.With(GlobalRegistry).NewCounterVec(
		prometheus.CounterOpts{
			Name: "rueidis_client_requests_total",
			Help: "total request counter",
		},
		[]string{ClientNameLabel, CommandLabel, SuccessLabel},
	)

	DialAttempts = promauto.With(GlobalRegistry).NewCounterVec(
		prometheus.CounterOpts{
			Name: "rueidis_client_dial_attempts",
			Help: "total dial attempt to redis",
		}, []string{ClientNameLabel})

	DialLatency = promauto.With(GlobalRegistry).NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "rueidis_client_dial_latency_seconds",
			Help:    "dial latency in seconds",
			Buckets: metricsbp.DefaultLatencyBuckets,
		}, []string{ClientNameLabel})

	DialSuccess = promauto.With(GlobalRegistry).NewCounterVec(
		prometheus.CounterOpts{
			Name: "rueidis_client_dial_success",
			Help: "total dial successes",
		}, []string{ClientNameLabel})

	LocalCacheHits = promauto.With(GlobalRegistry).NewCounterVec(
		prometheus.CounterOpts{
			Name: "rueidis_local_cache_hit_count",
			Help: "total local cache hits",
		}, []string{ClientNameLabel})

	LocalCacheMisses = promauto.With(GlobalRegistry).NewCounterVec(prometheus.CounterOpts{
		Name: "rueidis_local_cache_miss_count",
		Help: "total local cache misses",
	}, []string{ClientNameLabel})

	// Lock-specific metrics
	LockLatencySeconds = promauto.With(GlobalRegistry).NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "rueidis_lock_latency_seconds",
			Help:    "lock operation latency histogram",
			Buckets: metricsbp.DefaultLatencyBuckets,
		},
		[]string{ClientNameLabel, "lock_operation", SuccessLabel},
	)

	LockActiveRequests = promauto.With(GlobalRegistry).NewGaugeVec(
		prometheus.GaugeOpts{
			Name: "rueidis_lock_active_requests",
			Help: "total lock requests that are in-flight",
		},
		[]string{ClientNameLabel, "lock_operation"},
	)

	LockRequestsTotal = promauto.With(GlobalRegistry).NewCounterVec(
		prometheus.CounterOpts{
			Name: "rueidis_lock_requests_total",
			Help: "total lock request counter",
		},
		[]string{ClientNameLabel, "lock_operation", SuccessLabel},
	)
)
