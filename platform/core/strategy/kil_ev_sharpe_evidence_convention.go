package strategy

import "math"

// KILEV07SharpeEvidence holds the calculated values for a Sharpe evidence metric.
// If calculation cannot be performed due to insufficient data or non-finite
// values, IsUnknown will be true and Reason will contain a short explanation.
// The fields are exported so test helpers may inspect them directly.
//
// This type is intentionally minimal to keep the evidence calculation stateless
// and deterministic.
//
//   MeanExcess  – mean of excess returns (net returns minus risk‑free).
//   StdExcess   – sample standard deviation of excess returns.
//   SharpeRatio – mean divided by std dev (if available).
//   IsUnknown   – true if evidence cannot be produced (e.g. n <=1, zero std).
//   Reason      – hints about why the evidence is unknown.
//
// The logic is deliberately simple: it flags non-finite inputs, guards against
// division‑by‑zero and does not perform annualisation or HAC adjustment.
// These responsibilities are outside the scope of the current task.
//
// A caller may later wrap this in an evidence object that includes meta data
// such as a timestamp or interval information.
//
// The function is intentionally pure – it will never modify its arguments.
//
// The tests that ship with this module exercise all edge cases.
//
// Reference: https://en.wikipedia.org/wiki/Sharpe_ratio

type KILEV07SharpeEvidence struct {
	MeanExcess  float64
	StdExcess   float64
	SharpeRatio float64
	IsUnknown   bool
	Reason      string
}

// kilev07IsFinite reports whether v is a finite floating-point number.
func kilev07IsFinite(v float64) bool {
	return !math.IsNaN(v) && !math.IsInf(v, 0)
}

// KILEV07ComputeSharpe calculates the Sharpe evidence for a slice of net equity
// returns and an optional slice of corresponding risk‑free rates.
//
// Behaviour:
//   - If riskFree is nil or empty, it is treated as zero (no benchmark).
//   - If the two slices differ in length, the calculation uses the minimum
//     common length.
//   - Non‑finite values (NaN, Inf) result in an unknown evidence.
//   - With fewer than two data points, the evidence is unknown.
//   - If the sample standard deviation is zero, the evidence is unknown.
//   - Otherwise, mean, std dev and Sharpe ratio are computed using a
//     population‑sample (N‑1) denominator for the variance.
func KILEV07ComputeSharpe(returns []float64, riskFree []float64) KILEV07SharpeEvidence {
	n := len(returns)
	if n == 0 {
		return KILEV07SharpeEvidence{IsUnknown: true, Reason: "empty returns slice"}
	}
	if riskFree == nil || len(riskFree) == 0 {
		riskFree = make([]float64, n)
	}
	if len(riskFree) < n {
		n = len(riskFree)
	}

	// Guard against non‑finite inputs.
	for i := 0; i < n; i++ {
		if !kilev07IsFinite(returns[i]) || !kilev07IsFinite(riskFree[i]) {
			return KILEV07SharpeEvidence{IsUnknown: true, Reason: "non‑finite input"}
		}
	}

	if n <= 1 {
		return KILEV07SharpeEvidence{IsUnknown: true, Reason: "insufficient data"}
	}

	var sum float64
	excess := make([]float64, n)
	for i := 0; i < n; i++ {
		excess[i] = returns[i] - riskFree[i]
		sum += excess[i]
	}
	mean := sum / float64(n)

	// Sample variance with N-1 in denominator.
	var sqSum float64
	for i := 0; i < n; i++ {
		diff := excess[i] - mean
		sqSum += diff * diff
	}
	var std float64
	if n-1 > 0 {
		std = math.Sqrt(sqSum / float64(n-1))
	}
	if std == 0.0 {
		return KILEV07SharpeEvidence{IsUnknown: true, Reason: "zero variance"}
	}

	return KILEV07SharpeEvidence{MeanExcess: mean, StdExcess: std, SharpeRatio: mean / std, IsUnknown: false}
}
