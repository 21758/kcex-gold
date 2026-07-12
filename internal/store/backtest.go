package store

import (
	"context"
	"fmt"
	"math"
	"strings"
	"time"
)

const maxBacktestRawTicks = 500000

// BacktestParams configures spread mean-reversion simulation.
type BacktestParams struct {
	Interval string  `json:"interval"` // bucket: 1s, 5s, 1m, ...
	Lookback string  `json:"lookback"` // 1h, 6h, 24h, 7d, all

	BBPeriod int     `json:"bbPeriod"`
	BBMult   float64 `json:"bbMult"`

	// EntryZLong: enter long spread when z <= -EntryZLong (buy KCEX, sell MT5).
	EntryZLong float64 `json:"entryZLong"`
	// EntryZShort: enter short spread when z >= EntryZShort; 0 disables.
	EntryZShort float64 `json:"entryZShort"`
	ExitZ       float64 `json:"exitZ"` // long exits when z >= -ExitZ; short when z <= ExitZ
	StopZ       float64 `json:"stopZ"` // additional adverse move while in position
	ExitSpreadUSD float64 `json:"exitSpreadUsd"` // exit when within this distance of entry middle

	Direction string `json:"direction"` // long, short, both

	PositionOZ      float64 `json:"positionOz"`      // ounces per trade (1 PAXG ≈ 1 oz)
	CooldownMinutes int     `json:"cooldownMinutes"` // min minutes between trades
	MaxHoldBuckets  int     `json:"maxHoldBuckets"`  // 0 = no limit

	// Cost model (USD). Round-trip = open + close on both legs.
	KcexSpreadRTUSD       float64 `json:"kcexSpreadRtUsd"`       // spot bid-ask RT per oz
	Mt5SpreadRTUSD        float64 `json:"mt5SpreadRtUsd"`        // MT5 bid-ask RT per 0.01 lot (1 oz)
	KcexFuturesTakerPct   float64 `json:"kcexFuturesTakerPct"`   // short-spread leg (per side, % notional)
	Mt5CommissionPerLotUSD float64 `json:"mt5CommissionPerLotUsd"` // per side per 1.0 lot
	SlippageUSD           float64 `json:"slippageUsd"`           // extra buffer per RT per oz
	SwapLongPerNightUSD   float64 `json:"swapLongPerNightUsd"`   // per oz per night (MT5 long)
	SwapShortPerNightUSD  float64 `json:"swapShortPerNightUsd"`  // per oz per night (MT5 short)

	MinNetProfitUSD float64 `json:"minNetProfitUsd"` // skip entry if expected edge < this
}

// BacktestTrade is one simulated round trip.
type BacktestTrade struct {
	Side        string    `json:"side"` // long_spread | short_spread
	EntryTime   time.Time `json:"entryTime"`
	ExitTime    time.Time `json:"exitTime"`
	EntrySpread float64   `json:"entrySpread"`
	ExitSpread  float64   `json:"exitSpread"`
	EntryZ      float64   `json:"entryZ"`
	ExitZ       float64   `json:"exitZ"`
	Middle      float64   `json:"middleAtEntry"`
	GrossUSD    float64   `json:"grossUsd"`
	CostUSD     float64   `json:"costUsd"`
	SwapUSD     float64   `json:"swapUsd"`
	NetUSD      float64   `json:"netUsd"`
	HoldBuckets int       `json:"holdBuckets"`
	ExitReason  string    `json:"exitReason"` // target | stop | timeout
}

// BacktestSummary aggregates trade stats.
type BacktestSummary struct {
	TotalTrades    int     `json:"totalTrades"`
	Wins           int     `json:"wins"`
	Losses         int     `json:"losses"`
	WinRate        float64 `json:"winRate"`
	TotalGrossUSD  float64 `json:"totalGrossUsd"`
	TotalCostUSD   float64 `json:"totalCostUsd"`
	TotalSwapUSD   float64 `json:"totalSwapUsd"`
	TotalNetUSD    float64 `json:"totalNetUsd"`
	AvgNetUSD      float64 `json:"avgNetUsd"`
	MaxNetUSD      float64 `json:"maxNetUsd"`
	MinNetUSD      float64 `json:"minNetUsd"`
	ProfitFactor   float64 `json:"profitFactor"`
	SkippedEntries int     `json:"skippedEntries"`
	SkippedCooldown int    `json:"skippedCooldown"`
	SkippedMinEdge int     `json:"skippedMinEdge"`
	BBReadyPoints  int     `json:"bbReadyPoints"`
	SpreadMin      float64 `json:"spreadMin"`
	SpreadMax      float64 `json:"spreadMax"`
	SpreadStd      float64 `json:"spreadStd"`
}

