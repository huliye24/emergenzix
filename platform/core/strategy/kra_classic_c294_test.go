package strategy

import "testing"

func TestSimulateC294_Basic(t *testing.T) {
    seed := int64(1000)
    steps := 5
    expected := []float64{-0.6, -0.2, -0.01, 0.02, 0.05}
    out := SimulateC294(seed, steps)
    if len(out) != len(expected) {
        t.Fatalf("expected length %d got %d", len(expected), len(out))
    }
    for i, v := range expected {
        if out[i] != v {
            t.Fatalf("at step %d: expected %f got %f", i, v, out[i])
        }
    }
}
