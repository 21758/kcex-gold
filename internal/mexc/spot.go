package mexc

import (
	"context"
	"encoding/json"
	"fmt"
)

type SpotPrice struct {
	Symbol string `json:"symbol"`
	Price  string `json:"price"`
}

func (c *Client) GetSpotPrice(ctx context.Context, symbol string) (*SpotPrice, error) {
	raw, err := c.publicGet(ctx, "/api/v3/ticker/price", map[string]string{"symbol": symbol})
	if err != nil {
		return nil, err
	}

	var price SpotPrice
	if err := json.Unmarshal(raw, &price); err != nil {
		return nil, fmt.Errorf("decode spot price: %w, body=%s", err, string(raw))
	}
	if price.Symbol == "" {
		return nil, fmt.Errorf("spot price not found for symbol %s: %s", symbol, string(raw))
	}
	return &price, nil
}