// BacktestResult is the full API response.
type BacktestResult struct {
	Params  BacktestParams  `json:"params"`
	From    time.Time       `json:"from"`
	To      time.Time       `json:"to"`
	Points  int             `json:"points"`
	BucketMs int64          `json:"bucketMs"`
	CostLongRTUSD  float64  `json:"costLongRtUsd"`
	CostShortRTUSD float64  `json:"costShortRtUsd"`
	Summary BacktestSummary `json:"summary"`
	Trades  []BacktestTrade `json:"trades"`
}

// DefaultBacktestParams returns strategy defaults from SPREAD_ARBITRAGE.md.
func DefaultBacktestParams() BacktestParams {
	return BacktestParams{
		Interval:              "1s",
		Lookback:              "24h",
		BBPeriod:              20,
		BBMult:                2,
		EntryZLong:            3.5,
		EntryZShort:           6,
		ExitZ:                 0.3,
		StopZ:                 5,
		ExitSpreadUSD:         0.05,
		Direction:             "long",
		PositionOZ:            1,
		CooldownMinutes:       10,
		MaxHoldBuckets:        0,
		KcexSpreadRTUSD:       0.01,
		Mt5SpreadRTUSD:        0.26,
		KcexFuturesTakerPct:   0.01,
		Mt5CommissionPerLotUSD: 0,
		SlippageUSD:           0.05,
		SwapLongPerNightUSD:   0.005,
		SwapShortPerNightUSD:  0,
		MinNetProfitUSD:       0,
	}
}

func ParseLookback(s string) (time.Duration, bool, error) {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "1h":
		return time.Hour, false, nil
	case "6h":
		return 6 * time.Hour, false, nil
	case "24h":
		return 24 * time.Hour, false, nil
	case "7d":
		return 7 * 24 * time.Hour, false, nil
	case "all":
		return 0, true, nil
	default:
		return 0, false, fmt.Errorf("unknown lookback: %s", s)
	}
}

