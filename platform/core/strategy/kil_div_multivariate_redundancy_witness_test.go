package strategy

import (
	"fmt"
	"math"
	"reflect"
	"strings"
	"testing"
)

func KILDIV04Fixture() (KILDIV04Plan, KILDIV04Coefficients, []KILDIV04PairEvidence, []KILDIV04Row, []KILDIV04Row) {
	id := KILDIV04Identity{"SYNTHETIC", "fixture", "1", "src", "STANDARDIZED_FACTOR", "candidate", 1}
	pool := []string{"f1", "f2", "f3", "f4"}
	p := KILDIV04Plan{Identity: id, Pool: pool, TrainManifest: strings.Repeat("a", 64), DevManifest: strings.Repeat("b", 64), CoefficientReceipt: strings.Repeat("c", 64), FrozenAt: 30, Cutoff: 50, ResidualBound: 0, MinCandidateNorm: .1, HighPairwiseThreshold: .8}
	c := KILDIV04Coefficients{id, pool, p.TrainManifest, p.CoefficientReceipt, 20, []float64{.5, -.5, .5, .5}}
	pair := []KILDIV04PairEvidence{}
	for j, s := range pool {
		pair = append(pair, KILDIV04PairEvidence{id, s, p.TrainManifest, 20, true, c.Weights[j]})
	}
	train, dev := []KILDIV04Row{}, []KILDIV04Row{}
	for i := 0; i < 12; i++ {
		k := KILDIV04RowKey{fmt.Sprintf("row-%d", i), int64(i + 1)}
		m := p.TrainManifest
		if i >= 8 {
			k.At = 31 + int64(i-8)
			m = p.DevManifest
			p.Development = append(p.Development, k)
		} else {
			p.Train = append(p.Train, k)
		}
		bits := []int{i & 1, (i >> 1) & 1, (i >> 2) & 1, (i & 1) ^ ((i >> 1) & 1)}
		vals := []float64{}
		y := float64(0)
		for j, b := range bits {
			v := float64(1 - 2*b)
			vals = append(vals, v)
			y += c.Weights[j] * v
		}
		a := k.At + 1
		row := KILDIV04Row{id, append([]string(nil), pool...), m, k, true, a, []int64{a, a, a, a, a}, y, vals}
		if i >= 8 {
			dev = append(dev, row)
		} else {
			train = append(train, row)
		}
	}
	return p, c, pair, train, dev
}
func TestKILDIV04OrthogonalNormalizedSpan(t *testing.T) {
	p, c, pair, tr, dev := KILDIV04Fixture()
	r, e := KILDIV04Audit(p, c, pair, tr, dev)
	if e != nil || r.Train.Rank != 4 || !r.Train.WithinBound || !r.Development.WithinBound || !r.NoHighPairwise || r.MaxAbsPairwise != .5 || r.Train.ResidualNorm != 0 || math.Abs(r.Train.CandidateNorm-math.Sqrt(8)) > 1e-12 || r.OverallStatus != "FROZEN_WITNESS_SUPPORTED" {
		t.Fatal(r, e)
	}
	again, e := KILDIV04Audit(p, c, pair, tr, dev)
	if e != nil || !reflect.DeepEqual(r, again) {
		t.Fatal(again, e)
	}
	// Future development drift must not fit training weights.
	dev[0].Candidate += .25
	q, e := KILDIV04Audit(p, c, pair, tr, dev)
	if e != nil || q.OverallStatus != "FROZEN_WITNESS_DEVELOPMENT_DRIFT" || q.Development.ResidualNorm != .25 || q.Train != r.Train {
		t.Fatal(q, e)
	}
	q, e = KILDIV04Audit(p, c, pair, tr, dev[1:])
	if e != nil || q.Development.Unknown != 1 || q.Development.WitnessKnown {
		t.Fatal(q, e)
	}
}
func TestKILDIV04NonfiniteAndReceiptMismatch(t *testing.T) {
	p, c, pair, tr, dev := KILDIV04Fixture()
	tr[0].Candidate = math.NaN()
	if r, e := KILDIV04Audit(p, c, pair, tr, dev); e == nil {
		t.Fatal(r)
	}
	p, c, pair, tr, dev = KILDIV04Fixture()
	tr[0].Pool = []string{"f2", "f1", "f3", "f4"}
	if r, e := KILDIV04Audit(p, c, pair, tr, dev); e == nil {
		t.Fatal(r)
	}
	p, c, pair, tr, dev = KILDIV04Fixture()
	c.TrainManifest = p.DevManifest
	if r, e := KILDIV04Audit(p, c, pair, tr, dev); e == nil {
		t.Fatal(r)
	}
	p, c, pair, tr, dev = KILDIV04Fixture()
	tr[0].LegAvailableAt[0] = 21
	tr[0].AvailableAt = 21
	if r, e := KILDIV04Audit(p, c, pair, tr, dev); e == nil {
		t.Fatal(r)
	}
	p, c, pair, tr, dev = KILDIV04Fixture()
	dev[0].Key = tr[0].Key
	if r, e := KILDIV04Audit(p, c, pair, tr, dev); e == nil {
		t.Fatal(r)
	}
	p, c, pair, tr, dev = KILDIV04Fixture()
	for i := range tr {
		tr[i].Candidate = 0
	}
	q, e := KILDIV04Audit(p, c, pair, tr, dev)
	if e != nil || q.Train.WitnessKnown || q.Train.Status != "UNKNOWN_NEAR_ZERO_CANDIDATE" {
		t.Fatal(q, e)
	}
}
func TestKILDIV04TinyExactResidualAndHighPairwise(t *testing.T) {
	p, c, pair, tr, dev := KILDIV04Fixture()
	p.ResidualBound = .000001
	dev[0].Candidate += .00000001
	pair[0].SignedCorrelation = -.99
	q, e := KILDIV04Audit(p, c, pair, tr, dev)
	if e != nil || !q.Train.WithinBound || !q.Development.WithinBound || q.NoHighPairwise || q.MeritStatus != "NOT_EVALUATED_NO_TARGET_OUTCOMES" {
		t.Fatal(q, e)
	}
}

