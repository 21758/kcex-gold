package store

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"time"
)

type HistoryPoint struct {
	T     time.Time `json:"t"`
	Price float64   `json:"price"`
}

type HistorySeries struct {
	Exchange string         `json:"exchange"`
	Name     string         `json:"name"`
	Points   []HistoryPoint `json:"points"`
}

type HistoryResult struct {
	Interval  string          `json:"interval"`
	BucketMs  int64           `json:"bucketMs"`
	From      time.Time       `json:"from"`
	To        time.Time       `json:"to"`
	Series    []HistorySeries `json:"series"`
}

var exchangeNames = map[string]string{
	"mexc":    "MEXC",
	"binance": "Binance",
	"gate":    "Gate.io",
	"okx":     "OKX",
	"kcex":    "KCEX",
	"mt5":     "MT5",
}

func ParseInterval(s string) (bucketMs int64, isAll bool, err error) {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "1s":
		return 1000, false, nil
	case "5s":
		return 5000, false, nil
	case "10s":
		return 10000, false, nil
	case "20s":
		return 20000, false, nil
	case "30s":
		return 30000, false, nil
	case "1m", "1min":
		return 60000, false, nil
	case "3m", "3min":
		return 180000, false, nil
	case "5m", "5min":
		return 300000, false, nil
	case "10m", "10min":
		return 600000, false, nil
	case "15m", "15min":
		return 900000, false, nil
	case "30m", "30min":
		return 1800000, false, nil
	case "1h":
		return 3600000, false, nil
	case "3h":
		return 10800000, false, nil
	case "24h":
		return 86400000, false, nil
	case "all":
		return 0, true, nil
	default:
		return 0, false, fmt.Errorf("unknown interval: %s", s)
	}
}

func (s *Store) QueryHistory(ctx context.Context, interval string, exchanges []string) (HistoryResult, error) {
	bucketMs, isAll, err := ParseInterval(interval)
	if err != nil {
		return HistoryResult{}, err
	}
	if len(exchanges) == 0 {
		exchanges = []string{"mexc", "binance", "gate", "okx", "kcex", "mt5"}
	}

	now := time.Now().UTC()
	retentionStart := now.Add(-retentionDays * 24 * time.Hour)
	toMs := now.UnixMilli()

	fromMs, err := s.historyFromMs(ctx, exchanges, retentionStart, toMs)
	if err != nil {
		return HistoryResult{}, err
	}

	if isAll {
		span := toMs - fromMs
		if span <= 0 {
			bucketMs = 1000
		} else {
			bucketMs = span / defaultMaxPoints
			if bucketMs < 1000 {
				bucketMs = 1000
			}
		}
	}

	fromMs = capHistoryFrom(fromMs, toMs, bucketMs)

	result := HistoryResult{
		Interval: interval,
		BucketMs: bucketMs,
		From:     time.UnixMilli(fromMs).UTC(),
		To:       time.UnixMilli(toMs).UTC(),
	}

	for _, ex := range exchanges {
		series, err := s.querySeries(ctx, ex, fromMs, toMs, bucketMs)
		if err != nil {
			return HistoryResult{}, err
		}
		name := exchangeNames[ex]
		if name == "" {
			name = ex
		}
		result.Series = append(result.Series, HistorySeries{
			Exchange: ex,
			Name:     name,
			Points:   series,
		})
	}
	return result, nil
}

// historyFromMs returns the same start time for every interval: earliest tick
// in the selected exchanges (within retention), so only bucket size differs.
func (s *Store) historyFromMs(ctx context.Context, exchanges []string, retentionStart time.Time, toMs int64) (int64, error) {
	fromMs, err := s.minRecordedAt(ctx, exchanges)
	if err != nil {
		return 0, err
	}
	if fromMs == 0 {
		fromMs = toMs
	}
	retentionMs := retentionStart.UnixMilli()
	if fromMs < retentionMs {
		fromMs = retentionMs
	}
	return fromMs, nil
}

func capHistoryFrom(fromMs, toMs, bucketMs int64) int64 {
	if bucketMs > 0 {
		byPoints := toMs - bucketMs*int64(defaultMaxPoints)
		if byPoints > fromMs {
			fromMs = byPoints
		}
	}
	maxSpanMs := int64(maxHistorySpan / time.Millisecond)
	minFrom := toMs - maxSpanMs
	if minFrom > fromMs {
		fromMs = minFrom
	}
	return fromMs
}

func (s *Store) minRecordedAt(ctx context.Context, exchanges []string) (int64, error) {
	placeholders := make([]string, len(exchanges))
	args := make([]any, len(exchanges))
	for i, ex := range exchanges {
		placeholders[i] = "?"
		args[i] = ex
	}
	q := fmt.Sprintf(`SELECT MIN(recorded_at) FROM price_ticks WHERE exchange IN (%s)`, strings.Join(placeholders, ","))
	var minMs sql.NullInt64
	err := s.db.QueryRowContext(ctx, q, args...).Scan(&minMs)
	if err != nil {
		return 0, err
	}
	if !minMs.Valid {
		return 0, nil
	}
	return minMs.Int64, nil
}

func (s *Store) querySeries(ctx context.Context, exchange string, fromMs, toMs, bucketMs int64) ([]HistoryPoint, error) {
	rows, err := s.db.QueryContext(ctx, `
WITH recent AS (
  SELECT recorded_at, price
  FROM price_ticks
  WHERE exchange = ?
    AND recorded_at >= ?
    AND recorded_at <= ?
  ORDER BY recorded_at DESC
  LIMIT ?
),
bucketed AS (
  SELECT
    (recorded_at / ?) * ? AS bucket_ms,
    price,
    ROW_NUMBER() OVER (
      PARTITION BY (recorded_at / ?) * ?
      ORDER BY recorded_at DESC
    ) AS rn
  FROM recent
)
SELECT bucket_ms, price
FROM bucketed
WHERE rn = 1
ORDER BY bucket_ms ASC`,
		exchange, fromMs, toMs, maxHistoryRawTicks,
		bucketMs, bucketMs, bucketMs, bucketMs)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var points []HistoryPoint
	for rows.Next() {
		var bucketMsVal int64
		var price float64
		if err := rows.Scan(&bucketMsVal, &price); err != nil {
			return nil, err
		}
		points = append(points, HistoryPoint{
			T:     time.UnixMilli(bucketMsVal).UTC(),
			Price: price,
		})
	}
	return points, rows.Err()
}
