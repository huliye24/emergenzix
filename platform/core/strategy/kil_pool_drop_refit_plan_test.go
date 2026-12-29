package strategy

import (
	"math"
	"reflect"
	"strings"
	"testing"
)

func KILAP05fixtureEvidence() KILAP05Evidence {
	return KILAP05Evidence{
		ExpandedPoolHash: strings.Repeat("a", 64),
		FitID:            "fit-1",
		CohortID:         "cohort-1",
		ScalerID:         "scale-1",
		TargetID:         "target-1",
		Q:                13,
	}
}

func KILAP05fixture(t *testing.T) *KILAP05KILPool {
	t.Helper()
	gram := [][]float64{{6, 1, 2}, {1, 8, 3}, {2, 3, 9}}
	p, err := KILAP05NewKILPool(gram, []float64{3, 4, 5}, []float64{.2, -.3, .5}, []string{"A", "B", "C"}, KILAP05fixtureEvidence())
	if err != nil {
		t.Fatal(err)
	}
	return p
}

func KILAP05nominate(p *KILAP05KILPool, id string) KILAP05Nomination {
	return KILAP05Nomination{
		RequestKey:       "offline-trial-1",
		FactorID:         id,
		ExpectedPoolHash: p.KILAP05Hash(),
		Evidence:         p.KILAP05Evidence(),
	}
}

func TestKILAP05PrincipalReductionReference(t *testing.T) {
	p := KILAP05fixture(t)
	cases := []struct {
		name   string
		index  int
		gram   [][]float64
		target []float64
		ids    []string
		hint   []float64
	}{
		{"A", 0, [][]float64{{8, 3}, {3, 9}}, []float64{4, 5}, []string{"B", "C"}, []float64{-.3, .5}},
		{"B", 1, [][]float64{{6, 2}, {2, 9}}, []float64{3, 5}, []string{"A", "C"}, []float64{.2, .5}},
		{"C", 2, [][]float64{{6, 1}, {1, 8}}, []float64{3, 4}, []string{"A", "B"}, []float64{.2, -.3}},
	}
	seen := map[string]bool{}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			n := KILAP05nominate(p, tc.name)
			got, err := p.KILAP05PlanDrop(tc.index, n)
			if err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(got.KILAP05Gram(), tc.gram) ||
				!reflect.DeepEqual(got.KILAP05Target(), tc.target) ||
				!reflect.DeepEqual(got.KILAP05IDs(), tc.ids) ||
				!reflect.DeepEqual(got.KILAP05WarmStartHint(), tc.hint) {
				t.Fatalf("wrong principal submatrix, target, order or old-weight hint: %v", got)
			}
			if got.KILAP05Status() != "UNKNOWN" || got.KILAP05ParentHash() != p.KILAP05Hash() ||
				got.KILAP05Evidence() != p.KILAP05Evidence() || got.KILAP05RemovedID() != tc.name ||
				got.KILAP05RemovedIndex() != tc.index || got.KILAP05RequestKey() != n.RequestKey {
				t.Fatal("wrong identity, lost Q/fit/cohort/scaler or implied a final refit")
			}
			if len(got.KILAP05ID()) != 64 || seen[got.KILAP05ID()] || got.KILAP05ReducedHash() == p.KILAP05Hash() {
				t.Fatal("request/reduced identity is not distinct")
			}
			seen[got.KILAP05ID()] = true
			byID, err := p.KILAP05PlanDropByID(n)
			if err != nil || byID.KILAP05ID() != got.KILAP05ID() ||
				byID.KILAP05ReducedHash() != got.KILAP05ReducedHash() {
				t.Fatal("same nomination was not idempotent")
			}
		})
	}
	if !reflect.DeepEqual(p.KILAP05Gram(), [][]float64{{6, 1, 2}, {1, 8, 3}, {2, 3, 9}}) ||
		!reflect.DeepEqual(p.KILAP05Target(), []float64{3, 4, 5}) ||
		!reflect.DeepEqual(p.KILAP05OldWeights(), []float64{.2, -.3, .5}) ||
		!reflect.DeepEqual(p.KILAP05IDs(), []string{"A", "B", "C"}) {
		t.Fatal("parent changed")
	}
}

