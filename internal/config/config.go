package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

type Config struct {
	KCEXBaseURL        string
	ServerAddr         string
	KCEXSymbol         string
	MT5BridgeURL       string
	MT5Symbol          string
	HTTPProxy          string
	PollIntervalMs     int
	KCEXPollIntervalMs int
	DBPath             string
	ArchiveDir         string
}

func Load() (Config, error) {
	cfg := Config{
		KCEXBaseURL:        envOrDefault("KCEX_BASE_URL", "https://www.kcex.com"),
		ServerAddr:         envOrDefault("SERVER_ADDR", ":8080"),
		KCEXSymbol:         envOrDefault("KCEX_SYMBOL", "PAXG_USDT"),
		MT5BridgeURL:       envOrDefault("MT5_BRIDGE_URL", envOrDefault("EXNESS_BRIDGE_URL", "http://127.0.0.1:8090")),
		MT5Symbol:          envOrDefault("MT5_SYMBOL", envOrDefault("EXNESS_SYMBOL", "XAUUSDm")),
		HTTPProxy:          resolveHTTPProxy(),
		PollIntervalMs:     envIntOrDefault("POLL_INTERVAL_MS", 0),
		KCEXPollIntervalMs: envIntOrDefault("KCEX_POLL_INTERVAL_MS", 1000),
		DBPath:             envOrDefault("DB_PATH", "./prices.db"),
		ArchiveDir:         envOrDefault("ARCHIVE_DIR", "./archive"),
	}
	if cfg.KCEXBaseURL == "" {
		return cfg, fmt.Errorf("KCEX_BASE_URL must not be empty")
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
		"HTTP_PROXY",
		"http_proxy",
		"HTTPS_PROXY",
		"https_proxy",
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
