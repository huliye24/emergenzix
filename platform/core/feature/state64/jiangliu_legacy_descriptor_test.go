package state64

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestLegacyState64DescriptorIdentityAndLimits(t *testing.T) {
	d := DescribeLegacyState64()
	if d.ModelID != "state64" || d.ModelVersion != "legacy-descriptive-v1" {
		t.Fatalf("unexpected legacy identity: %s/%s", d.ModelID, d.ModelVersion)
	}
	if !d.DescriptiveOnly || !d.NotT328Validated || !d.NoIndependentBullBearModel ||
		!d.NoStateProbabilities || !d.NoFullOrderBookLiquidityDynamics ||
		!d.NoValidatedCausalVelocityAcceleration {
		t.Fatalf("legacy capability boundary missing: %+v", d)
	}
	if d.BitNames != BitNames {
		t.Fatalf("descriptor feature order %v differs from BitNames %v", d.BitNames, BitNames)
	}
	want := [6]string{"1d_trend", "4h_trend", "momentum", "volume", "taker_buy", "volatility"}
	if d.BitNames != want {
		t.Fatalf("legacy baseline version has unexpected feature order: %v", d.BitNames)
	}
	if d.Purpose == "" || d.Packing == "" {
		t.Fatal("missing descriptive purpose or packing")
	}
}

func TestLegacyState64DescriptorExistingRules(t *testing.T) {
	d := DescribeLegacyState64()
	for _, c := range []struct {
		field string
		want  []string
	}{
		{d.Trend, []string{"EMA200", "20 bars", "+0.5%", "-0.5%", "index < 220", "zero earlier EMA", "unknown"}},
		{d.Momentum, []string{"4h", "immediately preceding"}},
		{d.Volume, []string{"median", "preceding 20", "4h Bar.Volume values"}},
		{d.TakerBuy, []string{"quote volume > 0", "> 0.5", "not a missing-data verdict"}},
		{d.Volatility, []string{"ATR14", "arithmetic mean", "14 true ranges", "previous close", "median", "preceding 20"}},
		{d.AsOf, []string{"positive asOfMs", "CloseTime <= asOfMs", "fewer than 220", "exactly 220"}},
		{d.Availability, []string{"not source ingestion", "ObservedState", "0 < BarEnd <= cutoff", "0 < Inputs timestamp <= cutoff", "direction is independent"}},
	} {
		for _, want := range c.want {
			if !strings.Contains(c.field, want) {
				t.Errorf("metadata %q lacks %q", c.field, want)
			}
		}
	}
}

func TestLegacyState64DescriptorRepeatabilityAndIsolation(t *testing.T) {
	first := DescribeLegacyState64()
	before, err := json.Marshal(first)
	if err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 10; i++ {
		next := DescribeLegacyState64()
		if next != first {
			t.Fatalf("nonstable metadata: %+v vs %+v", next, first)
		}
		encoded, err := json.Marshal(next)
		if err != nil || string(encoded) != string(before) {
			t.Fatalf("nonstable serialization: %v", err)
		}
	}
	copyOfDescriptor := first
	copyOfDescriptor.BitNames[0] = "caller-local change"
	if copyOfDescriptor.BitNames[0] == first.BitNames[0] || DescribeLegacyState64() != first || BitNames[0] != first.BitNames[0] {
		t.Fatal("descriptor mutation changed canonical ordering")
	}
}

func TestLegacyState64DescriptorDoesNotAlterCompute(t *testing.T) {
	end := int64(1800000000000)
	h4 := makeBars(300, 4*60*60*1000, end, 100, 0.5)
	d1 := makeBars(300, dayMs, end, 100, 0.5)
	first, err := Compute(h4, d1, end)
	if err != nil {
		t.Fatal(err)
	}
	_ = DescribeLegacyState64()
	next, err := Compute(h4, d1, end)
	if err != nil || next != first || next.Label != "111111" {
		t.Fatalf("description changed legacy calculation: first=%+v next=%+v error=%v", first, next, err)
	}
	// Compute accepts exactly 220 bars but the last trend index is only 219.
	s, err := Compute(h4[80:], d1[80:], end)
	if err != nil || s.Trend1D != "unknown" || s.Trend4H != "unknown" {
		t.Fatalf("legacy warm-up behavior changed: %+v %v", s, err)
	}
}
