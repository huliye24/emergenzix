package strategy

import (
	"math"
	"testing"
)

func TestComputeRecurrence(t *testing.T) {
	records := []ErrorRecord{
		{Module: "alpha", Fingerprint: "errA", Version: 1},
		{Module: "alpha", Fingerprint: "errA", Version: 2},
		{Module: "alpha", Fingerprint: "errA", Version: 3},

		{Module: "beta", Fingerprint: "errB1", Version: 1},
		{Module: "beta", Fingerprint: "errB2", Version: 1},
		{Module: "beta", Fingerprint: "errB2", Version: 2},

		// invalid records should be ignored
		{Module: "", Fingerprint: "errC", Version: 1},
		{Module: "gamma", Fingerprint: "", Version: 1},
		{Module: "gamma", Fingerprint: "errG", Version: 0},
	}

	res, err := ComputeRecurrence(records)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	alpha, ok := res["alpha"]
	if !ok || alpha.Total != 3 || alpha.RecurrenceCount != 2 {
		t.Fatalf("expected alpha totals 3, rec 2 got %v", alpha)
	}
	if math.Abs(alpha.Rate-0.6666667) > 1e-6 {
		t.Fatalf("alpha rate expected ~0.6666667 got %f", alpha.Rate)
	}

	beta := res["beta"]
	if beta.Total != 3 || beta.RecurrenceCount != 1 {
		t.Fatalf("expected beta totals 3, rec 1 got %v", beta)
	}
	if math.Abs(beta.Rate-0.3333333) > 1e-6 {
		t.Fatalf("beta rate expected ~0.3333333 got %f", beta.Rate)
	}

	if _, exists := res["gamma"]; exists {
		t.Fatalf("gamma should be omitted due to invalid records")
	}
}

func TestEmptyInput(t *testing.T) {
	res, err := ComputeRecurrence(nil)
	if err != nil {
		t.Fatalf("unexpected error on nil input: %v", err)
	}
	if len(res) != 0 {
		t.Fatalf("expected no results for empty input, got %d items", len(res))
	}
}
