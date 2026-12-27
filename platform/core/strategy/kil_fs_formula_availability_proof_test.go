package strategy

import (
	"math"
	"testing"
)

func TestKILFS04AvailabilityProof_ValidCase(t *testing.T) {
	features := []KILFS04Feature{{ID: "f1", AvailableUntil: 1000, Lag: 10, Horizon: 20}}
	res := KILFS04AvailabilityProof(features, 2000)
	if !res.Valid || res.UpperBound != 1030 {
		t.Fatalf("expected valid upper bound 1030, got %+v", res)
	}
}

func TestKILFS04AvailabilityProof_ForwardLabel(t *testing.T) {
	features := []KILFS04Feature{{ID: "f2", AvailableUntil: 2000, Lag: 10, Horizon: 20}}
	res := KILFS04AvailabilityProof(features, 2025)
	if res.Valid {
		t.Fatalf("expected invalid due to forward label, got %+v", res)
	}
}

func TestKILFS04AvailabilityProof_OffByOneCutoff(t *testing.T) {
	features := []KILFS04Feature{{ID: "f3", AvailableUntil: 100, Lag: 10, Horizon: 5}}
	res := KILFS04AvailabilityProof(features, 115)
	if !res.Valid || res.UpperBound != 115 {
		t.Fatalf("expected upper bound 115 at cutoff, got %+v", res)
	}
}

func TestKILFS04AvailabilityProof_Overflow(t *testing.T) {
	max := int64(math.MaxInt64)
	features := []KILFS04Feature{{ID: "f4", AvailableUntil: max - 5, Lag: 5, Horizon: 1}}
	res := KILFS04AvailabilityProof(features, math.MaxInt64)
	if res.Valid {
		t.Fatalf("expected invalid due to overflow, got %+v", res)
	}
}

func TestKILFS04AvailabilityProof_SharedDependency(t *testing.T) {
	features := []KILFS04Feature{{ID: "f5", AvailableUntil: 300, Lag: 10, Horizon: 5}, {
		ID: "f6", AvailableUntil: 300, Lag: 10, Horizon: 5}}
	res := KILFS04AvailabilityProof(features, 1000)
	if !res.Valid || res.UpperBound != 315 {
		t.Fatalf("expected shared upper bound 315, got %+v", res)
	}
}