func TestKILAP05CopiesAndNoFinalWeights(t *testing.T) {
	gram := [][]float64{{2, 1}, {1, 3}}
	target := []float64{1, 2}
	weights := []float64{.75, -.9}
	ids := []string{"A", "B"}
	evidence := KILAP05fixtureEvidence()
	p, err := KILAP05NewKILPool(gram, target, weights, ids, evidence)
	if err != nil {
		t.Fatal(err)
	}
	hash := p.KILAP05Hash()
	gram[1][1], target[1], weights[1], ids[1] = 500, -99, 88, "X"
	p.KILAP05Gram()[1][1] = 91
	p.KILAP05Target()[1] = 92
	p.KILAP05OldWeights()[1] = 93
	p.KILAP05IDs()[1] = "Y"
	n := KILAP05nominate(p, "A")
	got, err := p.KILAP05PlanDrop(0, n)
	if err != nil {
		t.Fatal(err)
	}
	if p.KILAP05Hash() != hash || got.KILAP05Gram()[0][0] != 3 || got.KILAP05Target()[0] != 2 ||
		got.KILAP05WarmStartHint()[0] != -.9 || got.KILAP05IDs()[0] != "B" {
		t.Fatal("constructor/getter aliased caller or performed an optimizer solve")
	}
	// The closed-form one-factor unregularized optimum would be 2/3; the
	// request must carry only the old coefficient -.9, not that optimum.
	if got.KILAP05WarmStartHint()[0] == 2.0/3.0 || got.KILAP05Status() != "UNKNOWN" {
		t.Fatal("refit request masquerading as completed solve")
	}
	got.KILAP05Gram()[0][0] = 91
	got.KILAP05Target()[0] = 92
	got.KILAP05WarmStartHint()[0] = 93
	got.KILAP05IDs()[0] = "Y"
	if got.KILAP05Gram()[0][0] != 3 || got.KILAP05Target()[0] != 2 ||
		got.KILAP05WarmStartHint()[0] != -.9 || got.KILAP05IDs()[0] != "B" {
		t.Fatal("request accessors aliased request")
	}
	again, err := p.KILAP05PlanDrop(0, n)
	if err != nil || again.KILAP05ID() != got.KILAP05ID() ||
		!reflect.DeepEqual(again.KILAP05Gram(), got.KILAP05Gram()) {
		t.Fatal("caller mutations changed deterministic request")
	}
	n.RequestKey = "offline-trial-2"
	fresh, err := p.KILAP05PlanDrop(0, n)
	if err != nil || fresh.KILAP05ID() == got.KILAP05ID() || fresh.KILAP05ReducedHash() != got.KILAP05ReducedHash() {
		t.Fatal("fresh caller trial key did not change only request identity")
	}
	if old, err := p.DropRefit(0); old != nil || err == nil {
		t.Fatal("legacy optimizer-shaped API must fail closed")
	}
	if old, err := p.DropRefitByID("A"); old != nil || err == nil {
		t.Fatal("legacy optimizer-shaped API must fail closed")
	}
}

