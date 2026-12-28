package historical

import (
	"errors"
	"math"
	"math/big"
)

type T900x169CUSUMResult struct {
	Crossing  bool
	Index     int
	Direction int
	CPlus     float64
	CMinus    float64
	// Scores contains rounded (CPlus,CMinus) pairs for the consumed prefix.
	Scores []float64
}

// T900x169CUSUMSample represents a quote-free synthetic observation at a
// nonnegative UTC epoch tick. All At values must use the same time unit.
type T900x169CUSUMSample struct {
	At    int64
	Value float64
}

// T900x169CUSUMDetect is a two-sided fixed-reference tabular CUSUM diagnostic.
// The caller supplies one finite observation per consecutive equally spaced
// slot; this ordinal API has no time metadata. It stops at the first threshold
// crossing and never consults later observations. For explicit time validation
// use T900x169CUSUMDetectTimed. If both sides cross, the larger score wins,
// with positive taking an exact tie. Scores are rounded for display; crossing
// and direction use exact arithmetic. Any exact derived intermediate outside
// the finite binary64 range is rejected before clipping or display.
func T900x169CUSUMDetect(observations []float64, mu, allowance, threshold float64) (T900x169CUSUMResult, error) {
	return t900x169CUSUM(len(observations), func(i int) (float64, error) {
		return observations[i], nil
	}, mu, allowance, threshold)
}

// T900x169CUSUMDetectTimed additionally rejects non-increasing times and
// nonuniform gaps in the consumed prefix. The first two consumed timestamps
// establish its spacing; no missing slots are interpolated. Future rows are not
// validated after crossing. As with the ordinal API, Index is zero-based.
func T900x169CUSUMDetectTimed(observations []T900x169CUSUMSample, mu, allowance, threshold float64) (T900x169CUSUMResult, error) {
	return t900x169CUSUM(len(observations), func(i int) (float64, error) {
		s := observations[i]
		if s.At < 0 || (i > 0 && s.At <= observations[i-1].At) ||
			(i > 1 && s.At-observations[i-1].At != observations[1].At-observations[0].At) {
			return 0, errors.New("invalid or nonuniform CUSUM timestamp")
		}
		return s.Value, nil
	}, mu, allowance, threshold)
}

func t900x169CUSUM(n int, sample func(int) (float64, error), mu, allowance, threshold float64) (T900x169CUSUMResult, error) {
	out := T900x169CUSUMResult{Index: -1}
	finite := func(v float64) bool { return !math.IsNaN(v) && !math.IsInf(v, 0) }
	if n == 0 || n > 1000000 || !finite(mu) || !finite(allowance) || !finite(threshold) ||
		allowance < 0 || threshold <= 0 {
		return out, errors.New("invalid CUSUM parameters")
	}
	// The integer unit is 2^-1074, the smallest positive binary64. All
	// finite binary64 observations and exact sums/differences are integer
	// multiples of this unit. The range gate keeps scores at <=2098 bits,
	// with temporary sum/difference at most one extra bit. This avoids
	// arbitrary rational normalization on every observation.
	var muExact, allowanceExact, thresholdExact, maxFinite big.Int
	t900x169ExactUnits(&muExact, mu)
	t900x169ExactUnits(&allowanceExact, allowance)
	t900x169ExactUnits(&thresholdExact, threshold)
	t900x169ExactUnits(&maxFinite, math.MaxFloat64)
	inRange := func(v *big.Int) bool {
		// Reject any exact intermediate outside the finite binary64 range,
		// even when clipping or rounding could otherwise hide that overflow.
		return v.CmpAbs(&maxFinite) <= 0
	}
	var cplus, cminus, value, delta, up, down, p, m big.Int
	// Precision covers every valid scaled integer exactly; only Float64
	// rounds. Reuse the scratch value instead of allocating per display.
	display := new(big.Float).SetPrec(2098).SetMode(big.ToNearestEven)
	for i := 0; i < n; i++ {
		x, err := sample(i)
		if err != nil {
			return out, err
		}
		if !finite(x) {
			return out, errors.New("non-finite observation")
		}
		t900x169ExactUnits(&value, x)
		delta.Sub(&value, &muExact)
		if !inRange(&delta) {
			return out, errors.New("CUSUM arithmetic overflow")
		}
		up.Sub(&delta, &allowanceExact)
		down.Neg(&delta)
		down.Sub(&down, &allowanceExact)
		if !inRange(&up) || !inRange(&down) {
			return out, errors.New("CUSUM arithmetic overflow")
		}
		p.Add(&cplus, &up)
		m.Add(&cminus, &down)
		if !inRange(&p) || !inRange(&m) {
			return out, errors.New("CUSUM arithmetic overflow")
		}
		if p.Sign() < 0 {
			cplus.SetInt64(0)
		} else {
			cplus.Set(&p)
		}
		if m.Sign() < 0 {
			cminus.SetInt64(0)
		} else {
			cminus.Set(&m)
		}

		// Rounded public values are for display only. In particular a
		// displayed score can equal the threshold before exact crossing.
		out.CPlus = t900x169DisplayUnits(display, &cplus)
		out.CMinus = t900x169DisplayUnits(display, &cminus)
		out.Scores = append(out.Scores, out.CPlus, out.CMinus)
		pos, neg := cplus.Cmp(&thresholdExact) >= 0, cminus.Cmp(&thresholdExact) >= 0
		if pos || neg {
			out.Crossing = true
			out.Index = i
			if pos && (!neg || cplus.Cmp(&cminus) >= 0) {
				out.Direction = 1
			} else {
				out.Direction = -1
			}
			return out, nil
		}
	}
	return out, nil
}

// t900x169ExactUnits represents a checked finite float64 exactly in units of
// 2^-1074. Normal values have a hidden leading bit and an exponent-1 shift;
// subnormal values already carry the integer number of units in the fraction.
func t900x169ExactUnits(dst *big.Int, x float64) {
	bits := math.Float64bits(x)
	exponent := (bits >> 52) & 0x7ff
	mantissa := bits & ((uint64(1) << 52) - 1)
	if exponent != 0 {
		mantissa |= uint64(1) << 52
	}
	dst.SetUint64(mantissa)
	if exponent > 1 {
		dst.Lsh(dst, uint(exponent-1))
	}
	if bits>>63 != 0 {
		dst.Neg(dst)
	}
}

func t900x169DisplayUnits(scratch *big.Float, v *big.Int) float64 {
	if v.Sign() == 0 {
		return 0
	}
	// At 2098 bits of precision, SetInt and the power-of-two scale are exact.
	// Float64 then performs a single round-to-nearest conversion.
	scratch.SetInt(v)
	scratch.SetMantExp(scratch, -1074)
	x, _ := scratch.Float64()
	return x
}
