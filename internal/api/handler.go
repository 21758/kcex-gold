package api

import (
	"encoding/json"
	"net/http"
	"strings"

	"mecx/internal/market"
	"mecx/internal/store"
)

type Handler struct {
	market *market.Service
	store  *store.Store
}

func NewHandler(svc *market.Service, st *store.Store) *Handler {
	return &Handler{market: svc, store: st}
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

func (h *Handler) GetHistory(w http.ResponseWriter, r *http.Request) {
	if h.store == nil {
		writeError(w, http.StatusServiceUnavailable, errStoreDisabled)
		return
	}
	interval := r.URL.Query().Get("interval")
	if interval == "" {
		interval = "1m"
	}
	var exchanges []string
	if raw := r.URL.Query().Get("exchanges"); raw != "" {
		for _, part := range strings.Split(raw, ",") {
			part = strings.TrimSpace(strings.ToLower(part))
			if part != "" {
				exchanges = append(exchanges, part)
			}
		}
	}
	result, err := h.store.QueryHistory(r.Context(), interval, exchanges)
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	writeJSON(w, http.StatusOK, result)
}

func (h *Handler) GetSpreadHistory(w http.ResponseWriter, r *http.Request) {
	if h.store == nil {
		writeError(w, http.StatusServiceUnavailable, errStoreDisabled)
		return
	}
	interval := r.URL.Query().Get("interval")
	if interval == "" {
		interval = "1m"
	}
	result, err := h.store.QuerySpreadHistory(r.Context(), interval)
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	writeJSON(w, http.StatusOK, result)
}


var errStoreDisabled = &simpleError{msg: "history store not available"}

type simpleError struct{ msg string }

func (e *simpleError) Error() string { return e.msg }

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, err error) {
	writeJSON(w, status, ErrorResponse{Error: err.Error()})
}
