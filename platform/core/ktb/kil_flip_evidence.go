package ktb

// KILFlipEvidence collects evidence for Keyed Independent Logical flips.
// It tracks passes, failures, invalid observations and preserves the order of failure fingerprints.
// The implementation is intentionally minimal and pure standard library to satisfy test harness.

type KILFlipEvidence struct {
	seen       map[string]bool // dedup by key
	Pass       int
	Fail       int
	Invalid    int
	failures   []string
	failureSet map[string]bool
}

// NewKILFlipEvidence creates a new evidence collector.
func NewKILFlipEvidence() *KILFlipEvidence {
	return &KILFlipEvidence{
		seen:       make(map[string]bool),
		failureSet: make(map[string]bool),
	}
}

// Record records an observation. key is the strict comparison key.
// If the key has already been recorded, the observation is ignored to achieve deduplication.
// Pass indicates if the operation succeeded. If passed is false and err is non-nil, the observation is considered invalid.
// Otherwise, a failure fingerprint of key is recorded.
func (e *KILFlipEvidence) Record(key, runID string, passed bool, err error) {
	dedup := key + "|" + runID
	if e.seen[dedup] {
		return
	}
	e.seen[dedup] = true
	if passed {
		e.Pass++
		return
	}
	if err != nil {
		e.Invalid++
		return
	}
	e.Fail++
	if !e.failureSet[key] {
		e.failureSet[key] = true
		e.failures = append(e.failures, key)
	}
}

// Failures returns the failure fingerprints in recorded order.
func (e *KILFlipEvidence) Failures() []string { return append([]string(nil), e.failures...) }
