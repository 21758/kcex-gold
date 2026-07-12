package store

import (
	"context"
	"sort"
	"time"
)

type SpreadCandle struct {
	T     time.Time `json:"t"`
	Open  float64   `json:"open"`
	High  float64   `json:"high"`
	Low   float64   `json:"low"`
	Close float64   `json:"close"`
}

type SpreadHistoryResult struct {
	Interval string         `json:"interval"`
	BucketMs int64          `json:"bucketMs"`
	From     time.Time      `json:"from"`
	To       time.Time      `json:"to"`
	Label    string         `json:"label"`
	Points   []HistoryPoint `json:"points"`
	Candles  []SpreadCandle `json:"candles"`
}

type ohlcBucket struct {
	bucketMs int64
	open     float64
	high     float64
	low      float64
	close    float64
}

func (s *Store) QuerySpreadHistory(ctx context.Context, interval string) (SpreadHistoryResult, error) {
	bucketMs, isAll, err := ParseInterval(interval)
	if err != nil {
		return SpreadHistoryResult{}, err
	}

	exchanges := []string{"kcex", "mt5"}
	now := time.Now().UTC()
	retentionStart := now.Add(-retentionDays * 24 * time.Hour)
	toMs := now.UnixMilli()

	fromMs, err := s.historyFromMs(ctx, exchanges, retentionStart, toMs)
	if err != nil {
		return SpreadHistoryResult{}, err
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

	fromMs = capSpreadHistoryFrom(fromMs, toMs, bucketMs)

	kcex, err := s.queryOHLCSeries(ctx, "kcex", fromMs, toMs, bucketMs)
	if err != nil {
		return SpreadHistoryResult{}, err
	}
	mt5, err := s.queryOHLCSeries(ctx, "mt5", fromMs, toMs, bucketMs)
	if err != nil {
		return SpreadHistoryResult{}, err
	}

	points, candles := mergeSpread(kcex, mt5)

	return SpreadHistoryResult{
		Interval: interval,
		BucketMs: bucketMs,
		From:     time.UnixMilli(fromMs).UTC(),
		To:       time.UnixMilli(toMs).UTC(),
		Label:    "KCEX − MT5",
		Points:   points,
		Candles:  candles,
	}, nil
}

func capSpreadHistoryFrom(fromMs, toMs, bucketMs int64) int64 {
	if bucketMs > 0 {
		byPoints := toMs - bucketMs*int64(defaultMaxPoints)
		if byPoints > fromMs {
			fromMs = byPoints
		}
		bbFrom := toMs - bucketMs*int64(spreadBBMinBuckets)
		if bbFrom < fromMs {
			fromMs = bbFrom
		}
	}
	maxSpanMs := int64(spreadHistoryMaxSpan / time.Millisecond)
	minFrom := toMs - maxSpanMs
	if minFrom > fromMs {
		fromMs = minFrom
	}
	return fromMs
}

func mergeSpread(left, right map[int64]ohlcBucket) ([]HistoryPoint, []SpreadCandle) {
	buckets := make([]int64, 0, len(left))
	for bucketMs := range left {
		if _, ok := right[bucketMs]; ok {
			buckets = append(buckets, bucketMs)
		}
	}
	sort.Slice(buckets, func(i, j int) bool { return buckets[i] < buckets[j] })

	points := make([]HistoryPoint, 0, len(buckets))
	candles := make([]SpreadCandle, 0, len(buckets))
	for _, bucketMs := range buckets {
		k := left[bucketMs]
		m := right[bucketMs]
		t := time.UnixMilli(bucketMs).UTC()
		closeSpread := k.close - m.close
		points = append(points, HistoryPoint{T: t, Price: closeSpread})
		candles = append(candles, SpreadCandle{
			T:     t,
			Open:  k.open - m.open,
			High:  k.high - m.low,
			Low:   k.low - m.high,
			Close: closeSpread,
		})
	}
	return points, candles
}

func (s *Store) queryOHLCSeries(ctx context.Context, exchange string, fromMs, toMs, bucketMs int64) (map[int64]ohlcBucket, error) {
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
    recorded_at,
    ROW_NUMBER() OVER (
      PARTITION BY (recorded_at / ?) * ?
      ORDER BY recorded_at ASC
    ) AS rn_asc,
    ROW_NUMBER() OVER (
      PARTITION BY (recorded_at / ?) * ?
      ORDER BY recorded_at DESC
    ) AS rn_desc
  FROM recent
)
SELECT
  bucket_ms,
  MAX(CASE WHEN rn_asc = 1 THEN price END) AS open,
  MAX(price) AS high,
  MIN(price) AS low,
  MAX(CASE WHEN rn_desc = 1 THEN price END) AS close
FROM bucketed
GROUP BY bucket_ms
ORDER BY bucket_ms ASC`,
		exchange, fromMs, toMs, maxHistoryRawTicks,
		bucketMs, bucketMs, bucketMs, bucketMs, bucketMs, bucketMs)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make(map[int64]ohlcBucket)
	for rows.Next() {
		var b ohlcBucket
		if err := rows.Scan(&b.bucketMs, &b.open, &b.high, &b.low, &b.close); err != nil {
			return nil, err
		}
		out[b.bucketMs] = b
	}
	return out, rows.Err()
}
