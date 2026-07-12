package api

import "net/http"

func NewServer(handler *Handler) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /", handler.Index)
	mux.HandleFunc("GET /health", handler.Health)
	mux.HandleFunc("GET /api/v1/price", handler.GetPrices)
	mux.HandleFunc("GET /api/v1/prices", handler.GetPrices)
	mux.HandleFunc("GET /api/v1/history", handler.GetHistory)
	mux.HandleFunc("GET /api/v1/spread", handler.GetSpreadHistory)
	mux.HandleFunc("GET /api/v1/backtest", handler.RunBacktest)
	return mux
}
