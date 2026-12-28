package historical

import (
	"errors"
	"math"
	"math/big"
)

const T900x152MaxSamples = 100000

// Interval score (alpha miscoverage) compares identical frozen outcomes.
// The supplied finite binary64 values are represented exactly, accumulated
// as rationals, and rounded only for the displays. Reject per-row or
// aggregate width/penalty/score exceeding the finite binary64 range as
// specified by the contract; do not silently return infinity or repair bands.
func T900x152IntervalScore(lowers, uppers, realized []float64, alpha float64) (coverage, avgWidth, meanScore float64, count int, err error) {
	bad := func() (float64, float64, float64, int, error) {
		return 0, 0, 0, 0, errors.New("invalid or unrepresentable interval score")
	}
	n := len(lowers)
	if !(alpha > 0 && alpha < 1) || n == 0 || n > T900x152MaxSamples || len(uppers) != n || len(realized) != n {
		return bad()
	}
	max := new(big.Rat).SetFloat64(math.MaxFloat64)
	coeff := new(big.Rat).Quo(big.NewRat(2, 1), new(big.Rat).SetFloat64(alpha))
	var totalWidth, totalScore big.Rat
	covered := 0
	finite := func(x float64) bool { return !math.IsNaN(x) && !math.IsInf(x, 0) }
	for i, l := range lowers {
		u, y := uppers[i], realized[i]
		if !finite(l) || !finite(u) || !finite(y) || l > u {
			return bad()
		}
		low, up := new(big.Rat).SetFloat64(l), new(big.Rat).SetFloat64(u)
		width := new(big.Rat).Sub(up, low)
		if width.Cmp(max) > 0 {
			return bad()
		}
		score := new(big.Rat).Set(width)
		if y < l || y > u {
			v := new(big.Rat).SetFloat64(y)
			gap := new(big.Rat)
			if y < l {
				gap.Sub(low, v)
			} else {
				gap.Sub(v, up)
			}
			penalty := new(big.Rat).Mul(coeff, gap)
			if penalty.Cmp(max) > 0 {
				return bad()
			}
			score.Add(score, penalty)
		} else {
			covered++
		}
		if score.Cmp(max) > 0 {
			return bad()
		}
		totalWidth.Add(&totalWidth, width)
		totalScore.Add(&totalScore, score)
		if totalWidth.Cmp(max) > 0 || totalScore.Cmp(max) > 0 {
			return bad()
		}
	}
	totalWidth.Quo(&totalWidth, big.NewRat(int64(n), 1))
	totalScore.Quo(&totalScore, big.NewRat(int64(n), 1))
	aw, _ := totalWidth.Float64()
	ms, _ := totalScore.Float64()
	if !finite(aw) || !finite(ms) || aw == 0 && totalWidth.Sign() != 0 || ms == 0 && totalScore.Sign() != 0 {
		return bad()
	}
	return float64(covered) / float64(n), aw, ms, n, nil
}
