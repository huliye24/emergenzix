package historical

import (
	"errors"
	"math"
)

type PairedMoments struct {
	N                                                       int
	MeanX, MeanY, VarX, VarY, Cov, Beta, Intercept, Pearson float64
	RegressionDefined, CorrelationDefined                   bool
}

// X is the candidate, Y the reference. Paired Welford updates.
func PairedCovarianceBeta(x, y []float64) (PairedMoments, error) {
	var r, z PairedMoments
	bad := errors.New("invalid pair or overflow")
	if len(x) != len(y) || len(x) < 2 || len(x) > 100000 {
		return z, bad
	}
	for i, v := range x {
		dx, dy := v-r.MeanX, y[i]-r.MeanY
		r.N++
		r.MeanX += dx / float64(r.N)
		r.MeanY += dy / float64(r.N)
		r.VarX += dx * (v - r.MeanX)
		r.VarY += dy * (y[i] - r.MeanY)
		r.Cov += dx * (y[i] - r.MeanY)
	}
	denom := float64(r.N - 1)
	r.VarX /= denom
	r.VarY /= denom
	r.Cov /= denom
	if r.VarY > 0 {
		r.Beta = r.Cov / r.VarY
		r.Intercept = r.MeanX - r.Beta*r.MeanY
		r.RegressionDefined = true
		if r.VarX > 0 {
			r.Pearson = r.Cov / math.Sqrt(r.VarX) / math.Sqrt(r.VarY)
			r.CorrelationDefined = true
		}
	}
	for _, v := range []float64{r.MeanX, r.MeanY, r.VarX, r.VarY, r.Cov, r.Pearson, r.Intercept, r.Beta} {
		if math.IsInf(v, 0) || math.IsNaN(v) {
			return z, bad
		}
	}
	if r.VarX < 0 || r.VarY < 0 || math.Abs(r.Pearson) > 1+1e-10 {
		return z, bad
	}
	return r, nil
}
