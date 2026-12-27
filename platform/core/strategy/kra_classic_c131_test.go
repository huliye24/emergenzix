package strategy

import (
	"testing"
	"time"
)

func TestKRAC131ApplyContinuousLoss(t *testing.T) {
	now := time.Now()
	cfg := KRAC131Config{MaxContinuousLosses: 3}
	trades := []KRAC131Trade{
		{Profit: -10, Timestamp: now.Add(-4 * time.Minute)},
		{Profit: -5, Timestamp: now.Add(-3 * time.Minute)},
		{Profit: -2, Timestamp: now.Add(-2 * time.Minute)},
		{Profit: -1, Timestamp: now.Add(-1 * time.Minute)},
	}
	result := KRAC131Apply(trades, cfg)
	if !result.Stop {
		t.Fatalf("expected stop due to continuous loss, got no stop")
	}
	if len(result.Reasons) != 1 || result.Reasons[0] != "ContinuousLossThreshold" {
		t.Fatalf("unexpected reasons: %v", result.Reasons)
	}
}

func TestKRAC131ApplyOverTrade(t *testing.T) {
	now := time.Now()
	cfg := KRAC131Config{MaxTradesInWindow: 5, WindowDuration: time.Hour}
	trades := []KRAC131Trade{}
	for i := 0; i < 6; i++ {
		trades = append(trades, KRAC131Trade{Profit: 1, Timestamp: now.Add(time.Duration(i) * time.Minute)})
	}
	result := KRAC131Apply(trades, cfg)
	if !result.Stop {
		t.Fatalf("expected stop due to over trade, got no stop")
	}
	if len(result.Reasons) != 1 || result.Reasons[0] != "OverTradeThreshold" {
		t.Fatalf("unexpected reasons: %v", result.Reasons)
	}
}

func TestKRAC131ApplyNoStop(t *testing.T) {
	now := time.Now()
	cfg := KRAC131Config{MaxContinuousLosses: 3, MaxTradesInWindow: 5, WindowDuration: time.Hour}
	trades := []KRAC131Trade{
		{Profit: 10, Timestamp: now.Add(-4 * time.Minute)},
		{Profit: -5, Timestamp: now.Add(-3 * time.Minute)},
		{Profit: 7, Timestamp: now.Add(-2 * time.Minute)},
		{Profit: -1, Timestamp: now.Add(-1 * time.Minute)},
	}
	result := KRAC131Apply(trades, cfg)
	if result.Stop {
		t.Fatalf("expected no stop, got stop with reasons %v", result.Reasons)
	}
}
