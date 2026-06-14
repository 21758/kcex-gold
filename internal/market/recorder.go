package market

import "time"

// TickSink receives successful spot price ticks for persistence.
type TickSink interface {
	EnqueueTick(exchange, symbol string, price float64, at time.Time)
}
