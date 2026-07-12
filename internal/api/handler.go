package api

import (
	"encoding/json"
	"net/http"
	"strconv"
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

func (h *Handler) RunBacktest(w http.ResponseWriter, r *http.Request) {
	if h.store == nil {
		writeError(w, http.StatusServiceUnavailable, errStoreDisabled)
		return
	}
	params := parseBacktestParams(r)
	result, err := h.store.RunSpreadBacktest(r.Context(), params)
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	writeJSON(w, http.StatusOK, result)
}

func parseBacktestParams(r *http.Request) store.BacktestParams {
	q := r.URL.Query()
	d := store.DefaultBacktestParams()
	return store.BacktestParams{
		Interval:               q.Get("interval"),
		Lookback:               q.Get("lookback"),
		BBPeriod:               intOrDefault(q.Get("bbPeriod"), d.BBPeriod),
		BBMult:                 floatOrDefault(q.Get("bbMult"), d.BBMult),
		EntryZLong:             floatOrDefault(q.Get("entryZLong"), d.EntryZLong),
		EntryZShort:            floatOrDefault(q.Get("entryZShort"), d.EntryZShort),
		ExitZ:                  floatOrDefault(q.Get("exitZ"), d.ExitZ),
		StopZ:                  floatOrDefault(q.Get("stopZ"), d.StopZ),
		Direction:              strOrDefault(q.Get("direction"), d.Direction),
		PositionOZ:             floatOrDefault(q.Get("positionOz"), d.PositionOZ),
		CooldownMinutes:        intOrDefault(q.Get("cooldownMin"), d.CooldownMinutes),
		MaxHoldBuckets:         intOrDefault(q.Get("maxHoldBuckets"), d.MaxHoldBuckets),
		KcexSpreadRTUSD:        floatOrDefault(q.Get("kcexSpreadRt"), d.KcexSpreadRTUSD),
		Mt5SpreadRTUSD:         floatOrDefault(q.Get("mt5SpreadRt"), d.Mt5SpreadRTUSD),
		KcexFuturesTakerPct:    floatOrDefault(q.Get("kcexFuturesTakerPct"), d.KcexFuturesTakerPct),
		Mt5CommissionPerLotUSD: floatOrDefault(q.Get("mt5Commission"), d.Mt5CommissionPerLotUSD),
		SlippageUSD:            floatOrDefault(q.Get("slippage"), d.SlippageUSD),
		SwapLongPerNightUSD:    floatOrDefault(q.Get("swapLong"), d.SwapLongPerNightUSD),
		SwapShortPerNightUSD:   floatOrDefault(q.Get("swapShort"), d.SwapShortPerNightUSD),
		MinNetProfitUSD:        floatOrDefault(q.Get("minNetProfit"), d.MinNetProfitUSD),
		ExitSpreadUSD:          floatOrDefault(q.Get("exitSpreadUsd"), d.ExitSpreadUSD),
	}
}

func intOrDefault(s string, def int) int {
	if s == "" {
		return def
	}
	v, err := strconv.Atoi(s)
	if err != nil {
		return def
	}
	return v
}

func floatOrDefault(s string, def float64) float64 {
	if s == "" {
		return def
	}
	v, err := strconv.ParseFloat(s, 64)
	if err != nil {
		return def
	}
	return v
}

func strOrDefault(s, def string) string {
	if strings.TrimSpace(s) == "" {
		return def
	}
	return strings.TrimSpace(s)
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
