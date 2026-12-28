package historical

import (
	"fmt"
	"math"
	"math/big"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

const ME03MaxPrices = 100000
const ME03SyntheticScope = "SYNTHETIC_OFFLINE"

// PathEfficiencyResult retains the legacy values. Known flag distinguishes
// an exactly zero net but non-flat path from undefined zero-length path.
// Up/DownEfficiency are zero when that direction is absent, except flat NaN.
type PathEfficiencyResult struct {
	NetChange, TotalAbsChange, UpEfficiency, DownEfficiency float64
	Flat                                                    bool
	Count, StepCount                                        int
	Direction                                               string
	Efficiency                                              float64
	EfficiencyKnown                                         bool
}

func me03Float(x *big.Rat) (float64, error) {
	v, _ := x.Float64()
	if math.IsNaN(v) || math.IsInf(v, 0) || (v == 0 && x.Sign() != 0) {
		return 0, fmt.Errorf("ME03 arithmetic outside representable range")
	}
	return v, nil
}

// ComputePathEfficiency is an ordinal synthetic helper; no PIT evidence.
// Exact dyadic arithmetic avoids overflow/cancellation and only rounds output.
func ComputePathEfficiency(prices []float64) (*PathEfficiencyResult, error) {
	if len(prices) < 2 || len(prices) > ME03MaxPrices {
		return nil, fmt.Errorf("ME03 price count out of bounds")
	}
	for _, p := range prices {
		if p <= 0 || math.IsNaN(p) || math.IsInf(p, 0) {
			return nil, fmt.Errorf("ME03 price must be finite positive")
		}
	}
	var first, prev, cur, delta, length, net, ratio big.Rat
	first.SetFloat64(prices[0])
	prev.Set(&first)
	for i := 1; i < len(prices); i++ {
		cur.SetFloat64(prices[i])
		delta.Sub(&cur, &prev)
		delta.Abs(&delta)
		length.Add(&length, &delta)
		prev.Set(&cur)
	}
	net.Sub(&prev, &first)
	a, e := me03Float(&net)
	if e != nil {
		return nil, e
	}
	b, e := me03Float(&length)
	if e != nil {
		return nil, e
	}
	r := &PathEfficiencyResult{NetChange: a, TotalAbsChange: b, Count: len(prices), StepCount: len(prices) - 1, Direction: "ROUNDTRIP"}
	if length.Sign() == 0 {
		r.Flat = true
		r.Direction = "FLAT"
		r.Efficiency = math.NaN()
		r.UpEfficiency = math.NaN()
		r.DownEfficiency = math.NaN()
		return r, nil
	}
	ratio.Abs(&net)
	ratio.Quo(&ratio, &length)
	v, e := me03Float(&ratio)
	if e != nil || v < 0 || v > 1 {
		return nil, fmt.Errorf("ME03 invalid efficiency arithmetic")
	}
	r.Efficiency = v
	r.EfficiencyKnown = true
	if net.Sign() > 0 {
		r.Direction = "UP"
		r.UpEfficiency = v
	} else if net.Sign() < 0 {
		r.Direction = "DOWN"
		r.DownEfficiency = v
	}
	return r, nil
}

// ME03Plan freezes one source-specific complete closed-price window.
type ME03Plan struct {
	Scope, Source, DatasetVersion, Asset, PriceUnit string
	FrozenAt, FirstClose, Cutoff                    time.Time
	Step                                            time.Duration
	ExpectedPrices                                  int
}
type ME03Observation struct {
	Scope, Source, DatasetVersion, Asset, PriceUnit string
	CloseAt, AvailableAt                            time.Time
	Known                                           bool
	Price                                           float64
}
type ME03Report struct {
	Plan                                                                  ME03Plan
	Status                                                                string
	ExpectedPrices, ValidPrices, MissingPrices, ExpectedSteps, ValidSteps int
	UpWindows, DownWindows, FlatWindows, RoundtripWindows                 int
	Result                                                                *PathEfficiencyResult
}

func me03ID(s string) bool {
	return len(s) > 0 && len(s) <= 128 && utf8.ValidString(s) && strings.TrimSpace(s) == s && strings.IndexFunc(s, unicode.IsControl) < 0
}
func me03UTC(t time.Time) bool {
	return !t.IsZero() && t.Location() == time.UTC && time.Unix(0, t.UnixNano()).UTC().Equal(t)
}

// AuditME03PathEfficiency explicitly distinguishes missing (UNKNOWN) from
// invalid identity/time and future payload (error). Full fixed window only;
// no bridging, filling, execution, signal or actual market qualification.
func AuditME03PathEfficiency(p ME03Plan, rows []ME03Observation) (ME03Report, error) {
	zero := ME03Report{Status: "INVALID"}
	if p.Scope != ME03SyntheticScope || !me03ID(p.Source) || !me03ID(p.DatasetVersion) || !me03ID(p.Asset) || !me03ID(p.PriceUnit) || !me03UTC(p.FrozenAt) || !me03UTC(p.FirstClose) || !me03UTC(p.Cutoff) || p.Step <= 0 || p.ExpectedPrices < 2 || p.ExpectedPrices > ME03MaxPrices || len(rows) > p.ExpectedPrices || p.FirstClose.Sub(p.FrozenAt) < p.Step || int64(p.ExpectedPrices-1) > math.MaxInt64/int64(p.Step) {
		return zero, fmt.Errorf("ME03 invalid frozen window")
	}
	span := time.Duration(p.ExpectedPrices-1) * p.Step
	final := p.FirstClose.Add(span)
	if !me03UTC(final) || !final.After(p.FirstClose) || final.Sub(p.FirstClose) != span || final.After(p.Cutoff) {
		return zero, fmt.Errorf("ME03 cutoff/window invalid")
	}
	out := ME03Report{Plan: p, Status: "UNKNOWN", ExpectedPrices: p.ExpectedPrices, ExpectedSteps: p.ExpectedPrices - 1}
	prices := make([]float64, p.ExpectedPrices)
	known := make([]bool, p.ExpectedPrices)
	prev := -1
	for _, r := range rows {
		if r.Scope != p.Scope || r.Source != p.Source || r.DatasetVersion != p.DatasetVersion || r.Asset != p.Asset || r.PriceUnit != p.PriceUnit || !me03UTC(r.CloseAt) || r.CloseAt.Before(p.FirstClose) || r.CloseAt.After(final) {
			return zero, fmt.Errorf("ME03 scope or window mismatch")
		}
		d := r.CloseAt.Sub(p.FirstClose)
		if d%p.Step != 0 {
			return zero, fmt.Errorf("ME03 off-grid close")
		}
		i := int(d / p.Step)
		if i <= prev || i >= p.ExpectedPrices {
			return zero, fmt.Errorf("ME03 repeated or unordered close")
		}
		prev = i
		if !r.Known {
			if !r.AvailableAt.IsZero() || r.Price != 0 {
				return zero, fmt.Errorf("ME03 missing payload")
			}
			continue
		}
		if !me03UTC(r.AvailableAt) || r.AvailableAt.Before(r.CloseAt) || r.AvailableAt.After(p.Cutoff) || r.Price <= 0 || math.IsNaN(r.Price) || math.IsInf(r.Price, 0) {
			return zero, fmt.Errorf("ME03 invalid or future observation")
		}
		known[i] = true
		prices[i] = r.Price
		out.ValidPrices++
	}
	out.MissingPrices = p.ExpectedPrices - out.ValidPrices
	for i := 1; i < len(known); i++ {
		if known[i-1] && known[i] {
			out.ValidSteps++
		}
	}
	if out.MissingPrices != 0 {
		return out, nil
	}
	result, e := ComputePathEfficiency(prices)
	if e != nil {
		return zero, e
	}
	out.Result = result
	switch result.Direction {
	case "UP":
		out.UpWindows = 1
	case "DOWN":
		out.DownWindows = 1
	case "FLAT":
		out.FlatWindows = 1
	case "ROUNDTRIP":
		out.RoundtripWindows = 1
	}
	if result.EfficiencyKnown {
		out.Status = "COMPLETE_SYNTHETIC_PATH"
	} else {
		out.Status = "UNKNOWN_FLAT_PATH"
	}
	return out, nil
}
