package strategy

import (
	"errors"
	"fmt"
	"github.com/huliye24/emergenzix/platform/core/domain"
	"math"
	"math/big"
	"strings"
)

// AssetWeight pairs an instrument symbol with its fixed portfolio weight.
// The weight is expressed as a fraction summing to 1.0 across all assets.
// Zero or negative weights are considered invalid.
//
// Example: AssetWeight{Symbol: "BTCUSDT", Weight: 0.6}
//
// The struct is trivial and solely for test purposes.
//
// Owner discretion: this model may be replaced by more sophisticated
// basket management but is kept minimal for proof‑of‑concept.
// The package never logs or persists sensitive data.
// No runtime external calls are made.
//
// AssetWeight represents a static weighted asset in the strategy.
// Tolerance for weight sum validation: 1e‑6.
//
// The struct is exported so tests can instantiate directly.
//
// Author: Codex.
//
// End.
//
// Unit tests in kra_classic_c035_test.go verify expected behaviour.
// Go 1.22 – no special requirements.

type T900x349AssetWeight struct {
	Symbol string
	Weight float64
}

// KraClassicC035 implements the Strategy interface for a fixed‑weight
// multi‑asset basket. It does not generate real decisions but provides
// a deterministic scaffold for offline research tests.
// All exported methods are pure and side‑effect free.

type T900x349KraClassicC035 struct {
	basket []T900x349AssetWeight
}

// NewKraClassicC035 constructs a basket strategy. It validates that
// the sum of weights is close to 1.0 within a tolerance of 1e-6 and
// that two or more distinct assets have finite positive weights. This legacy
// long-only scaffold is not the residual model below. Ordering is preserved.
func T900x349NewKraClassicC035(basket []T900x349AssetWeight) (*T900x349KraClassicC035, error) {
	if len(basket) < 2 || len(basket) > 64 {
		return nil, errors.New("basket must contain two to 64 assets")
	}
	var sum float64
	seen := map[string]bool{}
	for _, aw := range basket {
		if aw.Weight <= 0 || math.IsNaN(aw.Weight) || math.IsInf(aw.Weight, 0) || !c035Token(aw.Symbol) || seen[aw.Symbol] {
			return nil, errors.New("asset weight must be positive")
		}
		seen[aw.Symbol] = true
		sum += aw.Weight
	}
	if math.Abs(sum-1.0) > 1e-6 {
		return nil, errors.New("asset weights must sum to 1.0")
	}
	copyBasket := make([]T900x349AssetWeight, len(basket))
	copy(copyBasket, basket)
	return &T900x349KraClassicC035{basket: copyBasket}, nil
}

// ID returns the strategy identifier.
func (s *T900x349KraClassicC035) ID() string { return "C035" }

// Version returns the strategy version.
func (s *T900x349KraClassicC035) Version() int { return 1 }

// OnBar satisfies the Strategy interface. For an offline research
// prototype we simply return an empty slice of decisions.
func (s *T900x349KraClassicC035) OnBar(ctx Context, bar domain.Bar) []domain.Decision {
	return nil
}

// Basket returns an immutable copy of the configured weights.
func (s *T900x349KraClassicC035) Basket() []T900x349AssetWeight {
	out := make([]T900x349AssetWeight, len(s.basket))
	copy(out, s.basket)
	return out
}

