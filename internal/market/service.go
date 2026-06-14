package market

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"
)

type Service struct {
	client      *HTTPClient
	urls        URLs
	symbols     Symbols
	minInterval time.Duration
	recorder    TickSink

	mu    sync.RWMutex
	cache AllQuotes
}

func NewService(httpProxy string, urls URLs, symbols Symbols, minInterval time.Duration, recorder TickSink) *Service {
	quotes := make([]Quote, 4)
	return &Service{
		client:      NewHTTPClient(httpProxy),
		urls:        urls,
		symbols:     symbols,
		minInterval: minInterval,
		recorder:    recorder,
		cache: AllQuotes{
			PollMode: "continuous",
			Quotes:   quotes,
		},
	}
}

func (s *Service) Start(ctx context.Context) {
	for _, f := range s.fetchers() {
		go s.pollLoop(ctx, f)
	}
}

func (s *Service) GetAllQuotes(_ context.Context) AllQuotes {
	s.mu.RLock()
	defer s.mu.RUnlock()

	out := s.cache
	out.Quotes = append([]Quote(nil), s.cache.Quotes...)
	return out
}

func (s *Service) fetchers() []fetcher {
	return []fetcher{
		{0, "mexc", s.fetchMEXC},
		{1, "binance", s.fetchBinance},
		{2, "gate", s.fetchGate},
		{3, "okx", s.fetchOKX},
	}
}

func (s *Service) pollLoop(ctx context.Context, f fetcher) {
	backoff := s.minInterval
	for {
		select {
		case <-ctx.Done():
			return
		default:
		}

		start := time.Now()
		q := f.fn()
		q.UpdatedAt = time.Now()
		q.LatencyMs = time.Since(start).Milliseconds()

		s.mu.Lock()
		s.cache.Quotes[f.idx] = q
		s.cache.UpdatedAt = time.Now()
		s.mu.Unlock()

		if s.recorder != nil && q.Error == "" && q.Price != "" {
			if price, err := strconv.ParseFloat(q.Price, 64); err == nil {
				s.recorder.EnqueueTick(q.Exchange, q.Symbol, price, q.UpdatedAt)
			}
		}

		wait := backoff
		if q.Error != "" {
			if wait < time.Second {
				wait = time.Second
			}
			if isRateLimited(q.Error) {
				wait = 5 * time.Second
			}
		}
		if wait > 0 {
			select {
			case <-ctx.Done():
				return
			case <-time.After(wait):
			}
		}
	}
}

func isRateLimited(msg string) bool {
	return containsAny(msg, "429", "Too Many Requests", "rate limit", "50011")
}

func containsAny(s string, parts ...string) bool {
	for _, p := range parts {
		if p != "" && strings.Contains(s, p) {
			return true
		}
	}
	return false
}

func (s *Service) fetchMEXC() Quote {
	q := Quote{Exchange: "mexc", Name: "MEXC", Symbol: s.symbols.MEXC}
	ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
	defer cancel()

	params := url.Values{"symbol": {s.symbols.MEXC}}
	raw, err := s.client.GetJSON(ctx, s.urls.MEXC, "/api/v3/ticker/price", params)
	if err != nil {
		q.Error = err.Error()
		return q
	}
	var data struct {
		Symbol string `json:"symbol"`
		Price  string `json:"price"`
	}
	if err := json.Unmarshal(raw, &data); err != nil {
		q.Error = fmt.Sprintf("decode mexc price: %v", err)
		return q
	}
	if data.Price == "" {
		q.Error = "mexc price empty"
		return q
	}
	q.Price = data.Price
	return q
}

func (s *Service) fetchBinance() Quote {
	q := Quote{Exchange: "binance", Name: "Binance", Symbol: s.symbols.Binance}
	ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
	defer cancel()

	params := url.Values{"symbol": {s.symbols.Binance}}
	raw, err := s.client.GetJSON(ctx, s.urls.Binance, "/api/v3/ticker/price", params)
	if err != nil {
		q.Error = err.Error()
		return q
	}
	var data struct {
		Symbol string `json:"symbol"`
		Price  string `json:"price"`
	}
	if err := json.Unmarshal(raw, &data); err != nil {
		q.Error = fmt.Sprintf("decode binance price: %v", err)
		return q
	}
	if data.Price == "" {
		q.Error = "binance price empty"
		return q
	}
	q.Price = trimPrice(data.Price)
	return q
}

func (s *Service) fetchGate() Quote {
	q := Quote{Exchange: "gate", Name: "Gate.io", Symbol: s.symbols.Gate}
	ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
	defer cancel()

	params := url.Values{"currency_pair": {s.symbols.Gate}}
	raw, err := s.client.GetJSON(ctx, s.urls.Gate, "/api/v4/spot/tickers", params)
	if err != nil {
		q.Error = err.Error()
		return q
	}
	var data []struct {
		CurrencyPair string `json:"currency_pair"`
		Last         string `json:"last"`
	}
	if err := json.Unmarshal(raw, &data); err != nil {
		q.Error = fmt.Sprintf("decode gate price: %v", err)
		return q
	}
	if len(data) == 0 || data[0].Last == "" {
		q.Error = "gate price empty"
		return q
	}
	q.Price = data[0].Last
	return q
}

func (s *Service) fetchOKX() Quote {
	q := Quote{Exchange: "okx", Name: "OKX", Symbol: s.symbols.OKX}
	ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
	defer cancel()

	params := url.Values{"instId": {s.symbols.OKX}}
	raw, err := s.client.GetJSON(ctx, s.urls.OKX, "/api/v5/market/ticker", params)
	if err != nil {
		q.Error = err.Error()
		return q
	}
	var envelope struct {
		Code string `json:"code"`
		Msg  string `json:"msg"`
		Data []struct {
			InstID string `json:"instId"`
			Last   string `json:"last"`
		} `json:"data"`
	}
	if err := json.Unmarshal(raw, &envelope); err != nil {
		q.Error = fmt.Sprintf("decode okx price: %v", err)
		return q
	}
	if envelope.Code != "0" {
		q.Error = fmt.Sprintf("okx error: %s %s", envelope.Code, envelope.Msg)
		return q
	}
	if len(envelope.Data) == 0 || envelope.Data[0].Last == "" {
		q.Error = "okx price empty"
		return q
	}
	q.Price = envelope.Data[0].Last
	return q
}

func trimPrice(p string) string {
	for len(p) > 1 && p[len(p)-1] == '0' && p[len(p)-2] != '.' {
		p = p[:len(p)-1]
	}
	if len(p) > 0 && p[len(p)-1] == '.' {
		p = p[:len(p)-1]
	}
	return p
}
