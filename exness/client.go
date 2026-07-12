package exness

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

const defaultTimeout = 8 * time.Second

type Client struct {
	baseURL string
	apiKey  string
	http    *http.Client
}

func NewClient(baseURL, apiKey string) *Client {
	baseURL = strings.TrimRight(strings.TrimSpace(baseURL), "/")
	return &Client{
		baseURL: baseURL,
		apiKey:  strings.TrimSpace(apiKey),
		http: &http.Client{
			Timeout: defaultTimeout,
		},
	}
}

func (c *Client) Enabled() bool {
	return c != nil && c.baseURL != ""
}

func (c *Client) Health(ctx context.Context) (Health, error) {
	var out Health
	err := c.getJSON(ctx, "/health", false, &out)
	return out, err
}

func (c *Client) Tick(ctx context.Context, symbol string) (Tick, error) {
	var out Tick
	path := "/tick/" + urlPathEscape(symbol)
	err := c.getJSON(ctx, path, false, &out)
	return out, err
}

func (c *Client) Account(ctx context.Context) (Account, error) {
	var out Account
	err := c.getJSON(ctx, "/account", true, &out)
	return out, err
}

func (c *Client) Positions(ctx context.Context, symbols string) ([]Position, error) {
	path := "/positions"
	if symbols != "" {
		path += "?symbols=" + urlQueryEscape(symbols)
	}
	var out []Position
	err := c.getJSON(ctx, path, true, &out)
	return out, err
}

func (c *Client) Order(ctx context.Context, req OrderRequest) (OrderResponse, error) {
	var out OrderResponse
	err := c.postJSON(ctx, "/order", true, req, &out)
	return out, err
}

func (c *Client) Close(ctx context.Context, ticket int) (StatusResponse, error) {
	var out StatusResponse
	err := c.postJSON(ctx, "/close", true, CloseRequest{Ticket: ticket}, &out)
	return out, err
}

func (c *Client) getJSON(ctx context.Context, path string, auth bool, out any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.baseURL+path, nil)
	if err != nil {
		return err
	}
	c.setHeaders(req, auth)

	resp, err := c.http.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	return decodeResponse(resp, out)
}

func (c *Client) postJSON(ctx context.Context, path string, auth bool, body any, out any) error {
	raw, err := json.Marshal(body)
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+path, bytes.NewReader(raw))
	if err != nil {
		return err
	}
	c.setHeaders(req, auth)
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.http.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	return decodeResponse(resp, out)
}

func (c *Client) setHeaders(req *http.Request, auth bool) {
	if auth && c.apiKey != "" {
		req.Header.Set("X-API-Key", c.apiKey)
	}
}

func decodeResponse(resp *http.Response, out any) error {
	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}
	if resp.StatusCode >= 400 {
		var er ErrorResponse
		if json.Unmarshal(raw, &er) == nil && er.Detail != "" {
			return fmt.Errorf("%s", er.Detail)
		}
		return fmt.Errorf("HTTP %d: %s", resp.StatusCode, strings.TrimSpace(string(raw)))
	}
	if out == nil {
		return nil
	}
	if err := json.Unmarshal(raw, out); err != nil {
		return fmt.Errorf("decode response: %w", err)
	}
	return nil
}

func urlPathEscape(s string) string {
	return strings.ReplaceAll(s, " ", "%20")
}

func urlQueryEscape(s string) string {
	replacer := strings.NewReplacer(",", "%2C", " ", "%20")
	return replacer.Replace(s)
}