func (s *Store) QuerySpreadForBacktest(ctx context.Context, interval, lookback string) ([]HistoryPoint, int64, time.Time, time.Time, error) {
	bucketMs, isAll, err := ParseInterval(interval)
	if err != nil {
		return nil, 0, time.Time{}, time.Time{}, err
	}
	lookbackDur, useAll, err := ParseLookback(lookback)
	if err != nil {
		return nil, 0, time.Time{}, time.Time{}, err
	}

	now := time.Now().UTC()
	toMs := now.UnixMilli()
	retentionStart := now.Add(-retentionDays * 24 * time.Hour)

	var fromMs int64
	if useAll || isAll {
		fromMs, err = s.historyFromMs(ctx, []string{"kcex", "mt5"}, retentionStart, toMs)
		if err != nil {
			return nil, 0, time.Time{}, time.Time{}, err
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
	} else {
		fromMs = toMs - lookbackDur.Milliseconds()
		retentionMs := retentionStart.UnixMilli()
		if fromMs < retentionMs {
			fromMs = retentionMs
		}
	}

	kcex, err := s.queryOHLCSeriesBacktest(ctx, "kcex", fromMs, toMs, bucketMs)
	if err != nil {
		return nil, 0, time.Time{}, time.Time{}, err
	}
	mt5, err := s.queryOHLCSeriesBacktest(ctx, "mt5", fromMs, toMs, bucketMs)
	if err != nil {
		return nil, 0, time.Time{}, time.Time{}, err
	}
	points, _ := mergeSpread(kcex, mt5)
	from := time.UnixMilli(fromMs).UTC()
	to := time.UnixMilli(toMs).UTC()
	return points, bucketMs, from, to, nil
}

func (s *Store) queryOHLCSeriesBacktest(ctx context.Context, exchange string, fromMs, toMs, bucketMs int64) (map[int64]ohlcBucket, error) {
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
      PARTITION BY (recorded_at / ?) * ? ORDER BY recorded_at ASC
    ) AS rn_asc,
    ROW_NUMBER() OVER (
      PARTITION BY (recorded_at / ?) * ? ORDER BY recorded_at DESC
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
		exchange, fromMs, toMs, maxBacktestRawTicks,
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

func (s *Store) RunSpreadBacktest(ctx context.Context, params BacktestParams) (BacktestResult, error) {
	params = normalizeBacktestParams(params)

	points, bucketMs, from, to, err := s.QuerySpreadForBacktest(ctx, params.Interval, params.Lookback)
	if err != nil {
		return BacktestResult{}, err
	}
	if len(points) < params.BBPeriod {
		return BacktestResult{}, fmt.Errorf("not enough data: %d points (need >= %d)", len(points), params.BBPeriod)
	}

	costLong := costLongSpreadRT(params)
	costShort := costShortSpreadRT(params)

	trades, summary := simulateSpreadBacktest(points, bucketMs, params, costLong, costShort)
	summary.BBReadyPoints = len(points) - params.BBPeriod + 1
	if len(points) > 0 {
		min, max := points[0].Price, points[0].Price
		var sum float64
		for _, pt := range points {
			if pt.Price < min {
				min = pt.Price
			}
			if pt.Price > max {
				max = pt.Price
			}
			sum += pt.Price
		}
		mean := sum / float64(len(points))
		var sumSq float64
		for _, pt := range points {
			d := pt.Price - mean
			sumSq += d * d
		}
		summary.SpreadMin = min
		summary.SpreadMax = max
		summary.SpreadStd = math.Sqrt(sumSq / float64(len(points)))
	}

	return BacktestResult{
		Params:         params,
		From:           from,
		To:             to,
		Points:         len(points),
		BucketMs:       bucketMs,
		CostLongRTUSD:  costLong,
		CostShortRTUSD: costShort,
		Summary:        summary,
		Trades:         trades,
	}, nil
}

func normalizeBacktestParams(p BacktestParams) BacktestParams {
	d := DefaultBacktestParams()
	if p.Interval == "" {
		p.Interval = d.Interval
	}
	if p.Lookback == "" {
		p.Lookback = d.Lookback
	}
	if p.BBPeriod <= 0 {
		p.BBPeriod = d.BBPeriod
	}
	if p.BBMult <= 0 {
		p.BBMult = d.BBMult
	}
	if p.EntryZLong <= 0 {
		p.EntryZLong = d.EntryZLong
	}
	// EntryZShort == 0 means disabled; only fill when unset from API defaults via handler.
	if p.ExitZ <= 0 {
		p.ExitZ = d.ExitZ
	}
	if p.StopZ <= 0 {
		p.StopZ = d.StopZ
	}
	if p.Direction == "" {
		p.Direction = d.Direction
	}
	if p.PositionOZ <= 0 {
		p.PositionOZ = d.PositionOZ
	}
	if p.CooldownMinutes < 0 {
		p.CooldownMinutes = d.CooldownMinutes
	}
	if p.KcexSpreadRTUSD <= 0 {
		p.KcexSpreadRTUSD = d.KcexSpreadRTUSD
	}
	if p.Mt5SpreadRTUSD <= 0 {
		p.Mt5SpreadRTUSD = d.Mt5SpreadRTUSD
	}
	if p.KcexFuturesTakerPct <= 0 {
		p.KcexFuturesTakerPct = d.KcexFuturesTakerPct
	}
	if p.Mt5CommissionPerLotUSD < 0 {
		p.Mt5CommissionPerLotUSD = d.Mt5CommissionPerLotUSD
	}
	if p.SlippageUSD < 0 {
		p.SlippageUSD = d.SlippageUSD
	}
	if p.SwapLongPerNightUSD < 0 {
		p.SwapLongPerNightUSD = d.SwapLongPerNightUSD
	}
	if p.SwapShortPerNightUSD < 0 {
		p.SwapShortPerNightUSD = d.SwapShortPerNightUSD
	}
	if p.ExitSpreadUSD <= 0 {
		p.ExitSpreadUSD = d.ExitSpreadUSD
	}
	return p
}

func costLongSpreadRT(p BacktestParams) float64 {
	// KCEX spot buy + sell; MT5 sell + buy; commission both sides on MT5.
	lots := p.PositionOZ / 100
	comm := p.Mt5CommissionPerLotUSD * lots * 4 // 2 legs × open/close
	return (p.KcexSpreadRTUSD + p.Mt5SpreadRTUSD + p.SlippageUSD) * p.PositionOZ + comm
}

func costShortSpreadRT(p BacktestParams) float64 {
	// KCEX futures short (taker open+close) + MT5 long.
	lots := p.PositionOZ / 100
	comm := p.Mt5CommissionPerLotUSD * lots * 4
	notional := 4100.0 * p.PositionOZ // approximate; actual uses entry spread context in sim
	fee := notional * (p.KcexFuturesTakerPct / 100) * 2
	return fee + (p.KcexSpreadRTUSD+p.Mt5SpreadRTUSD+p.SlippageUSD)*p.PositionOZ + comm
}

type bbSample struct {
	middle float64
	std    float64
	z      float64
}

func calcBB(values []float64, period int, mult float64) (bbSample, bool) {
	if len(values) < period {
		return bbSample{}, false
	}
	window := values[len(values)-period:]
	var sum float64
	for _, v := range window {
		sum += v
	}
	mean := sum / float64(period)
	var sumSq float64
	for _, v := range window {
		d := v - mean
		sumSq += d * d
	}
	std := math.Sqrt(sumSq / float64(period))
	if std < 0.05 {
		std = 0.05
	}
	last := values[len(values)-1]
	z := (last - mean) / std
	_ = mult
	return bbSample{middle: mean, std: std, z: z}, true
}

type posState struct {
	side   string
	entryI int
	entry  float64
	entryZ float64
	middle float64
	std    float64
}

func simulateSpreadBacktest(points []HistoryPoint, bucketMs int64, p BacktestParams, costLong, costShort float64) ([]BacktestTrade, BacktestSummary) {
	var (
		trades          []BacktestTrade
		summary         BacktestSummary
		position        *posState
		cooldownUntil   int64
		cooldownMs      = int64(p.CooldownMinutes) * 60 * 1000
		values          []float64
		allowLong       = p.Direction == "long" || p.Direction == "both"
		allowShort      = (p.Direction == "short" || p.Direction == "both") && p.EntryZShort > 0
	)

	for i, pt := range points {
		values = append(values, pt.Price)
		bb, ok := calcBB(values, p.BBPeriod, p.BBMult)
		if !ok {
			continue
		}

		tsMs := pt.T.UnixMilli()

		if position != nil {
			hold := i - position.entryI
			exitReason := ""
			shouldExit := false

			switch position.side {
			case "long_spread":
				exitBand := p.ExitSpreadUSD
				if exitBand <= 0 {
					exitBand = p.ExitZ * position.std
				}
				if pt.Price >= position.middle-exitBand {
					shouldExit, exitReason = true, "target"
				} else if pt.Price <= position.entry-(p.StopZ-p.EntryZLong)*position.std {
					shouldExit, exitReason = true, "stop"
				}
			case "short_spread":
				exitBand := p.ExitSpreadUSD
				if exitBand <= 0 {
					exitBand = p.ExitZ * position.std
				}
				if pt.Price <= position.middle+exitBand {
					shouldExit, exitReason = true, "target"
				} else if pt.Price >= position.entry+(p.StopZ-p.EntryZShort)*position.std {
					shouldExit, exitReason = true, "stop"
				}
			}
			if !shouldExit && p.MaxHoldBuckets > 0 && hold >= p.MaxHoldBuckets {
				shouldExit, exitReason = true, "timeout"
			}

			if shouldExit {
				var gross, cost, swap float64
				switch position.side {
				case "long_spread":
					gross = (pt.Price - position.entry) * p.PositionOZ
					cost = costLong
					swap = estimateSwap(hold, bucketMs, p.SwapShortPerNightUSD, p.PositionOZ) // MT5 short leg
				case "short_spread":
					gross = (position.entry - pt.Price) * p.PositionOZ
					cost = costShortSpreadRTAtPrice(p, position.entry)
					swap = estimateSwap(hold, bucketMs, p.SwapLongPerNightUSD, p.PositionOZ) // MT5 long leg
				}
				net := gross - cost - swap
				trades = append(trades, BacktestTrade{
					Side:        position.side,
					EntryTime:   points[position.entryI].T,
					ExitTime:    pt.T,
					EntrySpread: position.entry,
					ExitSpread:  pt.Price,
					EntryZ:      position.entryZ,
					ExitZ:       bb.z,
					Middle:      position.middle,
					GrossUSD:    gross,
					CostUSD:     cost,
					SwapUSD:     swap,
					NetUSD:      net,
					HoldBuckets: hold,
					ExitReason:  exitReason,
				})
				cooldownUntil = tsMs + cooldownMs
				position = nil
			}
			continue
		}

		if tsMs < cooldownUntil {
			if (allowLong && bb.z <= -p.EntryZLong) || (allowShort && bb.z >= p.EntryZShort) {
				summary.SkippedCooldown++
			}
			continue
		}

		tryLong := allowLong && bb.z <= -p.EntryZLong
		tryShort := allowShort && bb.z >= p.EntryZShort

		if tryLong {
			edge := (bb.middle - pt.Price) * p.PositionOZ
			if p.MinNetProfitUSD > 0 && edge-costLong < p.MinNetProfitUSD {
				summary.SkippedMinEdge++
				tryLong = false
			}
		}
		if tryShort {
			edge := (pt.Price - bb.middle) * p.PositionOZ
			costS := costShortSpreadRTAtPrice(p, pt.Price)
			if p.MinNetProfitUSD > 0 && edge-costS < p.MinNetProfitUSD {
				summary.SkippedMinEdge++
				tryShort = false
			}
		}

		switch {
		case tryLong && tryShort:
			summary.SkippedEntries++
		case tryLong:
			position = &posState{
				side: "long_spread", entryI: i, entry: pt.Price,
				entryZ: bb.z, middle: bb.middle, std: bb.std,
			}
		case tryShort:
			position = &posState{
				side: "short_spread", entryI: i, entry: pt.Price,
				entryZ: bb.z, middle: bb.middle, std: bb.std,
			}
		}
	}

	// Summarize
	var grossWin, grossLoss float64
	summary.TotalTrades = len(trades)
	for _, t := range trades {
		summary.TotalGrossUSD += t.GrossUSD
		summary.TotalCostUSD += t.CostUSD
		summary.TotalSwapUSD += t.SwapUSD
		summary.TotalNetUSD += t.NetUSD
		if t.NetUSD >= 0 {
			summary.Wins++
			grossWin += t.NetUSD
		} else {
			summary.Losses++
			grossLoss += -t.NetUSD
		}
		if summary.TotalTrades == 1 || t.NetUSD > summary.MaxNetUSD {
			summary.MaxNetUSD = t.NetUSD
		}
		if summary.TotalTrades == 1 || t.NetUSD < summary.MinNetUSD {
			summary.MinNetUSD = t.NetUSD
		}
	}
	if summary.TotalTrades > 0 {
		summary.AvgNetUSD = summary.TotalNetUSD / float64(summary.TotalTrades)
		summary.WinRate = float64(summary.Wins) / float64(summary.TotalTrades) * 100
	}
	if grossLoss > 0 {
		summary.ProfitFactor = grossWin / grossLoss
	} else if grossWin > 0 {
		summary.ProfitFactor = math.Inf(1)
	}
	return trades, summary
}

func costShortSpreadRTAtPrice(p BacktestParams, spread float64) float64 {
	lots := p.PositionOZ / 100
	comm := p.Mt5CommissionPerLotUSD * lots * 4
	// Approximate KCEX notional from MT5 side (~gold price); spread offset minor.
	notional := (4100 + spread) * p.PositionOZ
	if notional < 0 {
		notional = -notional
	}
	fee := notional * (p.KcexFuturesTakerPct / 100) * 2
	return fee + (p.KcexSpreadRTUSD+p.Mt5SpreadRTUSD+p.SlippageUSD)*p.PositionOZ + comm
}

func estimateSwap(holdBuckets int, bucketMs int64, swapPerNightPerOz, oz float64) float64 {
	if swapPerNightPerOz <= 0 || holdBuckets <= 0 || bucketMs <= 0 {
		return 0
	}
	holdMs := float64(holdBuckets) * float64(bucketMs)
	nights := holdMs / float64(24*time.Hour/time.Millisecond)
	return swapPerNightPerOz * oz * nights
}
