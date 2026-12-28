package strategy

import (
	"math"
	"testing"
)

func TestKRAC060KRAClassicC060DateVsDeviation(t *testing.T) {
	target := []float64{0.5, 0.5}
	prices := [][]float64{{100, 100}, {120, 100}, {120, 100}}
	date, err := KRAC060KRAClassicC060Rebalance(target, prices, "date", 0.1, 0, 100)
	if err != nil || date.Rebalances != 2 || math.Abs(date.FinalValue-110) > 1e-9 {
		t.Fatalf("date rebalance wrong: %+v err=%v", date, err)
	}
	dev, err := KRAC060KRAClassicC060Rebalance(target, prices, "deviation", 0.1, 0, 100)
	if err != nil || dev.Rebalances != 0 || math.Abs(dev.FinalValue-110) > 1e-9 || dev.Costs != 0 {
		t.Fatalf("deviation rebalance wrong: %+v err=%v", dev, err)
	}
	triggered, err := KRAC060KRAClassicC060Rebalance(target, prices, "deviation", 0.04, 0, 100)
	if err != nil || triggered.Rebalances == 0 || triggered.Turnover <= 0 {
		t.Fatalf("deviation threshold should trigger: %+v err=%v", triggered, err)
	}
}

func TestKRAC060KRAClassicC060CostsAndSingleAsset(t *testing.T) {
	target := []float64{0.5, 0.5}
	prices := [][]float64{{100, 100}, {120, 100}, {120, 100}}
	res, err := KRAC060KRAClassicC060Rebalance(target, prices, "date", 0.1, 10, 100)
	if err != nil || res.Costs <= 0 || res.FinalValue >= 110 || res.Turnover <= 0 {
		t.Fatalf("costs not modeled: %+v err=%v", res, err)
	}
	single, err := KRAC060KRAClassicC060Rebalance([]float64{1}, [][]float64{{100}, {110}, {121}}, "date", 0.1, 10, 100)
	if err != nil || single.Costs != 0 || single.Rebalances != 2 || math.Abs(single.FinalValue-121) > 1e-9 {
		t.Fatalf("single asset should need no turnover: %+v err=%v", single, err)
	}
}

func TestKRAC060KRAClassicC060Invalid(t *testing.T) {
	if _, err := KRAC060KRAClassicC060Rebalance([]float64{0.6, 0.6}, [][]float64{{1, 1}, {1, 1}}, "date", 0, 0, 100); err == nil {
		t.Fatal("weights must sum to one")
	}
	if _, err := KRAC060KRAClassicC060Rebalance([]float64{1}, [][]float64{{1}, {0}}, "date", 0, 0, 100); err == nil {
		t.Fatal("nonpositive price must reject")
	}
	if _, err := KRAC060KRAClassicC060Rebalance([]float64{1}, [][]float64{{1}, {2}}, "bad", 0, 0, 100); err == nil {
		t.Fatal("invalid mode must reject")
	}
	if _, err := KRAC060KRAClassicC060Rebalance([]float64{-0.5, 1.5}, [][]float64{{1, 1}, {1, 1}}, "date", 0, 0, 100); err == nil {
		t.Fatal("negative weight must reject")
	}
}
