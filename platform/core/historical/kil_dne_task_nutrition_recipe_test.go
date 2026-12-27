package historical

import (
	"testing"
)

func TestKILDNEDN02Validate_OK(t *testing.T) {
	rec := &KILDNEDN02Recipe{
		Kind:              "syntax",
		Market:            "equities",
		Regime:            "continuous",
		CorrectNegative:   true,
		Rare:              "yarn",
		RepetitionLimit:   2,
		ComputeTokenProxy: 10,
		SampleMix: []KILDNEDN02Sample{
			{ID: "s1", Label: "lbl1", Source: "src1", Value: 1.23},
			{ID: "s2", Label: "lbl2", Source: "src2", Value: 4.56},
		},
	}
	status := KILDNEDN02Validate(rec)
	if status != KILDNEDN02StatusOk {
		t.Fatalf("expected status OK, got %s", status)
	}
}

func TestKILDNEDN02Validate_DuplicateCapHold(t *testing.T) {
	rec := &KILDNEDN02Recipe{
		Kind:              "syntax",
		Market:            "equities",
		Regime:            "continuous",
		RepetitionLimit:   1,
		ComputeTokenProxy: 5,
		SampleMix: []KILDNEDN02Sample{
			{ID: "dup", Label: "lbl", Source: "src", Value: 0},
			{ID: "dup", Label: "lbl", Source: "src", Value: 0},
		},
	}
	status := KILDNEDN02Validate(rec)
	if status != KILDNEDN02StatusHold {
		t.Fatalf("expected status HOLD due to duplicate samples, got %s", status)
	}
}

func TestKILDNEDN02Validate_StaleHold(t *testing.T) {
	rec := &KILDNEDN02Recipe{
		Kind:              "calc",
		Market:            "forex",
		Regime:            "periodic",
		RepetitionLimit:   1,
		ComputeTokenProxy: 3,
		SampleMix:         []KILDNEDN02Sample{{ID: "s", IsStale: true}},
	}
	status := KILDNEDN02Validate(rec)
	if status != KILDNEDN02StatusHold {
		t.Fatalf("expected status HOLD due to stale sample, got %s", status)
	}
}

func TestKILDNEDN02Validate_UnknownHold(t *testing.T) {
	rec := &KILDNEDN02Recipe{
		Kind:              "usage",
		Market:            "options",
		Regime:            "byorder",
		RepetitionLimit:   1,
		ComputeTokenProxy: 2,
		SampleMix:         []KILDNEDN02Sample{{ID: "s", IsUnknown: true}},
	}
	status := KILDNEDN02Validate(rec)
	if status != KILDNEDN02StatusHold {
		t.Fatalf("expected status HOLD due to unknown label, got %s", status)
	}
}

func TestKILDNEDN02Hash_Reconciliation(t *testing.T) {
	rec1 := &KILDNEDN02Recipe{
		Kind:              "syntax",
		Market:            "future",
		Regime:            "continuous",
		RepetitionLimit:   1,
		ComputeTokenProxy: 5,
		SampleMix:         []KILDNEDN02Sample{{ID: "s", Label: "lbl", Value: 1.0}},
	}
	h1, err := KILDNEDN02Hash(rec1)
	if err != nil {
		t.Fatalf("hash error: %v", err)
	}
	rec2 := &KILDNEDN02Recipe{
		Kind:              "syntax",
		Market:            "future",
		Regime:            "continuous",
		RepetitionLimit:   1,
		ComputeTokenProxy: 5,
		SampleMix:         []KILDNEDN02Sample{{ID: "s", Label: "lbl", Value: 1.0}},
	}
	h2, err := KILDNEDN02Hash(rec2)
	if err != nil {
		t.Fatalf("hash error: %v", err)
	}
	if h1 != h2 {
		t.Fatalf("hashes differ for identical recipes: %s vs %s", h1, h2)
	}
	// Change a value to get a different hash
	rec2.SampleMix[0].Value = 2.0
	h3, err := KILDNEDN02Hash(rec2)
	if err != nil {
		t.Fatalf("hash error: %v", err)
	}
	if h1 == h3 {
		t.Fatalf("hash did not change after value modification: %s", h3)
	}
}
