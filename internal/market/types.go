package market

import "time"

type Quote struct {
	Exchange  string    `json:"exchange"`
	Name      string    `json:"name"`
	Symbol    string    `json:"symbol"`
	Price     string    `json:"price,omitempty"`
	Error     string    `json:"error,omitempty"`
	UpdatedAt time.Time `json:"updatedAt,omitempty"`
	LatencyMs int64     `json:"latencyMs,omitempty"`
}

type AllQuotes struct {
	UpdatedAt time.Time `json:"updatedAt"`
	PollMode  string    `json:"pollMode"`
	Quotes    []Quote   `json:"quotes"`
}

type Symbols struct {
	MEXC    string
	Binance string
	Gate    string
	OKX     string
	KCEX    string
}

type URLs struct {
	MEXC    string
	Binance string
	Gate    string
	OKX     string
	KCEX    string
}

type fetcher struct {
	idx         int
	name        string
	fn          func() Quote
	minInterval time.Duration
}
