package rueidislockbp

import (
	"context"
	"fmt"
	"github.com/redis/rueidis"
	"github.com/redis/rueidis/rueidislock"
	"github.snooguts.net/reddit-go/rueidisbp/internal/metrics"
	"strconv"
	"time"
)

type LockOption func(options *rueidislock.LockerOption)

func WithKeyPrefix(prefix string) LockOption {
	return func(options *rueidislock.LockerOption) {
		options.KeyPrefix = prefix
	}
}

func WithKeyValidity(validity time.Duration) LockOption {
	return func(options *rueidislock.LockerOption) {
		options.KeyValidity = validity
	}
}

func WithExtendInterval(interval time.Duration) LockOption {
	return func(options *rueidislock.LockerOption) {
		options.ExtendInterval = interval
	}
}

func WithTryNextAfter(tryNextAfter time.Duration) LockOption {
	return func(options *rueidislock.LockerOption) {
		options.TryNextAfter = tryNextAfter
	}
}

func WithKeyMajority(majority int32) LockOption {
	return func(options *rueidislock.LockerOption) {
		options.KeyMajority = majority
	}
}

func WithNoLoopTracking(noLoopTracking bool) LockOption {
	return func(options *rueidislock.LockerOption) {
		options.NoLoopTracking = noLoopTracking
	}
}

type Locker interface {
	// Lock acquires a distributed redis lock by name by waiting for it. It may return ErrLockerClosed.
	Lock(ctx context.Context, name string) (context.Context, context.CancelFunc, error)
	// TryLock tries to acquire a distributed redis lock by name without waiting. It may return ErrNotLocked.
	TryLock(ctx context.Context, name string) (context.Context, context.CancelFunc, error)
	// ForceLock takes over a distributed redis lock by canceling the original holder. It may return ErrNotLocked.
	ForceLock(ctx context.Context, name string) (context.Context, context.CancelFunc, error)
	// Client exports the underlying rueidis.Client
	Client() rueidis.Client
	// Close closes the underlying rueidis.Client
	Close()
}

// monitoredLocker implements the Locker interface and wraps rueidislock.Locker with metrics
type monitoredLocker struct {
	locker     rueidislock.Locker
	clientName string
}

func (m *monitoredLocker) Lock(ctx context.Context, name string) (context.Context, context.CancelFunc, error) {
	return m.instrumentLockOperation("Lock", func() (context.Context, context.CancelFunc, error) {
		return m.locker.WithContext(ctx, name)
	})
}

func (m *monitoredLocker) TryLock(ctx context.Context, name string) (context.Context, context.CancelFunc, error) {
	return m.instrumentLockOperation("TryLock", func() (context.Context, context.CancelFunc, error) {
		return m.locker.TryWithContext(ctx, name)
	})
}

func (m *monitoredLocker) ForceLock(ctx context.Context, name string) (context.Context, context.CancelFunc, error) {
	return m.instrumentLockOperation("ForceLock", func() (context.Context, context.CancelFunc, error) {
		return m.locker.ForceWithContext(ctx, name)
	})
}

func (m *monitoredLocker) Client() rueidis.Client {
	return m.locker.Client()
}

func (m *monitoredLocker) Close() {
	m.locker.Close()
}

func (m *monitoredLocker) instrumentLockOperation(operation string, fn func() (context.Context, context.CancelFunc, error)) (context.Context, context.CancelFunc, error) {
	start := time.Now()

	metrics.LockActiveRequests.WithLabelValues(m.clientName, operation).Inc()
	defer func() {
		metrics.LockActiveRequests.WithLabelValues(m.clientName, operation).Dec()
	}()

	lockCtx, cancel, err := fn()

	elapsed := time.Since(start).Seconds()
	success := strconv.FormatBool(err == nil)

	metrics.LockLatencySeconds.WithLabelValues(m.clientName, operation, success).Observe(elapsed)
	metrics.LockRequestsTotal.WithLabelValues(m.clientName, operation, success).Inc()

	return lockCtx, cancel, err
}

// NewRueidisLock creates a new monitored Locker that wraps rueidislock.Locker with metrics support.
func NewRueidisLock(clientName string, client rueidis.Client, opts ...LockOption) (Locker, error) {
	cliOpts := rueidislock.LockerOption{
		ClientBuilder: func(_ rueidis.ClientOption) (rueidis.Client, error) {
			return client, nil
		},
		KeyPrefix:      "rueidislock",
		KeyValidity:    5 * time.Second,
		ExtendInterval: 2 * time.Second,
		TryNextAfter:   20 * time.Millisecond,
		KeyMajority:    2,
		NoLoopTracking: false,
		FallbackSETPX:  false,
	}

	for _, opt := range opts {
		opt(&cliOpts)
	}

	rawLocker, err := rueidislock.NewLocker(cliOpts)
	if err != nil {
		return nil, fmt.Errorf("failed to create Rueidis lock: %w", err)
	}

	return &monitoredLocker{
		locker:     rawLocker,
		clientName: clientName,
	}, nil
}
