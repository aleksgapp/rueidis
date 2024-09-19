package rueidisbp

import (
	"context"
	"github.com/redis/rueidis"
	"github.com/redis/rueidis/rueidishook"
	"github.snooguts.net/reddit-go/rueidisbp/internal/metrics"
)

type ClientOption func(options *rueidis.ClientOption)

// WithClientTrackingOptions takes in a set of options that will be appended to CLIENT TRACKING ON command when the
// connection is established. The default is []string{"OPTIN"}
func WithClientTrackingOptions(opts []string) ClientOption {
	return func(options *rueidis.ClientOption) {
		options.ClientTrackingOptions = opts
	}
}

// WithForceSingleClient force the usage of a single client connection, without letting the lib guessing
// if redis instance is a cluster or a single redis instance.
func WithForceSingleClient(singleClient bool) ClientOption {
	return func(options *rueidis.ClientOption) {
		options.ForceSingleClient = singleClient
	}
}

// WithAuthCredentials specifies redis auth parameters - username and password.
func WithAuthCredentials(username string, password string) ClientOption {
	return func(options *rueidis.ClientOption) {
		options.Username = username
		options.Password = password
	}
}

// WithReplicaOnly when enabled the client will only try to connect to readonly replicas of redis setup.
func WithReplicaOnly(replicaOnly bool) ClientOption {
	return func(options *rueidis.ClientOption) {
		options.ReplicaOnly = replicaOnly
	}
}

// WithSendToReplicas accepts a function that returns true if the command should be sent to replicas.
// NOTE: Currently only used for cluster client. This function can't be used with ReplicaOnly option.
func WithSendToReplicas(fn func(completed rueidis.Completed) bool) ClientOption {
	return func(options *rueidis.ClientOption) {
		options.SendToReplicas = fn
	}
}

// WithPipelineMultiplex determines how many tcp connections used to pipeline commands to one redis instance.
// The default for single and sentinel clients is 2, which means 4 connections (2^2).
// The default for cluster clients is 0, which means 1 connection (2^0).
func WithPipelineMultiplex(count int) ClientOption {
	return func(options *rueidis.ClientOption) {
		options.PipelineMultiplex = count
	}
}

// WithAlwaysPipeline makes rueidis.Client always pipeline redis commands even if they are not issued concurrently.
func WithAlwaysPipeline(alwaysPipelining bool) ClientOption {
	return func(options *rueidis.ClientOption) {
		options.AlwaysPipelining = alwaysPipelining
	}
}

// WithDisableCache when true falls back Client.DoCache/Client.DoMultiCache to Client.Do/Client.DoMulti
func WithDisableCache(disableCache bool) ClientOption {
	return func(options *rueidis.ClientOption) {
		options.DisableCache = disableCache
	}
}

// WithCacheSizeEachConn sets the redis client side cache size that bind to each TCP connection to a single redis instance.
// The default is rueidis.DefaultCacheBytes.
func WithCacheSizeEachConn(size int) ClientOption {
	return func(options *rueidis.ClientOption) {
		options.CacheSizeEachConn = size
	}
}

// WithBlockingPoolSize is the size of the connection pool shared by blocking commands (ex BLPOP, XREAD with BLOCK).
// The default is DefaultPoolSize.
func WithBlockingPoolSize(size int) ClientOption {
	return func(options *rueidis.ClientOption) {
		options.BlockingPoolSize = size
	}
}

// WithBlockingPipelineSize sets the threshold of a pipeline that will be treated as blocking commands when exceeding it.
func WithBlockingPipelineSize(size int) ClientOption {
	return func(options *rueidis.ClientOption) {
		options.BlockingPipeline = size
	}
}

// NewClient creates a new rueidis.Client with monitoring enabled.
// Required options are client name and a list of contact points for redis nodes.
// Additional client options can be specified with a set of ClientOptions.
func NewClient(ctx context.Context, clientName string, addresses []string, opts ...ClientOption) (client rueidis.Client, err error) {
	cliOpts := rueidis.ClientOption{
		ClientName:  clientName,
		InitAddress: addresses,
	}

	for _, opt := range opts {
		opt(&cliOpts)
	}

	// Wrap dialer with monitored dialer.
	cliOpts.DialFn = metrics.NewMonitoredDialFunction(cliOpts.ClientName, cliOpts.DialFn)

	cli, err := rueidis.NewClient(cliOpts)
	if err != nil {
		return nil, err
	}

	// Add monitoring hook
	cli = rueidishook.WithHook(cli, metrics.NewMonitoringHook(cliOpts.ClientName))

	if err = cli.Do(ctx, cli.B().Ping().Build()).Error(); err != nil {
		return nil, err
	}

	return cli, nil
}
