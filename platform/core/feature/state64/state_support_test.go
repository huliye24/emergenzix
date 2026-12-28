package state64

import "testing"

func TestStateSupportAllReachable(t *testing.T) {
	rules := AllReachable()
	classifier := NewStateSupport(rules, 3)
	counts := map[uint8]int{0: 0, 1: 2, 2: 3, 3: 5}
	res, err := classifier.Classify(counts)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	// Verify specific classifications
	for _, r := range res {
		switch r.State {
		case 0:
			if r.Class != StateSupportReachableUnobserved {
				t.Fatalf("state 0 expected %s got %s", StateSupportReachableUnobserved, r.Class)
			}
		case 1:
			if r.Class != StateSupportBelowMin {
				t.Fatalf("state 1 expected %s got %s", StateSupportBelowMin, r.Class)
			}
		case 2:
			if r.Class != StateSupportSupported {
				t.Fatalf("state 2 expected %s got %s", StateSupportSupported, r.Class)
			}
		case 3:
			if r.Class != StateSupportSupported {
				t.Fatalf("state 3 expected %s got %s", StateSupportSupported, r.Class)
			}
		}
	}
}

func TestStateSupportContradictionUnreachableObserved(t *testing.T) {
	var rules StateSupportRuleTable
	rules[4] = false
	classifier := NewStateSupport(rules, 1)
	counts := map[uint8]int{4: 1}
	_, err := classifier.Classify(counts)
	if err == nil {
		t.Fatal("expected error for observed unreachable state")
	}
}

func TestStateSupportNegativeCount(t *testing.T) {
	classifier := NewStateSupport(AllReachable(), 1)
	counts := map[uint8]int{5: -1}
	_, err := classifier.Classify(counts)
	if err == nil {
		t.Fatal("expected error for negative count")
	}
}

func TestStateSupportZeroObservations(t *testing.T) {
	classifier := NewStateSupport(AllReachable(), 1)
	res, err := classifier.Classify(map[uint8]int{6: 0})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(res) != 64 {
		t.Fatalf("unexpected number of results: %d", len(res))
	}
	// state6 should be reach_unobs
	if res[6].Class != StateSupportReachableUnobserved {
		t.Fatalf("state 6 expected %s got %s", StateSupportReachableUnobserved, res[6].Class)
	}
}

func TestStateSupportThresholdEquality(t *testing.T) {
	classifier := NewStateSupport(AllReachable(), 2)
	res, err := classifier.Classify(map[uint8]int{7: 2})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if res[7].Class != StateSupportSupported {
		t.Fatalf("state 7 expected %s got %s", StateSupportSupported, res[7].Class)
	}
}

func TestPhaseCounts(t *testing.T) {
	reachable := []uint8{10, 20}
	min := 2
	counts := map[uint8]int{10: 1, 20: 0, 30: 1}
	res, err := PhaseCounts(counts, reachable, min)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	// state10 below_min, state20 reach_unobs, state30 unreachable
	if res[10].Class != StateSupportBelowMin {
		t.Fatalf("state10 expected %s got %s", StateSupportBelowMin, res[10].Class)
	}
	if res[20].Class != StateSupportReachableUnobserved {
		t.Fatalf("state20 expected %s got %s", StateSupportReachableUnobserved, res[20].Class)
	}
	if res[30].Class != StateSupportUnreachable {
		t.Fatalf("state30 expected %s got %s", StateSupportUnreachable, res[30].Class)
	}
}

// Benchmarks to observe allocation/latency benefit of preallocated labels
func BenchmarkClassify(b *testing.B) {
	rules := AllReachable()
	classifier := NewStateSupport(rules, 3)
	counts := make(map[uint8]int, 64)
	for i := 0; i < 64; i++ {
		counts[uint8(i)] = i % 5
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, err := classifier.Classify(counts)
		if err != nil {
			b.Fatalf("unexpected error: %v", err)
		}
	}
}

func BenchmarkPhaseCounts(b *testing.B) {
	reachable := []uint8{0, 1, 2, 3, 4, 5}
	min := 2
	counts := make(map[uint8]int, 64)
	for i := 0; i < 64; i++ {
		counts[uint8(i)] = i % 5
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, err := PhaseCounts(counts, reachable, min)
		if err != nil {
			b.Fatalf("unexpected error: %v", err)
		}
	}
}
