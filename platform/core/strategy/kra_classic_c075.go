package strategy

// KRA Classic C075: BTC Shock Spread
//
// This primitive detects a BTC price shock (a change in percent greater than
// a configured threshold) and counts the number of alt‑coins that move in the
// same direction within a lag window after the shock. It is intended for
// offline diagnostics and does *not* produce decisions or order intents.
//
// The functions are data‑centric and deterministic, making them suitable for
// unit tests and deterministic regression.

import (
	"errors"
	"github.com/huliye24/emergenzix/platform/core/domain"
)

// ShockResult holds the count of alt assets that moved with the BTC shock
// and the sign of the BTC shock.
// If ShockSign is zero, no shock was detected.
// The sign is +1 for a price increase and -1 for a price decrease.
// NOTE: The result is purely descriptive – it does not influence trading.
// Example usage:
//
//	shock := SpreadAfterBTCShock(btcBars, altBars, 0.02, 1)
//	if shock.ShockSign != 0 {
//	     fmt.Println("BTC shock detected", shock.Sign)
//	}
type KRAC075ShockResult struct {
	ShockSign int
	AltCount  int
}

// SpreadAfterBTCShock examines a slice of BTC bars and one or more alt‑coin
// bar slices. It returns a ShockResult.
// Parameters:
//
//	btcBars      – slice of BTC bars sorted by CloseTime ascending. At least
//	               two bars are required to compute a price change.
//	altBarsList  – a 2‑D slice where each element is a slice of alts
//	               corresponding to a single alt‑coin, also sorted by time.
//	shockThresh  – relative price change threshold (e.g., 0.02 for 2%).
//	lag          – number of recent bars to consider for alt‑coin
//	               movement. A lag of 1 looks at the last bar only.
//
// The function does not make cross‑asset time‑alignment assumptions – it
// simply looks at the last bar of each alt slice.
func KRAC075SpreadAfterBTCShock(btcBars []domain.Bar, altBarsList [][]domain.Bar, shockThresh float64, lag int) (KRAC075ShockResult, error) {
	if len(btcBars) < 2 {
		return KRAC075ShockResult{}, errors.New("btcBars must contain at least two bars")
	}
	// Compute BTC shock direction as the sign of the relative change between
	// the last two bars.
	prevClose := btcBars[len(btcBars)-2].Close
	lastClose := btcBars[len(btcBars)-1].Close
	var rel float64
	if prevClose != 0 {
		rel = (lastClose - prevClose) / prevClose
	}
	if rel == 0 || rel < shockThresh && rel > -shockThresh {
		// No shock detected
		return KRAC075ShockResult{}, nil
	}

	sign := 0
	if rel > 0 {
		sign = 1
	} else if rel < 0 {
		sign = -1
	}
	// Count alt assets moving in same direction in their last bar.
	count := 0
	for _, altBars := range altBarsList {
		if len(altBars) < lag+1 {
			// not enough data, skip
			continue
		}
		prevIdx := len(altBars) - lag - 1
		lastIdx := len(altBars) - lag
		// Skip if time does not advance (e.g., duplicate timestamps)
		if altBars[lastIdx].CloseTime <= altBars[prevIdx].CloseTime {
			continue
		}
		prev := altBars[prevIdx].Close
		last := altBars[lastIdx].Close
		dir := 0
		if prev != 0 {
			dir = KRAC075signFromDelta(last, prev)
		}
		if dir == sign {
			count++
		}
	}
	return KRAC075ShockResult{ShockSign: sign, AltCount: count}, nil
}

// signFromDelta returns 1 for positive change, -1 for negative, 0 for no change.
func KRAC075signFromDelta(curr, prev float64) int {
	if curr > prev {
		return 1
	}
	if curr < prev {
		return -1
	}
	return 0
}

// The following is a minimal Strategy implementation that uses the spread
// metric purely for diagnostics – it never generates decisions.
// This is to satisfy potential registry registrations and mirrors the
// interface of other strategies.

type KRAC075KRAClassicC075 struct{}

func (s *KRAC075KRAClassicC075) ID() string                                        { return "C075" }
func (s *KRAC075KRAClassicC075) Version() int                                      { return 1 }
func (*KRAC075KRAClassicC075) OnBar(ctx Context, bar domain.Bar) []domain.Decision { return nil }

// Register this strategy in a global registry – the test harness may ignore.
// The registration is cheap and harmless.
func init() {
	// It is safe to error‑ignore here; a duplicate registration is only
	// relevant for live use.
	_ = NewRegistry().Register(&KRAC075KRAClassicC075{})
}