func TestKILAP05NominationRejectsIdentityAndBounds(t *testing.T) {
	p := KILAP05fixture(t)
	base := KILAP05nominate(p, "B")
	cases := []struct {
		name  string
		index int
		edit  func(*KILAP05Nomination)
	}{
		{"wrong factor index", 0, func(n *KILAP05Nomination) {}},
		{"negative index", -1, func(n *KILAP05Nomination) {}},
		{"index too high", 3, func(n *KILAP05Nomination) {}},
		{"missing factor", 1, func(n *KILAP05Nomination) { n.FactorID = "" }},
		{"absent factor", 1, func(n *KILAP05Nomination) { n.FactorID = "X" }},
		{"wrong expected snapshot", 1, func(n *KILAP05Nomination) { n.ExpectedPoolHash = strings.Repeat("b", 64) }},
		{"wrong upstream expanded pool", 1, func(n *KILAP05Nomination) { n.Evidence.ExpandedPoolHash = strings.Repeat("b", 64) }},
		{"wrong fit", 1, func(n *KILAP05Nomination) { n.Evidence.FitID = "fit-2" }},
		{"wrong cohort", 1, func(n *KILAP05Nomination) { n.Evidence.CohortID = "cohort-2" }},
		{"wrong scaler", 1, func(n *KILAP05Nomination) { n.Evidence.ScalerID = "scale-2" }},
		{"wrong target", 1, func(n *KILAP05Nomination) { n.Evidence.TargetID = "target-2" }},
		{"wrong Q", 1, func(n *KILAP05Nomination) { n.Evidence.Q++ }},
		{"unknown evidence", 1, func(n *KILAP05Nomination) { n.Evidence.FitID = "" }},
		{"missing key", 1, func(n *KILAP05Nomination) { n.RequestKey = "" }},
		{"oversized key", 1, func(n *KILAP05Nomination) { n.RequestKey = strings.Repeat("a", KILAP05MaxIDBytes+1) }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			n := base
			tc.edit(&n)
			if got, err := p.KILAP05PlanDrop(tc.index, n); got != nil || err == nil {
				t.Fatal("accepted invalid nomination")
			}
			if p.KILAP05Hash() != base.ExpectedPoolHash {
				t.Fatal("failed nomination modified parent")
			}
		})
	}
	bad := base
	bad.FactorID = "X"
	if r, err := p.KILAP05PlanDropByID(bad); r != nil || err == nil {
		t.Fatal("unknown factor found")
	}
	one, err := KILAP05NewKILPool([][]float64{{1}}, []float64{.2}, []float64{.3}, []string{"A"}, KILAP05fixtureEvidence())
	if err != nil {
		t.Fatal(err)
	}
	if got, err := one.KILAP05PlanDrop(0, KILAP05nominate(one, "A")); got != nil || err == nil {
		t.Fatal("deleted last factor")
	}
	var nilPool *KILAP05KILPool
	if got, err := nilPool.KILAP05PlanDrop(0, base); got != nil || err == nil {
		t.Fatal("accepted absent pool")
	}
}

func TestKILAP05RejectsMalformedProblem(t *testing.T) {
	e := KILAP05fixtureEvidence()
	validGram := [][]float64{{2, 1}, {1, 2}}
	validTarget := []float64{3, 4}
	validWeights := []float64{.1, .2}
	validIDs := []string{"A", "B"}
	cases := []struct {
		name string
		edit func(*[][]float64, *[]float64, *[]float64, *[]string, *KILAP05Evidence)
	}{
		{"ragged", func(g *[][]float64, r, w *[]float64, ids *[]string, e *KILAP05Evidence) { (*g)[1] = nil }},
		{"asymmetric", func(g *[][]float64, r, w *[]float64, ids *[]string, e *KILAP05Evidence) { (*g)[0][1] = 2 }},
		{"nonfinite Gram", func(g *[][]float64, r, w *[]float64, ids *[]string, e *KILAP05Evidence) { (*g)[0][0] = math.NaN() }},
		{"negative diagonal", func(g *[][]float64, r, w *[]float64, ids *[]string, e *KILAP05Evidence) { (*g)[0][0] = -1 }},
		{"nonfinite r", func(g *[][]float64, r, w *[]float64, ids *[]string, e *KILAP05Evidence) { (*r)[1] = math.Inf(1) }},
		{"nonfinite weights", func(g *[][]float64, r, w *[]float64, ids *[]string, e *KILAP05Evidence) { (*w)[1] = math.NaN() }},
		{"nonfinite Q", func(g *[][]float64, r, w *[]float64, ids *[]string, e *KILAP05Evidence) { e.Q = math.Inf(1) }},
		{"negative Q", func(g *[][]float64, r, w *[]float64, ids *[]string, e *KILAP05Evidence) { e.Q = -1 }},
		{"short r", func(g *[][]float64, r, w *[]float64, ids *[]string, e *KILAP05Evidence) { *r = (*r)[:1] }},
		{"short weights", func(g *[][]float64, r, w *[]float64, ids *[]string, e *KILAP05Evidence) { *w = (*w)[:1] }},
		{"missing IDs", func(g *[][]float64, r, w *[]float64, ids *[]string, e *KILAP05Evidence) { *ids = nil }},
		{"duplicate IDs", func(g *[][]float64, r, w *[]float64, ids *[]string, e *KILAP05Evidence) { (*ids)[1] = (*ids)[0] }},
		{"blank ID", func(g *[][]float64, r, w *[]float64, ids *[]string, e *KILAP05Evidence) { (*ids)[1] = " " }},
		{"control ID", func(g *[][]float64, r, w *[]float64, ids *[]string, e *KILAP05Evidence) { (*ids)[1] = "B\x00C" }},
		{"malformed expanded hash", func(g *[][]float64, r, w *[]float64, ids *[]string, e *KILAP05Evidence) {
			e.ExpandedPoolHash = "unverified"
		}},
		{"missing target identity", func(g *[][]float64, r, w *[]float64, ids *[]string, e *KILAP05Evidence) { e.TargetID = "" }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			g := KILAP05copyGram(validGram)
			r := append([]float64(nil), validTarget...)
			w := append([]float64(nil), validWeights...)
			ids := append([]string(nil), validIDs...)
			meta := e
			tc.edit(&g, &r, &w, &ids, &meta)
			if p, err := KILAP05NewKILPool(g, r, w, ids, meta); p != nil || err == nil {
				t.Fatal("accepted malformed problem")
			}
		})
	}
	if p, err := KILAP05NewKILPool(validGram, validTarget, validWeights, validIDs); p != nil || err == nil || !strings.Contains(err.Error(), "UNKNOWN") {
		t.Fatal("accepted undocumented q/fit/cohort/scaler evidence")
	}
	if p, err := KILAP05NewKILPool(nil, nil, nil, make([]string, KILAP05MaxFactors+1), e); p != nil || err == nil {
		t.Fatal("accepted oversized pool")
	}
}

