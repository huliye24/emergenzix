package strategy

import "testing"

func TestRenkoBuildBricks_Simple(t *testing.T) {
	prices := []float64{100,115,125,110,95,85,70}
	r := NewRenko(10)
	bricks := r.BuildBricks(prices)
	expected := []float64{110,120,110,100,90,80,70}
	if len(bricks) != len(expected) {
		t.Fatalf("expected %d bricks, got %d", len(expected), len(bricks))
	}
	for i, v := range expected {
		if bricks[i] != v {
			t.Fatalf("brick %d: expected %v, got %v", i, v, bricks[i])
		}
	}
}

func TestRenkoBuildBricks_MultiJump(t *testing.T) {
	prices := []float64{100,150}
	r := NewRenko(10)
	bricks := r.BuildBricks(prices)
	expected := []float64{110,120,130,140,150}
	if len(bricks) != len(expected) {
		t.Fatalf("expected %d bricks, got %d", len(expected), len(bricks))
	}
	for i, v := range expected {
		if bricks[i] != v {
			t.Fatalf("brick %d: expected %v, got %v", i, v, bricks[i])
		}
	}
}
