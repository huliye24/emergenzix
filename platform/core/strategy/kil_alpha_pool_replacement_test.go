package strategy

import "testing"

func TestKILAC05ReplacePoolAlpha(t *testing.T) {
	pools := []KILAC05AlphaPool{
		{ID: "A", Metric: 0.9, Cost: 1.2},
		{ID: "B", Metric: 0.4, Cost: 1.0},
		{ID: "C", Metric: 0.5, Cost: 1.5},
	}
	retain, replace := KILAC05ReplacePoolAlpha(pools, 0.5)
	// Expected: retain A and C (since 0.5 is threshold and rule >=), replace B
	if want := []string{"A", "C"}; len(retain) != len(want) {
		t.Fatalf("expected %v retained, got %v", want, retain)
	} else {
		for i, v := range want {
			if retain[i] != v {
				t.Fatalf("retained[%d] should be %s, got %s", i, v, retain[i])
			}
		}
	}
	if want := []string{"B"}; len(replace) != len(want) {
		t.Fatalf("expected %v replaced, got %v", want, replace)
	} else {
		if replace[0] != "B" {
			t.Fatalf("expected B to be replaced, got %s", replace[0])
		}
	}
}
