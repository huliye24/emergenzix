package strategy

import (
	"errors"
	"math"
	"math/big"
	"strings"
)

const T900x340MaxBars = 10000
const T900x340MaxWork = 1000000
const T900x340MaxRationalBits = 16384

// Candlestick contains base-volume and positive quote/base prices.
type T900x340Candlestick struct{ High, Low, Close, Volume float64 }

// Plan binds a complete frozen ordinal slot grid to one asset, data version and units.
// Asset is the bare base asset, e.g. BTC; VolumeUnit must be that asset and
// PriceUnit must be quote/base, e.g. USD/BTC. All timestamps, Step and
// Cutoff are nonnegative UTC milliseconds; no other time unit is accepted.
type T900x340Plan struct {
	Asset, Version, Source, PriceUnit, VolumeUnit, TimeUnit string
	Start, Step, Cutoff                                     int64
	Expected, Period                                        int
}
type T900x340Sample struct {
	Asset, Version, Source, PriceUnit, VolumeUnit string
	At, Available                                 int64
	Known                                         bool
	Candle                                        T900x340Candlestick
}
type T900x340Window struct {
	EndAt, DecisionAt                                   int64
	Expected, Valid, PositiveVolume, Missing, ZeroRange int
	Value                                               float64
	Status                                              string
}
type T900x340Report struct {
	Expected, Observed, Missing int
	Windows                     []T900x340Window
	Status                      string
	// This is a descriptive indicator, not execution or P&L.
	Execution, Costs, Empirical string
}

func t900x340Finite(v float64) bool { return !math.IsNaN(v) && !math.IsInf(v, 0) }
func t900x340Units(asset, price, volume string) bool {
	if !t900x340Label(asset) || volume != asset {
		return false
	}
	q, b, ok := strings.Cut(price, "/")
	return ok && b == asset && q != asset && t900x340Label(q) && !strings.Contains(q, "/") && !strings.Contains(asset, "/")
}
func t900x340Label(s string) bool { return len(s) > 0 && len(s) <= 128 && strings.TrimSpace(s) == s }
func t900x340Validate(c T900x340Candlestick) bool {
	return t900x340Finite(c.High) && t900x340Finite(c.Low) && t900x340Finite(c.Close) && t900x340Finite(c.Volume) &&
		c.Low > 0 && c.High >= c.Low && c.Close >= c.Low && c.Close <= c.High && c.Volume >= 0
}
func t900x340Budget(n, p int) bool {
	return p > 0 && p <= T900x340MaxBars && n <= T900x340MaxBars && (n < p || n-p+1 <= T900x340MaxWork/p)
}

type t900x340Observation struct {
	known     bool
	candle    T900x340Candlestick
	available int64
}

// CMF = sum(((C-L)-(H-C))/(H-L)*V)/sum(V).
// Exact zero range is undefined if it carries positive volume: do not impute zero.
// A known zero-volume row has no influence (including a zero-range row).
func t900x340Window(rows []t900x340Observation) T900x340Window {
	w := T900x340Window{Expected: len(rows), Status: "UNKNOWN"}
	maxVol := 0.0
	for _, r := range rows {
		if !r.known {
			w.Missing++
			continue
		}
		w.Valid++
		c := r.candle
		if c.High == c.Low {
			w.ZeroRange++
		}
		if c.Volume > 0 {
			w.PositiveVolume++
			if c.Volume > maxVol {
				maxVol = c.Volume
			}
		}
	}
	if w.Missing != 0 || maxVol == 0 {
		return w
	}
	// Exact rational binary64 inputs avoid small differences/products rounding
	// away before the volume-weighted division. Bound rational sizes; a window
	// exceeding the budget remains UNKNOWN instead of yielding a partial score.
	var num, den, hi, lo, cl, vol, left, right, span, mult, weighted big.Rat
	bounded := func(x *big.Rat) bool {
		return x.Num().BitLen() <= T900x340MaxRationalBits && x.Denom().BitLen() <= T900x340MaxRationalBits
	}
	for _, r := range rows {
		c := r.candle
		if c.Volume == 0 {
			continue
		}
		if c.High == c.Low {
			return w
		}
		hi.SetFloat64(c.High)
		lo.SetFloat64(c.Low)
		cl.SetFloat64(c.Close)
		vol.SetFloat64(c.Volume)
		left.Sub(&cl, &lo)
		right.Sub(&hi, &cl)
		span.Sub(&hi, &lo)
		mult.Sub(&left, &right)
		mult.Quo(&mult, &span)
		weighted.Mul(&mult, &vol)
		num.Add(&num, &weighted)
		den.Add(&den, &vol)
		if !bounded(&num) || !bounded(&den) {
			return w
		}
	}
	if den.Sign() <= 0 {
		return w
	}
	mult.Quo(&num, &den)
	if !bounded(&mult) {
		return w
	}
	val, _ := mult.Float64()
	// Do not fabricate neutral when a nonzero exact score is too small to
	// represent, otherwise perform one correctly rounded binary64 conversion.
	if !t900x340Finite(val) || math.Abs(val) > 1 || (val == 0 && mult.Sign() != 0) {
		return w
	}
	w.Value = val
	w.Status = "OK"
	return w
}

