package historical

import "math"

// PartialCorrResult holds computed partial correlation data.
// Status describes the result: "ok" for successful calculation, otherwise a short reason.
// The struct also holds the individual Pearson correlations rxy, rxz, ryz, the partial correlation, and sample size N.
// The computation is pure: the input slices are not modified.
//
// Accepted states:
//   "ok" – partial correlation computed.
//   "mismatch" – input lengths differ or too short (n < 3).
//   "nonfinite" – any input contains NaN or Inf.
//   "constant" – any of the three series is constant.
//   "collinear" – control is nearly perfectly collinear with both x and y (denominator <= 1e-12).
//
// The partial correlation is only set when the status is "ok".
//
// Example usage:
//  res := ComputePartialCorrelation(x, y, z)
//  if res.Status == "ok" {
//      fmt.Println("partial:", res.Partial)
//  }
//
// The implementation follows the standard formula:
//   (rxy - rxz*ryz) / sqrt((1-rxz^2)*(1-ryz^2))
//
// Ref: https://en.wikipedia.org/wiki/Partial_correlation
//
// The tolerances and thresholds are chosen to avoid floating point noise.
//
// Output is deterministic and purely numeric, with no external dependencies.
//
// This file is part of the historical analysis utilities.

// PartialCorrResult holds computed partial correlation data.
// The struct is intentionally small and straightforward.
// Exported fields allow caller introspection and tests.
//
//   CorrelationXY – Pearson r between x and y.
//   CorrelationXZ – Pearson r between x and z.
//   CorrelationYZ – Pearson r between y and z.
//   Partial        – Partial correlation r(x,y|z). Only valid when Status == "ok".
//   N              – sample size.
//   Status         – Result status code.
//
// All fields are exported for testing and debugging.

// NOTE: The struct is defined before the ComputePartialCorrelation function to avoid circular imports.

type T900x181PartialCorrResult struct {
	CorrelationXY float64
	CorrelationXZ float64
	CorrelationYZ float64
	Partial       float64
	N             int
	Status        string
}

// ComputePartialCorrelation computes a partial linear correlation between two frozen paired scalar series (x and y), conditional on a measured control series (z).
// It returns a PartialCorrResult containing the partial correlation, individual correlations, sample size, and a status string.
// The function operates purely on the input data and does not modify the slices.
//
// Parameters:
//
//	x – first series.
//	y – second series.
//	z – control series.
//
// Returns:
//
//	PartialCorrResult
//
// The partial correlation is calculated via the standard formula using the centered Pearson correlations.
// If the input does not meet the requirements (lengths, finiteness, constancy, collinearity), the Status field indicates the failure.
func T900x181ComputePartialCorrelation(x, y, z []float64) T900x181PartialCorrResult {
	res := T900x181PartialCorrResult{}
	n := len(x)
	res.N = n

	// Basic checks
	if n < 3 || len(y) != n || len(z) != n {
		res.Status = "mismatch"
		return res
	}

	constTol := 1e-12
	// Detect nonfinite values and constancy in a single pass
	constX, constY, constZ := true, true, true
	for i := 0; i < n; i++ {
		vx, vy, vz := x[i], y[i], z[i]
		if !T900x181partialCorrelationFinite(vx) || !T900x181partialCorrelationFinite(vy) || !T900x181partialCorrelationFinite(vz) {
			res.Status = "nonfinite"
			return res
		}
		if constX && vx != x[0] {
			constX = false
		}
		if constY && vy != y[0] {
			constY = false
		}
		if constZ && vz != z[0] {
			constZ = false
		}
	}
	if constX || constY || constZ {
		res.Status = "constant"
		return res
	}

	// Compute means
	var sumX, sumY, sumZ float64
	for i := 0; i < n; i++ {
		sumX += x[i]
		sumY += y[i]
		sumZ += z[i]
	}
	meanX, meanY, meanZ := sumX/float64(n), sumY/float64(n), sumZ/float64(n)

	// Compute centered cross‑products and variances
	var sx2, sy2, sz2, sxy, sxz, syz float64
	for i := 0; i < n; i++ {
		dx := x[i] - meanX
		dy := y[i] - meanY
		dz := z[i] - meanZ
		sxy += dx * dy
		sxz += dx * dz
		syz += dy * dz
		sx2 += dx * dx
		sy2 += dy * dy
		sz2 += dz * dz
	}

	rxy := sxy / math.Sqrt(sx2*sy2)
	rxz := sxz / math.Sqrt(sx2*sz2)
	ryz := syz / math.Sqrt(sy2*sz2)
	res.CorrelationXY = rxy
	res.CorrelationXZ = rxz
	res.CorrelationYZ = ryz

	denom := math.Sqrt((1.0 - rxz*rxz) * (1.0 - ryz*ryz))
	if denom <= constTol {
		res.Status = "collinear"
		return res
	}

	res.Partial = (rxy - rxz*ryz) / denom
	res.Status = "ok"
	return res
}

func T900x181partialCorrelationFinite(v float64) bool { return !math.IsNaN(v) && !math.IsInf(v, 0) }
