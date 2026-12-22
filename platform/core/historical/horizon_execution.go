package historical

import (
	"errors"
	"fmt"
	"time"
)

// Errors returned by HorizonExecution.
var (
	ErrMissingDepthQueue = errors.New("missing depth or queue evidence")
	ErrStaleQuote        = errors.New("market quote stale")
	ErrDuplicateFill     = errors.New("duplicate fill for decision")
)

// HorizonExecution provides a minimal cost model for historical execution
// over a specified horizon. It also records decisions to guard against
// duplicate execution.
// All amounts are expressed in the same unit as the decision amounts.
// The implementation is intentionally lightweight for offline testing.

type HorizonExecution struct {
	// executed records decisions that have already been simulated.
	// The key is a simple deterministic string derived from
	// the decision action and timestamp.
	executed map[string]struct{}
}

// NewHorizonExecution returns a new instance.
func NewHorizonExecution() *HorizonExecution {
	return &HorizonExecution{executed: make(map[string]struct{})}
}

// costRates defines the per‑unit cost percentages.
// Values are intentionally small to keep the cost model readable.
const (
	spreadRate        = 0.001   // 0.1%
	feeRate           = 0.0005  // 0.05%
	fundingRatePerMin = 0.00001 // 0.001% per minute
)

// Execute calculates the execution cost for a single decision at the given
// market price and horizon. It validates that depth and queue evidence are
// present and that the market quote time is within the horizon window.
// A duplicate decision (same action and timestamp) is rejected.
// The cost is the sum of spread, fee and funding.
func (e *HorizonExecution) Execute(
	decision Decision,
	marketPrice float64,
	horizon time.Duration,
	depth bool,
	queue bool,
	marketTime time.Time,
) (float64, error) {
	if !depth || !queue {
		return 0, ErrMissingDepthQueue
	}
	if marketPrice <= 0 {
		return 0, errors.New("market price must be positive")
	}
	if marketTime.Before(decision.Timestamp) || marketTime.Sub(decision.Timestamp) > horizon {
		return 0, ErrStaleQuote
	}
	key := fmt.Sprintf("%s_%d_%d", decision.Action, decision.Timestamp.UnixNano(), horizon)
	if _, ok := e.executed[key]; ok {
		return 0, ErrDuplicateFill
	}
	e.executed[key] = struct{}{}
	return executionCost(marketPrice, horizon), nil
}

func executionCost(marketPrice float64, horizon time.Duration) float64 {
	spread := marketPrice * spreadRate
	fee := marketPrice * feeRate
	funding := marketPrice * fundingRatePerMin * float64(horizon.Minutes())
	return spread + fee + funding
}

// PartialCost returns the cost proportional to the filled amount. It uses
// Execute to calculate the full cost and then scales it by the ratio of the
// filled amount to the original decision amount. An error is returned if the
// decision amount is zero.
func (e *HorizonExecution) PartialCost(
	decision Decision,
	filledAmount float64,
	marketPrice float64,
	horizon time.Duration,
	depth bool,
	queue bool,
	marketTime time.Time,
) (float64, error) {
	if decision.Amount == 0 {
		return 0, errors.New("decision amount is zero")
	}
	if !depth || !queue {
		return 0, ErrMissingDepthQueue
	}
	if marketPrice <= 0 {
		return 0, errors.New("market price must be positive")
	}
	if marketTime.Before(decision.Timestamp) || marketTime.Sub(decision.Timestamp) > horizon {
		return 0, ErrStaleQuote
	}
	ratio := filledAmount / decision.Amount
	if ratio < 0 || ratio > 1 {
		return 0, errors.New("filled amount out of range")
	}
	return executionCost(marketPrice, horizon) * ratio, nil
}
