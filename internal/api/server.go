package api

import "net/http"

func NewServer(handler *Handler) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /", handler.Index)
	mux.HandleFunc("GET /health", handler.Health)
	mux.HandleFunc("GET /api/v1/price", handler.GetPrice)
	mux.HandleFunc("GET /api/v1/prices", handler.GetPrice)
	return mux
}
