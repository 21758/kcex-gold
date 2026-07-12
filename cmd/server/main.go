package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"time"

	"mecx/internal/api"
	"mecx/internal/config"
	"mecx/internal/market"
	"mecx/internal/store"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("load config: %v", err)
	}

	st, err := store.Open(cfg.DBPath, cfg.ArchiveDir)
	if err != nil {
		log.Fatalf("open store: %v", err)
	}
	defer st.Close()
	log.Printf("sqlite store: %s (archive: %s)", cfg.DBPath, st.ArchivePath())

	minInterval := time.Duration(cfg.PollIntervalMs) * time.Millisecond
	kcexMinInterval := time.Duration(cfg.KCEXPollIntervalMs) * time.Millisecond
	svc := market.NewService(cfg.HTTPProxy, market.URLs{
		MEXC:    cfg.BaseURL,
		Binance: cfg.BinanceBaseURL,
		Gate:    cfg.GateBaseURL,
		OKX:     cfg.OKXBaseURL,
		KCEX:    cfg.KCEXBaseURL,
	}, market.Symbols{
		MEXC:    cfg.SpotSymbol,
		Binance: cfg.BinanceSymbol,
		Gate:    cfg.GateSymbol,
		OKX:     cfg.OKXSymbol,
		KCEX:    cfg.KCEXSymbol,
	}, minInterval, kcexMinInterval, cfg.MT5BridgeURL, cfg.MT5Symbol, st)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	svc.Start(ctx)

	handler := api.NewHandler(svc, st)
	server := api.NewServer(handler)

	log.Printf("server listening on %s", cfg.ServerAddr)
	log.Printf("symbols: mexc=%s binance=%s gate=%s okx=%s kcex=%s", cfg.SpotSymbol, cfg.BinanceSymbol, cfg.GateSymbol, cfg.OKXSymbol, cfg.KCEXSymbol)
	if minInterval == 0 {
		log.Printf("poll mode: continuous (max speed, per-exchange parallel loops)")
	} else {
		log.Printf("poll mode: continuous with min interval %v", minInterval)
	}
	log.Printf("kcex poll interval: %v", kcexMinInterval)
	if cfg.MT5BridgeURL != "" {
		log.Printf("mt5 bridge: %s symbol=%s", cfg.MT5BridgeURL, cfg.MT5Symbol)
	}
	if cfg.HTTPProxy != "" {
		log.Printf("proxy: %s", cfg.HTTPProxy)
	}

	if err := http.ListenAndServe(cfg.ServerAddr, server); err != nil {
		log.Printf("server stopped: %v", err)
		os.Exit(1)
	}
}
