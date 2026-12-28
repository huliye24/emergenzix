package historical

import (
	"math"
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
