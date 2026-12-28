package historical

import (
	"math"
	"reflect"
	"testing"
)

func TestT900x173Turnover_Disjoint(t *testing.T) {
	a := map[string]float64{"A": 10, "B": 9, "C": 2, "D": 1}
	b := map[string]float64{"A": 1, "B": 2, "C": 10, "D": 9}
	k := 2
	r, err := T900x173Turnover(k, a, b)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if r.IntersectCount != 0 {
		t.Fatalf("intersect expected 0, got %d", r.IntersectCount)
	}
	if r.UnionCount != 4 {
		t.Fatalf("union expected 4, got %d", r.UnionCount)
	}
	if r.Jaccard != 0 {
		t.Fatalf("jaccard expected 0, got %f", r.Jaccard)
	}
	if r.RetainedFraction != 0 {
		t.Fatalf("retained expected 0, got %f", r.RetainedFraction)
	}
	if r.ReplacementFraction != 1 {
		t.Fatalf("replacement expected 1, got %f", r.ReplacementFraction)
	}
	expectedEntered := []string{"C", "D"}
	if !T900x173rankPersistenceEqualSlices(r.Entered, expectedEntered) {
		t.Fatalf("entered expected %v got %v", expectedEntered, r.Entered)
	}
	expectedExited := []string{"A", "B"}
	if !T900x173rankPersistenceEqualSlices(r.Exited, expectedExited) {
		t.Fatalf("exited expected %v got %v", expectedExited, r.Exited)
	}
	expectedTop1 := []string{"A", "B"}
	expectedTop2 := []string{"C", "D"}
	if !T900x173rankPersistenceEqualSlices(r.TopK1, expectedTop1) || !T900x173rankPersistenceEqualSlices(r.TopK2, expectedTop2) {
		t.Fatalf("topks mismatch: %v vs %v", r.TopK1, r.TopK2)
	}
	if r.TiedCount1 != 1 || r.TiedCount2 != 1 {
		t.Fatalf("tied counts expected 1, got %d %d", r.TiedCount1, r.TiedCount2)
	}
}

func TestT900x173Turnover_PartialOverlap(t *testing.T) {
	a := map[string]float64{"A": 10, "B": 9, "C": 8, "D": 7}
	b := map[string]float64{"A": 6, "B": 10, "C": 8, "D": 9}
	k := 2
	r, err := T900x173Turnover(k, a, b)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if r.IntersectCount != 1 {
		t.Fatalf("intersect expected 1, got %d", r.IntersectCount)
	}
	if r.UnionCount != 3 {
		t.Fatalf("union expected 3, got %d", r.UnionCount)
	}
	if r.Jaccard != 1.0/3.0 {
		t.Fatalf("jaccard expected %f, got %f", 1.0/3.0, r.Jaccard)
	}
	if r.RetainedFraction != 0.5 {
		t.Fatalf("retained expected 0.5, got %f", r.RetainedFraction)
	}
	if r.ReplacementFraction != 0.5 {
		t.Fatalf("replacement expected 0.5, got %f", r.ReplacementFraction)
	}
	expectedEntered := []string{"D"}
	if !T900x173rankPersistenceEqualSlices(r.Entered, expectedEntered) {
		t.Fatalf("entered expected %v got %v", expectedEntered, r.Entered)
	}
	expectedExited := []string{"A"}
	if !T900x173rankPersistenceEqualSlices(r.Exited, expectedExited) {
		t.Fatalf("exited expected %v got %v", expectedExited, r.Exited)
	}
	expectedTop1 := []string{"A", "B"}
	expectedTop2 := []string{"B", "D"}
	if !T900x173rankPersistenceEqualSlices(r.TopK1, expectedTop1) || !T900x173rankPersistenceEqualSlices(r.TopK2, expectedTop2) {
		t.Fatalf("topks mismatch: %v vs %v", r.TopK1, r.TopK2)
	}
	if r.TiedCount1 != 1 || r.TiedCount2 != 1 {
		t.Fatalf("tied counts expected 1, got %d %d", r.TiedCount1, r.TiedCount2)
	}
}

func TestT900x173Turnover_Ties(t *testing.T) {
	a := map[string]float64{"A": 5, "B": 5, "C": 5}
	b := map[string]float64{"A": 5, "B": 5, "C": 5}
	k := 2
	r, err := T900x173Turnover(k, a, b)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if r.IntersectCount != 2 {
		t.Fatalf("intersect expected 2, got %d", r.IntersectCount)
	}
	if r.UnionCount != 2 {
		t.Fatalf("union expected 2, got %d", r.UnionCount)
	}
	if r.Jaccard != 1.0 {
		t.Fatalf("jaccard expected 1.0, got %f", r.Jaccard)
	}
	if r.RetainedFraction != 1.0 {
		t.Fatalf("retained expected 1.0, got %f", r.RetainedFraction)
	}
	if r.ReplacementFraction != 0.0 {
		t.Fatalf("replacement expected 0.0, got %f", r.ReplacementFraction)
	}
	if len(r.Entered) != 0 || len(r.Exited) != 0 {
		t.Fatalf("entered/exited expected empty got %v %v", r.Entered, r.Exited)
	}
	expectedTop := []string{"A", "B"}
	if !T900x173rankPersistenceEqualSlices(r.TopK1, expectedTop) || !T900x173rankPersistenceEqualSlices(r.TopK2, expectedTop) {
		t.Fatalf("topks mismatch: %v vs %v", r.TopK1, r.TopK2)
	}
	if r.TiedCount1 != 3 || r.TiedCount2 != 3 {
		t.Fatalf("tied counts expected 3, got %d %d", r.TiedCount1, r.TiedCount2)
	}
}

