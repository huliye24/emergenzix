package strategy

import (
	"math"

	"github.com/huliye24/emergenzix/platform/core/domain"
)

// KRAClassicC118 implements an offline impulse-exhaustion reversal diagnostic.
// The equilibrium is the mean close of the kraC118Lookback bars immediately
// before the final bar, and its dispersion is the population standard
// deviation of those closes. Overextension is measured by the final bar's
// extreme (high for upward exhaustion, low for downward exhaustion) in those
// standard-deviation units. A reversal is confirmed only when the final bar
// also closes against the extension and against the preceding close.
//
// The final bar is the only identification time. Earlier bars are never
// re-labelled after later bars arrive, and no future bar can enter Evaluate.
const (
	KRAC118kraC118Lookback       = 20
	KRAC118kraC118MinBars        = KRAC118kraC118Lookback + 1
	KRAC118kraC118ExtensionSigma = 2.0
	KRAC118kraC118MaxPrice       = 1e12
	KRAC118kraC118MaxAmount      = 1e18
)

// KRAClassicC118 is a stateless reversal marker.
type KRAC118KRAClassicC118 struct{}

// Evaluate checks the final closed bar for an overextended extreme followed by
// a reversal close. bars must be chronologically ordered, complete and contain
// at least kraC118MinBars entries. If evidence is insufficient or invalid, or
// no confirmed exhaustion reversal exists, Evaluate returns nil. RiskUSDT is
// always zero and the returned proposal carries no execution authority.
func (k *KRAC118KRAClassicC118) Evaluate(bars []domain.Bar, instrument string) *domain.Decision {
	if len(bars) < KRAC118kraC118MinBars {
		return nil
	}
	if !KRAC118kraC118ValidSeries(bars, instrument) {
		return nil
	}
	n := len(bars)
	current := bars[n-1]
	baseline := bars[n-1-KRAC118kraC118Lookback : n-1]

	var sum float64
	for _, b := range baseline {
		sum += b.Close
	}
	mean := sum / float64(KRAC118kraC118Lookback)

	var squareSum float64
	for _, b := range baseline {
		diff := b.Close - mean
		squareSum += diff * diff
	}
	stddev := math.Sqrt(squareSum / float64(KRAC118kraC118Lookback))
	if !KRAC118kraC118Finite(stddev) || stddev <= 0 {
		return nil
	}

	upExtension := (current.High - mean) / stddev
	downExtension := (mean - current.Low) / stddev
	side := domain.Flat
	switch {
	case upExtension >= KRAC118kraC118ExtensionSigma &&
		current.Close < current.Open &&
		current.Close < bars[n-2].Close:
		side = domain.Short
	case downExtension >= KRAC118kraC118ExtensionSigma &&
		current.Close > current.Open &&
		current.Close > bars[n-2].Close:
		side = domain.Long
	}
	if side == domain.Flat {
		return nil
	}
	return &domain.Decision{
		Kind:       domain.DecisionEnter,
		Instrument: instrument,
		Side:       side,
		RiskUSDT:   0,
		Confidence: 1.0,
		Reason:     "C118 ImpulseExhaustionReversal",
	}
}

func KRAC118kraC118ValidSeries(bars []domain.Bar, instrument string) bool {
	var previousCloseTime int64
	for i, b := range bars {
		if b.OpenTime < 0 || b.CloseTime <= b.OpenTime || b.CloseTime <= 0 {
			return false
		}
		if i > 0 && b.CloseTime <= previousCloseTime {
			return false
		}
		previousCloseTime = b.CloseTime
		if b.Instrument != "" && instrument != "" && b.Instrument != instrument {
			return false
		}
		prices := [...]float64{b.Open, b.High, b.Low, b.Close}
		for _, p := range prices {
			if !KRAC118kraC118Finite(p) || p <= 0 || p > KRAC118kraC118MaxPrice {
				return false
			}
		}
		if b.High < b.Low || b.High < b.Open || b.High < b.Close || b.Low > b.Open || b.Low > b.Close {
			return false
		}
		if !KRAC118kraC118Finite(b.Volume) || b.Volume < 0 || b.Volume > KRAC118kraC118MaxAmount {
			return false
		}
		if !KRAC118kraC118Finite(b.QuoteVolume) || b.QuoteVolume < 0 || b.QuoteVolume > KRAC118kraC118MaxAmount {
			return false
		}
	}
	return true
}

func KRAC118kraC118Finite(v float64) bool {
	return !math.IsNaN(v) && !math.IsInf(v, 0)
}
