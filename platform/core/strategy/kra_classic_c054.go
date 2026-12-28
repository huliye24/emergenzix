package strategy

import (
	"time"
)

// Candle represents a standard OHLC candle.
// All prices are expressed in the same currency unit.
// Time is the closing time of the candle.
//
// The struct is used both for creating inputs to the Heikin‑Ashi
// transformation and for storing the smoothed output.
//
// Example:
//   c := Candle{Time: t, Open: 10, High: 12, Low: 9, Close: 11}
//
// All fields need to be non‑zero for meaningful calculations.
//
// The implementation follows the standard definition from
// https://www.tradingview.com/wiki/Heikin%E2%80%93Ashi_Technique.
// See also https://www.investopedia.com/articles/trading/11/heikin-ashi-chart.asp.
//
// This file implements the offline calculation of Heikin‑Ashi candles and
// provides basic signal comparisons for research purposes only.
// It deliberately avoids any external dependencies to keep the
// implementation deterministic and testable.
//
// The struct is intentionally tiny; no extra methods are exported
// beyond the ones required for the test harness.

type Candle struct {
    Time   time.Time
    Open   float64
    High   float64
    Low    float64
    Close  float64
}

// HeikinAshiCalculator computes the Heikin‑Ashi pairing over a slice of
// standard candles. The input order must be chronological with the
// first element representing the earliest candle.
//
// The calculation returns a new slice of candles where each element
// contains the smoothed Open, High, Low and Close values. The Time of
// each output candle is the same as the input time.
//
// If the input slice is empty, the function returns an empty slice.
// NaN or infinite values are passed through unchanged; callers should
// validate numeric sanity before use.
func HeikinAshiCalculator(candles []Candle) []Candle {
    if len(candles) == 0 {
        return []Candle{}
    }
    out := make([]Candle, len(candles))
    // The first HA candle's Open is the average of the real Open and Close.
    first := candles[0]
    haOpen := (first.Open + first.Close) / 2
    haClose := (first.Open + first.High + first.Low + first.Close) / 4
    out[0] = Candle{Time: first.Time, Open: haOpen, High: first.High, Low: first.Low, Close: haClose}
    // For subsequent candles use the running previous HA values.
    for i := 1; i < len(candles); i++ {
        prev := out[i-1]
        cur := candles[i]
        haOpen = (prev.Open + prev.Close) / 2
        haClose = (cur.Open + cur.High + cur.Low + cur.Close) / 4
        out[i] = Candle{Time: cur.Time, Open: haOpen, High: cur.High, Low: cur.Low, Close: haClose}
    }
    return out
}

// CompareSignals compares the directional change of consecutive candles
// in the input slice and in the smoothed output. It returns a slice of
// bools where true indicates the same direction (up or down) compared to
// the previous candle in both series. For the first candle all values are
// false because there is no prior candle to compare.
//
// The comparison is based solely on the Close price.
func CompareSignals(real, smoothed []Candle) []bool {
    if len(real) == 0 || len(smoothed) == 0 {
        return []bool{}
    }
    n := min(len(real), len(smoothed))
    res := make([]bool, n)
    for i := 1; i < n; i++ {
        realDiff := real[i].Close - real[i-1].Close
        smoothDiff := smoothed[i].Close - smoothed[i-1].Close
        res[i] = (realDiff >= 0 && smoothDiff >= 0) || (realDiff < 0 && smoothDiff < 0)
    }
    return res
}

func min(a, b int) int {
    if a < b {
        return a
    }
    return b
}
