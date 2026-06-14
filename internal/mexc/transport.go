package mexc

import (
	"context"
	"net"
	"net/http"
	"time"
)

func systemTransport(httpProxy string, timeout time.Duration) *http.Transport {
	return &http.Transport{
		Proxy:               proxyFunc(httpProxy),
		DialContext:         newDialer().DialContext,
		TLSHandshakeTimeout: 10 * time.Second,
	}
}

func newDialer() *net.Dialer {
	return &net.Dialer{
		Timeout:   10 * time.Second,
		KeepAlive: 30 * time.Second,
		Resolver:  trustedResolver(),
	}
}

func trustedResolver() *net.Resolver {
	return &net.Resolver{
		PreferGo: true,
		Dial: func(ctx context.Context, network, address string) (net.Conn, error) {
			d := net.Dialer{Timeout: 5 * time.Second}
			return d.DialContext(ctx, "udp", "223.5.5.5:53")
		},
	}
}
