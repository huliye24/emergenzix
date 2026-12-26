package historical

import (
	"errors"
	"math"
	"sort"
)

type RobustMAD struct {
	Median, MAD, NormalScale float64
	N                        int
	Degenerate               bool
}

func MedianMAD(x []float64) (RobustMAD, error) {
	var z RobustMAD
	bad := errors.New("invalid sample or derived scale")
	if len(x) == 0 || len(x) > 100000 {
		return z, bad
	}
	a := append([]float64(nil), x...)
	for _, v := range a {
		if math.IsInf(v, 0) || math.IsNaN(v) {
			return z, bad
		}
	}
	median := func() float64 {
		sort.Float64s(a)
		i := len(a) / 2
		if len(a)%2 != 0 {
			return a[i]
		}
		l, h := a[i-1], a[i]
		if math.Signbit(l) != math.Signbit(h) {
			return (l + h) / 2
		}
		return l + (h-l)/2
	}
	m := median()
	for i, v := range a {
		a[i] = math.Abs(v - m)
		if math.IsInf(a[i], 0) {
			return z, bad
		}
	}
	d := median()
	s := d * 1.4826
	if math.IsInf(s, 0) {
		return z, bad
	}
	return RobustMAD{m, d, s, len(a), d == 0}, nil
}
