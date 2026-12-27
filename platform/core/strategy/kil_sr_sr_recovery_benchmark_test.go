package strategy

import (
	"math"
	"testing"
)

func TestKILSR12BenchmarkSimple(t *testing.T) {
	b := &KILSR12Benchmark{}
	b.Add(KILSR12Proposal{Arm: ArmGPOnly, OK: true, Cost: 10})
	b.Add(KILSR12Proposal{Arm: ArmGPOnly, OK: false, Cost: 15})
	b.Add(KILSR12Proposal{Arm: ArmRLOnly, OK: true, Cost: 20})

	stats := b.Summary()
	if got, ok := stats[ArmGPOnly]; !ok {
		t.Fatalf("missing stats for %s", ArmGPOnly)
	} else {
		if got.Total != 2 || got.Success != 1 || got.Fail != 1 || got.TotalCost != 25 {
			t.Fatalf("unexpected stats for %s: %+v", ArmGPOnly, got)
		}
	}
	if got, ok := stats[ArmRLOnly]; !ok {
		t.Fatalf("missing stats for %s", ArmRLOnly)
	} else if got.Total != 1 || got.Success != 1 || got.Fail != 0 || got.TotalCost != 20 {
		t.Fatalf("unexpected stats for %s: %+v", ArmRLOnly, got)
	}

	// Recovery rate
	if rate := b.RecoveryRate(ArmGPOnly); rate != 0.5 {
		t.Fatalf("unexpected recovery rate for %s: %v", ArmGPOnly, rate)
	}
	if rate := b.RecoveryRate(ArmRLOnly); rate != 1.0 {
		t.Fatalf("unexpected recovery rate for %s: %v", ArmRLOnly, rate)
	}

	// Compare canonical
	rec := b.CompareCanonicalRecovery()
	if rec[ArmGPOnly] != 0.5 || rec[ArmRLOnly] != 1.0 {
		t.Fatalf("unexpected compare rec: %+v", rec)
	}
}

func TestKILSR12BenchmarkNoProposals(t *testing.T) {
	b := &KILSR12Benchmark{}
	if !math.IsNaN(b.RecoveryRate(ArmUniformTypedRandom)) {
		t.Fatalf("expected NaN for arm with no proposals")
	}
}
