package strategy

import "testing"

// helper to compare slices
func equalSlices(a, b []string) bool {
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

func TestKRAClassicC187AblateBasic(t *testing.T) {
	conds := []string{"a", "ab", "abc", "xyz", "xy"}
	kc := NewKRAClassicC187(conds)
	out := kc.Ablade()
	want := []string{"ab", "abc", "xyz"}
	if !equalSlices(out, want) {
		t.Fatalf("unexpected ablation result: want %v got %v", want, out)
	}
}

func TestKRAClassicC187AblateDuplicates(t *testing.T) {
	conds := []string{"ab", "ab", "abc", "abc", "a"}
	kc := NewKRAClassicC187(conds)
	out := kc.Ablade()
	// 'a' is redundant as prefix of 'ab' and 'abc'; duplicates removed.
	want := []string{"ab", "abc"}
	if !equalSlices(out, want) {
		t.Fatalf("unexpected ablation result (duplicates): want %v got %v", want, out)
	}
}

func TestKRAClassicC187Empty(t *testing.T) {
	kc := NewKRAClassicC187([]string{})
	if got := kc.Ablade(); len(got) != 0 {
		t.Fatalf("expected empty result for empty input, got %v", got)
	}
}

