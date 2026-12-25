package historical

import (
    "errors"
    "math"
)

// MaxSampleSize limits the number of points considered in each input
// sample to avoid excessive computation time.
const MaxSampleSize = 256

// MMD computes the biased empirical squared Maximum Mean Discrepancy
// between two one‑dimensional samples x and y using a Gaussian
// RBF kernel k(a,b)=exp(-(a-b)^2/(2*sigma^2)). The function returns
// a non‑negative distance value.
//
// Constraints:
//   * Both samples must be non‑empty, have a length <= MaxSampleSize.
//   * All values must be finite (not NaN or Inf).
//   * sigma must be a positive finite number.
//
// Errors are returned for violations of these constraints.
func MMD(x []float64, y []float64, sigma float64) (float64, error) {
    if len(x) == 0 || len(y) == 0 {
        return 0, errors.New("samples must be non-empty")
    }
    if len(x) > MaxSampleSize || len(y) > MaxSampleSize {
        return 0, errors.New("sample size exceeds MaxSampleSize")
    }
    if sigma <= 0 || math.IsNaN(sigma) || math.IsInf(sigma, 0) {
        return 0, errors.New("sigma must be positive finite")
    }

    invSig2 := 1.0 / (2 * sigma * sigma)
    // Validate inputs and compute constant 1/(m^2), etc.
    m := float64(len(x))
    n := float64(len(y))
    invMM := 1.0 / (m * m)
    invNN := 1.0 / (n * n)
    invMN := 1.0 / (m * n)

    var sumXX, sumYY, sumXY float64
    for i := 0; i < len(x); i++ {
        if math.IsNaN(x[i]) || math.IsInf(x[i], 0) {
            return 0, errors.New("x contains non-finite value")
        }
        for j := 0; j < len(x); j++ {
            sumXX += math.Exp(-invSig2*math.Pow(x[i]-x[j], 2))
        }
    }
    for i := 0; i < len(y); i++ {
        if math.IsNaN(y[i]) || math.IsInf(y[i], 0) {
            return 0, errors.New("y contains non-finite value")
        }
        for j := 0; j < len(y); j++ {
            sumYY += math.Exp(-invSig2*math.Pow(y[i]-y[j], 2))
        }
    }
    for i := 0; i < len(x); i++ {
        for j := 0; j < len(y); j++ {
            sumXY += math.Exp(-invSig2*math.Pow(x[i]-y[j], 2))
        }
    }

    mmd := invMM*sumXX + invNN*sumYY - 2*invMN*sumXY
    if mmd < 0 && -mmd < 1e-12 {
        mmd = 0
    }
    if mmd < 0 {
        // Real negative implies numerical issue; treat as error.
        return 0, errors.New("negative MMD value, numerical issue")
    }
    return mmd, nil
}
