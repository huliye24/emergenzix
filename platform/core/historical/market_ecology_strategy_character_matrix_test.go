package historical

import (
	"fmt"
	"math"
	"reflect"
	"testing"
	"time"
)

func me14Fixture() (ME14Plan, []ME14Pair) {
	t := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	cell := ME14Cell{"strategy", "family", "v1", "baseline", "b1", "BTC", "profile1", "bull"}
	b := cell
	b.Asset = "ETH"
	b.MarketState = "bear"
	p := ME14Plan{Scope: ME14SyntheticScope, Source: "fixture", DatasetVersion: "d1", ExperimentVersion: "x1", StateVersion: "state1", Unit: ME14Unit, FrozenAt: t.Add(-time.Hour), Cutoff: t.Add(6 * time.Hour), MinSamples: 2}
	var rows []ME14Pair
	for i, z := range []ME14Cell{cell, cell, b, b} {
		from := t.Add(time.Duration(i) * time.Hour)
		end := from.Add(time.Hour)
		id := fmt.Sprint(i)
		sample := "sample-" + id
		x := ME14Expected{PairID: id, SampleID: sample, Cell: z, Start: from, End: end}
		p.Expected = append(p.Expected, x)
		r := ME14Pair{PairID: id, Scope: p.Scope, Source: p.Source, DatasetVersion: p.DatasetVersion, ExperimentVersion: p.ExperimentVersion, StateVersion: p.StateVersion, Known: true, EvidenceID: "receipt-" + id}
		r.Candidate = ME14Leg{ID: z.Strategy, Version: z.StrategyVersion, Asset: z.Asset, SampleID: sample, Unit: p.Unit, Start: from, End: end, AvailableAt: end, Net: []float64{10, 2, 3, 3}[i], Cost: 1}
		r.Baseline = ME14Leg{ID: z.Baseline, Version: z.BaselineVersion, Asset: z.Asset, SampleID: sample, Unit: p.Unit, Start: from, End: end, AvailableAt: end, Net: []float64{5, 5, 3, 3}[i], Cost: 2}
		rows = append(rows, r)
	}
	return p, rows
}
func TestME14HandPairedNonzeroAndUnknown(t *testing.T) {
	p, rows := me14Fixture()
	r, e := BuildME14Matrix(p, rows)
	if e != nil || r.Valid != 4 || len(r.Cells) != 2 || r.ActualVerified {
		t.Fatal(r, e)
	}
	a, b := r.Cells[0], r.Cells[1]
	// Original 10-vs-5 difference is same sample, no inferred mismatch.
	if a.Count != 2 || a.MeanDifference != 1 || a.NegativeCount != 1 || !a.SameSampleComparison || !a.MinimumMet || a.CandidateCost != 2 || a.BaselineCost != 4 || !a.MeanKnown || a.ActualKTBVerified || a.RealE0Verified || b.ZeroDifferenceCount != 2 || b.MeanDifference != 0 {
		t.Fatalf("%+v %+v", a, b)
	}
	rows[2].Known = false
	rows[2].Candidate = ME14Leg{}
	rows[2].Baseline = ME14Leg{}
	rows[2].EvidenceID = ""
	r, e = BuildME14Matrix(p, rows[:3])
	if e != nil || r.Missing != 1 || r.Unknown != 1 || r.Valid != 2 || r.Cells[1].MinimumMet || r.Cells[1].MeanKnown || r.Cells[1].MissingCount != 1 || r.Cells[1].UnknownCount != 1 {
		t.Fatal(r, e)
	}
}
func TestME14RejectOverlapAndUnpaired(t *testing.T) {
	for _, mut := range []func(*ME14Plan, []ME14Pair){
		func(p *ME14Plan, r []ME14Pair) {
			p.Expected[1].Start = p.Expected[0].Start
			p.Expected[1].End = p.Expected[0].End
		},
		func(p *ME14Plan, r []ME14Pair) { p.Expected[1].PairID = p.Expected[0].PairID },
		func(p *ME14Plan, r []ME14Pair) { p.Expected[1].Cell.StrategyVersion = "v2" },
		func(p *ME14Plan, r []ME14Pair) { p.Expected[1].Cell.ProfileVersion = "p2" },
		func(p *ME14Plan, r []ME14Pair) { r[1].EvidenceID = r[0].EvidenceID },
		func(p *ME14Plan, r []ME14Pair) { r[1].PairID = r[0].PairID },
		func(p *ME14Plan, r []ME14Pair) { r[0].Baseline.SampleID = "different" },
		func(p *ME14Plan, r []ME14Pair) { r[0].Baseline.Start = r[0].Baseline.Start.Add(time.Second) },
		func(p *ME14Plan, r []ME14Pair) { r[0].Baseline.Asset = "ETH" },
		func(p *ME14Plan, r []ME14Pair) { r[0].Baseline.Unit = "USD" },
		func(p *ME14Plan, r []ME14Pair) { r[0].Candidate.AvailableAt = p.Cutoff.Add(time.Second) },
		func(p *ME14Plan, r []ME14Pair) { r[0].Baseline.Cost = math.NaN() },
		func(p *ME14Plan, r []ME14Pair) { r[0].Candidate.Net = math.Inf(1) },
		func(p *ME14Plan, r []ME14Pair) { r[0].Known = false },
		func(p *ME14Plan, r []ME14Pair) { p.Scope = "REAL" },
	} {
		p, r := me14Fixture()
		mut(&p, r)
		if out, e := BuildME14Matrix(p, r); e == nil || len(out.Cells) != 0 {
			t.Fatalf("invalid accepted %+v %+v %v", p, r, e)
		}
	}
}
func TestME14ImmutablePermutationAndReference(t *testing.T) {
	p, rows := me14Fixture()
	for k := 0; k < 128; k++ {
		rows[0].Candidate.Net = float64(k%37 - 18)
		rows[1].Candidate.Net = float64((k*13)%23 - 11)
		want := (rows[0].Candidate.Net - rows[0].Baseline.Net + rows[1].Candidate.Net - rows[1].Baseline.Net) / 2
		before := append([]ME14Pair(nil), rows...)
		expected := append([]ME14Expected(nil), p.Expected...)
		r, e := BuildME14Matrix(p, rows)
		if e != nil || r.Cells[0].MeanDifference != want || !reflect.DeepEqual(before, rows) || !reflect.DeepEqual(expected, p.Expected) {
			t.Fatal(r, e)
		}
		a := []ME14Pair{rows[3], rows[1], rows[0], rows[2]}
		q := p
		q.Expected = []ME14Expected{p.Expected[3], p.Expected[0], p.Expected[2], p.Expected[1]}
		s, e := BuildME14Matrix(q, a)
		if e != nil || !reflect.DeepEqual(r, s) {
			t.Fatal(r, s, e)
		}
	}
	p, rows = me14Fixture()
	rows[0].Candidate.Net = math.MaxFloat64
	rows[0].Baseline.Net = -math.MaxFloat64
	rows[1].Candidate.Net = math.MaxFloat64
	rows[1].Baseline.Net = -math.MaxFloat64
	if _, e := BuildME14Matrix(p, rows); e == nil {
		t.Fatal("unrepresentable mean accepted")
	}
}
func TestME14AssertionCannotVerify(t *testing.T) {
	p, r := me14Fixture()
	r[0].AssertedKTB = "claimed-ktb"
	r[0].AssertedE0 = "claimed-e0"
	s, e := BuildME14Matrix(p, r)
	if e != nil || s.ActualVerified || s.Cells[0].ActualKTBVerified || s.Cells[0].RealE0Verified {
		t.Fatal(s, e)
	}
}

