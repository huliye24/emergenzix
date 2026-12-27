package strategy_test

import (
	"testing"

	"github.com/huliye24/emergenzix/platform/core/domain"
	"github.com/huliye24/emergenzix/platform/core/strategy"
)

// helper to create bars from close prices.
func KRAC155barsFromCloses(closes []float64) []domain.Bar {
	bars := make([]domain.Bar, len(closes))
	for i, c := range closes {
		bars[i] = domain.Bar{Close: c}
	}
	return bars
}

func TestKRAC155ComputeEMA(t *testing.T) {
	prices := []float64{10, 12, 14, 16}
	ema := strategy.KRAC155ComputeEMA(prices, 12)
	if len(ema) != len(prices) {
		t.Fatalf("EMA length mismatch: got %d expected %d", len(ema), len(prices))
	}
	if ema[0] != prices[0] {
		t.Fatalf("EMA first element should equal first price, got %v", ema[0])
	}
}

func TestKRAC155ComputeMACDLength(t *testing.T) {
	prices := []float64{10, 12, 14, 16}
	macd, signal, hist := strategy.KRAC155ComputeMACD(prices)
	if len(macd) != len(prices) || len(signal) != len(prices) || len(hist) != len(prices) {
		t.Fatalf("MACD output lengths mismatch: macd=%d signal=%d hist=%d", len(macd), len(signal), len(hist))
	}
}

func TestKRAC155KraClassicC155NoDivergence(t *testing.T) {
	closes := []float64{1, 2, 3, 4, 5, 6, 7}
	bars := KRAC155barsFromCloses(closes)
	doubleBull, tripleBull, doubleBear, tripleBear := strategy.KRAC155KraClassicC155(bars)
	if doubleBull || tripleBull || doubleBear || tripleBear {
		t.Fatalf("Expected no divergences on monotonic series, got: doubleBull=%v tripleBull=%v doubleBear=%v tripleBear=%v", doubleBull, tripleBull, doubleBear, tripleBear)
	}
}
