package strategy

import (
	"math"
	"reflect"
	"testing"
)

func KILDIV02Fixture() (KILDIV02Plan, []KILDIV02Evidence) {
	id := KILDIV02Identity{"SYNTHETIC", "fixture", "1", "src", 1}
	p := KILDIV02Plan{Identity: id, FrozenAt: 1, Cutoff: 100}
	ev := []KILDIV02Evidence{}
	for i, regime := range []string{"bull", "bear", "POOLED", "empty"} {
		c := KILDIV02CellPlan{KILDIV02Key{"A", "B", "group", regime}, "support-" + regime, "TIME_SERIES", 10, 20, 10, 3, 1}
		p.Cells = append(p.Cells, c)
		if i < 3 {
			ev = append(ev, KILDIV02Evidence{id, c, 21, 10, nil, true, true, []float64{.99, -.99, .02}[i]})
		}
	}
	return p, ev
}
func TestKILDIV02SignedRegimeAndPooled(t *testing.T) {
	p, e := KILDIV02Fixture()
	r, err := KILDIV02Summarize(p, e)
	if err != nil || r.Known != 3 || r.Unknown != 1 || !r.Groups[0].SignReversal || !r.Groups[0].SignReversalKnown || r.Groups[0].SignReversalStatus != "OBSERVED_SUPPORTED_REVERSAL" || r.Groups[0].WorstAbsolute != .99 || r.Groups[0].WorstRegime != "bear" || r.Groups[0].PooledSigned != .02 || r.Groups[0].SupportedRegimes != 2 {
		t.Fatal(r, err)
	}
	q, err := KILDIV02Summarize(p, []KILDIV02Evidence{e[2], e[1], e[0]})
	if err != nil || !reflect.DeepEqual(r, q) {
		t.Fatal(q, err)
	}
	// Invert both signed regimes; absolute redundancy unchanged, signed worst reverses.
	e[0].SignedCorrelation = -.99
	e[1].SignedCorrelation = .99
	q, err = KILDIV02Summarize(p, e)
	if err != nil || q.Groups[0].WorstAbsolute != .99 || q.Groups[0].WorstSigned != .99 || !q.Groups[0].SignReversal {
		t.Fatal(q, err)
	}
}
func TestKILDIV02DegeneracyAndInvalid(t *testing.T) {
	p, e := KILDIV02Fixture()
	p.Cells[0].SampleKind = "CROSS_SECTION"
	p.Cells[0].Assets = 2
	p.Cells[0].Expected = 2
	e[0].Cell = p.Cells[0]
	e[0].Observed = 2
	e[0].ObservedAssetIDs = []string{"BTC", "ETH"}
	r, err := KILDIV02Summarize(p, e)
	if err != nil || r.Known != 2 || r.Unknown != 2 || r.Groups[0].SignReversal || r.Groups[0].SignReversalKnown {
		t.Fatal(r, err)
	}
	p, e = KILDIV02Fixture()
	e[0].AvailableAt = 101
	e[0].SignedCorrelation = math.NaN()
	r, err = KILDIV02Summarize(p, e)
	if err != nil || r.Known != 2 {
		t.Fatal(r, err)
	}
	for _, mut := range []func(*KILDIV02Plan, []KILDIV02Evidence){func(p *KILDIV02Plan, e []KILDIV02Evidence) { p.Cells[0].Key.FactorB = "A" }, func(p *KILDIV02Plan, e []KILDIV02Evidence) { e[0].Cell.SupportManifest = "other" }, func(p *KILDIV02Plan, e []KILDIV02Evidence) { e[0].SignedCorrelation = 1.01 }, func(p *KILDIV02Plan, e []KILDIV02Evidence) { e[0].AvailableAt = 20 }, func(p *KILDIV02Plan, e []KILDIV02Evidence) { e[0].Observed = 11 }} {
		p, e = KILDIV02Fixture()
		mut(&p, e)
		if r, err = KILDIV02Summarize(p, e); err == nil {
			t.Fatal(r)
		}
	}
	p, e = KILDIV02Fixture()
	e[0].VarianceOK = false
	e[0].CorrelationKnown = false
	e[0].SignedCorrelation = 0
	e[1].Observed = 2
	e[1].CorrelationKnown = false
	e[1].SignedCorrelation = 0
	r, err = KILDIV02Summarize(p, e)
	if err != nil || r.Known != 1 || r.Groups[0].WorstKnown {
		t.Fatal(r, err)
	}
}

func TestKILDIV02TruthfulSparsePlan(t *testing.T) {
	p, e := KILDIV02Fixture()
	p.Cells[0].SampleKind = "CROSS_SECTION"
	p.Cells[0].Assets = 2
	p.Cells[0].Expected = 2
	p.Cells[0].Minimum = 3
	e[0].Cell = p.Cells[0]
	e[0].Observed = 2
	e[0].ObservedAssetIDs = []string{"BTC", "ETH"}
	e[0].CorrelationKnown = false
	e[0].SignedCorrelation = 0
	r, err := KILDIV02Summarize(p, e)
	if err != nil || r.Known != 2 || r.Unknown != 2 || r.Groups[0].SignReversalKnown || r.Groups[0].SignReversalStatus != "UNKNOWN_INCOMPLETE_REGIMES" {
		t.Fatal(r, err)
	}
	e[0].ObservedAssetIDs = []string{"BTC", "BTC"}
	if r, err = KILDIV02Summarize(p, e); err == nil {
		t.Fatal(r)
	}
	e[0].ObservedAssetIDs = []string{"BTC", "ETH", "X"}
	e[0].Observed = 3
	if r, err = KILDIV02Summarize(p, e); err == nil {
		t.Fatal(r)
	}
	p.Cells[0].Expected = 0
	e = e[1:]
	if r, err = KILDIV02Summarize(p, e); err != nil || r.Unknown != 2 {
		t.Fatal(r, err)
	}
}
