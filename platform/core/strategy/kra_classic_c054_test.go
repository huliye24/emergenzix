package strategy

import (
	"testing"
	"time"
)

func TestHeikinAshiCalculator(t *testing.T) {
    // synthetic candles
    now := time.Now()
    candles := []Candle{
        {Time: now, Open: 10, High: 12, Low: 9, Close: 11},
        {Time: now.Add(time.Hour), Open: 11, High: 13, Low: 10, Close: 12},
        {Time: now.Add(2 * time.Hour), Open: 12, High: 14, Low: 11, Close: 13},
    }
    expected := []Candle{
        {Time: now, Open: 10.5, High: 12, Low: 9, Close: 10.5},
        {Time: now.Add(time.Hour), Open: 10.5, High: 13, Low: 10, Close: 11.5},
        {Time: now.Add(2 * time.Hour), Open: 11, High: 14, Low: 11, Close: 12.5},
    }
    ha := HeikinAshiCalculator(candles)
    if len(ha) != len(expected) {
        t.Fatalf("expected %d candles, got %d", len(expected), len(ha))
    }
    for i, got := range ha {
        exp := expected[i]
        if got.Open != exp.Open || got.Low != exp.Low || got.High != exp.High || got.Close != exp.Close {
            t.Errorf("candle %d mismatch: got %+v, expected %+v", i, got, exp)
        }
    }
}

func TestCompareSignals(t *testing.T) {
    now := time.Now()
    real := []Candle{
        {Time: now, Close: 11},
        {Time: now.Add(time.Hour), Close: 12},
        {Time: now.Add(2 * time.Hour), Close: 13},
    }
    smooth := []Candle{
        {Time: now, Close: 10.5},
        {Time: now.Add(time.Hour), Close: 11.5},
        {Time: now.Add(2 * time.Hour), Close: 12.5},
    }
    sig := CompareSignals(real, smooth)
    if len(sig) != 3 {
        t.Fatalf("expected 3 signals, got %d", len(sig))
    }
    if sig[0] != false {
        t.Errorf("first signal should be false, got %v", sig[0])
    }
    if !sig[1] || !sig[2] {
        t.Errorf("expected signals 1 and 2 to be true, got %v %v", sig[1], sig[2])
    }
}

func TestEmptyInputHeikinAshi(t *testing.T) {
    var empty []Candle
    ha := HeikinAshiCalculator(empty)
    if len(ha) != 0 {
        t.Fatalf("expected empty slice, got %d", len(ha))
    }
    sig := CompareSignals(empty, empty)
    if len(sig) != 0 {
        t.Fatalf("expected empty signal slice, got %d", len(sig))
    }
}
