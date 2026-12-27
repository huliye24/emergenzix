package strategy

import "math"

// Arm type represents a benchmark arm.
// The string values correspond to the arm names used in the tests.
const (
	ArmUniformTypedRandom = "UniformTypedRandom"
	ArmGPOnly             = "GPOnly"
	ArmRLOnly             = "RLOnly"
	ArmRLSeededGP         = "RLSeededGP"
	ArmExprPretrained     = "ExprPretrained"
)

// KILSR12Proposal represents a single synthetic proposal in the benchmark.
// Outcome is true if the proposal was successful; false otherwise.
// Cost is the token or computation cost used for the proposal.
// Arm must be one of the Arm* constants.
// For simplicity, validation is minimal.
// This type is exported for test visibility.
type KILSR12Proposal struct {
	Arm  string
	OK   bool
	Cost int
}

// KILSR12Benchmark holds proposals for all arms and provides simple metrics.
// It is safe for a single goroutine.
// The zero value is usable.
type KILSR12Benchmark struct {
	proposals []KILSR12Proposal
}

// Add records a new proposal to the benchmark.
func (b *KILSR12Benchmark) Add(p KILSR12Proposal) {
	b.proposals = append(b.proposals, p)
}

// Summary returns statistics per arm: total proposals, successes, failures, and average cost.
func (b *KILSR12Benchmark) Summary() map[string]KILSR12ArmStats {
	stats := make(map[string]KILSR12ArmStats)
	for _, p := range b.proposals {
		st, ok := stats[p.Arm]
		if !ok {
			st = KILSR12ArmStats{}
		}
		st.Total++
		if p.OK {
			st.Success++
		} else {
			st.Fail++
		}
		st.TotalCost += p.Cost
		stats[p.Arm] = st
	}
	return stats
}

// RecoveryRate calculates the proportion of successful proposals in an arm.
// If there are no proposals for the arm, it returns NaN.
func (b *KILSR12Benchmark) RecoveryRate(arm string) float64 {
	st, ok := b.Summary()[arm]
	if !ok || st.Total == 0 {
		return math.NaN()
	}
	return float64(st.Success) / float64(st.Total)
}

// KILSR12ArmStats holds simple metrics for a single arm.
// Zero value represents an empty arm.
// Exported for test access.
type KILSR12ArmStats struct {
	Total     int
	Success   int
	Fail      int
	TotalCost int
}

// AvgCostPerSuccess returns the average cost per successful proposal in the arm.
// If no successes, it returns NaN.
func (s KILSR12ArmStats) AvgCostPerSuccess() float64 {
	if s.Success == 0 {
		return math.NaN()
	}
	return float64(s.TotalCost) / float64(s.Success)
}

// CompareCanonicalRecovery returns a map of recovery rates per arm.
// Arms with no proposals are omitted.
func (b *KILSR12Benchmark) CompareCanonicalRecovery() map[string]float64 {
	rec := make(map[string]float64)
	summary := b.Summary()
	for arm, st := range summary {
		if st.Total > 0 {
			rec[arm] = float64(st.Success) / float64(st.Total)
		}
	}
	return rec
}
