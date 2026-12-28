package historical

import (
	"errors"
	"math"
)

// HACVariance computes the sample mean, Newey‑West (Bartlett) long‑run variance
// of an ordered, equally spaced loss-difference series, and the standard error
// of the mean. The series must contain at least two observations.

// The lag argument specifies the number of lags to include in the Bartlett
// kernel. The value must satisfy 0 <= L < n where n is the series length.

// The function validates inputs and rejects NaN/Inf values, negative lag, or
// lag >= n. It also rejects series that would produce a substantially
// negative long‑run variance (LRV) due to rounding errors; a tolerance of
// 1e‑10 is used, which is order of magnitude smaller than the smallest
// representable unit for float64 in the context of common financial data.

// On success the returned values are:
//   mean   – sample mean of the series
//   lrvar  – Newey‑West long‑run variance
//   se     – standard error of the mean = sqrt(lrvar / n)
//   n      – length of the series
//   L      – lag used
//   err    – nil
// In error cases return zero values and a non‑nil error.
func T900x153HACVariance(series []float64, lag int) (mean, lrvar, se float64, n, L int, err error) {
	n = len(series)
	L = lag
	if n < 2 {
		err = errors.New("series must contain at least two observations")
		return
	}
	if L < 0 || L >= n {
		err = errors.New("lag must satisfy 0 <= lag < len(series)")
		return
	}
	for _, v := range series {
		if math.IsNaN(v) || math.IsInf(v, 0) {
			err = errors.New("series contains NaN or Inf")
			return
		}
	}
	var sum float64
	for _, v := range series {
		sum += v
	}
	mean = sum / float64(n)
	dev := make([]float64, n)
	for i, v := range series {
		dev[i] = v - mean
	}
	var gam0 float64
	for _, d := range dev {
		gam0 += d * d
	}
	gam0 /= float64(n)
	gamma := make([]float64, L+1)
	gamma[0] = gam0
	for k := 1; k <= L; k++ {
		var sumk float64
		for t := k; t < n; t++ {
			sumk += dev[t] * dev[t-k]
		}
		gamma[k] = sumk / float64(n)
	}
	lr := gamma[0]
	for k := 1; k <= L; k++ {
		weight := 1.0 - float64(k)/float64(L+1)
		lr += 2 * weight * gamma[k]
	}
	if lr < -1e-10 {
		err = errors.New("negative long‑run variance after rounding")
		return
	}
	if lr < 0 {
		lr = 0
	}
	lrvar = lr
	se = math.Sqrt(lrvar / float64(n))
	return
}
