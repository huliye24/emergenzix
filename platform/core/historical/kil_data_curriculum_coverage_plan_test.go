package historical

import (
	"reflect"
	"testing"
)

func TestKILDA08CommonClass(t *testing.T) {
	samples := []KILDA08Sample{}
	for i := 0; i < 10; i++ {
		samples = append(samples, KILDA08Sample{Category: "A", Valid: true, Negative: false})
	}
	for i := 0; i < 5; i++ {
		samples = append(samples, KILDA08Sample{Category: "B", Valid: true, Negative: false})
	}
	quotas, err := KILDA08PlanQuotas(samples, 15)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	expected := map[string]int{"A": 10, "B": 5}
	if !reflect.DeepEqual(quotas, expected) {
		t.Fatalf("expected %v, got %v", expected, quotas)
	}
}

func TestKILDA08ScarceValidNegative(t *testing.T) {
	samples := []KILDA08Sample{
		{Category: "C", Valid: true, Negative: true}, // treated as negative
		{Category: "A", Valid: true, Negative: false},
	}
	quotas, err := KILDA08PlanQuotas(samples, 10)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	// Only category A should receive quota
	if len(quotas) != 1 {
		t.Fatalf("expected 1 category, got %d", len(quotas))
	}
	if q, ok := quotas["A"]; !ok || q != 10 {
		t.Fatalf("expected A:10, got %v", quotas)
	}
}

func TestKILDA08AllRejected(t *testing.T) {
	samples := []KILDA08Sample{
		{Category: "X", Valid: false, Negative: false},
	}
	_, err := KILDA08PlanQuotas(samples, 5)
	if err == nil {
		t.Fatalf("expected error for no valid samples")
	}
}

func TestKILDA08ImpossibleFloors(t *testing.T) {
	samples := []KILDA08Sample{
		{Category: "A", Valid: true, Negative: false},
		{Category: "B", Valid: true, Negative: false},
	}
	_, err := KILDA08PlanQuotas(samples, 1)
	if err == nil {
		t.Fatalf("expected error for quota limit too low")
	}
}

func TestKILDA08ConflictingClassification(t *testing.T) {
	samples := []KILDA08Sample{
		{Category: "A", Valid: true, Negative: true}, // treated negative
		{Category: "B", Valid: true, Negative: false},
	}
	quotas, err := KILDA08PlanQuotas(samples, 3)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(quotas) != 1 || quotas["B"] != 3 {
		t.Fatalf("expected only category B allocated 3, got %v", quotas)
	}
}

func TestKILDA08BoundedMemory(t *testing.T) {
	// create a slice just over the limit
	samples := make([]KILDA08Sample, 1_000_001)
	for i := range samples {
		samples[i] = KILDA08Sample{Category: "A", Valid: true, Negative: false}
	}
	_, err := KILDA08PlanQuotas(samples, 100)
	if err == nil {
		t.Fatalf("expected memory limit error")
	}
}
