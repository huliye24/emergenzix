package paper

import (
	"fmt"
)

// ExecutionUpdate represents an incremental or cumulative execution
// powerful for fill recovery. Only one of IncrementalQty or CumulativeQty
// should be provided; values are interpreted relative to the previous
// cumulative volume for the same ExecutionID.
// The Order.Side indicates the direction: SideBuy for positive quantity
// and SideSell for negative.
// For a cumulative update the engine may provide the total volume
// that has been reached at the time of the report.
// If both fields are non-zero an error is returned.
// Stale cumulative (decrease) also results in an error.
// Duplicate identical updates are ignored.
type ExecutionUpdate struct {
	ExecutionID    string
	Instrument     string
	Side           Side
	IncrementalQty float64 // non-zero if incremental
	CumulativeQty  float64 // non-zero if cumulative
	Price          float64
}

// UpdateFromExecution applies a slice of ExecutionUpdate to the account.
// It merges cumulative updates and incremental fills into one position
// per instrument. New orders are created on the fly and applied using
// Account.ApplyOrder. The method ensures no partial update mixes
// incremental and cumulative in the same call. Duplicate updates
// (i.e. same execution ID reporting same cumulative volume) are
// effectively no‑ops. A stale cumulative report that decreases the
// tracked cumulative volume results in an error.
func (a *Account) UpdateFromExecution(updates []ExecutionUpdate) error {
	// map of execution id to known cumulative volume
	execCumulative := make(map[string]float64)
	type incrementalFingerprint struct {
		side  Side
		qty   float64
		price float64
	}
	lastIncremental := make(map[string]incrementalFingerprint)
	for idx, upd := range updates {
		if upd.ExecutionID == "" {
			continue
		}
		if upd.IncrementalQty != 0 && upd.CumulativeQty != 0 {
			return fmt.Errorf("execution %s provides both incremental and cumulative", upd.ExecutionID)
		}
		prior := execCumulative[upd.ExecutionID]
		var newCum float64
		if upd.IncrementalQty != 0 {
			fp := incrementalFingerprint{side: upd.Side, qty: upd.IncrementalQty, price: upd.Price}
			if last, ok := lastIncremental[upd.ExecutionID]; ok && last == fp {
				continue
			}
			lastIncremental[upd.ExecutionID] = fp
			newCum = prior + upd.IncrementalQty
		} else {
			delete(lastIncremental, upd.ExecutionID)
			newCum = upd.CumulativeQty
		}
		delta := newCum - prior
		// duplicate or no-op: skip
		if delta == 0 {
			continue
		}
		if delta < 0 {
			return fmt.Errorf("stale cumulative for execution %s", upd.ExecutionID)
		}
		// build an order to apply the delta
		orderID := fmt.Sprintf("%s_%d", upd.ExecutionID, idx)
		// side stays same; but for a sell the caller should use SideSell
		ord := Order{ID: orderID, Instrument: upd.Instrument, Side: upd.Side, Quantity: delta, Price: upd.Price}
		if err := a.ApplyOrder(ord); err != nil {
			return fmt.Errorf("apply order failed for exec %s: %w", upd.ExecutionID, err)
		}
		execCumulative[upd.ExecutionID] = newCum
	}
	return nil
}
