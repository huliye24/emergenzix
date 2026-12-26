package historical

import "math"

import "testing"

func equalDepthSlices(a, b []R185DepthLevel) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i].Price != b[i].Price || a[i].Size != b[i].Size {
			return false
		}
	}
	return true
}

func TestComputeProfilesBasic(t *testing.T) {
	bids := []R185DepthLevel{{Price: 10.0, Size: 5.0}, {Price: 9.0, Size: 3.0}}
	asks := []R185DepthLevel{{Price: 10.5, Size: 4.0}, {Price: 11.0, Size: 2.0}}
	cutoffs := []int{1, 2}
	expected := []ImbalanceProfile{
		{Level: 1, BidSize: 5.0, AskSize: 4.0, Imbalance: (5.0 - 4.0) / 9.0},
		{Level: 2, BidSize: 8.0, AskSize: 6.0, Imbalance: (8.0 - 6.0) / 14.0},
	}
	got, err := ComputeProfiles(bids, asks, cutoffs)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !EqualProfiles(got, expected) {
		t.Fatalf("profiles differ. got %+v, expected %+v", got, expected)
	}
}

func TestComputeProfilesBalanced(t *testing.T) {
	bids := []R185DepthLevel{{Price: 20.0, Size: 1.0}, {Price: 19.0, Size: 1.0}}
	asks := []R185DepthLevel{{Price: 20.5, Size: 1.0}, {Price: 21.0, Size: 1.0}}
	cutoffs := []int{1, 2}
	got, err := ComputeProfiles(bids, asks, cutoffs)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	for _, p := range got {
		if p.Imbalance != 0.0 {
			t.Fatalf("expected zero imbalance, got %v", p.Imbalance)
		}
	}
}

func TestComputeProfilesZeroSizes(t *testing.T) {
	bids := []R185DepthLevel{{Price: 12.0, Size: 0.0}, {Price: 11.0, Size: 0.0}}
	asks := []R185DepthLevel{{Price: 12.5, Size: 0.0}, {Price: 13.0, Size: 0.0}}
	cutoffs := []int{1, 2}
	got, err := ComputeProfiles(bids, asks, cutoffs)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	for _, p := range got {
		if p.BidSize != 0.0 || p.AskSize != 0.0 || p.Imbalance != 0.0 {
			t.Fatalf("expected all zeros, got %+v", p)
		}
	}
}

func TestComputeProfilesErrorInsufficientLevels(t *testing.T) {
	bids := []R185DepthLevel{{Price: 10.0, Size: 5.0}}
	asks := []R185DepthLevel{{Price: 10.5, Size: 4.0}}
	if _, err := ComputeProfiles(bids, asks, []int{2}); err == nil {
		t.Fatalf("expected error for cutoff exceeding level count")
	}
}

func TestComputeProfilesErrorCrossedTop(t *testing.T) {
	bids := []R185DepthLevel{{Price: 10.0, Size: 5.0}}
	asks := []R185DepthLevel{{Price: 9.5, Size: 4.0}}
	if _, err := ComputeProfiles(bids, asks, []int{1}); err == nil {
		t.Fatalf("expected error for crossed top")
	}
}

func TestComputeProfilesErrorMalformedAskOrder(t *testing.T) {
	bids := []R185DepthLevel{{Price: 10.0, Size: 5.0}}
	asks := []R185DepthLevel{{Price: 10.5, Size: 4.0}, {Price: 10.4, Size: 2.0}}
	if _, err := ComputeProfiles(bids, asks, []int{1}); err == nil {
		t.Fatalf("expected error for descending ask order")
	}
}

func TestComputeProfilesErrorDuplicatePrice(t *testing.T) {
	bids := []R185DepthLevel{{Price: 10.0, Size: 5.0}, {Price: 10.0, Size: 3.0}}
	asks := []R185DepthLevel{{Price: 10.5, Size: 4.0}}
	if _, err := ComputeProfiles(bids, asks, []int{1}); err == nil {
		t.Fatalf("expected error for duplicate bid price")
	}
}

func TestComputeProfilesErrorDuplicateAskPrice(t *testing.T) {
	bids := []R185DepthLevel{{Price: 10.0, Size: 5.0}}
	asks := []R185DepthLevel{{Price: 10.5, Size: 4.0}, {Price: 10.5, Size: 2.0}}
	if _, err := ComputeProfiles(bids, asks, []int{1}); err == nil {
		t.Fatalf("expected error for duplicate ask price")
	}
}

func TestComputeProfilesErrorCutoffsNotIncreasing(t *testing.T) {
	bids := []R185DepthLevel{{Price: 10.0, Size: 5.0}}
	asks := []R185DepthLevel{{Price: 10.5, Size: 4.0}}
	if _, err := ComputeProfiles(bids, asks, []int{1, 1}); err == nil {
		t.Fatalf("expected error for non‑increasing cutoffs")
	}
}

func TestComputeProfilesErrorEmptyLevels(t *testing.T) {
	if _, err := ComputeProfiles([]R185DepthLevel{}, []R185DepthLevel{{Price: 10.5, Size: 4.0}}, []int{1}); err == nil {
		t.Fatalf("expected error for empty bid levels")
	}
	if _, err := ComputeProfiles([]R185DepthLevel{{Price: 10.0, Size: 5.0}}, []R185DepthLevel{}, []int{1}); err == nil {
		t.Fatalf("expected error for empty ask levels")
	}
}

func TestComputeProfilesErrorCutoffZeroOrNegative(t *testing.T) {
	bids := []R185DepthLevel{{Price: 10.0, Size: 5.0}}
	asks := []R185DepthLevel{{Price: 10.5, Size: 4.0}}
	if _, err := ComputeProfiles(bids, asks, []int{0}); err == nil {
		t.Fatalf("expected error for zero cutoff")
	}
	if _, err := ComputeProfiles(bids, asks, []int{-1}); err == nil {
		t.Fatalf("expected error for negative cutoff")
	}
}

func TestComputeProfilesErrorOverflow(t *testing.T) {
	// Use a very large size to trigger overflow to +Inf
	bids := []R185DepthLevel{{Price: 10.0, Size: math.Inf(1)}}
	asks := []R185DepthLevel{{Price: 10.5, Size: math.Inf(1)}}
	if _, err := ComputeProfiles(bids, asks, []int{1}); err == nil {
		t.Fatalf("expected error for overflow in cumulative size")
	}
}

func TestComputeProfilesNoMutation(t *testing.T) {
	bids := []R185DepthLevel{{Price: 10.0, Size: 5.0}}
	asks := []R185DepthLevel{{Price: 10.5, Size: 4.0}}
	cutoffs := []int{1}
	originalBids := make([]R185DepthLevel, len(bids))
	copy(originalBids, bids)
	originalAsks := make([]R185DepthLevel, len(asks))
	copy(originalAsks, asks)
	_, err := ComputeProfiles(bids, asks, cutoffs)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !equalDepthSlices(bids, originalBids) || !equalDepthSlices(asks, originalAsks) {
		t.Fatalf("input slices were mutated")
	}
}