func TestME14RejectSelfBaseline(t *testing.T) {
	p, rows := me14Fixture()
	p.Expected = p.Expected[:1]
	p.MinSamples = 1
	rows = rows[:1]
	c := &p.Expected[0].Cell
	c.Baseline, c.BaselineVersion = c.Strategy, c.StrategyVersion
	rows[0].Baseline.ID, rows[0].Baseline.Version = c.Baseline, c.BaselineVersion
	// Same identity, same world, unequal net/cost must not claim an advantage.
	if r, e := BuildME14Matrix(p, rows); e == nil || r.Status != "INVALID" || len(r.Cells) != 0 {
		t.Fatalf("self-baseline was admitted: %+v %v", r, e)
	}
	// Even equal outcomes or missing evidence cannot constitute a distinct comparison.
	rows[0].Baseline = rows[0].Candidate
	if r, e := BuildME14Matrix(p, rows); e == nil || r.Status != "INVALID" {
		t.Fatalf("identical comparator was admitted: %+v %v", r, e)
	}
	if r, e := BuildME14Matrix(p, nil); e == nil || r.Status != "INVALID" {
		t.Fatalf("missing self-baseline was admitted: %+v %v", r, e)
	}
	// A deliberately frozen different version of the same strategy is a distinct identity.
	c.BaselineVersion = "prior"
	rows[0].Baseline.Version = c.BaselineVersion
	rows[0].Baseline.Net = 5
	if r, e := BuildME14Matrix(p, rows); e != nil || len(r.Cells) != 1 || r.Cells[0].MeanDifference != 5 {
		t.Fatalf("distinct prior version rejected: %+v %v", r, e)
	}
}
