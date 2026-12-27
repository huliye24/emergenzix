package strategy

import (
	"reflect"
	"testing"
)

// helper child generator that adds missing factors from 1 to 3.
func KILNE17addChildren(parent KILNEFactorSet) []KILNEFactorSet {
	var res []KILNEFactorSet
	exist := make(map[int]bool)
	for _, f := range parent {
		exist[f] = true
	}
	for f := 1; f <= 3; f++ {
		if !exist[f] {
			child := make(KILNEFactorSet, len(parent))
			copy(child, parent)
			child = append(child, f)
			res = append(res, child)
		}
	}
	return res
}

// helper eval that returns sum, available always true.
func KILNE17sumEval(set KILNEFactorSet) KILNE17EvaluateResult {
	sum := 0
	for _, v := range set {
		sum += v
	}
	return KILNE17EvaluateResult{Score: sum, Available: true}
}

func KILNE17find(set KILNEFactorSet, v int) bool {
	for _, x := range set {
		if x == v {
			return true
		}
	}
	return false
}

func TestKILNE17EmptyPool(t *testing.T) {
	planner := KILNE17BeamPlanner{BeamWidth: 3, Budget: 0}
	pool := []KILNEFactorSet{{}}
	got := planner.Expand(pool, KILNE17addChildren, KILNE17sumEval)
	if len(got) != 3 {
		t.Fatalf("expected 3 candidates, got %d", len(got))
	}
	exp := []KILNEFactorSet{{1}, {2}, {3}}
	for i, s := range exp {
		if !reflect.DeepEqual(got[i], s) {
			t.Fatalf("expected %v, got %v", s, got[i])
		}
	}
}

func TestKILNE17DuplicateFactors(t *testing.T) {
	planner := KILNE17BeamPlanner{BeamWidth: 5, Budget: 0}
	pool := []KILNEFactorSet{{1}}
	got := planner.Expand(pool, KILNE17addChildren, KILNE17sumEval)
	// only new factors 2 and 3 should be generated
	if len(got) != 2 {
		t.Fatalf("expected 2 candidates, got %d", len(got))
	}
}

func TestKILNE17Remove(t *testing.T) {
	// remove child generator
	removeChildren := func(parent KILNEFactorSet) []KILNEFactorSet {
		var res []KILNEFactorSet
		for i := range parent {
			child := make(KILNEFactorSet, len(parent)-1)
			copy(child, parent[:i])
			copy(child[i:], parent[i+1:])
			res = append(res, child)
		}
		return res
	}
	planner := KILNE17BeamPlanner{BeamWidth: 1, Budget: 0}
	pool := []KILNEFactorSet{{1, 2}}
	got := planner.Expand(pool, removeChildren, KILNE17sumEval)
	if len(got) != 1 || !reflect.DeepEqual(got[0], KILNEFactorSet{2}) {
		t.Fatalf("expected [{2}], got %v", got)
	}
}

func TestKILNE17Swap(t *testing.T) {
	swapChildren := func(parent KILNEFactorSet) []KILNEFactorSet {
		var res []KILNEFactorSet
		exist := make(map[int]bool)
		for _, f := range parent {
			exist[f] = true
		}
		for i := range parent {
			for f := 1; f <= 3; f++ {
				if !exist[f] {
					child := make(KILNEFactorSet, len(parent))
					copy(child, parent)
					child[i] = f
					res = append(res, child)
				}
			}
		}
		return res
	}
	planner := KILNE17BeamPlanner{BeamWidth: 2, Budget: 0}
	pool := []KILNEFactorSet{{1, 2}}
	got := planner.Expand(pool, swapChildren, KILNE17sumEval)
	if len(got) != 2 {
		t.Fatalf("expected 2 candidates, got %d", len(got))
	}
}

func TestKILNE17TieOrder(t *testing.T) {
	planner := KILNE17BeamPlanner{BeamWidth: 2, Budget: 0}
	pool := []KILNEFactorSet{{}}
	ch := func(parent KILNEFactorSet) []KILNEFactorSet {
		return []KILNEFactorSet{{1}, {3}}
	}
	got := planner.Expand(pool, ch, KILNE17sumEval)
	if len(got) != 2 || !reflect.DeepEqual(got[0], KILNEFactorSet{1}) || !reflect.DeepEqual(got[1], KILNEFactorSet{3}) {
		t.Fatalf("expected order {1},{3}, got %v", got)
	}
}

func TestKILNE17Budget(t *testing.T) {
	planner := KILNE17BeamPlanner{BeamWidth: 2, Budget: 1}
	pool := []KILNEFactorSet{{1}}
	got := planner.Expand(pool, KILNE17addChildren, KILNE17sumEval)
	if len(got) != 1 {
		t.Fatalf("expected 1 candidate due to budget, got %d", len(got))
	}
}

func TestKILNE17InvalidFitContext(t *testing.T) {
	eval := func(set KILNEFactorSet) KILNE17EvaluateResult {
		if len(set) == 2 && KILNE17find(set, 1) && KILNE17find(set, 2) {
			return KILNE17EvaluateResult{Score: 0, Available: false}
		}
		sum := 0
		for _, v := range set {
			sum += v
		}
		return KILNE17EvaluateResult{Score: sum, Available: true}
	}
	planner := KILNE17BeamPlanner{BeamWidth: 1, Budget: 0}
	pool := []KILNEFactorSet{{1}}
	got := planner.Expand(pool, KILNE17addChildren, eval)
	if len(got) != 1 || !reflect.DeepEqual(got[0], KILNEFactorSet{1, 2}) {
		t.Fatalf("expected [{1,2}], got %v", got)
	}
}
