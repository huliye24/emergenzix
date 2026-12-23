package historical

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
)

// HistRollbackRoute provides a simple rollback operation for historical experiment results.
// The rollback clears all decisions from the given ExperimentResult and re‑computes a
// deterministic evidence hash based on the now-empty decisions. This demonstrates that
// a rollback does not retain or reuse completed decisions.
//
// The interface is intentionally tiny to keep the core pure; no I/O, network or
// external dependencies are required.

// HistRollbackRoute is a stateless helper type.
// It exists mainly for semantic clarity and potential future extension.
//go:generate -n

type HistRollbackRoute struct{}

// NewHistRollbackRoute creates a new route instance.
func NewHistRollbackRoute() *HistRollbackRoute {
	return &HistRollbackRoute{}
}

// Rollback returns a new ExperimentResult derived from the input result but with all
// decisions cleared. The EvidenceHash is re‑calculated from the stripped result.
// If the input result is nil, an error is returned.
func (r *HistRollbackRoute) Rollback(ctx context.Context, res *ExperimentResult) (*ExperimentResult, error) {
	if res == nil {
		return nil, fmt.Errorf("nil experiment result")
	}

	// Create a shallow copy of ArmResults with decisions reset.
	newArms := make([]ArmResult, len(res.ArmResults))
	for i, ar := range res.ArmResults {
		newArms[i] = ArmResult{
			Symbol:        ar.Symbol,
			StrategyID:    ar.StrategyID,
			Decisions:     nil,
			Failure:       ar.Failure,
			Position:      0,
			EquitySummary: 0,
		}
	}

	newRes := &ExperimentResult{ArmResults: newArms}
	// Compute a deterministic hash of the arm results.
	data, err := json.Marshal(newRes.ArmResults)
	if err != nil {
		return nil, fmt.Errorf("marshal arm results: %w", err)
	}
	h := sha256.Sum256(data)
	newRes.EvidenceHash = fmt.Sprintf("%x", h)

	return newRes, nil
}
