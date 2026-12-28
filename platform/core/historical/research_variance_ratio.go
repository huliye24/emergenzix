package historical

import (
    "errors"
    "math"
)

// OverlapVarianceRatio computes the overlapping-horizon variance ratio for a
// series of chronological, evenly spaced log‑returns (or any additive series).
// values must contain at least three observations. q defines an integer horizon
// such that 2 <= q < len(values)-1 and (len(values)-q+1) >= 2. The function
// operates on the first‑step differences of values. For a series v[0], …, v[n‑1]
// the first‑step differences are d[i] = v[i+1]-v[i]. The algorithm then:
//
//   1. Compute the sample variance of the one‑step differences: σ²₁ =
//      Σ(d[i]-μ₁)² / (n‑2).
//   2. Compute the series of overlapping q‑step summed differences: s[j] =
//      Σ_{k=0..q-1} d[j+k] = v[j+q]-v[j] for j = 0 … n‑q.
//   3. Compute the sample variance of s: σ²_q = Σ(s[j]-μ_q)² / (n‑q).
//   4. Return σ²_q / (q * σ²₁).
//
// The function returns an error if q is out of bounds, if there are
// insufficient samples to compute variances, or if σ²₁ is zero (variance of
// one‑step increments is undefined for a constant series).
func OverlapVarianceRatio(values []float64, q int) (float64, error) {
    n := len(values)
    if n < 3 {
        return 0, errors.New("insufficient values")
    }
    if q < 2 || q >= n {
        return 0, errors.New("invalid q")
    }
    if n-q+1 < 2 {
        return 0, errors.New("insufficient overlapping sums")
    }
    const maxVarianceRatioWork = int64(10_000_000)
    if int64(q) > 0 && int64(n) > maxVarianceRatioWork/int64(q) {
        return 0, errors.New("n*q work exceeds bounded maximum")
    }

    // One‑step differences d[0 .. n-2]
    d := make([]float64, n-1)
    for i := 0; i < n-1; i++ {
        d[i] = values[i+1] - values[i]
    }

    // Mean of d
    mean1 := 0.0
    for _, v := range d {
        mean1 += v
    }
    mean1 /= float64(len(d))

    // Sample variance of d (unbiased)
    sumSq1 := 0.0
    for _, v := range d {
        diff := v - mean1
        sumSq1 += diff * diff
    }
    var1 := sumSq1 / float64(len(d)-1)
    if math.IsNaN(var1) || math.IsInf(var1, 0) {
        return 0, errors.New("undefined variance of one‑step increments")
    }
    if var1 == 0 {
        return 0, errors.New("zero variance of one‑step increments")
    }

    // Summed q‑step series s[0 .. n-q]
    nSums := n - q
    s := make([]float64, nSums)
    for i := 0; i < nSums; i++ {
        // sum of d[i:i+q] which equals values[i+q]-values[i]
        s[i] = values[i+q] - values[i]
    }

    // Mean of s
    meanQ := 0.0
    for _, v := range s {
        meanQ += v
    }
    meanQ /= float64(len(s))

    sumSqQ := 0.0
    for _, v := range s {
        diff := v - meanQ
        sumSqQ += diff * diff
    }
    varQ := sumSqQ / float64(len(s)-1)

    if math.IsNaN(varQ) || math.IsInf(varQ, 0) {
        return 0, errors.New("undefined variance of q‑step sums")
    }

    ratio := varQ / (float64(q) * var1)
    return ratio, nil
}
