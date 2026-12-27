package historical

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"sort"
	"time"
)

// KILDA13Observation represents a single market observation at decision time.
type KILDA13Observation struct {
	DecisionID       string
	Instrument       string
	Venue            string
	Contract         string
	SourceEvent      string
	Timestamp        time.Time
	FeatureID        string
	EvaluatorVersion string
	StrategyVersion  string
	DatasetRevision  string
}

// KILDA13Snapshot is an immutable record of observations for a decision.
type KILDA13Snapshot struct {
	CanonicalHash string
	Observations  []KILDA13Observation
}

// KILDA13BuildSnapshot constructs an immutable snapshot from a slice of observations.
// It validates that all observations share the same decision parameters and
// that no KILDA13Observation violates the snapshot constraints (duplicate FeatureID,
// timestamps after DecisionCutoff, etc.). It returns an error if any check
// fails.
func KILDA13BuildSnapshot(observations []KILDA13Observation, decisionCutoff time.Time) (KILDA13Snapshot, error) {
	if len(observations) == 0 {
		return KILDA13Snapshot{}, errors.New("no observations provided")
	}

	// Use first observation as canonical reference for decision parameters.
	ref := observations[0]

	// Validate each observation.
	for _, obs := range observations {
		if obs.DecisionID == "" || obs.Instrument == "" || obs.Venue == "" || obs.Contract == "" {
			return KILDA13Snapshot{}, errors.New("observation missing required identifiers")
		}
		if obs.Timestamp.After(decisionCutoff) {
			return KILDA13Snapshot{}, errors.New("observation timestamp after decision cutoff")
		}
		if obs.DecisionID != ref.DecisionID || obs.Instrument != ref.Instrument || obs.Venue != ref.Venue || obs.Contract != ref.Contract {
			return KILDA13Snapshot{}, errors.New("observation decision context mismatch")
		}
	}

	// Check for duplicate FeatureID.
	seen := make(map[string]struct{})
	for _, obs := range observations {
		if _, ok := seen[obs.FeatureID]; ok {
			return KILDA13Snapshot{}, errors.New("duplicate feature ID observed")
		}
		seen[obs.FeatureID] = struct{}{}
	}

	// Create a deterministic order.
	sortedObs := make([]KILDA13Observation, len(observations))
	copy(sortedObs, observations)
	sort.Slice(sortedObs, func(i, j int) bool {
		return sortedObs[i].FeatureID < sortedObs[j].FeatureID
	})

	// Compute canonical hash of the ordered observations.
	h := sha256.New()
	for _, obs := range sortedObs {
		h.Write([]byte(obs.FeatureID))
		h.Write([]byte(obs.Timestamp.UTC().Format(time.RFC3339Nano)))
	}
	canonicalHash := hex.EncodeToString(h.Sum(nil))

	return KILDA13Snapshot{CanonicalHash: canonicalHash, Observations: sortedObs}, nil
}
