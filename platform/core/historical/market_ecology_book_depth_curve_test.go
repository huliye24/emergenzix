package historical

import "testing"

func TestComputeDepthCurveBasic(t *testing.T) {
	bids := []R275DepthLevel{{Price: 100.0, Qty: 10}, {Price: 99.0, Qty: 5}}
	asks := []R275DepthLevel{{Price: 101.0, Qty: 8}, {Price: 102.0, Qty: 12}}
	mid, bidB, askB, err := ComputeDepthCurve(bids, asks, 100)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if mid != 100.5 {
		t.Fatalf("mid should be 100.5, got %v", mid)
	}
	if len(bidB) != 2 || len(askB) != 2 {
		t.Fatalf("expected 2 bid and 2 ask buckets, got %d %d", len(bidB), len(askB))
	}
	// Check cumulative qty in first bid bucket corresponds to price 100.0
	if bidB[0].Qty != 10 || askB[0].Qty != 8 {
		t.Fatalf("unexpected first bucket qty: %v %v", bidB[0].Qty, askB[0].Qty)
	}
}

func TestComputeDepthCurveAggregatesDuplicates(t *testing.T) {
	bids := []R275DepthLevel{{Price: 100.0, Qty: 3}, {Price: 100.0, Qty: 7}}
	asks := []R275DepthLevel{{Price: 101.0, Qty: 4}, {Price: 101.0, Qty: 6}}
	mid, bidB, askB, err := ComputeDepthCurve(bids, asks, 1000)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if mid != 100.5 {
		t.Fatalf("mid should be 100.5, got %v", mid)
	}
	if len(bidB) != 1 || len(askB) != 1 {
		t.Fatalf("expected single aggregated bucket, got %d %d", len(bidB), len(askB))
	}
	if bidB[0].Qty != 10 || askB[0].Qty != 10 {
		t.Fatalf("aggregate qty incorrect: %d %d", bidB[0].Qty, askB[0].Qty)
	}
}

func TestComputeDepthCurveCrossError(t *testing.T) {
	bids := []R275DepthLevel{{Price: 101.0, Qty: 10}}
	asks := []R275DepthLevel{{Price: 100.0, Qty: 8}}
	_, _, _, err := ComputeDepthCurve(bids, asks, 100)
	if err == nil {
		t.Fatal("expected error on crossing prices, got none")
	}
}

func TestComputeDepthCurveEmptySide(t *testing.T) {
	bids := []R275DepthLevel{}
	asks := []R275DepthLevel{{Price: 102.0, Qty: 5}}
	mid, bidB, askB, err := ComputeDepthCurve(bids, asks, 100)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if mid != 102.0 {
		t.Fatalf("mid should equal best ask 102.0, got %v", mid)
	}
	if len(bidB) != 0 {
		t.Fatalf("bid buckets should be empty, got %d", len(bidB))
	}
	if len(askB) != 1 {
		t.Fatalf("ask buckets should have one entry, got %d", len(askB))
	}
}

func TestComputeDepthCurveInvalidInterval(t *testing.T) {
	bids := []R275DepthLevel{{Price: 100.0, Qty: 10}}
	asks := []R275DepthLevel{{Price: 101.0, Qty: 5}}
	_, _, _, err := ComputeDepthCurve(bids, asks, 0)
	if err == nil {
		t.Fatal("expected error for non‑positive intervalBP, got none")
	}
}
