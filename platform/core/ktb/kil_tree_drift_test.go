package ktb

import (
	"testing"
)

func TestHashDeterministic(t *testing.T) {
	r1 := NewTreeRecord([]string{"b", "a", "c", "a"})
	r2 := NewTreeRecord([]string{"a", "b", "c"})
	if h1 := r1.Hash(); h1 != r2.Hash() {
		t.Fatalf("hashes differ: %s vs %s", h1, r2.Hash())
	}
}

func TestDiffWorks(t *testing.T) {
	t1 := NewTreeRecord([]string{"a", "b", "c"})
	t2 := NewTreeRecord([]string{"b", "c", "d"})
	diff := t1.Diff(t2)
	expected := []string{"-a", "+d"}
	if len(diff) != len(expected) {
		t.Fatalf("diff length %d, expected %d", len(diff), len(expected))
	}
	for i, exp := range expected {
		if diff[i] != exp {
			t.Fatalf("diff element %d: got %s, want %s", i, diff[i], exp)
		}
	}
}

func TestDiffEmpty(t *testing.T) {
	t1 := NewTreeRecord([]string{})
	t2 := NewTreeRecord([]string{"x"})
	diff := t1.Diff(t2)
	if len(diff) != 1 || diff[0] != "+x" {
		t.Fatalf("diff expected [+x], got %v", diff)
	}
}