// T900x340AuditCMF consumes only closed and available synthetic samples from a
// frozen grid, never retrieves data or emits decisions. Missing slots remain
// UNKNOWN; wrong scope, late values, duplicates and malformed rows are INVALID.
func T900x340AuditCMF(plan T900x340Plan, in []T900x340Sample) (T900x340Report, error) {
	bad := T900x340Report{Status: "INVALID", Execution: "NOT_EVALUATED", Costs: "NOT_EVALUATED", Empirical: "HOLD"}
	if !t900x340Label(plan.Asset) || !t900x340Label(plan.Version) || !t900x340Label(plan.Source) || !t900x340Units(plan.Asset, plan.PriceUnit, plan.VolumeUnit) || plan.TimeUnit != "UTC-ms" || plan.Start < 0 || plan.Step <= 0 || plan.Cutoff < plan.Start || plan.Expected <= 0 || !t900x340Budget(plan.Expected, plan.Period) || len(in) > plan.Expected || (plan.Cutoff-plan.Start)/plan.Step != int64(plan.Expected-1) {
		return bad, errors.New("invalid frozen CMF plan")
	}
	rows := make([]t900x340Observation, plan.Expected)
	prev := -1
	known := 0
	for _, s := range in {
		if s.Asset != plan.Asset || s.Version != plan.Version || s.Source != plan.Source || s.PriceUnit != plan.PriceUnit || s.VolumeUnit != plan.VolumeUnit || s.At < plan.Start || s.At > plan.Cutoff || (s.At-plan.Start)%plan.Step != 0 {
			return bad, errors.New("CMF scope or grid mismatch")
		}
		i := int((s.At - plan.Start) / plan.Step)
		if i <= prev || i >= plan.Expected {
			return bad, errors.New("duplicate or unsorted CMF row")
		}
		prev = i
		if !s.Known {
			if s.Available != 0 || s.Candle != (T900x340Candlestick{}) {
				return bad, errors.New("unknown row has payload")
			}
			continue
		}
		if s.Available < s.At || s.Available > plan.Cutoff || s.Available-s.At >= plan.Step || !t900x340Validate(s.Candle) {
			return bad, errors.New("invalid or late CMF row")
		}
		rows[i] = t900x340Observation{true, s.Candle, s.Available}
		known++
	}
	out := T900x340Report{Expected: plan.Expected, Observed: known, Missing: plan.Expected - known, Status: "OK", Execution: "NOT_EVALUATED", Costs: "NOT_EVALUATED", Empirical: "HOLD"}
	if plan.Expected < plan.Period {
		out.Status = "UNKNOWN"
		return out, nil
	}
	for i := plan.Period - 1; i < len(rows); i++ {
		w := t900x340Window(rows[i-plan.Period+1 : i+1])
		w.EndAt = plan.Start + int64(i)*plan.Step
		w.DecisionAt = w.EndAt
		if rows[i].known && rows[i].available > w.DecisionAt {
			w.DecisionAt = rows[i].available
		}
		// Every source observation must actually be available at this window's
		// evaluation. Closed-time-only ordinal windows are evaluated at the end of
		// their slot (EndAt+Step, exclusive), and samples are bound to that slot.
		if w.Status != "OK" {
			out.Status = "UNKNOWN"
		}
		out.Windows = append(out.Windows, w)
	}
	return out, nil
}

// T900x340ChaikinMoneyFlow is a legacy ordinal synthetic indicator helper.
// It has no PIT metadata and cannot be admitted as empirical evidence.
// Undefined windows are NaN, not fabricated neutral values.
func T900x340ChaikinMoneyFlow(c []T900x340Candlestick, p int) ([]float64, error) {
	if !t900x340Budget(len(c), p) {
		return nil, errors.New("invalid CMF period or work budget")
	}
	rows := make([]t900x340Observation, len(c))
	for i, x := range c {
		if !t900x340Validate(x) {
			return nil, errors.New("invalid CMF candle")
		}
		rows[i] = t900x340Observation{known: true, candle: x}
	}
	out := make([]float64, 0)
	for i := p - 1; i < len(rows); i++ {
		w := t900x340Window(rows[i-p+1 : i+1])
		if w.Status == "OK" {
			out = append(out, w.Value)
		} else {
			out = append(out, math.NaN())
		}
	}
	return out, nil
}
