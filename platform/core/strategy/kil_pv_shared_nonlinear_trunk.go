package strategy

import (
	"errors"
	"math"
	"math/big"
)

const KILPV03MaxDimension = 128
const KILPV03MaxWeights = 32768

// Pure synthetic reference only; no loss selection, optimizer, mutable training
// state, persistence or external model. Row-major W1[hidden][input],
// Wpol[action][hidden], Wval[hidden], linear policy/value outputs.
type KILPV03Network struct {
	W1         [][]float64
	B1         []float64
	Wpol       [][]float64
	Bpol, Wval []float64
	Bval       float64
}
type KILPV03Gradients struct {
	DW1              [][]float64
	DB1              []float64
	DWpol            [][]float64
	DBpol, DWval, DX []float64
	DBval            float64
}

func kilPV03finite(v float64) bool { return !math.IsNaN(v) && !math.IsInf(v, 0) }
func kilPV03vec(v []float64, n int) bool {
	if len(v) != n {
		return false
	}
	for _, x := range v {
		if !kilPV03finite(x) {
			return false
		}
	}
	return true
}
func kilPV03dims(n *KILPV03Network) (int, int, int, bool) {
	if n == nil {
		return 0, 0, 0, false
	}
	h, o := len(n.W1), len(n.Wpol)
	if h < 1 || h > KILPV03MaxDimension || o < 1 || o > KILPV03MaxDimension {
		return 0, 0, 0, false
	}
	i := len(n.W1[0])
	if i < 1 || i > KILPV03MaxDimension || h*(i+o+1) > KILPV03MaxWeights || !kilPV03vec(n.B1, h) || !kilPV03vec(n.Bpol, o) || !kilPV03vec(n.Wval, h) || !kilPV03finite(n.Bval) {
		return 0, 0, 0, false
	}
	for _, r := range n.W1 {
		if !kilPV03vec(r, i) {
			return 0, 0, 0, false
		}
	}
	for _, r := range n.Wpol {
		if !kilPV03vec(r, h) {
			return 0, 0, 0, false
		}
	}
	return i, h, o, true
}
func kilPV03rat(x float64) *big.Rat { return new(big.Rat).SetFloat64(x) }
func kilPV03display(v *big.Rat) (float64, bool) {
	x, _ := v.Float64()
	return x, kilPV03finite(x) && (x != 0 || v.Sign() == 0)
}

// Exact dyadic accumulation eliminates avoidable float cancellation/overflow.
// Round each exposed/intermediate binary64 value once; reject nonrepresentable
// nonzero results or overflow rather than treating them as zero/Inf.
func kilPV03dot(a, b []float64, bias float64) (float64, bool) {
	r := kilPV03rat(bias)
	for i, x := range a {
		r.Add(r, new(big.Rat).Mul(kilPV03rat(x), kilPV03rat(b[i])))
	}
	return kilPV03display(r)
}
func kilPV03forward(n *KILPV03Network, x []float64) ([]float64, []float64, []float64, float64, error) {
	bad := func() ([]float64, []float64, []float64, float64, error) {
		return nil, nil, nil, 0, errors.New("invalid or unrepresentable KILPV03 synthetic forward")
	}
	i, h, o, ok := kilPV03dims(n)
	if !ok || !kilPV03vec(x, i) {
		return bad()
	}
	z, a, l := make([]float64, h), make([]float64, h), make([]float64, o)
	for j := 0; j < h; j++ {
		if z[j], ok = kilPV03dot(n.W1[j], x, n.B1[j]); !ok {
			return bad()
		}
		a[j] = math.Tanh(z[j])
		if !kilPV03finite(a[j]) {
			return bad()
		}
	}
	for j := 0; j < o; j++ {
		if l[j], ok = kilPV03dot(n.Wpol[j], a, n.Bpol[j]); !ok {
			return bad()
		}
	}
	v, ok := kilPV03dot(n.Wval, a, n.Bval)
	if !ok {
		return bad()
	}
	return z, a, l, v, nil
}
func (n *KILPV03Network) KILPV03Forward(x []float64) ([]float64, float64, error) {
	_, _, l, v, e := kilPV03forward(n, x)
	return l, v, e
}

