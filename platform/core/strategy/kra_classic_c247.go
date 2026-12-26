package strategy

import (
	"math"
)

// MarketState represents a market condition (e.g., bull, bear, sideways).
// Using string to keep it flexible for unit tests.
type MarketState string

// SignalType represents a trading signal direction or type.
// Using string for flexibility.
type SignalType string

// K247Expectation stores a single return observation after deducting costs.
// It is only a placeholder for a float64 value.
type K247Expectation struct {
	Value float64
}

// K247ConditionExpectationMatrix maps a market state and signal type to a slice of observations.
// It accumulates observations for conditional expectation calculations.
// The key is a composite of market state and signal type.
type K247ConditionExpectationMatrix struct {
	data map[MarketState]map[SignalType][]K247Expectation
}

// NewK247ConditionExpectationMatrix constructs an empty matrix.
func NewK247ConditionExpectationMatrix() K247ConditionExpectationMatrix {
	return K247ConditionExpectationMatrix{data: make(map[MarketState]map[SignalType][]K247Expectation)}
}

// AddObservation adds a new expectation to the matrix for a given market state and signal type.
func (m *K247ConditionExpectationMatrix) AddObservation(state MarketState, signal SignalType, value float64) {
	if _, ok := m.data[state]; !ok {
		m.data[state] = make(map[SignalType][]K247Expectation)
	}
	m.data[state][signal] = append(m.data[state][signal], K247Expectation{Value: value})
}

// GetObservations retrieves the slice of expectations for a particular state and signal.
func (m *K247ConditionExpectationMatrix) GetObservations(state MarketState, signal SignalType) []K247Expectation {
	if s, ok := m.data[state]; ok {
		if v, ok2 := s[signal]; ok2 {
			return v
		}
	}
	return nil
}

// Mean computes the sample mean of the observations for a specific state and signal.
// If no observations exist, it returns NaN.
func (m *K247ConditionExpectationMatrix) Mean(state MarketState, signal SignalType) float64 {
	obs := m.GetObservations(state, signal)
	if len(obs) == 0 {
		return math.NaN()
	}
	var sum float64
	for _, o := range obs {
		sum += o.Value
	}
	return sum / float64(len(obs))
}

// StdDev computes the population standard deviation of the observations for a specific state and signal.
// If less than 2 observations, it returns NaN.
func (m *K247ConditionExpectationMatrix) StdDev(state MarketState, signal SignalType) float64 {
	obs := m.GetObservations(state, signal)
	n := len(obs)
	if n < 2 {
		return math.NaN()
	}
	mean := m.Mean(state, signal)
	var sumSq float64
	for _, o := range obs {
		diff := o.Value - mean
		sumSq += diff * diff
	}
	return math.Sqrt(sumSq / float64(n))
}

// ConfidenceInterval computes the 95%% confidence interval for the mean using the t‑distribution approximation of Normal.
// It returns (lower, upper). If insufficient data, returns NaN for both.
func (m *K247ConditionExpectationMatrix) ConfidenceInterval(state MarketState, signal SignalType) (float64, float64) {
	n := len(m.GetObservations(state, signal))
	if n < 2 {
		return math.NaN(), math.NaN()
	}
	mean := m.Mean(state, signal)
	std := m.StdDev(state, signal)
	z := 1.96
	margin := z * std / math.Sqrt(float64(n))
	return mean - margin, mean + margin
}
