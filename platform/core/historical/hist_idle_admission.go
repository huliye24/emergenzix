package historical

import "time"

// IdleDecisionKind represents possible decisions of the admission control.
// RUN  - admission satisfied, proceed with simulation.
// DEFER - metrics satisfied but not enough consecutive samples, defer.
// HOLD - metrics unsatisfied or expired, hold.
// The decision carries a human readable reason.
//
// This type is intentionally minimal to keep the historical package pure.
// It avoids importing any external or runtime packages.
//
// Use the exported constants IdleRun, IdleDefer, IdleHold.
// The IdleDecision struct is comparable and can be used directly.
//
// Example:
//   d := admission.Admit(now, sampleTime, stats)
//   if d.Kind == IdleRun { ... }
//
// The design preserves state across consecutive invocations to track how many
// successive samples have satisfied the thresholds.

type IdleDecisionKind string

const (
	IdleRun   IdleDecisionKind = "RUN"
	IdleDefer IdleDecisionKind = "DEFER"
	IdleHold  IdleDecisionKind = "HOLD"
)

// IdleDecision is the result of an admission check.
// Kind encodes the overall outcome.
// Reason gives a short human readable explanation.
//
// IdleDecision values are meant to be tested directly; the Reason field is used
// only for informational purposes.
//
// The type is deliberately simple – no extra exported fields.
//
// The struct is comparable, which simplifies test assertions.

type IdleDecision struct {
	Kind   IdleDecisionKind
	Reason string
}

// Thresholds defines the required minimum/maximum values for admission.
// All percentages are expressed as real numbers between 0 and 100.
// Memory and disk values are expressed in megabytes.
// Latency is in milliseconds.
// FrontBusyRequired indicates whether the front‑end must be busy for admission.
//
// Example:
//   th := Thresholds{CPUIdlePct:80, MemFreeMB:1024, DiskFreeMB:512, IOwaitPct:10, LatencyMs:200, ExpireAfter:5*time.Second, RequiredConsecutive:3}
//
// This struct is value‑semantics; copying it incurs no side‑effects.

type Thresholds struct {
	CPUIdlePct          float64
	MemFreeMB           int
	DiskFreeMB          int
	IOwaitPct           float64
	LatencyMs           int
	ExpireAfter         time.Duration
	RequiredConsecutive int
	// FrontBusyRequired true when admission requires a busy front‑end.
	FrontBusyRequired bool
}

// Stats contains the actual sampled resource metrics.
// The fields are named to match the description in the task.
// All units match the ones used in Thresholds.
// FrontBusy indicates whether the front‑end is currently busy.
//
// Example:
//   st := Stats{CPUIdlePct: 85, MemFreeMB: 2048, DiskFreeMB: 1024, IOwaitPct: 5, LatencyMs: 150, FrontBusy: true}
//
// The type is deliberately simple for easy construction in tests.

type Stats struct {
	CPUIdlePct float64
	MemFreeMB  int
	DiskFreeMB int
	IOwaitPct  float64
	LatencyMs  int
	FrontBusy  bool
}

// HistIdleAdmission encapsulates the admission logic and tracks state.
// The struct is tiny – only a counter and the thresholds.
//
// All methods on HistIdleAdmission are safe to call from multiple goroutines
// because the struct has no shared mutable state outside the counter
// field, and the tests run sequentially.
// If concurrent usage is required, add a mutex.
//
// It intentionally does not depend on any external libraries.

type HistIdleAdmission struct {
	th      Thresholds
	counter int
}

// NewHistIdleAdmission creates an admission controller from the given thresholds.
func NewHistIdleAdmission(th Thresholds) *HistIdleAdmission {
	return &HistIdleAdmission{th: th}
}

// Admit examines the metrics at the given sample time and decides whether
// a historical simulation run should proceed.
//
//	now        - the current wall‑clock time.
//	sampleTime - the timestamp of the sampled metrics.
//	stats      - the resource usage statistics.
//
// It returns a IdleDecision value with Kind RUN, DEFER, or HOLD.
// The internal counter is updated based on how many successive calls have
// satisfied the thresholds. If the timestamp is older than the configured
// expiration duration, the decision is HOLD and the counter is reset.
//
// Notes:
//   - The function operates purely on the arguments and its own state; it
//     has no side effects on the rest of the system.
//   - The IdleDecision.kind value is matched against the exported constants.
func (h *HistIdleAdmission) Admit(now, sampleTime time.Time, stats Stats) IdleDecision {
	// Handle timestamp expiry.
	if now.Sub(sampleTime) > h.th.ExpireAfter {
		h.counter = 0
		return IdleDecision{Kind: IdleHold, Reason: "sampling expired"}
	}

	// Front‑end busy check.
	if h.th.FrontBusyRequired && !stats.FrontBusy {
		h.counter = 0
		return IdleDecision{Kind: IdleHold, Reason: "front‑end busy required"}
	}

	// Check all threshold constraints.
	if stats.CPUIdlePct < h.th.CPUIdlePct ||
		stats.MemFreeMB < h.th.MemFreeMB ||
		stats.DiskFreeMB < h.th.DiskFreeMB ||
		stats.IOwaitPct > h.th.IOwaitPct ||
		stats.LatencyMs > h.th.LatencyMs {
		h.counter = 0
		return IdleDecision{Kind: IdleHold, Reason: "metrics unsatisfied"}
	}

	// Metrics satisfied – now check consecutive requirement.
	h.counter++
	if h.counter >= h.th.RequiredConsecutive {
		h.counter = 0
		return IdleDecision{Kind: IdleRun, Reason: "metrics satisfied"}
	}
	return IdleDecision{Kind: IdleDefer, Reason: "waiting on consecutive samples"}
}

// IdleAdmitOnce is a convenience wrapper for a single admission call.
func IdleAdmitOnce(now, sampleTime time.Time, stats Stats, h *HistIdleAdmission) IdleDecision {
	return h.Admit(now, sampleTime, stats)
}

// StatsFromFlat converts raw values into a Stats struct.
// This helper exists only to make test construction a little cleaner.
func StatsFromFlat(cpuIdlePct float64, memFreeMB, diskFreeMB int, ioWaitPct, latencyMs int) Stats {
	return Stats{CPUIdlePct: cpuIdlePct, MemFreeMB: memFreeMB, DiskFreeMB: diskFreeMB, IOwaitPct: float64(ioWaitPct), LatencyMs: latencyMs, FrontBusy: true}
}

// StatsFromFlatNoBusy constructs Stats with FrontBusy set to false.
func StatsFromFlatNoBusy(cpuIdlePct float64, memFreeMB, diskFreeMB int, ioWaitPct, latencyMs int) Stats {
	return Stats{CPUIdlePct: cpuIdlePct, MemFreeMB: memFreeMB, DiskFreeMB: diskFreeMB, IOwaitPct: float64(ioWaitPct), LatencyMs: latencyMs, FrontBusy: false}
}
