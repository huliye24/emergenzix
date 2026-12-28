package historical

import (
	"fmt"
	"math"
	"math/big"
)

// PinballLossReport gives the mean loss in units of the input values,
// with an explicit paired-sample denominator. Error means no valid report.
type PinballLossReport struct {
	Mean                                   float64
	ExpectedPairs, ValidPairs, Denominator int
	Unit                                   string
}

// PinballLossSummary scores frozen paired observations. No missing or
// nonfinite row is silently skipped. The open interval 0<alpha<1 is required.
// Exact rational accumulation avoids intermediate overflow/cancellation;
// results outside representable positive float64 range are rejected.
func PinballLossSummary(yTrue, yPred []float64, alpha float64) (PinballLossReport, error) {
	r := PinballLossReport{ExpectedPairs: len(yTrue), Unit: "input_value"}
	if len(yTrue) != len(yPred) || len(yTrue) == 0 {
		return r, fmt.Errorf("pinball: nonempty equal-length pairs required")
	}
	if math.IsNaN(alpha) || math.IsInf(alpha, 0) || alpha <= 0 || alpha >= 1 {
		return r, fmt.Errorf("pinball: alpha must be finite in (0,1)")
	}
	q := new(big.Rat).SetFloat64(alpha)
	oneMinus := new(big.Rat).Sub(big.NewRat(1, 1), q)
	sum, diff, a, b := new(big.Rat), new(big.Rat), new(big.Rat), new(big.Rat)
	for i, t := range yTrue {
		p := yPred[i]
		if math.IsNaN(t) || math.IsInf(t, 0) || math.IsNaN(p) || math.IsInf(p, 0) {
			return r, fmt.Errorf("pinball: nonfinite pair %d", i)
		}
		diff.Sub(a.SetFloat64(t), b.SetFloat64(p))
		if diff.Sign() < 0 {
			diff.Neg(diff)
			diff.Mul(diff, oneMinus)
		} else {
			diff.Mul(diff, q)
		}
		sum.Add(sum, diff)
	}
	sum.Quo(sum, big.NewRat(int64(len(yTrue)), 1))
	v, _ := sum.Float64()
	if math.IsInf(v, 0) || (v == 0 && sum.Sign() != 0) {
		return r, fmt.Errorf("pinball: score outside representable range")
	}
	r.Mean = v
	r.ValidPairs = len(yTrue)
	r.Denominator = len(yTrue)
	return r, nil
}

func PinballLoss(yTrue, yPred []float64, alpha float64) (float64, error) {
	r, e := PinballLossSummary(yTrue, yPred, alpha)
	return r.Mean, e
}
func PinballLossScalar(yTrue, yPred, alpha float64) (float64, error) {
	return PinballLoss([]float64{yTrue}, []float64{yPred}, alpha)
}
func ComputePinballLoss(yTrue, yPred []float64, alpha float64) (float64, error) {
	return PinballLoss(yTrue, yPred, alpha)
}
