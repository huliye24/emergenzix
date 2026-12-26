package strategy

// ConditionalAdvantage represents a simple diagnostic for
// conditional advantage stability. It records the outcome
// (win or loss) of the previous trade and the expected
// net result of the next trade.
// The idea is that a stable advantage management
// pipeline should exhibit the same sign of expectation
// as the previous result.
//
// For simplicity the model assumes a zero‑threshold
// classifier: a win is defined by nextNet >= 0 and a
// loss by nextNet <= 0.
//
// This struct is intentionally lightweight and pure.
// The Stable method implements the logic.

type ConditionalAdvantage struct {
	// PrevWin is true if the prior trade was a win, false otherwise.
	PrevWin bool
	// NextNet is the expected net result of the following trade.
	NextNet float64
}

// Stable returns true when the sign of NextNet aligns
// with the sign of PrevWin according to the zero‑threshold
// rule described above.
func (c *ConditionalAdvantage) Stable() bool {
	if c == nil {
		return false
	}
	if c.PrevWin {
		return c.NextNet >= 0
	}
	return c.NextNet <= 0
}

// StabilityScore is an optional metric that quantifies the
// magnitude of stability. It returns the absolute normalized
// difference between the expected next net and the zero
// threshold, capped at 1.0. A value of 0 indicates perfect
// alignment, 1 indicates maximum divergence.
func (c *ConditionalAdvantage) StabilityScore() float64 {
	if c == nil {
		return 1.0
	}
	abs := c.NextNet
	if abs < 0 {
		abs = -abs
	}
	if abs > 1 {
		return 1.0
	}
	return abs
}

// Example usage in tests or downstream code:
//  adv := ConditionalAdvantage{PrevWin: true, NextNet: 0.5}
//  if !adv.Stable() {
//      // handle instability
//  }
