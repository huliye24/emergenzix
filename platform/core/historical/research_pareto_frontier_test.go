package historical

import (
	"fmt"
	"math"
	"math/rand"
	"reflect"
	"testing"
)

func TestT900x170ParetoBasic(t *testing.T) {
	cs := []*T900x170Candidate{
		{ID: "a", ContractID: "c1", Score: 10, Cost: 2, Downside: 2},
		{ID: "b", ContractID: "c1", Score: 9, Cost: 3, Downside: 3},
		{ID: "c", ContractID: "c1", Score: 9, Cost: 2, Downside: 3},
		{ID: "d", ContractID: "c1", Score: 10, Cost: 2, Downside: 2},
	}
	nd, dom, err := T900x170DiagnosePareto(cs)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	expectedND := []string{"a", "d"}
	if !T900x170equalStringSlice(nd, expectedND) {
		t.Fatalf("expected nd %v got %v", expectedND, nd)
	}
	if w, ok := dom["b"]; !ok || w.Witness != "a" || w.DenominatorScore != 10 {
		t.Fatalf("dominated record for b wrong: %v", w)
	}
}

func TestT900x170ReorderInvariance(t *testing.T) {
	cs := []*T900x170Candidate{
		{ID: "d", ContractID: "c1", Score: 10, Cost: 2, Downside: 2},
		{ID: "c", ContractID: "c1", Score: 9, Cost: 2, Downside: 3},
		{ID: "b", ContractID: "c1", Score: 9, Cost: 3, Downside: 3},
		{ID: "a", ContractID: "c1", Score: 10, Cost: 2, Downside: 2},
	}
	nd, _, err := T900x170DiagnosePareto(cs)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	expectedND := []string{"a", "d"}
	if !T900x170equalStringSlice(nd, expectedND) {
		t.Fatalf("reordering invariance failed. got %v", nd)
	}
}

func TestT900x170StrictDominance(t *testing.T) {
	cs := []*T900x170Candidate{
		{ID: "x", ContractID: "c1", Score: 10, Cost: 1, Downside: 1},
		{ID: "y", ContractID: "c1", Score: 9, Cost: 2, Downside: 2},
	}
	nd, dom, err := T900x170DiagnosePareto(cs)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(nd) != 1 || nd[0] != "x" {
		t.Fatalf("expected non-dominated to be [x], got %v", nd)
	}
	if w, ok := dom["y"]; !ok || w.Witness != "x" {
		t.Fatalf("expected y dominated by x, got witness %v", w)
	}
}

func TestT900x170DominatedWitnessLex(t *testing.T) {
	cs := []*T900x170Candidate{
		{ID: "a", ContractID: "c1", Score: 10, Cost: 1, Downside: 1},
		{ID: "b", ContractID: "c1", Score: 9, Cost: 1, Downside: 2},
		{ID: "c", ContractID: "c1", Score: 8, Cost: 1, Downside: 3},
	}
	// Both a and b dominate c; witness should be lexicographically lower ("a").
	nd, dom, err := T900x170DiagnosePareto(cs)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(nd) != 1 || nd[0] != "a" {
		t.Fatalf("expected one non-dominated [a], got %v", nd)
	}
	if w, ok := dom["c"]; !ok || w.Witness != "a" {
		t.Fatalf("expected witness a for c, got %v", w)
	}
}

