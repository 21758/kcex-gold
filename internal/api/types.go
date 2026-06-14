package api

import "mecx/internal/market"

type PricesResponse struct {
	market.AllQuotes
}

type ErrorResponse struct {
	Error string `json:"error"`
}