func TestT900x173Turnover_K1andN(t *testing.T) {
	// k=1
	a := map[string]float64{"A": 10, "B": 9}
	b := map[string]float64{"B": 8, "A": 9}
	r1, err := T900x173Turnover(1, a, b)
	if err != nil {
		t.Fatalf("k1 unexpected error %v", err)
	}
	if r1.IntersectCount != 1 {
		t.Fatalf("k1 intersect expected 1 got %d", r1.IntersectCount)
	}
	if r1.UnionCount != 1 {
		t.Fatalf("k1 union expected 1 got %d", r1.UnionCount)
	}
	if r1.Jaccard != 1.0 {
		t.Fatalf("k1 jaccard expected 1 got %f", r1.Jaccard)
	}
	if r1.RetainedFraction != 1.0 {
		t.Fatalf("k1 retained expected 1 got %f", r1.RetainedFraction)
	}
	if r1.ReplacementFraction != 0.0 {
		t.Fatalf("k1 replacement expected 0 got %f", r1.ReplacementFraction)
	}

	// k=n
	r2, err := T900x173Turnover(2, a, b)
	if err != nil {
		t.Fatalf("k2 unexpected error %v", err)
	}
	if r2.IntersectCount != 2 {
		t.Fatalf("k2 intersect expected 2 got %d", r2.IntersectCount)
	}
	if r2.UnionCount != 2 {
		t.Fatalf("k2 union expected 2 got %d", r2.UnionCount)
	}
	if r2.Jaccard != 1.0 {
		t.Fatalf("k2 jaccard expected 1 got %f", r2.Jaccard)
	}
}

func TestT900x173Turnover_MismatchedUniverse(t *testing.T) {
	a := map[string]float64{"A": 10, "B": 9}
	b := map[string]float64{"A": 8, "C": 7}
	if _, err := T900x173Turnover(1, a, b); err == nil {
		t.Fatalf("expected error for mismatched universe, got none")
	}
}

func TestT900x173Turnover_Nonfinite(t *testing.T) {
	a := map[string]float64{"A": math.NaN()}
	b := map[string]float64{"A": 10}
	if _, err := T900x173Turnover(1, a, b); err == nil {
		t.Fatalf("expected error for NaN score, got none")
	}
}

func TestT900x173Turnover_Shuffled(t *testing.T) {
	a := map[string]float64{"B": 9, "A": 10, "C": 8}
	b := map[string]float64{"A": 5, "B": 4, "C": 3}
	r, err := T900x173Turnover(2, a, b)
	if err != nil {
		t.Fatalf("unexpected error %v", err)
	}
	expected1 := []string{"A", "B"}
	if !T900x173rankPersistenceEqualSlices(r.TopK1, expected1) {
		t.Fatalf("topk1 expected %v got %v", expected1, r.TopK1)
	}
}

func TestT900x173Turnover_NoMutation(t *testing.T) {
	a := map[string]float64{"A": 10, "B": 9}
	b := map[string]float64{"C": 8, "D": 7}
	aCopy := make(map[string]float64, len(a))
	for k, v := range a {
		aCopy[k] = v
	}
	bCopy := make(map[string]float64, len(b))
	for k, v := range b {
		bCopy[k] = v
	}
	_, _ = T900x173Turnover(1, a, b)
	if !T900x173equalMaps(a, aCopy) || !T900x173equalMaps(b, bCopy) {
		t.Fatalf("input maps were mutated")
	}
}

func T900x173rankPersistenceEqualSlices(a, b []string) bool {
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

func T900x173equalMaps(a, b map[string]float64) bool {
	if len(a) != len(b) {
		return false
	}
	for k, va := range a {
		vb, ok := b[k]
		if !ok || va != vb {
			return false
		}
	}
	return true
}

func TestT900x173RejectBlank(t *testing.T) {
	if r, e := T900x173Turnover(1, map[string]float64{"": 1}, map[string]float64{"": 2}); e == nil {
		t.Fatal("blank candidate accepted", r)
	}
}

func TestT900x173EntriesAndBudget(t *testing.T) {
	a := []T900x173RankEntry{{"B", 1}, {"A", 1}, {"C", 0}}
	b := []T900x173RankEntry{{"C", 2}, {"A", 1}, {"B", 0}}
	before := append([]T900x173RankEntry(nil), a...)
	r, e := T900x173TurnoverEntries(2, a, b)
	if e != nil || r.N != 3 || r.K != 2 || r.IntersectCount != 1 || r.TiedCount1 != 2 || r.TiedCount2 != 1 || !reflect.DeepEqual(r.TopK1, []string{"A", "B"}) || !reflect.DeepEqual(a, before) {
		t.Fatal(r, e)
	}
	a[0], a[2] = a[2], a[0]
	r2, e := T900x173TurnoverEntries(2, a, b)
	if e != nil || !reflect.DeepEqual(r, r2) {
		t.Fatal(r2, e)
	}
	a[0] = a[1]
	if _, e = T900x173TurnoverEntries(2, a, b); e == nil {
		t.Fatal("duplicate row accepted")
	}
	if _, e = T900x173TurnoverEntries(1, make([]T900x173RankEntry, T900x173MaxCandidates+1), make([]T900x173RankEntry, T900x173MaxCandidates+1)); e == nil {
		t.Fatal("unbounded candidate census")
	}
	if _, e = T900x173Turnover(1, map[string]float64{" A ": 1}, map[string]float64{" A ": 2}); e == nil {
		t.Fatal("noncanonical ID")
	}
}
