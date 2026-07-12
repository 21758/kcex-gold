package market

import (
	"context"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"time"
)

const defaultTimeout = 30 * time.Second

type HTTPClient struct {
	http *http.Client
}

func NewHTTPClient(httpProxy string) *HTTPClient {
	return &HTTPClient{
		http: &http.Client{
			Timeout:   defaultTimeout,
			Transport: newTransport(httpProxy),
		},
	}
}

func (c *HTTPClient) Get(ctx context.Context, fullURL string) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, fullURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("User-Agent", "mecx/1.0")

	resp, err := c.http.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode >= 400 {
		return raw, &HTTPError{StatusCode: resp.StatusCode, Body: string(raw)}
	}
	return raw, nil
}

func (c *HTTPClient) GetJSON(ctx context.Context, baseURL, path string, params url.Values) ([]byte, error) {
	u, err := url.Parse(baseURL + path)
	if err != nil {
		return nil, err
	}
	if len(params) > 0 {
		u.RawQuery = params.Encode()
	}
	return c.Get(ctx, u.String())
}

type HTTPError struct {
	StatusCode int
	Body       string
}

func (e *HTTPError) Error() string {
	if e.StatusCode == 429 {
		return fmt.Sprintf("429 Too Many Requests: %s", e.Body)
	}
	return e.Body
}

func newTransport(httpProxy string) *http.Transport {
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

func proxyFunc(httpProxy string) func(*http.Request) (*url.URL, error) {
	envProxy := http.ProxyFromEnvironment
	if httpProxy == "" {
		return envProxy
	}
	proxyURL, err := url.Parse(httpProxy)
	if err != nil {
		return envProxy
	}
	return func(req *http.Request) (*url.URL, error) {
		return proxyURL, nil
	}
}
