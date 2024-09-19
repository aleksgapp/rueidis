package metrics

import (
	"crypto/tls"
	"net"
	"time"
)

type DialFunction = func(string, *net.Dialer, *tls.Config) (conn net.Conn, err error)

func NewMonitoredDialFunction(clientName string, dfn DialFunction) DialFunction {
	if dfn == nil {
		return trackDialing(clientName, defaultDialFn)
	}

	return trackDialing(clientName, dfn)
}

func trackDialing(clientName string, dfn DialFunction) func(string, *net.Dialer, *tls.Config) (conn net.Conn, err error) {
	return func(network string, dialer *net.Dialer, tlsConfig *tls.Config) (conn net.Conn, err error) {
		DialAttempts.WithLabelValues(clientName).Add(1)
		start := time.Now()

		conn, err = dfn(network, dialer, tlsConfig)
		if err != nil {
			return nil, err
		}

		DialLatency.WithLabelValues(clientName).Observe(time.Since(start).Seconds())
		DialSuccess.WithLabelValues(clientName).Add(1)
		return conn, nil
	}
}

func defaultDialFn(dst string, dialer *net.Dialer, cfg *tls.Config) (conn net.Conn, err error) {
	if cfg != nil {
		return tls.DialWithDialer(dialer, "tcp", dst, cfg)
	}
	return dialer.Dial("tcp", dst)
}
