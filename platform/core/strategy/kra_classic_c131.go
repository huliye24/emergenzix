package strategy

import "time"

// Trade represents a single executed trade with its profit and the time it occurred.
// Profit > 0 indicates a winning trade, while Profit <= 0 is considered a loss.
// In this simplified model the timestamp is only used for over‑trade window calculations.
type KRAC131Trade struct {
	Profit    float64   // profit or loss for the trade
	Timestamp time.Time // when the trade was executed
}

// Config holds the parameters that govern continuous‑stop‑loss and over‑trade constraints.
//
// MaxContinuousLosses is the number of consecutive non‑profitable trades that
// will trigger a stop. If set to 0 the continuous‑stop‑loss is disabled.
//
// MaxTradesInWindow is the maximum number of trades allowed in the time window
// defined by WindowDuration. If set to 0 the over‑trade check is disabled.
//
// WindowDuration specifies how far back the trade count is considered.
//
// These values are intentionally simple; a real trading engine would expose
// them via configuration files or a registry.
type KRAC131Config struct {
	MaxContinuousLosses int
	MaxTradesInWindow   int
	WindowDuration      time.Duration
}

// ConstraintResult reports whether trading should be stopped and the reasons.
// Reasons are order‑invariant.
type KRAC131ConstraintResult struct {
	Stop    bool
	Reasons []string
}

// Apply evaluates a sequence of trades against the specified configuration and
// returns the stopping decision with explanatory reasons. The function is purely
// deterministic and performs no I/O.
func KRAC131Apply(trades []KRAC131Trade, cfg KRAC131Config) KRAC131ConstraintResult {
	var reasons []string
	var continuousLosses int
	var stop bool

	// Continuous loss check
	for _, t := range trades {
		if t.Profit <= 0 {
			continuousLosses++
		} else {
			continuousLosses = 0
		}
		if cfg.MaxContinuousLosses > 0 && continuousLosses >= cfg.MaxContinuousLosses {
			stop = true
			reasons = append(reasons, "ContinuousLossThreshold")
			break
		}
	}

	// Over‑trade check – if stop already triggered, skip counting.
	if !stop && cfg.MaxTradesInWindow > 0 && cfg.WindowDuration > 0 {
		n := len(trades)
		if n == 0 {
			return KRAC131ConstraintResult{Stop: false, Reasons: []string{}}
		}
		end := trades[n-1].Timestamp
		// Count how many trades fall within the sliding window ending at the last timestamp.
		count := 0
		for i := n - 1; i >= 0; i-- {
			if end.Sub(trades[i].Timestamp) <= cfg.WindowDuration {
				count++
				if count > cfg.MaxTradesInWindow {
					stop = true
					reasons = append(reasons, "OverTradeThreshold")
					break
				}
			} else {
				break
			}
		}
	}

	return KRAC131ConstraintResult{Stop: stop, Reasons: reasons}
}