// dLogit and dValue are caller supplied upstream derivatives, NOT targets.
// illegal[j] true requires exact zero incoming derivative. Value-only mode
// permits an all-illegal mask only with zero policy derivatives. Stable
// sech²(z)=exp(log(4)-2|z|-2log1p(exp(-2|z|))) avoids 1-tanh² saturation.
func kilPV03derivative(z float64) float64 {
	a := math.Abs(z)
	if a < 1 {
		h := math.Tanh(z)
		return 1 - h*h
	}
	if a > 400 {
		return 0
	}
	return math.Exp(math.Log(4) - 2*a - 2*math.Log1p(math.Exp(-2*a)))
}
func (n *KILPV03Network) KILPV03Backward(x []float64, illegal []bool, dLogit []float64, dValue float64) (*KILPV03Gradients, error) {
	bad := func() (*KILPV03Gradients, error) {
		return nil, errors.New("invalid or unrepresentable KILPV03 synthetic gradient")
	}
	i, h, o, ok := kilPV03dims(n)
	if !ok || !kilPV03vec(x, i) || len(illegal) != o || !kilPV03vec(dLogit, o) || !kilPV03finite(dValue) {
		return bad()
	}
	for j, g := range dLogit {
		if illegal[j] && g != 0 {
			return bad()
		}
	}
	z, a, _, _, e := kilPV03forward(n, x)
	if e != nil {
		return bad()
	}
	out := &KILPV03Gradients{DW1: make([][]float64, h), DB1: make([]float64, h), DWpol: make([][]float64, o), DBpol: make([]float64, o), DWval: make([]float64, h), DX: make([]float64, i), DBval: dValue}
	for j := 0; j < o; j++ {
		out.DWpol[j] = make([]float64, h)
		if illegal[j] {
			continue
		}
		out.DBpol[j] = dLogit[j]
		for k := 0; k < h; k++ {
			out.DWpol[j][k], ok = kilPV03display(new(big.Rat).Mul(kilPV03rat(dLogit[j]), kilPV03rat(a[k])))
			if !ok {
				return bad()
			}
		}
	}
	dx := make([]big.Rat, i)
	for k := 0; k < h; k++ {
		out.DWval[k], ok = kilPV03display(new(big.Rat).Mul(kilPV03rat(dValue), kilPV03rat(a[k])))
		if !ok {
			return bad()
		}
		dh := new(big.Rat).Mul(kilPV03rat(dValue), kilPV03rat(n.Wval[k]))
		for j := 0; j < o; j++ {
			if !illegal[j] {
				dh.Add(dh, new(big.Rat).Mul(kilPV03rat(dLogit[j]), kilPV03rat(n.Wpol[j][k])))
			}
		}
		deriv := kilPV03derivative(z[k])
		// A subnormal binary64 local derivative has lost substantial relative
		// precision before rescaling by an arbitrary upstream gradient. Reject
		// a nonzero dh in that range; exact zero dh remains mathematically zero.
		if !kilPV03finite(deriv) || (deriv < math.Float64frombits(0x0010000000000000) && dh.Sign() != 0) {
			return bad()
		}
		dz := new(big.Rat).Mul(dh, kilPV03rat(deriv))
		out.DB1[k], ok = kilPV03display(dz)
		if !ok {
			return bad()
		}
		out.DW1[k] = make([]float64, i)
		for j := 0; j < i; j++ {
			out.DW1[k][j], ok = kilPV03display(new(big.Rat).Mul(dz, kilPV03rat(x[j])))
			if !ok {
				return bad()
			}
			dx[j].Add(&dx[j], new(big.Rat).Mul(dz, kilPV03rat(n.W1[k][j])))
		}
	}
	for j := 0; j < i; j++ {
		out.DX[j], ok = kilPV03display(&dx[j])
		if !ok {
			return bad()
		}
	}
	return out, nil
}
