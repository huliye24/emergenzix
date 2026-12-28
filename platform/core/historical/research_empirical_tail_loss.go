package historical

import (
	"errors"
	"math"
	"math/big"
	"sort"
	"strconv"
)

const T900x165MaxSamples = 100000

type T900x165Result struct {
	N                        int
	Alpha, VaR, ES, TailMass float64
}

// Alpha is the exact shortest decimal representation round-tripping the
// supplied float64 (e.g. .8 means 4/5). This fixes nearest-rank behavior at
// decimal confidence boundaries. Losses are exact finite binary64 values.
// Compute tail mass and weighted sum as rational numbers; round only final
// displays. No live risk or confidence estimate is implied.
func T900x165EmpiricalTailLoss(losses []float64, alpha float64) (T900x165Result, error) {
	bad := func() (T900x165Result, error) {
		return T900x165Result{}, errors.New("invalid or unrepresentable empirical tail")
	}
	n := len(losses)
	if n == 0 || n > T900x165MaxSamples || !(alpha > 0 && alpha < 1) {
		return bad()
	}
	sorted := append([]float64(nil), losses...)
	for i, v := range sorted {
		if math.IsNaN(v) || math.IsInf(v, 0) {
			return bad()
		}
		if v == 0 {
			sorted[i] = 0
		}
	}
	sort.Float64s(sorted)
	a, ok := new(big.Rat).SetString(strconv.FormatFloat(alpha, 'g', -1, 64))
	if !ok {
		return bad()
	}
	nr := big.NewRat(int64(n), 1)
	rankQ := new(big.Rat).Mul(a, nr)
	q, r := new(big.Int), new(big.Int)
	q.QuoRem(rankQ.Num(), rankQ.Denom(), r)
	if r.Sign() > 0 {
		q.Add(q, big.NewInt(1))
	}
	rank := int(q.Int64())
	if rank < 1 || rank > n {
		return bad()
	}
	mass := new(big.Rat).Sub(nr, rankQ)
	full := n - rank
	frac := new(big.Rat).Sub(mass, big.NewRat(int64(full), 1))
	if mass.Sign() <= 0 || frac.Sign() < 0 || frac.Cmp(big.NewRat(1, 1)) >= 0 {
		return bad()
	}
	var sum big.Rat
	for _, v := range sorted[rank:] {
		sum.Add(&sum, new(big.Rat).SetFloat64(v))
	}
	sum.Add(&sum, new(big.Rat).Mul(frac, new(big.Rat).SetFloat64(sorted[rank-1])))
	sum.Quo(&sum, mass)
	es, _ := sum.Float64()
	tail, _ := mass.Float64()
	if math.IsNaN(es) || math.IsInf(es, 0) || es == 0 && sum.Sign() != 0 || tail <= 0 || math.IsInf(tail, 0) {
		return bad()
	}
	return T900x165Result{N: n, Alpha: alpha, VaR: sorted[rank-1], ES: es, TailMass: tail}, nil
}
