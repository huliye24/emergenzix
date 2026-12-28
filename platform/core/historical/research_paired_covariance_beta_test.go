package historical

import (
	"math"
	"testing"
)

func TestPairedCovarianceBeta(t *testing.T) {
	r, e := PairedCovarianceBeta([]float64{5, 3, 1}, []float64{1, 2, 3})
	if e != nil || r.Beta != -2 || r.Intercept != 7 || r.Pearson != -1 || r.Cov != -2 || r.VarX != 4 {
		t.Fatal(r, e)
	}
	r, e = PairedCovarianceBeta([]float64{2, 4}, []float64{3, 3})
	if e != nil || r.RegressionDefined || r.CorrelationDefined {
		t.Fatal(r, e)
	}
	for _, x := range [][]float64{{1}, {1, math.NaN()}, {math.MaxFloat64, -math.MaxFloat64}} {
		if _, e = PairedCovarianceBeta(x, []float64{1, 2}); e == nil {
			t.Fatal(x)
		}
	}
}
