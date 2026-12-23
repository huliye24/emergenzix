package ktb

import "testing"

func TestKILMinimalConflict(t *testing.T) {
	cases := []struct {
		name        string
		failures    [][]string
		wantMinimal [][]string
		wantMissing [][]string
	}{
		{
			name:        "simple",
			failures:    [][]string{{"A"}, {"A", "B"}, {"B"}},
			wantMinimal: [][]string{{"A"}, {"B"}},
			wantMissing: [][]string{},
		},
		{
			name:        "subset",
			failures:    [][]string{{"A", "B"}, {"A"}},
			wantMinimal: [][]string{{"A"}},
			wantMissing: [][]string{},
		},
		{
			name:        "missing sub",
			failures:    [][]string{{"A", "B"}, {"C"}},
			wantMinimal: [][]string{{"A", "B"}, {"C"}},
			wantMissing: [][]string{{"A"}, {"B"}},
		},
		{
			name:        "none",
			failures:    [][]string{},
			wantMinimal: [][]string{},
			wantMissing: [][]string{},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			res := KILMinimalConflict(tc.failures)
			// compare minimal and missing ignoring order
			if !eqSetSlice(res.Minimal, wantPatchSets(tc.wantMinimal)) {
				t.Fatalf("minimal mismatch: got %v want %v", res.Minimal, tc.wantMinimal)
			}
			if !eqSetSlice(res.Missing, wantPatchSets(tc.wantMissing)) {
				t.Fatalf("missing mismatch: got %v want %v", res.Missing, tc.wantMissing)
			}
		})
	}
}

func wantPatchSets(x [][]string) []PatchSet {
	out := make([]PatchSet, len(x))
	for i := range x {
		out[i] = PatchSet(x[i])
	}
	return out
}
