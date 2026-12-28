package historical

import (
	"math"
	"testing"
	"time"
)

func T900x184approxEqual(a, b, tol float64) bool {
	return math.Abs(a-b) <= tol
}

func TestT900x184ComputeMetrics_ValidEqualMid(t *testing.T) {
	q := T900x184Quote{BidPrice: 100, AskPrice: 100, BidSize: 10, AskSize: 10, Timestamp: time.Now().Add(-time.Second)}
	m, err := T900x184ComputeMetrics(q)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !T900x184approxEqual(m.Midpoint, 100, 1e-9) {
		t.Errorf("midpoint %v, want 100", m.Midpoint)
	}
	if !T900x184approxEqual(m.SpreadAbsBP, 0, 1e-9) {
		t.Errorf("abs spread %v, want 0", m.SpreadAbsBP)
	}
	if !T900x184approxEqual(m.SpreadRelBP, 0, 1e-9) {
		t.Errorf("rel spread %v, want 0", m.SpreadRelBP)
	}
	if !T900x184approxEqual(m.Imbalance, 0, 1e-9) {
		t.Errorf("imbalance %v, want 0", m.Imbalance)
	}
	if !T900x184approxEqual(m.WeightedMidpoint, 100, 1e-9) {
		t.Errorf("weighted %v, want 100", m.WeightedMidpoint)
	}
}

func TestT900x184ComputeMetrics_DominantBid(t *testing.T) {
	q := T900x184Quote{BidPrice: 99, AskPrice: 101, BidSize: 20, AskSize: 5, Timestamp: time.Now().Add(-time.Second)}
	m, err := T900x184ComputeMetrics(q)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	expectedMid := 100.0
	if !T900x184approxEqual(m.Midpoint, expectedMid, 1e-9) {
		t.Errorf("midpoint %v, want %v", m.Midpoint, expectedMid)
	}
	if !T900x184approxEqual(m.SpreadAbsBP, 100*(101-99)/expectedMid, 1e-6) {
		t.Errorf("abs spread %v wrong", m.SpreadAbsBP)
	}
	expectedImb := (20.0 - 5.0) / 25.0
	if !T900x184approxEqual(m.Imbalance, expectedImb, 1e-9) {
		t.Errorf("imbalance %v, want %v", m.Imbalance, expectedImb)
	}
	expectedWeighted := (101*20 + 99*5) / 25.0
	if !T900x184approxEqual(m.WeightedMidpoint, expectedWeighted, 1e-9) {
		t.Errorf("weighted %v, want %v", m.WeightedMidpoint, expectedWeighted)
	}
}

func TestT900x184ComputeMetrics_CrossedBidAsk(t *testing.T) {
	q := T900x184Quote{BidPrice: 102, AskPrice: 100, BidSize: 10, AskSize: 10, Timestamp: time.Now().Add(-time.Second)}
	_, err := T900x184ComputeMetrics(q)
	if err == nil {
		t.Error("expected error for crossed bid>ask, got none")
	}
}

func TestT900x184ComputeMetrics_ZeroOneSided(t *testing.T) {
	q := T900x184Quote{BidPrice: 100, AskPrice: 101, BidSize: 0, AskSize: 10, Timestamp: time.Now().Add(-time.Second)}
	m, err := T900x184ComputeMetrics(q)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	// weighted midpoint should be bid price since only bid price weighted heavier (formula)
	if !T900x184approxEqual(m.WeightedMidpoint, 100, 1e-9) {
		t.Errorf("weighted %v, want 100", m.WeightedMidpoint)
	}
}

func TestT900x184ComputeMetrics_MissingTimestamp(t *testing.T) {
	q := T900x184Quote{BidPrice: 100, AskPrice: 100, BidSize: 10, AskSize: 10}
	_, err := T900x184ComputeMetrics(q)
	if err == nil {
		t.Error("expected error for missing timestamp, got none")
	}
}

func TestT900x184ComputeMetrics_FutureTimestamp(t *testing.T) {
	q := T900x184Quote{BidPrice: 100, AskPrice: 100, BidSize: 10, AskSize: 10, Timestamp: time.Now().Add(time.Hour)}
	_, err := T900x184ComputeMetrics(q)
	if err == nil {
		t.Error("expected error for future timestamp, got none")
	}
}

func TestT900x184ComputeMetrics_Nonfinite(t *testing.T) {
	q := T900x184Quote{BidPrice: math.NaN(), AskPrice: 100, BidSize: 10, AskSize: 10, Timestamp: time.Now().Add(-time.Second)}
	_, err := T900x184ComputeMetrics(q)
	if err == nil {
		t.Error("expected error for nonfinite price, got none")
	}
}

func TestT900x184ComputeMetrics_Overflow(t *testing.T) {
	big := 1e308
	q := T900x184Quote{BidPrice: big, AskPrice: big, BidSize: big, AskSize: big, Timestamp: time.Now().Add(-time.Second)}
	_, err := T900x184ComputeMetrics(q)
	if err == nil {
		t.Error("expected overflow error, got none")
	}
}
