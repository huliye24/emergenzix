package strategy

import "testing"

func TestT900x338ConsistentTrend_Positive(t *testing.T) {
	periods := []T900x338TrendData{
		{Period: "1h", Values: []float64{100, 110}},
		{Period: "4h", Values: []float64{102, 115}},
	}
	if !T900x338ConsistentTrend(periods) {
		t.Fatalf("expected true for all positive slopes")
	}
}

func TestT900x338ConsistentTrend_Negative(t *testing.T) {
	periods := []T900x338TrendData{
		{Period: "1h", Values: []float64{110, 100}},
		{Period: "4h", Values: []float64{115, 102}},
	}
	if !T900x338ConsistentTrend(periods) {
		t.Fatalf("expected true for all negative slopes")
	}
}

func TestT900x338ConsistentTrend_Mixed(t *testing.T) {
	periods := []T900x338TrendData{
		{Period: "1h", Values: []float64{100, 110}},
		{Period: "4h", Values: []float64{115, 102}},
	}
	if T900x338ConsistentTrend(periods) {
		t.Fatalf("expected false for mixed slopes")
	}
}

func TestT900x338ConsistentTrend_AllZero(t *testing.T) {
	periods := []T900x338TrendData{
		{Period: "1h", Values: []float64{100, 100}},
		{Period: "4h", Values: []float64{110, 110}},
	}
	if !T900x338ConsistentTrend(periods) {
		t.Fatalf("expected true for all zero slopes")
	}
}

func TestT900x338ConsistentTrend_MixedWithZero(t *testing.T) {
	periods := []T900x338TrendData{
		{Period: "1h", Values: []float64{100, 110}},
		{Period: "4h", Values: []float64{110, 110}},
	}
	if !T900x338ConsistentTrend(periods) {
		t.Fatalf("expected true when ignoring zero slope")
	}
}

func TestT900x338ConsistentTrend_SinglePoint(t *testing.T) {
	periods := []T900x338TrendData{
		{Period: "1h", Values: []float64{100}},
		{Period: "4h", Values: []float64{110, 120}},
	}
	if T900x338ConsistentTrend(periods) {
		t.Fatalf("expected false when a series has <2 values")
	}
}

func TestT900x338ConsistentTrend_Empty(t *testing.T) {
	if T900x338ConsistentTrend(nil) {
		t.Fatalf("expected false for empty slice")
	}
}
