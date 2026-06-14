package api

import (
	"encoding/json"
	"net/http"

	"mecx/internal/market"
)

type Handler struct {
	market *market.Service
}

func NewHandler(svc *market.Service) *Handler {
	return &Handler{market: svc}
}

func (h *Handler) Health(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (h *Handler) Index(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = w.Write([]byte(indexHTML))
}

func (h *Handler) GetPrices(w http.ResponseWriter, r *http.Request) {
	quotes := h.market.GetAllQuotes(r.Context())
	writeJSON(w, http.StatusOK, PricesResponse{AllQuotes: quotes})
}

func (h *Handler) GetPrice(w http.ResponseWriter, r *http.Request) {
	h.GetPrices(w, r)
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, err error) {
	writeJSON(w, status, ErrorResponse{Error: err.Error()})
}