// C035 is an explicitly synthetic residual-stability diagnostic, not a
// formal cointegration significance test or a strategy. Each level is an
// integer micro-log-price (1e-6 natural log), with one common unit. Row
// availability is caller-frozen max actual availability of all constituents.
// NO inference from asynchronous timestamps, forward filling, or trading.
// C035Identity is exact caller provenance, not source authentication.
// Unit must be MICRO_NATURAL_LOG_PRICE for every constituent.
type C035Identity struct{ Scope, Dataset, Source, Version, Unit string }
type C035Protocol struct {
	Scope, Version                                                                 string
	Dataset, Source, Unit                                                          string
	Assets                                                                         []string // target first, then two or more preregistered regressors
	FrozenAt, FirstEvent, Step, LastTrainEvent, TrainCutoff, LastTestEvent, Cutoff int64
	BreakAbsMicroLog                                                               float64 // predeclared absolute residual alert threshold
}
type C035Frame struct {
	EventAt, AvailableAt int64
	Known                bool
	Levels               []int64 // matches frozen asset order
	Identity             C035Identity
	AssetOrder           []string // labels each column in order; must equal frozen roster
	LegAvailableAt       []int64  // actual per-leg arrival, max must equal AvailableAt
}
type C035ResidualSummary struct {
	Expected, Eligible, Unknown, Exceedances int
	Known                                    bool
	Mean, MeanAbsolute, MaxAbsolute          float64
}
type C035Report struct {
	Identity                                                     C035Identity
	Scope, Version, Status, EconomicStatus                       string
	Assets                                                       []string
	FrozenAt, TrainCutoff, LastTrainEvent, LastTestEvent, Cutoff int64
	Train, Test                                                  C035ResidualSummary
	WeightKnown, BreakKnown, BreakObserved                       bool
	Intercept                                                    float64
	Weights                                                      []float64 // signed target hedge coefficients, not portfolio orders
	NetResidualExposure, GrossCoefficientExposure                float64   // algebraic, not market risk
}

func c035Token(v string) bool     { return len(v) > 0 && len(v) <= 128 && strings.TrimSpace(v) == v }
func c035RatInt(v int64) *big.Rat { return new(big.Rat).SetInt64(v) }
func c035Float(v *big.Rat) (float64, bool) {
	x, _ := v.Float64()
	return x, !math.IsNaN(x) && !math.IsInf(x, 0) && (x != 0 || v.Sign() == 0)
}

