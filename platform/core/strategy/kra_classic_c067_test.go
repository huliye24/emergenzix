package strategy

import "testing"

func TestKRAC067DetectLiquidityDrop_Basic(t *testing.T) {
	prev := KRAC067LiquiditySnapshot{{Price: 0.95, Size: 10}, {Price: 0.96, Size: 10}}
	curr := KRAC067LiquiditySnapshot{{Price: 0.95, Size: 4}, {Price: 0.96, Size: 4}}
	// threshold 0.5 requires at least 5 liquidity; we have 8 => drop
	if !KRAC067DetectLiquidityDrop(prev, curr, 0.5) {
		t.Error("expected drop detected when liquidity fell to 80% of previous")
	}
}

func TestKRAC067DetectLiquidityDrop_NoDrop(t *testing.T) {
	prev := KRAC067LiquiditySnapshot{{Price: 0.95, Size: 10}, {Price: 0.96, Size: 10}}
	curr := KRAC067LiquiditySnapshot{{Price: 0.95, Size: 7}, {Price: 0.96, Size: 7}}
	// 70% of prev, threshold 0.5 => no drop
	if KRAC067DetectLiquidityDrop(prev, curr, 0.5) {
		t.Error("expected no drop when liquidity retention above threshold")
	}
}

func TestKRAC067DetectLiquidityDrop_EmptySnapshot(t *testing.T) {
	prev := KRAC067LiquiditySnapshot{}
	curr := KRAC067LiquiditySnapshot{{Price: 0.95, Size: 1}}
	if KRAC067DetectLiquidityDrop(prev, curr, 0.5) {
		t.Error("expected false for empty prev snapshot")
	}
}

func TestKRAC067DetectLiquidityDrop_ThresholdBounds(t *testing.T) {
	prev := KRAC067LiquiditySnapshot{{Price: 0.95, Size: 10}}
	curr := KRAC067LiquiditySnapshot{{Price: 0.95, Size: 9}}
	// threshold outside (0,1] should be ignored.
	if KRAC067DetectLiquidityDrop(prev, curr, -0.1) {
		t.Error("expected false for negative threshold")
	}
	if KRAC067DetectLiquidityDrop(prev, curr, 1.2) {
		t.Error("expected false for >1 threshold")
	}
}