func TestKILAP05CanonicalHashBindsOrderBitsAndMetadata(t *testing.T) {
	base := KILAP05fixture(t)
	makePool := func(g [][]float64, r, w []float64, ids []string, e KILAP05Evidence) *KILAP05KILPool {
		t.Helper()
		p, err := KILAP05NewKILPool(g, r, w, ids, e)
		if err != nil {
			t.Fatal(err)
		}
		return p
	}
	copyPool := makePool(base.KILAP05Gram(), base.KILAP05Target(), base.KILAP05OldWeights(), base.KILAP05IDs(), base.KILAP05Evidence())
	if copyPool.KILAP05Hash() != base.KILAP05Hash() {
		t.Fatal("nondeterministic snapshot hash")
	}
	vec := base.KILAP05Target()
	vec[0] = math.Nextafter(vec[0], math.Inf(1))
	candidate := makePool(base.KILAP05Gram(), vec, base.KILAP05OldWeights(), base.KILAP05IDs(), base.KILAP05Evidence())
	if candidate.KILAP05Hash() == base.KILAP05Hash() {
		t.Fatal("float bit distinction lost")
	}
	ids := base.KILAP05IDs()
	ids[0], ids[1] = ids[1], ids[0]
	if makePool(base.KILAP05Gram(), base.KILAP05Target(), base.KILAP05OldWeights(), ids, base.KILAP05Evidence()).KILAP05Hash() == base.KILAP05Hash() {
		t.Fatal("ordered ID not bound")
	}
	meta := base.KILAP05Evidence()
	meta.Q++
	if makePool(base.KILAP05Gram(), base.KILAP05Target(), base.KILAP05OldWeights(), base.KILAP05IDs(), meta).KILAP05Hash() == base.KILAP05Hash() {
		t.Fatal("Q not bound")
	}
	meta = base.KILAP05Evidence()
	meta.TargetID = "different"
	if makePool(base.KILAP05Gram(), base.KILAP05Target(), base.KILAP05OldWeights(), base.KILAP05IDs(), meta).KILAP05Hash() == base.KILAP05Hash() {
		t.Fatal("target identity not bound")
	}
}

func TestKILAP05SingularReductionIsRequestNotSolve(t *testing.T) {
	p, err := KILAP05NewKILPool([][]float64{{0, 0}, {0, 0}}, []float64{0, 0}, []float64{.1, .2}, []string{"X", "Y"}, KILAP05fixtureEvidence())
	if err != nil {
		t.Fatal(err)
	}
	got, err := p.KILAP05PlanDropByID(KILAP05nominate(p, "X"))
	if err != nil || got.KILAP05Status() != "UNKNOWN" || got.KILAP05Gram()[0][0] != 0 || got.KILAP05WarmStartHint()[0] != .2 {
		t.Fatal("a structurally valid singular problem should be a pending request, not an optimizer result")
	}
}
