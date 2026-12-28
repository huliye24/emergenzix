package strategy

// KraClassicC061Snapshot captures a frozen snapshot of the perpetual market
// at a single point in time.  Only price values are recorded – nothing that
// would expose private state.  The struct is intentionally small to keep the
// logic simple and deterministic.
//
// MarkPrice – the perpetual contract mark price from the exchange.
// IndexPrice – the underlying index price used to compute the mark.
// TradePrice – the last executed trade price.
//
// The struct is immutable; callers should treat the fields as read‑only.
// The package contains small helper methods that provide common basis
// calculations used by the KRA findings.
//
// Example usage:
//
//    snap1 := KraClassicC061Snapshot{MarkPrice: 100, IndexPrice: 95, TradePrice: 90}
//    fmt.Println("Mark‑Index basis:", snap1.MarkIndex())
//
// All functions return a float64 – values are expressed in the same unit as
// the input prices.

import "math"

// KraClassicC061Snapshot holds frozen price data.
type KRAC061KraClassicC061Snapshot struct {
	MarkPrice  float64
	IndexPrice float64
	TradePrice float64
}

// MarkIndex returns the basis between the mark and the index: Mark - Index.
func (s *KRAC061KraClassicC061Snapshot) MarkIndex() float64 {
	if s == nil {
		return math.NaN()
	}
	return s.MarkPrice - s.IndexPrice
}

// MarkTrade returns the basis between the mark and the trade price: Mark - Trade.
func (s *KRAC061KraClassicC061Snapshot) MarkTrade() float64 {
	if s == nil {
		return math.NaN()
	}
	return s.MarkPrice - s.TradePrice
}

// IndexTrade returns the basis between the index and the trade price: Index - Trade.
func (s *KRAC061KraClassicC061Snapshot) IndexTrade() float64 {
	if s == nil {
		return math.NaN()
	}
	return s.IndexPrice - s.TradePrice
}

// BasisVector returns a three‑element array of the three basis values in
// the order: [MarkIndex, MarkTrade, IndexTrade].  The vector is useful for
// deterministic unit tests that want to compare snapshots element‑wise.
func (s *KRAC061KraClassicC061Snapshot) BasisVector() [3]float64 {
	return [3]float64{s.MarkIndex(), s.MarkTrade(), s.IndexTrade()}
}

// CompareBasis compares two snapshots and reports whether the mark‑index
// and mark‑trade baselines have expanded or regressed.  Expansion is
// defined as an increase in absolute value; regression is a decrease.  The
// function reports separately for the two baselines and allows callers to
// decide how to interpret the result.
func KRAC061CompareBasis(prev, curr *KRAC061KraClassicC061Snapshot) (expIndex, expTrade, regIndex, regTrade bool) {
	if prev == nil || curr == nil {
		return
	}
	mIPrev := prev.MarkIndex()
	mIPrevAbs := math.Abs(mIPrev)
	mI := curr.MarkIndex()
	mIAbs := math.Abs(mI)

	mTPrev := prev.MarkTrade()
	mTPrevAbs := math.Abs(mTPrev)
	mT := curr.MarkTrade()
	mTAbs := math.Abs(mT)

	if mI > mIPrev {
		expIndex = true
	} else if mI < mIPrev {
		regIndex = true
	}
	if mT > mTPrev {
		expTrade = true
	} else if mT < mTPrev {
		regTrade = true
	}

	// It is useful for tests to also consider magnitudes: a larger absolute
	// change indicates a stronger expansion/regression.
	if mIAbs > mIPrevAbs {
		expIndex = true
	} else if mIAbs < mIPrevAbs {
		regIndex = true
	}
	if mTAbs > mTPrevAbs {
		expTrade = true
	} else if mTAbs < mTPrevAbs {
		regTrade = true
	}

	return
}

// The exported functions and types above are intentionally small.  They can
// be imported by test harnesses or by other strategy modules that need a
// deterministic, read‑only, offline representation of the basis.  No network
// I/O or external dependencies are performed.
