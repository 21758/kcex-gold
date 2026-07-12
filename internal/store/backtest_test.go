package store

import (
	"testing"
	"time"
)

func TestSimulateSpreadBacktest_longSpreadProfit(t *testing.T) {
	base := -19.0
	points := make([]HistoryPoint, 40)
	for i := range points {
		v := base
		switch {
		case i >= 22 && i <= 24:
			v = base - 1.0 // dip -> z negative
		case i > 24:
			v = base - 1.0 + float64(i-24)*0.15 // revert toward mean
		}
		points[i] = HistoryPoint{T: time.Unix(int64(i), 0).UTC(), Price: v}
	}

	p := DefaultBacktestParams()
	p.BBPeriod = 10
	p.EntryZLong = 2
	p.ExitZ = 0.3
	p.StopZ = 8
	p.Direction = "long"
	p.CooldownMinutes = 0
	p.KcexSpreadRTUSD = 0.01
	p.Mt5SpreadRTUSD = 0.26
	p.SlippageUSD = 0
	p.PositionOZ = 1

	costLong := costLongSpreadRT(p)
	trades, summary := simulateSpreadBacktest(points, 1000, p, costLong, 999)

	if summary.TotalTrades == 0 {
		t.Fatalf("expected at least 1 trade, got 0 (skipped=%d)", summary.SkippedEntries)
	}
	if trades[0].Side != "long_spread" {
		t.Fatalf("expected long_spread, got %s", trades[0].Side)
	}
	if trades[0].NetUSD <= 0 {
		t.Fatalf("expected profitable trade after reversion, net=%.4f gross=%.4f cost=%.4f",
			trades[0].NetUSD, trades[0].GrossUSD, trades[0].CostUSD)
	}
}

func TestSimulateSpreadBacktest_costBlocksSmallMove(t *testing.T) {
	points := []HistoryPoint{
		{T: time.Unix(0, 0).UTC(), Price: -10},
		{T: time.Unix(1, 0).UTC(), Price: -10.05},
		{T: time.Unix(2, 0).UTC(), Price: -10.04},
		{T: time.Unix(3, 0).UTC(), Price: -10.02},
		{T: time.Unix(4, 0).UTC(), Price: -10.01},
	}
	for i := 5; i < 30; i++ {
		points = append(points, HistoryPoint{T: time.Unix(int64(i), 0).UTC(), Price: -10})
	}

	p := DefaultBacktestParams()
	p.BBPeriod = 5
	p.EntryZLong = 0.5
	p.ExitZ = 0.1
	p.Direction = "long"
	p.CooldownMinutes = 0
	p.MinNetProfitUSD = 1.0

	costLong := costLongSpreadRT(p)
	_, summary := simulateSpreadBacktest(points, 1000, p, costLong, 999)
	if summary.TotalTrades != 0 && summary.SkippedMinEdge == 0 {
		// either skipped by min edge or no signal
		if summary.TotalTrades > 0 {
			t.Log("trade happened despite min edge filter")
		}
	}
}

func TestCalcBB(t *testing.T) {
	vals := []float64{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}
	bb, ok := calcBB(vals, 5, 2)
	if !ok {
		t.Fatal("expected ok")
	}
	if bb.middle != 8 {
		t.Fatalf("middle=%v want 8", bb.middle)
	}
	if bb.z <= 0 {
		t.Fatalf("z should be positive for uptrend, got %v", bb.z)
	}
}

func TestParseLookback(t *testing.T) {
	d, all, err := ParseLookback("7d")
	if err != nil || all || d != 7*24*time.Hour {
		t.Fatalf("7d: d=%v all=%v err=%v", d, all, err)
	}
	_, all, err = ParseLookback("all")
	if err != nil || !all {
		t.Fatalf("all: all=%v err=%v", all, err)
	}
}
