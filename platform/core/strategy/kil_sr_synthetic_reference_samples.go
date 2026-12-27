package strategy

import (
	"math"
	"math/rand"
)

type KILSR02Sample struct {
	X, Y  float64
	Valid bool
}

type KILSR02Generator struct{ src *rand.Rand }

func NewKILSR02Generator(seed int64) *KILSR02Generator {
	return &KILSR02Generator{src: rand.New(rand.NewSource(seed))}
}

func KILSR02ReferenceFunction(name string) (fn func(float64) (float64, bool), l, u float64) {
	switch name {
	case "poly":
		l, u = -10, 10
		fn = func(x float64) (float64, bool) {
			if x < l || x > u {
				return math.NaN(), false
			}
			return 2*x*x + 3, true
		}
	case "sine":
		l, u = 0, 2*math.Pi
		fn = func(x float64) (float64, bool) {
			if x < l || x > u {
				return math.NaN(), false
			}
			return math.Sin(x), true
		}
	case "rational":
		l, u = -5, 5
		fn = func(x float64) (float64, bool) {
			if x < l || x > u {
				return math.NaN(), false
			}
			return 1 / (1 + math.Exp(-x)), true
		}
	default:
		fn = func(x float64) (float64, bool) { return math.NaN(), false }
		l, u = math.Inf(-1), math.Inf(1)
	}
	return fn, l, u
}

func (g *KILSR02Generator) GenerateSamples(t string, n int, noise bool, ns int64) []KILSR02Sample {
	if n <= 0 {
		return nil
	}
	fn, l, u := KILSR02ReferenceFunction(t)
	var a []KILSR02Sample
	for i := 0; i < n; i++ {
		x := l + float64(i)*(u-l)/float64(n-1)
		v, valid := fn(x)
		if noise && i == 0 {
			nsrc := rand.New(rand.NewSource(ns))
			v += nsrc.NormFloat64() * 0.1
		}
		a = append(a, KILSR02Sample{X: x, Y: v, Valid: valid})
	}
	a = append(a, KILSR02Sample{X: u + 1, Y: math.NaN(), Valid: false})
	return a
}

func KILSR02FilterValid(s []KILSR02Sample) []KILSR02Sample {
	var o []KILSR02Sample
	for _, x := range s {
		if x.Valid {
			o = append(o, x)
		}
	}
	return o
}

func KILSR02FilterInvalid(s []KILSR02Sample) []KILSR02Sample {
	var o []KILSR02Sample
	for _, x := range s {
		if !x.Valid {
			o = append(o, x)
		}
	}
	return o
}

func KILSR02VerifySamples(s []KILSR02Sample, t string) []int {
	fn, _, _ := KILSR02ReferenceFunction(t)
	var f []int
	for i, x := range s {
		if x.Valid {
			e, _ := fn(x.X)
			if math.Abs(e-x.Y) > 1e-6 {
				f = append(f, i)
			}
		}
	}
	return f
}

func KILSR02EqualSlices(a, b []KILSR02Sample) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i].X != b[i].X || a[i].Y != b[i].Y || a[i].Valid != b[i].Valid {
			return false
		}
	}
	return true
}
