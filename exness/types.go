package exness

import "time"

type Tick struct {
	Time    int     `json:"time"`
	TimeMsc int     `json:"time_msc"`
	Bid     float64 `json:"bid"`
	Ask     float64 `json:"ask"`
	Last    float64 `json:"last"`
	Volume  int     `json:"volume"`
}

type Health struct {
	Status       string `json:"status"`
	MT5Connected bool   `json:"mt5_connected"`
	Platform     string `json:"platform"`
}

type Account struct {
	Login       int     `json:"login"`
	Balance     float64 `json:"balance"`
	Equity      float64 `json:"equity"`
	Margin      float64 `json:"margin"`
	MarginFree  float64 `json:"margin_free"`
	MarginLevel float64 `json:"margin_level"`
	Leverage    int     `json:"leverage"`
	Currency    string  `json:"currency"`
	Server      string  `json:"server"`
}

type Position struct {
	Ticket       int     `json:"ticket"`
	Symbol       string  `json:"symbol"`
	Type         string  `json:"type"`
	Volume       float64 `json:"volume"`
	PriceOpen    float64 `json:"price_open"`
	Comment      string  `json:"comment"`
	Magic        int     `json:"magic"`
	SL           float64 `json:"sl"`
	TP           float64 `json:"tp"`
	PriceCurrent float64 `json:"price_current"`
	Profit       float64 `json:"profit"`
	Time         int     `json:"time"`
	TimeMsc      int     `json:"time_msc"`
}

type OrderRequest struct {
	Symbol  string  `json:"symbol"`
	Type    string  `json:"type"`
	Volume  float64 `json:"volume"`
	SL      float64 `json:"sl,omitempty"`
	TP      float64 `json:"tp,omitempty"`
	Comment string  `json:"comment,omitempty"`
	Magic   int     `json:"magic,omitempty"`
}

type OrderResponse struct {
	Status string `json:"status"`
	Ticket int    `json:"ticket"`
}

type CloseRequest struct {
	Ticket int `json:"ticket"`
}

type StatusResponse struct {
	Status string `json:"status"`
}

type ErrorResponse struct {
	Detail string `json:"detail"`
}

func (t Tick) MidPrice() float64 {
	if t.Bid > 0 && t.Ask > 0 {
		return (t.Bid + t.Ask) / 2
	}
	if t.Last > 0 {
		return t.Last
	}
	if t.Bid > 0 {
		return t.Bid
	}
	return t.Ask
}

func (t Tick) UpdatedAt() time.Time {
	if t.TimeMsc > 0 {
		return time.UnixMilli(int64(t.TimeMsc)).UTC()
	}
	if t.Time > 0 {
		return time.Unix(int64(t.Time), 0).UTC()
	}
	return time.Now().UTC()
}
