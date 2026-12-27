package historical

import (
	"math"
	"sort"
	"time"
)

// Label represents the forward‑return label for a given bar and horizon.
// Valid is false when a label cannot be produced for the requested horizon.
// Value holds the return when Valid is true.  The semantics of the
// return are defined by the LogReturn flag passed to the builder.
// If LogReturn is false the value is the simple return.
// If LogReturn is true the value is the natural log return.
// No internal mutation of the original time series occurs.
type KHSEX05Label struct {
	Index   int           // index of the base bar eligible for the forward label
	Horizon time.Duration // horizon for the return
	Valid   bool
	Value   float64
}

// isFinite reports whether f is neither NaN nor Inf. It uses the
// standard library's math.IsNaN and math.IsInf to avoid reliance on
// math.IsFinite, which may not exist on older Go versions.
func KHSEX05isFinite(f float64) bool {
	return !math.IsNaN(f) && !math.IsInf(f, 0)
}

// BuildForwardReturnLabels creates forward‑return labels for each bar in the
// provided series and each horizon specified. It operates over a frozen
// sequence of Bars that are expected to be sorted by Time. The function
// performs no interpolation. If the exact future bar matching the
// horizon is not found, Valid will be false for that label. Price values
// that are not finite or that are zero or negative result in an
// invalid label.
// The function is intentionally deterministic and requires no external
// state; it is fully unit‑testable.
func KHSEX05BuildForwardReturnLabels(bars []Bar, horizons []time.Duration, logReturn bool) []KHSEX05Label {
	if len(bars) == 0 || len(horizons) == 0 {
		return nil
	}

	// Ensure bars are sorted; we prefer to copy to avoid side effects.
	sorted := make([]Bar, len(bars))
	copy(sorted, bars)
	sort.Slice(sorted, func(i, j int) bool { return sorted[i].Time.Before(sorted[j].Time) })

	labels := make([]KHSEX05Label, 0, len(sorted)*len(horizons))
	n := len(sorted)
	// Map times to indices for O(1) lookup of future bars.
	timeIndex := make(map[time.Time]int, n)
	for i, b := range sorted {
		timeIndex[b.Time] = i
	}

	for i, base := range sorted {
		// Invalid starting price => all associated labels invalid.
		if base.Close <= 0 || !KHSEX05isFinite(base.Close) {
			for _, h := range horizons {
				labels = append(labels, KHSEX05Label{Index: i, Horizon: h, Valid: false})
			}
			continue
		}

		for _, h := range horizons {
			futureTime := base.Time.Add(h)
			futureIdx, ok := timeIndex[futureTime]
			if !ok {
				// missing future bar => unknown
				labels = append(labels, KHSEX05Label{Index: i, Horizon: h, Valid: false})
				continue
			}

			future := sorted[futureIdx]
			if future.Close <= 0 || !KHSEX05isFinite(future.Close) {
				labels = append(labels, KHSEX05Label{Index: i, Horizon: h, Valid: false})
				continue
			}

			var ret float64
			if logReturn {
				ret = math.Log(future.Close / base.Close)
			} else {
				ret = (future.Close - base.Close) / base.Close
			}

			labels = append(labels, KHSEX05Label{Index: i, Horizon: h, Valid: true, Value: ret})
		}
	}

	return labels
}

// FindLabelIndex returns the index of the label in the slice that matches the
// given base index and horizon. The function returns -1 if no such label exists.
func KHSEX05FindLabelIndex(labels []KHSEX05Label, baseIndex int, horizon time.Duration) int {
	for i, l := range labels {
		if l.Index == baseIndex && l.Horizon == horizon {
			return i
		}
	}
	return -1
}