func TestT900x170BruteForceReference(t *testing.T) {
	cs := []*T900x170Candidate{
		{ID: "a", ContractID: "c1", Score: 10, Cost: 2, Downside: 2},
		{ID: "b", ContractID: "c1", Score: 9, Cost: 3, Downside: 3},
		{ID: "c", ContractID: "c1", Score: 9, Cost: 2, Downside: 3},
		{ID: "d", ContractID: "c1", Score: 10, Cost: 2, Downside: 2},
	}
	// Brute force reference calculation
	optSet := make(map[string]struct{})
	domMap := make(map[string]T900x170DominatedReason)
	for _, cand := range cs {
		optSet[cand.ID] = struct{}{}
	}
	for i := 0; i < len(cs); i++ {
		for j := i + 1; j < len(cs); j++ {
			a := cs[i]
			b := cs[j]
			dominatesAB := a.Score >= b.Score && a.Cost <= b.Cost && a.Downside <= b.Downside && (a.Score > b.Score || a.Cost < b.Cost || a.Downside < b.Downside)
			dominatesBA := b.Score >= a.Score && b.Cost <= a.Cost && b.Downside <= a.Downside && (b.Score > a.Score || b.Cost < a.Cost || b.Downside < a.Downside)
			if dominatesAB {
				delete(optSet, b.ID)
				if e, ok := domMap[b.ID]; !ok || a.ID < e.Witness {
					domMap[b.ID] = T900x170DominatedReason{Witness: a.ID, DenominatorScore: a.Score}
				}
			} else if dominatesBA {
				delete(optSet, a.ID)
				if e, ok := domMap[a.ID]; !ok || b.ID < e.Witness {
					domMap[a.ID] = T900x170DominatedReason{Witness: b.ID, DenominatorScore: b.Score}
				}
			}
		}
	}
	expectedND := []string{"a", "d"}
	nd, dom, err := T900x170DiagnosePareto(cs)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !T900x170equalStringSlice(nd, expectedND) {
		t.Fatalf("expected nd %v got %v", expectedND, nd)
	}
	if len(domMap) != len(dom) {
		t.Fatalf("dom map size mismatch: expected %d got %d", len(domMap), len(dom))
	}
	for id, expected := range domMap {
		if w, ok := dom[id]; !ok || w.Witness != expected.Witness || math.Abs(w.DenominatorScore-expected.DenominatorScore) > 1e-9 {
			t.Fatalf("dominated candidate %s expected %v got %v", id, expected, w)
		}
	}
}

func TestT900x170NegativeCost(t *testing.T) {
	cs := []*T900x170Candidate{{ID: "e", ContractID: "c1", Score: 5, Cost: -1, Downside: 1}}
	if _, _, err := T900x170DiagnosePareto(cs); err == nil {
		t.Fatalf("expected error for negative cost")
	}
}

func TestT900x170NonInfiniteScore(t *testing.T) {
	cs := []*T900x170Candidate{{ID: "f", ContractID: "c1", Score: math.Inf(1), Cost: 1, Downside: 1}}
	if _, _, err := T900x170DiagnosePareto(cs); err == nil {
		t.Fatalf("expected error for non-finite score")
	}
}

func TestT900x170ContractMismatch(t *testing.T) {
	cs := []*T900x170Candidate{{ID: "g1", ContractID: "c1", Score: 5, Cost: 1, Downside: 1},
		{ID: "g2", ContractID: "c2", Score: 6, Cost: 1, Downside: 1}}
	if _, _, err := T900x170DiagnosePareto(cs); err == nil {
		t.Fatalf("expected contract mismatch error")
	}
}

func TestT900x170DuplicateID(t *testing.T) {
	cs := []*T900x170Candidate{{ID: "h", ContractID: "c1", Score: 2, Cost: 1, Downside: 1},
		{ID: "h", ContractID: "c1", Score: 3, Cost: 1, Downside: 1}}
	if _, _, err := T900x170DiagnosePareto(cs); err == nil {
		t.Fatalf("expected duplicate id error")
	}
}

func TestT900x170TieMetrics(t *testing.T) {
	cs := []*T900x170Candidate{{ID: "i", ContractID: "c1", Score: 5, Cost: 1, Downside: 1},
		{ID: "j", ContractID: "c1", Score: 5, Cost: 1, Downside: 1}}
	nd, _, err := T900x170DiagnosePareto(cs)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	expectedND := []string{"i", "j"}
	if !T900x170equalStringSlice(nd, expectedND) {
		t.Fatalf("expected nd %v got %v", expectedND, nd)
	}
}

