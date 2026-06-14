package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

type Config struct {
	APIKey         string
	APISecret      string
	BaseURL        string
	BinanceBaseURL string
	GateBaseURL    string
	OKXBaseURL     string
	ServerAddr     string
	SpotSymbol     string
	BinanceSymbol  string
	GateSymbol     string
	OKXSymbol      string
	HTTPProxy      string
	PollIntervalMs int
}

func Load() (Config, error) {
	cfg := Config{
		APIKey:         os.Getenv("MEXC_API_KEY"),
		APISecret:      os.Getenv("MEXC_API_SECRET"),
		BaseURL:        envOrDefault("MEXC_BASE_URL", "https://api.mexc.com"),
		BinanceBaseURL: envOrDefault("BINANCE_BASE_URL", "https://api.binance.com"),
		GateBaseURL:    envOrDefault("GATE_BASE_URL", "https://api.gateio.ws"),
		OKXBaseURL:     envOrDefault("OKX_BASE_URL", "https://www.okx.com"),
		ServerAddr:     envOrDefault("SERVER_ADDR", ":8080"),
		SpotSymbol:     envOrDefault("SPOT_SYMBOL", "GOLD(PAXG)USDT"),
		BinanceSymbol:  envOrDefault("BINANCE_SYMBOL", "PAXGUSDT"),
		GateSymbol:     envOrDefault("GATE_SYMBOL", "PAXG_USDT"),
		OKXSymbol:      envOrDefault("OKX_SYMBOL", "PAXG-USDT"),
		HTTPProxy:      resolveHTTPProxy(),
		PollIntervalMs: envIntOrDefault("POLL_INTERVAL_MS", 0),
	}
	if cfg.BaseURL == "" {
		return cfg, fmt.Errorf("MEXC_BASE_URL must not be empty")
	}
	return cfg, nil
}

func envIntOrDefault(key string, fallback int) int {
	v := strings.TrimSpace(os.Getenv(key))
	if v == "" {
		return fallback
	}
	n, err := strconv.Atoi(v)
	if err != nil || n < 0 {
		return fallback
	}
	return n
}

func resolveHTTPProxy() string {
	for _, key := range []string{
		"MEXC_HTTP_PROXY",
		"HTTPS_PROXY",
		"https_proxy",
		"HTTP_PROXY",
		"http_proxy",
		"ALL_PROXY",
		"all_proxy",
	} {
		if v := strings.TrimSpace(os.Getenv(key)); v != "" {
			return normalizeProxyURL(v)
		}
	}
	return detectSystemProxy()
}

func normalizeProxyURL(raw string) string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return ""
	}
	if !strings.Contains(raw, "://") {
		return "http://" + raw
	}
	return raw
}

func envOrDefault(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
