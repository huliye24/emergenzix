package historical

import "testing"

func c185EqualDepthSlices(a, b []DepthLevel) bool {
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
	bids := []DepthLevel{{Price: 10.0, Size: 5.0}, {Price: 9.0, Size: 3.0}}
	asks := []DepthLevel{{Price: 10.5, Size: 4.0}, {Price: 11.0, Size: 2.0}}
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
	bids := []DepthLevel{{Price: 20.0, Size: 1.0}, {Price: 19.0, Size: 1.0}}
	asks := []DepthLevel{{Price: 20.5, Size: 1.0}, {Price: 21.0, Size: 1.0}}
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
	bids := []DepthLevel{{Price: 12.0, Size: 0.0}, {Price: 11.0, Size: 0.0}}
	asks := []DepthLevel{{Price: 12.5, Size: 0.0}, {Price: 13.0, Size: 0.0}}
	cutoffs := []int{1, 2}
	if _, err := ComputeProfiles(bids, asks, cutoffs); err == nil {
		t.Fatal("zero total depth must be undefined/error")
	}
}

func TestComputeProfilesErrorInsufficientLevels(t *testing.T) {
	bids := []DepthLevel{{Price: 10.0, Size: 5.0}}
	asks := []DepthLevel{{Price: 10.5, Size: 4.0}}
	if _, err := ComputeProfiles(bids, asks, []int{2}); err == nil {
		t.Fatalf("expected error for cutoff exceeding level count")
	}
}

func TestComputeProfilesErrorCrossedTop(t *testing.T) {
	bids := []DepthLevel{{Price: 10.0, Size: 5.0}}
	asks := []DepthLevel{{Price: 9.5, Size: 4.0}}
	if _, err := ComputeProfiles(bids, asks, []int{1}); err == nil {
		t.Fatalf("expected error for crossed top")
	}
}

func TestComputeProfilesErrorMalformedAskOrder(t *testing.T) {
	bids := []DepthLevel{{Price: 10.0, Size: 5.0}}
	asks := []DepthLevel{{Price: 10.5, Size: 4.0}, {Price: 10.4, Size: 2.0}}
	if _, err := ComputeProfiles(bids, asks, []int{1}); err == nil {
		t.Fatalf("expected error for descending ask order")
	}
}

func TestComputeProfilesErrorDuplicatePrice(t *testing.T) {
	bids := []DepthLevel{{Price: 10.0, Size: 5.0}, {Price: 10.0, Size: 3.0}}
	asks := []DepthLevel{{Price: 10.5, Size: 4.0}}
	if _, err := ComputeProfiles(bids, asks, []int{1}); err == nil {
		t.Fatalf("expected error for duplicate bid price")
	}
}

func TestComputeProfilesErrorDuplicateAskPrice(t *testing.T) {
	bids := []DepthLevel{{Price: 10.0, Size: 5.0}}
	asks := []DepthLevel{{Price: 10.5, Size: 4.0}, {Price: 10.5, Size: 2.0}}
	if _, err := ComputeProfiles(bids, asks, []int{1}); err == nil {
		t.Fatalf("expected error for duplicate ask price")
	}
}

func TestComputeProfilesErrorCutoffsNotIncreasing(t *testing.T) {
	bids := []DepthLevel{{Price: 10.0, Size: 5.0}}
	asks := []DepthLevel{{Price: 10.5, Size: 4.0}}
	if _, err := ComputeProfiles(bids, asks, []int{1, 1}); err == nil {
		t.Fatalf("expected error for non‑increasing cutoffs")
	}
}

func TestComputeProfilesErrorEmptyLevels(t *testing.T) {
	if _, err := ComputeProfiles([]DepthLevel{}, []DepthLevel{{Price: 10.5, Size: 4.0}}, []int{1}); err == nil {
		t.Fatalf("expected error for empty bid levels")
	}
	if _, err := ComputeProfiles([]DepthLevel{{Price: 10.0, Size: 5.0}}, []DepthLevel{}, []int{1}); err == nil {
		t.Fatalf("expected error for empty ask levels")
	}
}

func TestComputeProfilesErrorCutoffZeroOrNegative(t *testing.T) {
	bids := []DepthLevel{{Price: 10.0, Size: 5.0}}
	asks := []DepthLevel{{Price: 10.5, Size: 4.0}}
	if _, err := ComputeProfiles(bids, asks, []int{0}); err == nil {
		t.Fatalf("expected error for zero cutoff")
	}
	if _, err := ComputeProfiles(bids, asks, []int{-1}); err == nil {
		t.Fatalf("expected error for negative cutoff")
	}
}

func TestComputeProfilesErrorOverflow(t *testing.T) {
	bids := []DepthLevel{{Price: 10.0, Size: 1e308}, {Price: 9.0, Size: 1e308}}
	asks := []DepthLevel{{Price: 10.5, Size: 1.0}}
	if _, err := ComputeProfiles(bids, asks, []int{1}); err == nil {
		t.Fatalf("expected error for overflow in cumulative size")
	}
}

func TestComputeProfilesNoMutation(t *testing.T) {
	bids := []DepthLevel{{Price: 10.0, Size: 5.0}}
	asks := []DepthLevel{{Price: 10.5, Size: 4.0}}
	cutoffs := []int{1}
	originalBids := make([]DepthLevel, len(bids))
	copy(originalBids, bids)
	originalAsks := make([]DepthLevel, len(asks))
	copy(originalAsks, asks)
	_, err := ComputeProfiles(bids, asks, cutoffs)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !c185EqualDepthSlices(bids, originalBids) || !c185EqualDepthSlices(asks, originalAsks) {
		t.Fatalf("input slices were mutated")
	}
}

func TestComputeProfilesCrossedTopWithDeepBid(t *testing.T) {
	bids := []DepthLevel{{Price: 10.0, Size: 5.0}, {Price: 8.0, Size: 3.0}}
	asks := []DepthLevel{{Price: 9.0, Size: 4.0}}
	if _, err := ComputeProfiles(bids, asks, []int{1}); err == nil {
		t.Fatal("top bid crossing ask must be rejected")
	}
}
