package arena

import "testing"

func TestAdaptiveDuelAct(t *testing.T) {
    d := NewAdaptiveDuel()
    // Provide two prior records for cue 1
    d.Record(1, 1)
    d.Record(1, 1)
    // First call should act and consume one lot, predicting 1
    pred, acted, residual := d.NextAction(1)
    if !acted {
        t.Fatalf("expected action to be taken after two records")
    }
    if pred != 1 {
        t.Fatalf("expected prediction 1, got %d", pred)
    }
    if residual != 1 {
        t.Fatalf("expected 1 lot remaining, got %d", residual)
    }
    // Second call should not act because only one lot left but majority still
    // exists. According to our logic, it should act again.
    pred, acted, residual = d.NextAction(1)
    if !acted {
        t.Fatalf("expected second action to be taken again")
    }
    if residual != 0 {
        t.Fatalf("expected 0 lots remaining, got %d", residual)
    }
    // Third call should not act due to no lots
    pred, acted, residual = d.NextAction(1)
    if acted {
        t.Fatalf("did not expect action when lots exhausted")
    }
}

func TestAdaptiveDuelTie(t *testing.T) {
    d := NewAdaptiveDuel()
    d.Record(2, 1)
    d.Record(2, 2)
    // With a tie, Get should not act and prediction should be 0
    pred, acted, _ := d.NextAction(2)
    if acted {
        t.Fatalf("did not expect action on tie")
    }
    if pred != 0 {
        t.Fatalf("expected prediction 0 on tie, got %d", pred)
    }
}
