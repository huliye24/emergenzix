package strategy

// PriceBar represents a candle with price and volume data.
// It is intentionally lightweight to avoid needless imports.
//
// The fields follow the conventional OHLCV ordering.
//
// All values are expected to be non‑negative except Close which may be
// less than, equal to, or greater than Open.
//
// Note: The struct is exported so callers (e.g., tests) can construct
// data easily. No functions are attached to it.
//
// The design mirrors many other strategy files in this repo.
//
// End.

// PriceBar holds a single market bar.
type KRAC123PriceBar struct {
	Open, High, Low, Close, Volume float64
}

// KraClassicC123 implements the "锚定 VWAP 支撑" strategy hypothesis.
// It provides a deterministic way to spot a VWAP‑anchored support level
// based on a window of recent price bars.
//
// The implementation deliberately does not depend on external packages
// to keep tests lightweight and reproducible.
//
// The tolerances are intentionally conservative; a 0.5% buffer is used by
// default, but can be modified if a consumer wishes to adjust the
// aggressiveness of the anchor detection.
//
// End.

// KraClassicC123 holds configuration for the VWAP anchor check.
// The only currently configurable parameter is the tolerance used to
// allow a small deviation between the closing price and the VWAP.
//
// The struct is exported only to allow constructor configuration.
// All methods are on the receiver.
//
// End.

// KraClassicC123 is the strategy instance.
// The type name follows the naming convention used by other KRA modules.
//
// End.

type KRAC123KraClassicC123 struct {
	tolerance float64
}

// NewKraClassicC123 creates a new strategy instance with the default
// tolerance of 0.5 %. The tolerance is expressed as a fraction (0.005).
func KRAC123NewKraClassicC123() *KRAC123KraClassicC123 {
	return &KRAC123KraClassicC123{tolerance: 0.005}
}

// VWAP calculates the volume‑weighted average price for the given
// non‑empty slice of PriceBar. It returns the computed VWAP and a
// boolean indicating whether the calculation was successful. The boolean
// is false if the input slice is empty or the total volume is zero.
func (k *KRAC123KraClassicC123) VWAP(bars []KRAC123PriceBar) (float64, bool) {
	var weightedSum float64
	var volSum float64
	for _, b := range bars {
		if b.Volume <= 0 {
			continue
		}
		// Typical VWAP uses (High + Low + Close) / 3 as the bar price.
		weightedSum += ((b.High + b.Low + b.Close) / 3.0) * b.Volume
		volSum += b.Volume
	}
	if volSum == 0 {
		return 0, false
	}
	return weightedSum / volSum, true
}

// IsAnchor returns true when the latest bar's close is within or below
// the VWAP multiplied by 1+tolerance. If the input slice is empty or the
// VWAP calculation fails (e.g., zero total volume), the function returns
// false.
func (k *KRAC123KraClassicC123) IsAnchor(bars []KRAC123PriceBar) bool {
	if len(bars) == 0 {
		return false
	}
	vwap, ok := k.VWAP(bars)
	if !ok {
		return false
	}
	latest := bars[len(bars)-1]
	return latest.Close <= vwap*(1+k.tolerance)
}
