package strategy

import (
	"testing"

	"github.com/huliye24/emergenzix/platform/core/domain"
)

func TestBuildBatchExitDecisions_Valid(t *testing.T) {
	side := domain.Long
	qty := 10.0
	bands := []float64{100.0, 200.0, 300.0}
	dec := BuildBatchExitDecisions(side, qty, bands)
	if len(dec) != len(bands) {
		t.Fatalf("expected %d decisions, got %d", len(bands), len(dec))
	}
	for i, d := range dec {
		if d.Kind != domain.DecisionReduce {
			t.Fatalf("decision %d: expected kind %s, got %s", i, domain.DecisionReduce, d.Kind)
		}
		if d.Side != side {
			t.Fatalf("decision %d: expected side %s, got %s", i, side, d.Side)
		}
		expectedRisk := bands[i] * qty
		if d.RiskUSDT != expectedRisk {
			t.Fatalf("decision %d: expected risk %f, got %f", i, expectedRisk, d.RiskUSDT)
		}
	}
}

func TestBuildBatchExitDecisions_Invalid(t *testing.T) {
	side := domain.Flat
	if dec := BuildBatchExitDecisions(side, 10, []float64{100}); dec != nil {
		t.Fatalf("expected nil for flat side, got %v", dec)
	}
	if dec := BuildBatchExitDecisions(domain.Short, 0, []float64{100}); dec != nil {
		t.Fatalf("expected nil for zero qty, got %v", dec)
	}
	if dec := BuildBatchExitDecisions(domain.Long, 10, nil); dec != nil {
		t.Fatalf("expected nil for empty bands, got %v", dec)
	}
}
