package strategy

import "math"

// KRAClassicC220 implements a diagnostic tool that generates volatility
// images – a rolling standard deviation of return data over several
// window sizes. The implementation intentionally remains simple so that
// it can be tested deterministically with synthetic data.
//
// The VolatilityImage method accepts a slice of daily return values
// (or any periodic return series) and a list of window lengths.  For
// each window it returns a slice of the same length with the computed
// rolling standard deviation; leading entries where the window cannot
// fit are filled with 0.
//
// The simple implementation keeps the code minimal – it does not
// provide sliding window optimisations or precious error handling –
// because the goal is to provide a deterministic offline primitive
// that can be unit‑tested.
//
// Example:
//   returns = []float64{0.01, -0.02, 0.03, ...}
//   windows = []int{3, 5}
//   vol := k.VolatilityImage(returns, windows)
//   // vol[0] contains volatility results for window 3.
//   // vol[1] contains volatility results for window 5.
//
// The output dimensions are len(returns) for each window.
//
// Considerations:
// – Standard deviation is computed using the sample variance
//   (divide by n, not n-1) for simplicity.
// – For windows larger than the data length the result slice will be
//   all zeros.
//
// The design follows the style of existing strategy modules: a
// struct with a method and no external dependencies beyond stdlib.
//
// This file is deliberately self‑contained and does not touch any
// repository state beyond the implemented function.

// KRAClassicC220 diagnoses volatility patterns.
type KRAClassicC220 struct{}

// VolatilityImage returns a slice of rolling standard deviations for
// each window size specified.
func (k *KRAClassicC220) VolatilityImage(returns []float64, windows []int) [][]float64 {
	onlyLength := len(returns)
	result := make([][]float64, 0, len(windows))
	for _, w := range windows {
		if w <= 0 || onlyLength == 0 {
			// Append a slice of zeros if the window is invalid or data empty.
			zeroSlice := make([]float64, onlyLength)
			result = append(result, zeroSlice)
			continue
		}
		single := make([]float64, onlyLength)
		// For indices before w-1 the value remains zero.
		for i := w - 1; i < onlyLength; i++ {
			start := i - w + 1
			sum := 0.0
			for j := start; j <= i; j++ {
				sum += returns[j]
			}
			mean := sum / float64(w)
			varSum := 0.0
			for j := start; j <= i; j++ {
				diff := returns[j] - mean
				varSum += diff * diff
			}
			std := math.Sqrt(varSum / float64(w))
			single[i] = std
		}
		result = append(result, single)
	}
	return result
}
