package strategy

import "testing"

func TestKeyPriceLevelValidity_Compute(t *testing.T) {
    // Define a synthetic price series.
    prices := []float64{1.00, 1.10, 1.20, 1.22, 1.30}
    minExit := 0.05
    minRetrace := 0.04

    kv := KeyPriceLevelValidity{
        Prices:    prices,
        MinExit:   minExit,
        MinRetrace: minRetrace,
    }
    expected := []bool{true, true, true, false, true}
    // The last level has no exit distance; it is considered invalid.
    // The 4th level has exit distance 0.08 which meets minExit but
    // retrace distance is only 0.02 which is below minRetrace.
    got := kv.Compute()
    if len(got) != len(expected) {
        t.Fatalf("expected length %d, got %d", len(expected), len(got))
    }
    for i, v := range expected {
        if got[i] != v {
            t.Errorf("index %d: expected %v, got %v", i, v, got[i])
        }
    }
}
