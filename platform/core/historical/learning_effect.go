package historical

import (
	"fmt"
)

// Opponent represents the type of opponent used in the learning effect analysis.
// The system only accepts these three opponents.

type Opponent string

const (
	OppFrozen   Opponent = "frozen"
	OppSham     Opponent = "sham"
	OppLearning Opponent = "learning"
)

// NetBPMap is a mapping from an opponent to the net basis points
// (candidate minus baseline) observed in the simulation.
// The values are expected to be integers.

type NetBPMap map[Opponent]int

// LearningEffect holds the gap values for each opponent and the derived
// metrics: erosion and placebo.
// A LearningEffect is considered valid only if it contains all three
// opponents and no other keys.
//
// Gap values are defined as the C-B gap for each opponent.
// Erosion is defined as shamGap - learningGap.
// Placebo is defined as frozenGap - shamGap.
//
// Example: If the gaps are 10 (frozen), 9 (sham), 3 (learning), then
// erosion = 9 - 3 = 6 and placebo = 10 - 9 = 1.
//
// A gap of zero is permitted but all three keys must be present.
//
// A `ValidateAndCompute` method must be called before accessing
// erosion and placebo to ensure the structure is fully configured.

type LearningEffect struct {
	Gaps    NetBPMap
	Erosion int
	Placebo int
}

// ValidateAndCompute validates that Gaps contains the exact three
// required Opponent keys and that all values are integers (which they
// always are because the type enforcement). It then computes the
// derived metrics (erosion and placebo).  If validation fails, an
// error is returned.
func (le *LearningEffect) ValidateAndCompute() error {
	// Ensure we have the exact three opponents.
	required := []Opponent{OppFrozen, OppSham, OppLearning}
	if len(le.Gaps) != len(required) {
		return fmt.Errorf("expected gaps for %d opponents, got %d", len(required), len(le.Gaps))
	}
	for _, opp := range required {
		if _, ok := le.Gaps[opp]; !ok {
			return fmt.Errorf("missing gap for opponent %s", opp)
		}
	}
	// Check for mixed keys.
	for k := range le.Gaps {
		switch k {
		case OppFrozen, OppSham, OppLearning:
		default:
			return fmt.Errorf("unknown opponent key %s", k)
		}
	}

	frozenGap := le.Gaps[OppFrozen]
	shamGap := le.Gaps[OppSham]
	learningGap := le.Gaps[OppLearning]
	le.Erosion = shamGap - learningGap
	le.Placebo = frozenGap - shamGap
	return nil
}

// NewLearningEffect creates a new LearningEffect from a NetBPMap and runs
// validation and computation immediately.
func NewLearningEffect(gaps NetBPMap) (*LearningEffect, error) {
	le := &LearningEffect{Gaps: gaps}
	if err := le.ValidateAndCompute(); err != nil {
		return nil, err
	}
	return le, nil
}