// helper
func T900x170equalStringSlice(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func TestT900x170OriginalNilCandidate(t *testing.T) {
	defer func() {
		if p := recover(); p != nil {
			t.Fatalf("nil candidate caused panic: %v", p)
		}
	}()
	f, d, e := T900x170DiagnosePareto([]*T900x170Candidate{nil})
	if e == nil || f != nil || d != nil {
		t.Fatal(f, d, e)
	}
}
func TestT900x170OriginalBlankID(t *testing.T) {
	f, d, e := T900x170DiagnosePareto([]*T900x170Candidate{{ID: " ", ContractID: "c"}})
	if e == nil || f != nil || d != nil {
		t.Fatal(f, d, e)
	}
}

func TestT900x170BoundedDenominator(t *testing.T) {
	r, e := T900x170AuditPareto(make([]*T900x170Candidate, T900x170MaxCandidates+1))
	if e == nil || r.Status != "INVALID" || r.Valid != 0 || r.Expected != T900x170MaxCandidates+1 || r.Frontier != nil || r.Dominated != nil {
		t.Fatal(r, e)
	}
	r, e = T900x170AuditPareto(nil)
	if e != nil || r.Status != "EMPTY" || r.Expected != 0 || r.Valid != 0 {
		t.Fatal(r, e)
	}
	a := []*T900x170Candidate{{ID: "a", ContractID: "c", Score: -1, Cost: 1, Downside: 2}, {ID: "b", ContractID: "c", Score: -2, Cost: 1, Downside: 3}}
	r, e = T900x170AuditPareto(a)
	if e != nil || r.Status != "OK" || r.Valid != 2 || r.Expected != 2 || r.Dominated["b"].Denominator != 2 || r.Dominated["b"].DenominatorScore != -1 {
		t.Fatal(r, e)
	}
}
func TestT900x170IndependentReferenceAndPermutation(t *testing.T) {
	rng := rand.New(rand.NewSource(170))
	for trial := 0; trial < 100; trial++ {
		n := 2 + rng.Intn(20)
		c := make([]*T900x170Candidate, n)
		for i := range c {
			c[i] = &T900x170Candidate{ID: fmt.Sprintf("x%03d", i), ContractID: "frozen", Score: float64(rng.Intn(8) - 4), Cost: float64(rng.Intn(4)), Downside: float64(rng.Intn(4))}
		}
		input := make([]T900x170Candidate, n)
		for i, x := range c {
			input[i] = *x
		}
		// Independently classify each candidate by scanning the complete other set.
		want := map[string]string{}
		var frontier []string
		for _, a := range input {
			witness := ""
			for _, b := range input {
				if a.ID == b.ID {
					continue
				}
				if b.Score >= a.Score && b.Cost <= a.Cost && b.Downside <= a.Downside && (b.Score > a.Score || b.Cost < a.Cost || b.Downside < a.Downside) {
					if witness == "" || b.ID < witness {
						witness = b.ID
					}
				}
			}
			if witness == "" {
				frontier = append(frontier, a.ID)
			} else {
				want[a.ID] = witness
			}
		}
		r, e := T900x170AuditPareto(c)
		if e != nil || !reflect.DeepEqual(r.Frontier, frontier) || len(r.Dominated) != len(want) {
			t.Fatal(r, e, frontier, want)
		}
		for id, w := range want {
			if r.Dominated[id].Witness != w || r.Dominated[id].Denominator != n {
				t.Fatal(id, r.Dominated[id], w)
			}
		}
		for i, x := range c {
			if *x != input[i] {
				t.Fatal("input changed")
			}
		}
		rng.Shuffle(n, func(i, j int) { c[i], c[j] = c[j], c[i] })
		r2, e := T900x170AuditPareto(c)
		if e != nil || !reflect.DeepEqual(r, r2) {
			t.Fatal("permutation", r, r2, e)
		}
	}
}