// Exact small rational normal equation solve. Singular designs return UNKNOWN.
func c035Fit(rows [][]int64, n int) ([]*big.Rat, bool) {
	a := make([][]*big.Rat, n)
	for i := range a {
		a[i] = make([]*big.Rat, n+1)
		for j := range a[i] {
			a[i][j] = new(big.Rat)
		}
	}
	for _, row := range rows {
		v := make([]*big.Rat, n)
		v[0] = c035RatInt(1)
		for j := 1; j < n; j++ {
			v[j] = c035RatInt(row[j])
		}
		y := c035RatInt(row[0])
		for i := 0; i < n; i++ {
			for j := 0; j < n; j++ {
				a[i][j].Add(a[i][j], new(big.Rat).Mul(v[i], v[j]))
			}
			a[i][n].Add(a[i][n], new(big.Rat).Mul(v[i], y))
		}
	}
	for j := 0; j < n; j++ {
		p := j
		for p < n && a[p][j].Sign() == 0 {
			p++
		}
		if p == n {
			return nil, false
		}
		a[j], a[p] = a[p], a[j]
		pivot := new(big.Rat).Set(a[j][j])
		for k := j; k <= n; k++ {
			a[j][k].Quo(a[j][k], pivot)
		}
		for i := 0; i < n; i++ {
			if i == j {
				continue
			}
			factor := new(big.Rat).Set(a[i][j])
			for k := j; k <= n; k++ {
				a[i][k].Sub(a[i][k], new(big.Rat).Mul(factor, a[j][k]))
			}
		}
	}
	out := make([]*big.Rat, n)
	for i := range out {
		out[i] = a[i][n]
	}
	return out, true
}
func c035Summarize(rows [][]int64, expected int, w []*big.Rat, threshold *big.Rat) (C035ResidualSummary, bool) {
	s := C035ResidualSummary{Expected: expected, Eligible: len(rows), Unknown: expected - len(rows)}
	if len(rows) == 0 {
		return s, true
	}
	sum, absSum, max := new(big.Rat), new(big.Rat), new(big.Rat)
	for _, row := range rows {
		r := new(big.Rat).Sub(c035RatInt(row[0]), w[0])
		for i := 1; i < len(w); i++ {
			r.Sub(r, new(big.Rat).Mul(c035RatInt(row[i]), w[i]))
		}
		sum.Add(sum, r)
		ar := new(big.Rat).Abs(r)
		absSum.Add(absSum, ar)
		if ar.Cmp(max) > 0 {
			max.Set(ar)
		}
		if ar.Cmp(threshold) > 0 {
			s.Exceedances++
		}
	}
	count := c035RatInt(int64(len(rows)))
	var ok bool
	s.Mean, ok = c035Float(sum.Quo(sum, count))
	if !ok {
		return s, false
	}
	s.MeanAbsolute, ok = c035Float(absSum.Quo(absSum, count))
	if !ok {
		return s, false
	}
	s.MaxAbsolute, ok = c035Float(max)
	if !ok {
		return s, false
	}
	s.Known = true
	return s, true
}
func EvaluateC035(p C035Protocol, frames []C035Frame) (C035Report, error) {
	var z C035Report
	id := C035Identity{p.Scope, p.Dataset, p.Source, p.Version, p.Unit}
	if !c035Token(p.Dataset) || !c035Token(p.Source) || p.Unit != "MICRO_NATURAL_LOG_PRICE" {
		return z, fmt.Errorf("invalid dataset, source or unit")
	}
	if p.Scope != "SYNTHETIC" || !c035Token(p.Version) || len(p.Assets) < 3 || len(p.Assets) > 8 || p.FrozenAt < 0 || p.FirstEvent <= p.FrozenAt || p.Step <= 0 || p.LastTrainEvent < p.FirstEvent || p.TrainCutoff < p.LastTrainEvent || p.LastTestEvent <= p.TrainCutoff || p.Cutoff < p.LastTestEvent || p.TrainCutoff >= p.LastTestEvent || math.IsNaN(p.BreakAbsMicroLog) || math.IsInf(p.BreakAbsMicroLog, 0) || p.BreakAbsMicroLog <= 0 || p.BreakAbsMicroLog > 1e9 {
		return z, fmt.Errorf("invalid frozen basket/time/threshold")
	}
	seen := map[string]bool{}
	for _, a := range p.Assets {
		if !c035Token(a) || seen[a] {
			return z, fmt.Errorf("invalid asset identity")
		}
		seen[a] = true
	}
	if (p.LastTrainEvent-p.FirstEvent)%p.Step != 0 || (p.LastTestEvent-p.FirstEvent)%p.Step != 0 {
		return z, fmt.Errorf("non-lattice endpoint")
	}
	nAll := (p.LastTestEvent - p.FirstEvent) / p.Step
	nTrain := (p.LastTrainEvent-p.FirstEvent)/p.Step + 1
	if nAll >= 4096 || nTrain < int64(len(p.Assets)+1) || len(frames) > int(nAll+1) || p.TrainCutoff-p.LastTrainEvent >= p.Step {
		return z, fmt.Errorf("invalid budget/split")
	}
	nTest := int(nAll + 1 - nTrain)
	if nTest < 2 {
		return z, fmt.Errorf("insufficient heldout cohort")
	}
	r := C035Report{Identity: id, Scope: p.Scope, Version: p.Version, Assets: append([]string(nil), p.Assets...), FrozenAt: p.FrozenAt, TrainCutoff: p.TrainCutoff, LastTrainEvent: p.LastTrainEvent, LastTestEvent: p.LastTestEvent, Cutoff: p.Cutoff, Status: "UNKNOWN", EconomicStatus: "NOT_EVALUATED_NO_EXECUTION_OR_FILLS", Train: C035ResidualSummary{Expected: int(nTrain), Unknown: int(nTrain)}, Test: C035ResidualSummary{Expected: nTest, Unknown: nTest}}
	train, test := [][]int64{}, [][]int64{}
	var last int64 = -1
	for _, f := range frames {
		if f.EventAt < p.FirstEvent || f.EventAt > p.LastTestEvent || (f.EventAt-p.FirstEvent)%p.Step != 0 || f.EventAt <= last {
			return z, fmt.Errorf("non-lattice, extra or duplicate event")
		}
		last = f.EventAt
		if f.Identity != id || len(f.AssetOrder) != len(p.Assets) {
			return z, fmt.Errorf("mismatched frame identity or roster")
		}
		for i, a := range f.AssetOrder {
			if a != p.Assets[i] {
				return z, fmt.Errorf("mismatched ordered asset roster")
			}
		}
		cutoff := p.Cutoff
		isTrain := f.EventAt <= p.LastTrainEvent
		if isTrain {
			cutoff = p.TrainCutoff
		}
		if !f.Known {
			if f.AvailableAt != 0 || len(f.Levels) != 0 || len(f.LegAvailableAt) != 0 {
				return z, fmt.Errorf("missing frame carries payload or availability")
			}
			continue
		}
		if len(f.LegAvailableAt) != len(p.Assets) {
			return z, fmt.Errorf("missing per-leg actual availability")
		}
		maxAt := int64(0)
		for _, at := range f.LegAvailableAt {
			if at < f.EventAt {
				return z, fmt.Errorf("invalid leg availability")
			}
			if at > maxAt {
				maxAt = at
			}
		}
		if f.AvailableAt != maxAt {
			return z, fmt.Errorf("aggregate availability does not equal latest leg")
		}
		if f.AvailableAt < f.EventAt {
			return z, fmt.Errorf("invalid actual availability")
		}
		if f.AvailableAt > cutoff {
			continue
		}
		if len(f.Levels) != len(p.Assets) {
			return z, fmt.Errorf("wrong asset width")
		}
		for _, v := range f.Levels {
			if v < -1000000000 || v > 1000000000 {
				return z, fmt.Errorf("level exceeds bound")
			}
		}
		if isTrain {
			train = append(train, f.Levels)
		} else {
			test = append(test, f.Levels)
		}
	}
	r.Train.Eligible = len(train)
	r.Train.Unknown = r.Train.Expected - len(train)
	r.Test.Eligible = len(test)
	r.Test.Unknown = r.Test.Expected - len(test)
	if r.Train.Unknown != 0 {
		r.Status = "UNKNOWN_INCOMPLETE_TRAIN"
		return r, nil
	}
	w, ok := c035Fit(train, len(p.Assets))
	if !ok {
		r.Status = "UNKNOWN_SINGULAR_TRAIN"
		return r, nil
	}
	r.Intercept, ok = c035Float(w[0])
	if !ok {
		return z, fmt.Errorf("unrepresentable intercept")
	}
	r.Weights = make([]float64, len(w)-1)
	net, gross := c035RatInt(1), c035RatInt(1)
	for i := 1; i < len(w); i++ {
		v, valid := c035Float(w[i])
		if !valid || math.Abs(v) > 1e6 {
			return z, fmt.Errorf("unrepresentable or unbounded coefficient")
		}
		r.Weights[i-1] = v
		net.Sub(net, w[i])
		gross.Add(gross, new(big.Rat).Abs(w[i]))
	}
	r.NetResidualExposure, ok = c035Float(net)
	if !ok {
		return z, fmt.Errorf("unrepresentable net exposure")
	}
	r.GrossCoefficientExposure, ok = c035Float(gross)
	if !ok {
		return z, fmt.Errorf("unrepresentable gross exposure")
	}
	r.WeightKnown = true
	threshold := new(big.Rat).SetFloat64(p.BreakAbsMicroLog)
	r.Train, ok = c035Summarize(train, r.Train.Expected, w, threshold)
	if !ok {
		return z, fmt.Errorf("unrepresentable train summary")
	}
	r.Test, ok = c035Summarize(test, r.Test.Expected, w, threshold)
	if !ok {
		return z, fmt.Errorf("unrepresentable test summary")
	}
	// A threshold already exceeded in train cannot demonstrate a new break.
	// Any known heldout exceedance remains visible, but an incomplete heldout
	// cannot support a complete classification even when no observed exceedance.
	if r.Train.Exceedances != 0 {
		r.Status = "TRAIN_RELATION_NOT_SUPPORTED"
		return r, nil
	}
	r.BreakObserved = r.Test.Exceedances > 0
	r.BreakKnown = r.Test.Unknown == 0
	if !r.BreakKnown {
		r.Status = "UNKNOWN_INCOMPLETE_HELDOUT"
	} else if r.BreakObserved {
		r.Status = "HELDOUT_RESIDUAL_ALERT"
	} else {
		r.Status = "HELDOUT_NO_RESIDUAL_ALERT"
	}
	return r, nil
}
