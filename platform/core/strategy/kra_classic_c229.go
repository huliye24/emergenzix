package strategy

// Candle represents a single candle with OHLC data.
// All values are of type float64 to offer flexibility for
// any numeric source, and are assumed to be in the same units
// (e.g., price points).
//
// The struct, while minimal, follows the naming convention used
// in other strategy files in this repository.
type Candle struct {
	Open  float64
	High  float64
	Low   float64
	Close float64
}

// PatternType enumerates the specific type of engulfing pattern
// identified by DetectEngulfing.
// PatternNone indicates no engulfing relationship.
// PatternBodyEngulf indicates that the body of curr completely
// engulfs the body of prev but the ranges are not fully
// engulfing.
// PatternFullRangeEngulf indicates that curr fully engulfs the
// previous candle on both high and low extremes.
type PatternType int

const (
	PatternNone PatternType = iota
	PatternBodyEngulf
	PatternFullRangeEngulf
)

// DetectEngulfing examines two consecutive candles and returns
// whether an engulfing pattern exists between them.  The function
// first checks for a full‑range engulf; if that is not present it
// checks for a body engulf.  The match is symmetric with respect
// to bullish or bearish direction – i.e. it simply looks at the
// relative open/close values.
func DetectEngulfing(prev, curr Candle) (bool, PatternType) {
	// Full‑range engulf: curr spans a higher high and a lower low.
	if curr.High > prev.High && curr.Low < prev.Low {
		return true, PatternFullRangeEngulf
	}

	// Body engulf: curr body entirely contains prev body.
	currBodyMin, currBodyMax := bodyMinMax(curr)
	prevBodyMin, prevBodyMax := bodyMinMax(prev)
	if currBodyMin < prevBodyMin && currBodyMax > prevBodyMax {
		return true, PatternBodyEngulf
	}

	return false, PatternNone
}

// bodyMinMax returns the lower and upper price of a candle's body.
func bodyMinMax(c Candle) (float64, float64) {
	if c.Open < c.Close {
		return c.Open, c.Close
	}
	return c.Close, c.Open
}
