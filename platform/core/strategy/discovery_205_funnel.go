package strategy

import (
	"sync"
)

// FunnelStage represents the phase of a problem in the discovery funnel.
// The order is intentionally defined but is not strictly enforced.
//
// The zero value is Contact.
//
// Unexported to keep state internal.

type FunnelStage int

const (
	FunnelFunnelStageContact FunnelStage = iota
	FunnelStagePrediction
	FunnelStageVerification
	FunnelStagePrototype
	FunnelStageReproduction
)

// ProblemInfo holds the stages reached for a particular problem.
// Only the stages present are recorded; each stage is stored as a bool.
// For the Prediction stage we store the prediction string which
// allows counting unique predictions across problems.
//
// The struct is immutable once constructed, any mutation is performed
// via the Funnel methods which guard against concurrent access.
//
// Exported only for test visibility.

type ProblemInfo struct {
	Contact        bool
	Prediction     bool
	PredictionText string
	Verification   bool
	Prototype      bool
	Reproduction   bool
}

// Funnel groups problems by their ID and aggregates stage counts.
// It is safe for concurrent use.
//
// The primary goal is to provide a lightweight, isolated view of how
// many problems are at each funnel stage, as described in the
// T205 task.
//
// Only the required counts are exposed through a simple
// ReadOnlyCounts value to avoid leaking internal state.
//
// No external configuration dependencies; all state lives in RAM.
//
// Exported for maximum usefulness.

type Funnel struct {
	mu          sync.Mutex
	problems    map[string]*ProblemInfo
	predictions map[string]struct{}

	// Incremental counts maintained for O(1) snapshots.
	contactCount      int
	verificationCount int
	prototypeCount    int
	reproductionCount int
	unresolvedCount   int
}

// NewFunnel returns a fresh funnel instance.
func NewFunnel() *Funnel {
	return &Funnel{
		problems:    make(map[string]*ProblemInfo),
		predictions: make(map[string]struct{}),
	}
}

// MarkStage records that a problem (identified by id) has reached the
// specified FunnelStage. For FunnelStagePrediction an additional prediction string
// should be supplied; it is ignored for other stages.
// The method is idempotent: marking the same stage twice has no
// further impact on counts.
func (f *Funnel) MarkStage(id string, stage FunnelStage, pred string) {
	f.mu.Lock()
	defer f.mu.Unlock()

	// Lazy initialization of maps for zero-value support.
	if f.problems == nil {
		f.problems = make(map[string]*ProblemInfo)
	}
	pi, ok := f.problems[id]
	if !ok {
		pi = &ProblemInfo{}
		f.problems[id] = pi
		// New problem is initially unresolved.
		f.unresolvedCount++
	}

	switch stage {
	case FunnelFunnelStageContact:
		if !pi.Contact {
			pi.Contact = true
			f.contactCount++
		}
	case FunnelStagePrediction:
		if !pi.Prediction {
			pi.Prediction = true
			pi.PredictionText = pred
			if f.predictions == nil {
				f.predictions = make(map[string]struct{})
			}
			if _, exists := f.predictions[pred]; !exists {
				f.predictions[pred] = struct{}{}
			}
		}
	case FunnelStageVerification:
		if !pi.Verification {
			pi.Verification = true
			f.verificationCount++
		}
	case FunnelStagePrototype:
		if !pi.Prototype {
			pi.Prototype = true
			f.prototypeCount++
		}
	case FunnelStageReproduction:
		if !pi.Reproduction {
			pi.Reproduction = true
			f.reproductionCount++
			f.unresolvedCount--
		}
	}
}

// CountsSnapshot captures the current stage counts.
// All counters are derived from the current data.
// The snapshot is read‑only; modifying it does not affect the Funnel.
//
// The struct is intentionally simple for testing and reading.
//
// Exported for the unit tests.

type CountsSnapshot struct {
	SourceProblems    int
	ContactCount      int
	PredictionUnique  int
	VerificationCount int
	PrototypeCount    int
	ReproductionCount int
	UnresolvedCount   int
}

// Snapshot returns a fresh copy of the counts.
func (f *Funnel) Snapshot() CountsSnapshot {
	f.mu.Lock()
	defer f.mu.Unlock()

	var cs CountsSnapshot
	cs.SourceProblems = len(f.problems)
	cs.ContactCount = f.contactCount
	cs.PredictionUnique = len(f.predictions)
	cs.VerificationCount = f.verificationCount
	cs.PrototypeCount = f.prototypeCount
	cs.ReproductionCount = f.reproductionCount
	cs.UnresolvedCount = f.unresolvedCount
	return cs
}

// IsFullyResolved returns true iff every recorded problem has reached
// the Reproduction stage.
func (f *Funnel) IsFullyResolved() bool {
	f.mu.Lock()
	defer f.mu.Unlock()

	for _, pi := range f.problems {
		if !pi.Reproduction {
			return false
		}
	}
	return true
}
