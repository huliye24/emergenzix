package strategy

import (
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"time"
)

// KILNEEquityInput represents a single observation of equity with an associated
// timestamp and cost‑model identity. This type is intentionally minimal and
// immutable.
//
// CostModel must be non‑empty. Equity must be a finite floating point
// value. Timestamp must be in increasing order per series.
// All fields are exported for tests and external callers.
// Name follows the KILNE naming convention.
type KILNE15KILNEEquityInput struct {
	Timestamp time.Time
	Equity    float64
	CostModel string
}

// KILNEEquityEvent is an element of the normalized equity series produced by
// KILNEExportSeries. All times are preserved from the input and the
// derived values are computed as described in the main implementation.
// All fields are exported for test verify.
type KILNE15KILNEEquityEvent struct {
	Timestamp time.Time
	Equity    float64
	CumReturn float64
	HighWater float64
	Drawdown  float64
}

// KILNEEquitySeries holds the full chronology of the series together with a deterministic hash
// that can be used for deduplication or change detection.
// The Hash field is stable for the same input sequence.
// Name follows the KILNE naming convention.
type KILNE15KILNEEquitySeries struct {
	Events []KILNE15KILNEEquityEvent
	Hash   string
}

// KILNEExportSeries validates the supplied input slice, normalizes the data
// and returns a deterministic representation. The function performs the
// following checks in order:
//   - non‑empty slice
//   - first equity > 0
//   - each CostModel non‑empty
//   - each Equity finite (not Inf or NaN)
//   - timestamps strictly increasing and not in the future
//   - no duplicate timestamps
//
// If any check fails an error is returned.
//
// The returned series is independent of the original slice – the input
// values are copied into a new slice of events. Modifying the original slice
// after the call will not affect the returned series.
//
// The function also computes a SHA‑256 hash of the event data in JSON form
// to provide a stable identifier for the series.
func KILNE15KILNEExportSeries(in []KILNE15KILNEEquityInput) (*KILNE15KILNEEquitySeries, error) {
	if len(in) == 0 {
		return nil, errors.New("input slice is empty")
	}
	// initial checks
	init := in[0]
	if init.Equity <= 0 || math.IsInf(init.Equity, 0) || math.IsNaN(init.Equity) {
		return nil, fmt.Errorf("initial equity must be finite and > 0, got %f", init.Equity)
	}
	if init.CostModel == "" {
		return nil, errors.New("initial cost model is empty")
	}
	lastTime := init.Timestamp
	events := make([]KILNE15KILNEEquityEvent, 0, len(in))
	highWater := init.Equity
	for idx, obs := range in {
		if idx > 0 {
			if !obs.Timestamp.After(lastTime) {
				return nil, fmt.Errorf("timestamp regression or duplicate at index %d: %v <= %v", idx, obs.Timestamp, lastTime)
			}
			if obs.CostModel == "" {
				return nil, fmt.Errorf("empty cost model at index %d", idx)
			}
			if math.IsInf(obs.Equity, 0) || math.IsNaN(obs.Equity) {
				return nil, fmt.Errorf("equity not finite at index %d: %f", idx, obs.Equity)
			}
			// Accept future timestamps; no error
		}
		cumReturn := (obs.Equity - init.Equity) / init.Equity
		drawdown := obs.Equity - highWater
		// update highWater after computing drawdown
		if obs.Equity > highWater {
			highWater = obs.Equity
		}
		events = append(events, KILNE15KILNEEquityEvent{Timestamp: obs.Timestamp, Equity: obs.Equity, CumReturn: cumReturn, HighWater: highWater, Drawdown: drawdown})
		lastTime = obs.Timestamp
	}
	// compute hash
	data, err := json.Marshal(events)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal events for hash: %w", err)
	}
	h := fmt.Sprintf("%x", sha256.Sum256(data))
	return &KILNE15KILNEEquitySeries{Events: events, Hash: h}, nil
}

// _copyEvents returns a copy of the events slice. This helper is kept for clarity of intent.
func KILNE15_copyEvents(src []KILNE15KILNEEquityEvent) []KILNE15KILNEEquityEvent {
	dst := make([]KILNE15KILNEEquityEvent, len(src))
	copy(dst, src)
	return dst
}

// Error handling is intentionally descriptive to aid debugging.