func TestKILDIV04ConstantPairwiseUnknown(t *testing.T) {
	p, c, pair, tr, dev := KILDIV04Fixture()
	for i := range tr {
		tr[i].Candidate = 1
		tr[i].PoolValues = []float64{1, 1, 1, 1}
	}
	q, e := KILDIV04Audit(p, c, pair, tr, dev)
	if e != nil || q.PairwiseScreenKnown || q.NoHighPairwise || q.PairwiseObserved != 0 || !q.Train.WithinBound {
		t.Fatal(q, e)
	}
	p, c, pair, tr, dev = KILDIV04Fixture()
	for i := range tr {
		tr[i].PoolValues[0] = 1
	}
	q, e = KILDIV04Audit(p, c, pair, tr, dev)
	if e != nil || q.PairwiseScreenKnown || q.NoHighPairwise || q.PairwiseObserved != 3 {
		t.Fatal(q, e)
	}
	p, c, pair, tr, dev = KILDIV04Fixture()
	q, e = KILDIV04Audit(p, c, pair, tr[1:], dev)
	if e != nil || q.PairwiseObserved != 0 || q.PairwiseScreenKnown || q.NoHighPairwise {
		t.Fatal(q, e)
	}
	p, c, pair, tr, dev = KILDIV04Fixture()
	tr[0].LegAvailableAt[0] = 19
	tr[0].AvailableAt = 19
	pair[0].AvailableAt = 18
	if q, e = KILDIV04Audit(p, c, pair, tr, dev); e == nil {
		t.Fatal("correlation predates actual train receipt", q)
	}
}
