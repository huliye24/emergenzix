package historical

import (
	"math"
	"reflect"
	"testing"
)

func me06Fixture() (ResidualPlan, []ResidualPair) {
	a := ME06Market{"ETH", "ETHUSDT", "sim", "src-e", "d1", "NONLEVERAGED_DECIMAL_RETURN"}
	b := ME06Market{"BTC", "BTCUSDT", "sim", "src-b", "d2", "NONLEVERAGED_DECIMAL_RETURN"}
	p := ResidualPlan{Scope: "SYNTHETIC_OFFLINE", Asset: a, BTC: b, Beta: ME06Beta{a, b, "train", "beta", 1, 3, 4, -2}, FrozenAt: 4, Start: 5, Step: 10, Cutoff: 40, MaxAvailabilityDelay: 2, Expected: 3, Extreme: .25}
	var r []ResidualPair
	for i, x := range []float64{-.5, .5, .25} {
		s := p.Start + int64(i)*p.Step
		e := s + p.Step
		r = append(r, ResidualPair{"train", "beta", s, ME06Leg{a, s, e, e, true, x}, ME06Leg{b, s, e, e, true, []float64{.25, -.125, -.5}[i]}})
	}
	return p, r
}
func TestME06ResidualExactReference(t *testing.T) {
	p, r := me06Fixture()
	before := append([]ResidualPair(nil), r...)
	q, ok := AssetResiduals(p, r)
	// residual [0,+.25,-.75], mean -1/6, raw RMS sqrt(.5625/3), residual RMS sqrt(.625/3).
	if !ok || !q.Defined || q.Valid != 3 || q.Zero != 1 || q.Positive != 1 || q.Negative != 1 || q.Extreme != 2 || q.ExtremePositive != 1 || q.ExtremeNegative != 1 || q.PositiveMean != .25 || q.NegativeMeanAbs != .75 || q.Mean != -1.0/6 || math.Abs(q.RawRMS-math.Sqrt(.5625/3)) > 1e-15 || math.Abs(q.ResidualRMS-math.Sqrt(.625/3)) > 1e-15 || q.BTCUpResidualMean != 0 || q.BTCDownResidualMean != -.25 || !reflect.DeepEqual(before, r) {
		t.Fatal(q)
	}
}
func TestME06MissingLateStaleAndBaseline(t *testing.T) {
	p, r := me06Fixture()
	r = r[:2]
	r[0].BTC.AvailableAt += 3
	r[1].Asset.AvailableAt = p.Cutoff + 1
	r[1].Asset.Return = math.NaN()
	q, ok := AssetResiduals(p, r)
	if !ok || q.Valid != 0 || q.Defined || q.MatchedSummaryKnown || q.MissingRows != 1 || q.StaleBTC != 1 || q.LateAsset != 1 || q.Unmatched != 3 {
		t.Fatal(q)
	}
	p, r = me06Fixture()
	r[1].BTC.Known = false
	r[1].BTC.AvailableAt = 0
	r[1].BTC.Return = 0
	q, ok = AssetResiduals(p, r)
	if !ok || q.Defined || !q.MatchedSummaryKnown || q.Valid != 2 || q.MissingBTC != 1 {
		t.Fatal(q)
	}
	p, r = me06Fixture()
	p.Asset = p.BTC
	p.Beta.Asset = p.BTC
	p.Beta.Value = 0
	for i := range r {
		r[i].Asset = r[i].BTC
	}
	q, ok = AssetResiduals(p, r)
	if !ok || !q.Defined || q.Mode != "BTC_UNHEDGED_SELF_BASELINE" || q.RawRMS != q.ResidualRMS {
		t.Fatal(q)
	}
	r[0].Asset.Return = .1
	if q, ok = AssetResiduals(p, r); ok {
		t.Fatal("inconsistent self BTC", q)
	}
}
func TestME06TinyAndInvalid(t *testing.T) {
	p, r := me06Fixture()
	p.Beta.Value = 0
	for i := range r {
		r[i].Asset.Return = math.SmallestNonzeroFloat64
	}
	q, ok := AssetResiduals(p, r)
	if !ok || q.RawRMS != math.SmallestNonzeroFloat64 || q.ResidualRMS != math.SmallestNonzeroFloat64 || q.Positive != 3 || q.Mean != math.SmallestNonzeroFloat64 {
		t.Fatal(q)
	}
	for name, f := range map[string]func(*ResidualPlan, []ResidualPair){"wrong version": func(p *ResidualPlan, r []ResidualPair) { r[0].BetaVersion = "other" }, "train leaked": func(p *ResidualPlan, r []ResidualPair) { p.Beta.TrainEnd = 6 }, "wrong source": func(p *ResidualPlan, r []ResidualPair) { r[0].BTC.Market.Source = "other" }, "time offset": func(p *ResidualPlan, r []ResidualPair) { r[0].BTC.End++ }, "invalid return": func(p *ResidualPlan, r []ResidualPair) { r[0].Asset.Return = -1.01 }, "overflow": func(p *ResidualPlan, r []ResidualPair) { p.Beta.Value = math.MaxFloat64; r[0].BTC.Return = 2 }, "duplicate": func(p *ResidualPlan, r []ResidualPair) { r[1] = r[0] }, "NaN": func(p *ResidualPlan, r []ResidualPair) { r[0].Asset.Return = math.NaN() }, "future beta": func(p *ResidualPlan, r []ResidualPair) { p.Beta.AvailableAt = p.FrozenAt + 1 }, "wrong market": func(p *ResidualPlan, r []ResidualPair) { p.BTC.Asset = "ETH" }, "sealed": func(p *ResidualPlan, r []ResidualPair) { p.Scope = "SEALED" }} {
		t.Run(name, func(t *testing.T) {
			p, r := me06Fixture()
			f(&p, r)
			q, ok := AssetResiduals(p, r)
			if ok || q.Status != "INVALID" {
				t.Fatal(q)
			}
		})
	}
}
