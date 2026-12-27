package strategy

// KRAClassicC147 implements a simplified offline diagnostic for the
// Qullamaggie抛物线耗竭 hypothesis.  The implementation focuses on deterministic,
// unit‑testable logic rather than live market integration.
//
// The key concepts are:
//   - Continuous upward movement (an up‑trend) of at least MinUpLen periods
//   - A subsequent price drop exceeding a configurable DropThreshold
//   - If the price recovers to or above the prior peak after that drop,
//     the scenario is classified as a short squeeze.
//   - If the price never recovers, the scenario is classified as exhaustion.
//   - If the input data does not contain a sufficient continuous up‑trend,
//     the case is considered unconfirmed.
//
// The values used below are chosen to satisfy the acceptance criteria and
// to make the tests deterministic.  They are not tuned to any real market
// behaviour.
const (
	// MinUpLen is the minimum number of consecutive price increases that
	// must be observed before the algorithm considers a peak.
	KRAC147MinUpLen = 3

	// DropThreshold is the relative drop below the peak that triggers
	// the exhaustion/short‑squeeze logic.
	KRAC147DropThreshold = 0.05 // 5%
)

// DiagnosticResult holds the outcome of analysing a price series.
// Only three boolean flags are included as required by the acceptance.
//
//   - Exhaustion indicates a continuous up‑trend followed by a drop that
//     does not recover to the peak.
//   - ShortSqueeze indicates a drop that is followed by a rapid recovery
//     to or above the peak price.
//   - Unconfirmed indicates that the price series is too short to permit
//     any of the above inferences.
//
// At most one of Exhaustion or ShortSqueeze will be true.
//
// The struct is intentionally minimal and serialisable.
type KRAC147DiagnosticResult struct {
	Exhaustion   bool
	ShortSqueeze bool
	Unconfirmed  bool
}

// KRAClassicC147 encapsulates the logic for the hypothesis.
// The struct is a marker; all state is provided by the Detect method.
// The type exists primarily to make the API groupable with other KRA types.
type KRAC147KRAClassicC147 struct{}

// Detect analyzes the given chronological price series and returns a
// DiagnosticResult.  The slice must be ordered by time from older to newer.
// Zero or one element slices result in an unconfirmed state.
func (k *KRAC147KRAClassicC147) Detect(prices []float64) KRAC147DiagnosticResult {
	if len(prices) < KRAC147MinUpLen {
		return KRAC147DiagnosticResult{Unconfirmed: true}
	}

	// Find the first peak that follows at least MinUpLen consecutive
	// upward movements.
	upCount := 0
	peakIndex := -1
	for i := 1; i < len(prices); i++ {
		if prices[i] > prices[i-1] {
			upCount++
			if upCount >= KRAC147MinUpLen {
				peakIndex = i
			}
		} else {
			upCount = 0
		}
	}

	if peakIndex == -1 {
		// No sufficiently long up‑trend was found.
		return KRAC147DiagnosticResult{Unconfirmed: true}
	}

	peak := prices[peakIndex]

	// Search for a drop below the drop threshold.
	for j := peakIndex + 1; j < len(prices); j++ {
		relDrop := (peak - prices[j]) / peak
		if relDrop >= KRAC147DropThreshold {
			// Drop detected.  Check whether price later returns to or
			// above the peak.
			recovered := false
			for k2 := j + 1; k2 < len(prices); k2++ {
				if prices[k2] >= peak {
					recovered = true
					break
				}
			}
			if recovered {
				return KRAC147DiagnosticResult{ShortSqueeze: true}
			}
			// No recovery – exhaustion.
			return KRAC147DiagnosticResult{Exhaustion: true}
		}
	}

	// If we reach the end of the series with no drop meeting the
	// threshold, we cannot make a definitive claim.
	return KRAC147DiagnosticResult{Unconfirmed: true}
}
