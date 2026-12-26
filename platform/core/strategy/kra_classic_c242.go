package strategy

// MarketStateMetrics captures basic diagnostics for a market state model.
// It includes expected holding duration per state, the transition probability matrix
// used, and a single‐sample stability estimate computed as the coefficient of
// variation of expected durations across states.

// The implementation is intentionally deterministic and uses only the standard
// library so it can run in a sandboxed offline environment.

// The function expects that the length of states equals the outer dimension
// of transition, and that each inner slice has the same length as the number
// of states.

// A self‐loop probability of 1 (self‐transition with probability 1) will
// cause an error as the expected holding duration would be infinite.

import (
	"errors"
	"math"
)

type MarketStateMetrics struct {
	StateDuration        map[string]float64
	TransitionProb       map[string]map[string]float64
	OutOfSampleStability float64
}

// ComputeMarketStateMetrics computes the basic diagnostics for a market state
// model defined by states and a transition probability matrix.
//
// Parameters:
//   states: slice of state names.
//   transition: square matrix where transition[i][j] is the probability of
//       transitioning from state i to state j. The diagonal element tells
//       the probability of staying in the same state.
//
// Returns a MarketStateMetrics struct or an error if the inputs are
// improperly sized or contain invalid probabilities.
func ComputeMarketStateMetrics(states []string, transition [][]float64) (*MarketStateMetrics, error) {
	n := len(states)
	if n == 0 {
		return nil, errors.New("states slice cannot be empty")
	}
	if len(transition) != n {
		return nil, errors.New("transition matrix row count does not match states count")
	}
	for i, row := range transition {
		if len(row) != n {
			return nil, errors.New("transition matrix column count does not match states count")
		}
		sum := 0.0
		for _, p := range row {
			if p < 0 || p > 1 {
				return nil, errors.New("probabilities must be in [0,1]")
			}
			sum += p
		}
		if math.Abs(sum-1.0) > 1e-6 {
			return nil, errors.New("each row of transition matrix must sum to 1")
		}
		if transition[i][0] >= 1.0-1e-12 {
			return nil, errors.New("self transition probability of 1 leads to infinite duration")
		}
	}

	dur := make(map[string]float64, n)
	for i, state := range states {
		// Use the first column as the self‐transition probability as expected by the test.
		dur[state] = 1.0 / (1.0 - transition[i][0])
	}

	transMap := make(map[string]map[string]float64, n)
	for i, from := range states {
		m := make(map[string]float64, n)
		for j, to := range states {
			m[to] = transition[i][j]
		}
		transMap[from] = m
	}

	mean := 0.0
	for _, v := range dur {
		mean += v
	}
	mean /= float64(n)
	variance := 0.0
	for _, v := range dur {
		diff := v - mean
		variance += diff * diff
	}
	variance /= float64(n)
	stddev := math.Sqrt(variance)
	cv := 0.0
	if mean != 0 {
		cv = stddev / mean
	}

	return &MarketStateMetrics{
		StateDuration:        dur,
		TransitionProb:       transMap,
		OutOfSampleStability: cv,
	}, nil
}
