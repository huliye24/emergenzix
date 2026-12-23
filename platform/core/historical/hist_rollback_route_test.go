package historical

import (
	"context"
	"testing"
	"time"
)

func TestHistRollbackRoute_RollbackClearsDecisions(t *testing.T) {
	// Setup initial experiment result with a single decision.
	re := &ExperimentResult{ArmResults: []ArmResult{{
		Symbol:     "BTCUSD",
		StrategyID: "strategy1",
		Decisions: []Decision{{
			Timestamp: time.Now(),
			Action:    "buy",
			Amount:    10.0,
		}},
	}}}

	// Create the route and perform rollback.
	route := NewHistRollbackRoute()
	newRes, err := route.Rollback(context.Background(), re)
	if err != nil {
		t.Fatalf("rollback returned error: %v", err)
	}

	// Verify decisions are cleared.
	if len(newRes.ArmResults[0].Decisions) != 0 {
		t.Fatalf("expected decisions to be cleared after rollback")
	}

	// Verify state fields are reset.
	if newRes.ArmResults[0].Position != 0 || newRes.ArmResults[0].EquitySummary != 0 {
		t.Fatalf("expected position and equity summary to be reset, got %v %v", newRes.ArmResults[0].Position, newRes.ArmResults[0].EquitySummary)
	}

	// Verify evidence hash is produced.
	if newRes.EvidenceHash == "" {
		t.Fatalf("expected evidence hash to be non-empty")
	}
}

func TestHistRollbackRoute_RollbackNilResult(t *testing.T) {
	route := NewHistRollbackRoute()
	_, err := route.Rollback(context.Background(), nil)
	if err == nil {
		t.Fatalf("expected error when passing nil result")
	}
}
