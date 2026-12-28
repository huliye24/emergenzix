package strategy

import "testing"

func TestKRAC084NoRoll(t *testing.T) {
	k := KRAC084NewKRAClassicC084(100, 0.05)
	k.Handle(90)
	if len(k.Layers()) != 0 {
		t.Fatalf("expected 0 layers, got %d", len(k.Layers()))
	}
}

func TestKRAC084AddSingleLayer(t *testing.T) {
	k := KRAC084NewKRAClassicC084(100, 0.05)
	k.Handle(110)
	if got := len(k.Layers()); got != 1 {
		t.Fatalf("expected 1 layer, got %d", got)
	}
	if k.Layers()[0] != 105 {
		t.Fatalf("expected threshold 105, got %v", k.Layers()[0])
	}
	// Overlap trigger should not add more
	k.Handle(112)
	if len(k.Layers()) != 1 {
		t.Fatalf("overlap should not add new layer")
	}
}

func TestKRAC084ContinuousJumpAddsMultiple(t *testing.T) {
	k := KRAC084NewKRAClassicC084(100, 0.05)
	k.Handle(150)
	if len(k.Layers()) != 5 {
		t.Fatalf("expected 5 layers, got %d", len(k.Layers()))
	}
	expected := []float64{105, 115, 125, 135, 145}
	layers := k.Layers()
	for i, v := range expected {
		if layers[i] != v {
			t.Fatalf("layer %d expected %v, got %v", i, v, layers[i])
		}
	}
}

func TestKRAC084Removal(t *testing.T) {
	k := KRAC084NewKRAClassicC084(100, 0.05)
	k.Handle(150) // 5 layers
	k.Handle(100) // roll back
	if len(k.Layers()) != 1 {
		t.Fatalf("expected 1 layer after roll back, got %d", len(k.Layers()))
	}
	if k.Layers()[0] != 105 {
		t.Fatalf("expected 105, got %v", k.Layers()[0])
	}
}
