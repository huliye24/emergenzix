package strategy

import "time"

// PriceBar represents a time‑stamped market price point.
// In a realistic implementation this might be a candle or tick structure.
type PriceBar struct {
	Time  time.Time
	Price float64
}

// ExitOutcome describes which exit condition triggered and when.
type ExitOutcome struct {
	Reason string    // "price", "time", or "none"
	At     time.Time // timestamp of the trigger
	Price  float64   // price at trigger (zero if price exit)
}

// CheckExit simulates a trade starting at entryTime with entryPrice. It is
// evaluated against a time‑based stop (duration) and a price‑based stop
// (stopPrice). When either condition is satisfied the function returns the
// earliest trigger.
//
// The function is deterministic and pure, making it suitable for unit tests.
func CheckExit(entryPrice float64, entryTime time.Time, stopPrice float64, duration time.Duration, series []PriceBar) ExitOutcome {
	// If the series is empty, no exit triggers.
	if len(series) == 0 {
		return ExitOutcome{Reason: "none"}
	}
	timeTrigger := entryTime.Add(duration)
	// Scan the series in chronological order.
	for _, bar := range series {
		// Ensure the bar is after the entry.
		if !bar.Time.After(entryTime) {
			continue
		}
		// First check price exit.
		if bar.Price <= stopPrice {
			return ExitOutcome{Reason: "price", At: bar.Time, Price: bar.Price}
		}
		// Then check time exit.
		if !bar.Time.After(timeTrigger) {
			// bar happened before the time trigger; keep scanning.
			continue
		}
		// If we reach a bar after the time trigger without hitting price stop,
		// the time exit occurred just at the trigger.
		return ExitOutcome{Reason: "time", At: timeTrigger}
	}
	// If the loop completes with no exit, determine which would have happened
	// first after the series.
	// Price exit never happened, so time exit will happen at timeTrigger.
	return ExitOutcome{Reason: "time", At: timeTrigger}
}
