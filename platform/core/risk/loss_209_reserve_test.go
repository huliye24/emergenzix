package risk

import (
	"testing"

	"github.com/huliye24/emergenzix/platform/core/domain"
)

func TestReserver(t *testing.T) {
	r := NewReserver()

	tr1 := domain.Tranche{ID: "t1", Instrument: "BTCUSDT", Side: domain.Long, Entry: 50000, Stop: 40000, Qty: 10, RiskUSDT: 1000}
	if err := r.Add("acct1", "intent1", tr1); err != nil {
		t.Fatalf("unexpected error adding first reservation: %v", err)
	}
	if got := r.TotalRisk(); got != 1000 {
		t.Fatalf("expected total risk 1000, got %v", got)
	}

	tr2 := domain.Tranche{ID: "t2", Instrument: "ETHUSDT", Side: domain.Short, Entry: 2000, Stop: 2500, Qty: 5, RiskUSDT: 2000}
	if err := r.Add("acct1", "intent2", tr2); err != nil {
		t.Fatalf("unexpected error adding second reservation: %v", err)
	}
	if got := r.TotalRisk(); got != 3000 {
		t.Fatalf("expected total risk 3000, got %v", got)
	}

	// duplicate key should fail
	if err := r.Add("acct1", "intent1", tr1); err == nil {
		t.Fatalf("expected error on duplicate add, got nil")
	}

	// reduce partial
	if err := r.Reduce("acct1", "intent1", 5, 500); err != nil {
		t.Fatalf("unexpected error reducing: %v", err)
	}
	if got := r.TotalRisk(); got != 2500 {
		t.Fatalf("expected total risk 2500 after partial reduce, got %v", got)
	}

	// reduce remaining, should delete reservation
	if err := r.Reduce("acct1", "intent1", 5, 500); err != nil {
		t.Fatalf("unexpected error on full reduce: %v", err)
	}
	if got := r.TotalRisk(); got != 2000 {
		t.Fatalf("expected total risk 2000 after complete reduce, got %v", got)
	}

	r.Release("acct1", "intent2")
	if got := r.TotalRisk(); got != 0 {
		t.Fatalf("expected total risk 0 after release, got %v", got)
	}
}
