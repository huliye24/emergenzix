package strategy

import "testing"

func TestKILFS01FeatureDescriptorValidate(t *testing.T) {
	// missing required fields
	_, err := NewKILFS01FeatureDescriptor("Test", KILFS01PriceKindLast, KILFS01FlowKindBase, KILFS01OKKindOpenInterest, KILFS01CounterKindCumulative, KILFS01FundingKindRate, KILFS01LiquidationKindMagnitude, KILFS01InstrumentLinear, KILFS01AggregationMinute, "", "source", "v1")
	if err == nil {
		t.Fatalf("expected error for missing TimeRule, got nil")
	}

	_, err = NewKILFS01FeatureDescriptor("Test", KILFS01PriceKindLast, KILFS01FlowKindBase, KILFS01OKKindOpenInterest, KILFS01CounterKindCumulative, KILFS01FundingKindRate, KILFS01LiquidationKindMagnitude, KILFS01InstrumentLinear, KILFS01AggregationMinute, "1m", "", "v1")
	if err == nil {
		t.Fatalf("expected error for missing Source, got nil")
	}

	_, err = NewKILFS01FeatureDescriptor("Test", KILFS01PriceKindLast, KILFS01FlowKindBase, KILFS01OKKindOpenInterest, KILFS01CounterKindCumulative, KILFS01FundingKindRate, KILFS01LiquidationKindMagnitude, KILFS01InstrumentLinear, KILFS01AggregationMinute, "1m", "source", "")
	if err == nil {
		t.Fatalf("expected error for missing Version, got nil")
	}

	// unknown enum values
	_, err = NewKILFS01FeatureDescriptor("Test", KILFS01PriceKindUnknown, KILFS01FlowKindBase, KILFS01OKKindOpenInterest, KILFS01CounterKindCumulative, KILFS01FundingKindRate, KILFS01LiquidationKindMagnitude, KILFS01InstrumentLinear, KILFS01AggregationMinute, "1m", "source", "v1")
	if err == nil {
		t.Fatalf("expected error for unknown price kind")
	}
}

func TestKILFS01FeatureDescriptorID(t *testing.T) {
	fd1, err := NewKILFS01FeatureDescriptor("Test", KILFS01PriceKindLast, KILFS01FlowKindBase, KILFS01OKKindOpenInterest, KILFS01CounterKindCumulative, KILFS01FundingKindRate, KILFS01LiquidationKindMagnitude, KILFS01InstrumentLinear, KILFS01AggregationMinute, "1m", "source", "v1")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	fd2, err := NewKILFS01FeatureDescriptor("Test", KILFS01PriceKindMark, KILFS01FlowKindBase, KILFS01OKKindOpenInterest, KILFS01CounterKindCumulative, KILFS01FundingKindRate, KILFS01LiquidationKindMagnitude, KILFS01InstrumentLinear, KILFS01AggregationMinute, "1m", "source", "v1")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if fd1.ID() == fd2.ID() {
		t.Fatalf("expected different IDs for different price kinds")
	}

	// deterministic test
	fd3, _ := NewKILFS01FeatureDescriptor("Test", KILFS01PriceKindLast, KILFS01FlowKindBase, KILFS01OKKindOpenInterest, KILFS01CounterKindCumulative, KILFS01FundingKindRate, KILFS01LiquidationKindMagnitude, KILFS01InstrumentLinear, KILFS01AggregationMinute, "1m", "source", "v1")
	if fd1.ID() != fd3.ID() {
		t.Fatalf("expected same ID for identical descriptors")
	}

	if len(fd1.ID()) != 64 {
		t.Fatalf("expected 64 hex characters, got %d", len(fd1.ID()))
	}
}
