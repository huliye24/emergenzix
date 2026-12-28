package strategy

import (
	"errors"
	"time"
)

// KILFECandidate indicates the factor is still viable.
const KILFE12KILFECandidate = "candidate"

// KILFEMonitored indicates the factor status is neutral.
const KILFE12KILFEMonitored = "monitored"

// KILFEDegraded indicates the factor has started to lose performance.
const KILFE12KILFEDegraded = "degraded"

// KILFEREtiredRecommended indicates the factor should be retired.
const KILFE12KILFEREtiredRecommended = "retired-recommended"

// KILFEWindow represents an independently measured performance window for a factor.
// For simplicity a window contains the factor name, the measured value, and the timestamp.
// The timestamp is only used to detect duplicate reports.
// The values are float64s representing performance metrics (e.g., Sharpe, IR).
// The implementation does not depend on specific metrics.
// The type is exported to be used by tests and other packages.
type KILFE12KILFEWindow struct {
	Factor string
	Value  float64
	Time   time.Time
}

// KILFECategorize examines a set of windows and returns a lifecycle status for the factor.
// The status is one of the KILFE* constants. The function returns an error if the
// input contains duplicate timestamps or a non‑positive value.
// The algorithm uses a conservative approach: any negative value immediately
// retires the factor; otherwise the latest value is compared to the baseline
// (first window) to determine a status.
func KILFE12KILFECategorize(windows []KILFE12KILFEWindow) (string, error) {
	if len(windows) == 0 {
		return KILFE12KILFECandidate, nil
	}

	// Detect duplicates – duplicate timestamps are treated as an error.
	timestampSet := make(map[time.Time]struct{}, len(windows))
	for _, w := range windows {
		if _, ok := timestampSet[w.Time]; ok {
			return "", errors.New("duplicate window timestamp")
		}
		timestampSet[w.Time] = struct{}{}
		if w.Value <= 0 {
			return KILFE12KILFEREtiredRecommended, nil
		}
	}

	baseline := windows[0].Value
	last := windows[len(windows)-1].Value

	// Define simple thresholds – these are conservative and deterministic.
	if last >= baseline*1.05 {
		return KILFE12KILFECandidate, nil
	}

	if last < baseline*0.90 {
		return KILFE12KILFEDegraded, nil
	}

	// When the value is within ±5% of baseline, treat as monitored.
	return KILFE12KILFEMonitored, nil
}
