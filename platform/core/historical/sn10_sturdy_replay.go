package historical

import (
	"errors"
	"math"
)

// ReplayResult holds per‑period net returns for the three strategies
// (candidate allocation, equal‑weight and all‑cash), the cumulative compound
// return, the maximum drawdown and the difference between candidate and
// equal‑weight cumulative returns.
//
// The values are expressed as raw return factors per period (e.g. 0.10 for a
// 10 % return).  CumulativeReturn is calculated as (1+R1)*(1+R2)…−1.
// MaxDrawdown is expressed as a fraction of the peak equity (e.g. 0.25 for
// a 25 % drawdown).
//
// See the test sn10_sturdy_replay_test.go for usage examples.
//
// We intentionally keep this package free of any external dependencies so it
// can be used by Go test harnesses without network access.

type ReplayResult struct {
	CandidatePeriodReturns []float64
	EqualPeriodReturns     []float64
	CashPeriodReturns      []float64
	CandidateCumReturn     float64
	EqualCumReturn         float64
	CashCumReturn          float64
	MaxDrawdown            float64
	BaselineDiff           float64
}

// ReplaySturdyAllocation replays a historical asset‑allocation scenario.
//
// weightMap specifies the initial (stable) allocation expressed as a map
// from pool name to weight.  The weights need not sum to exactly one – they
// will be normalised internally.
//
// cash represents the initial cash balance that is invested according to the
// snapshot allocations.  At every period the value of the portfolio grows
// by the weighted pool return.
//
// poolReturns is a slice of return vectors, one per period.  Each return
// vector is a slice of the same length as poolNames and contains the raw
// (un‑scaled) return for each pool.  For example a 10 % return is represented
// as 0.10.
//
// poolNames specifies the ordering of pools across the weight map and
// return vectors.
//
// sideCostBps indicates any one‑sided rebalancing cost expressed in basis
// points.  Because the candidate strategy keeps the weights constant the
// cost is ignored in the current implementation.  The parameter is kept to
// honour the historical API and to allow future extensions.
//
// The function returns a ReplayResult containing per‑period returns for the
// three strategies along with overall metrics.  An error is returned if the
// input is malformed (mismatched slice lengths, missing pools, negative
// weights, etc.).
func ReplaySturdyAllocation(weightMap map[string]float64, cash float64, poolReturns [][]float64, poolNames []string, sideCostBps float64) (ReplayResult, error) {
	if len(poolNames) == 0 {
		return ReplayResult{}, errors.New("no pool names provided")
	}
	if cash < 0 {
		return ReplayResult{}, errors.New("negative cash")
	}
	if sideCostBps < 0 {
		return ReplayResult{}, errors.New("negative side cost")
	}

	// Normalise weights and build ordered slice
	weights := make([]float64, len(poolNames))
	totalWeight := 0.0
	for i, name := range poolNames {
		w, ok := weightMap[name]
		if !ok {
			return ReplayResult{}, errors.New("missing weight for pool " + name)
		}
		if w < 0 {
			return ReplayResult{}, errors.New("negative weight for pool " + name)
		}
		weights[i] = w
		totalWeight += w
	}
	if totalWeight == 0 {
		return ReplayResult{}, errors.New("total weight is zero")
	}
	for i := range weights {
		weights[i] /= totalWeight
	}

	nPools := len(poolNames)
	equalWeight := make([]float64, nPools)
	for i := range equalWeight {
		equalWeight[i] = 1.0 / float64(nPools)
	}

	// Validate return vectors
	for i, ret := range poolReturns {
		if len(ret) != nPools {
			return ReplayResult{}, errors.New("return vector length mismatch at period " + string(rune(i)))
		}
		for _, r := range ret {
			if math.IsNaN(r) || math.IsInf(r, 0) {
				return ReplayResult{}, errors.New("invalid return value at period " + string(rune(i)))
			}
		}
	}

	candidateRates := make([]float64, len(poolReturns))
	equalRates := make([]float64, len(poolReturns))
	cashRates := make([]float64, len(poolReturns))
	// cashRates are all 0

	// compute returns per period
	for p, ret := range poolReturns {
		// weighted return for candidate
		var cand float64
		for i, r := range ret {
			cand += weights[i] * r
		}
		// subtract side cost if any (unused for constant weight)
		// side cost for a rebalancing can be calculated as: sideCostBps/10000 * abs(weightChange) * cash
		// but since weights don't change here, cost is zero.
		candidateRates[p] = cand

		// equal weight return
		var eq float64
		for i, r := range ret {
			eq += equalWeight[i] * r
		}
		equalRates[p] = eq
	}

	// cumulative and max drawdown calculation for candidate (example)
	cumCandidate := 1.0
	maxEquity := 1.0
	maxDD := 0.0
	for _, r := range candidateRates {
		cumCandidate *= (1 + r)
		if cumCandidate > maxEquity {
			maxEquity = cumCandidate
		}
		dd := (maxEquity - cumCandidate) / maxEquity
		if dd > maxDD {
			maxDD = dd
		}
	}

	// equal cumulative return
	cumEqual := 1.0
	for _, r := range equalRates {
		cumEqual *= (1 + r)
	}
	// cash cumulative return is 1 (no growth)

	// baseline diff between candidate and equal cumulative returns
	baselineDiff := cumCandidate - cumEqual

	result := ReplayResult{
		CandidatePeriodReturns: candidateRates,
		EqualPeriodReturns:     equalRates,
		CashPeriodReturns:      cashRates,
		CandidateCumReturn:     cumCandidate - 1,
		EqualCumReturn:         cumEqual - 1,
		CashCumReturn:          0,
		MaxDrawdown:            maxDD,
		BaselineDiff:           baselineDiff,
	}
	return result, nil
}

// Helper function to calculate weighted sum of a slice of weights and values.
func weightedSum(weights, values []float64) float64 {
	if len(weights) != len(values) {
		return 0
	}
	sum := 0.0
	for i, w := range weights {
		sum += w * values[i]
	}
	return sum
}

// MinusHalfCost calculates a simple one‑sided rebalancing cost.  It is not
// currently used by the core ReplaySturdyAllocation logic but can be useful
// in unit tests or future extensions.
func MinusHalfCost(prevWeights, newWeights []float64, cash float64, sideCostBps float64) float64 {
	if len(prevWeights) != len(newWeights) {
		return 0
	}
	l1Change := 0.0
	for i := range prevWeights {
		l1Change += math.Abs(prevWeights[i] - newWeights[i])
	}
	// the change in cash weight is l1Change * cash
	// one‑sided cost is half of that amount, expressed in bp
	return (sideCostBps / 10000) * (l1Change * cash / 2)
}
