package arena

import "testing"

func TestLagImitator(t *testing.T) {
    var li LagImitator
    // No data yet, should abstain
    if _, ok := li.Predict(7); ok {
        t.Fatalf("expected abstain on empty data")
    }
    li.Learn(7, SignPositive)
    if _, ok := li.Predict(7); ok {
        t.Fatalf("expected abstain after one observation")
    }
    li.Learn(7, SignPositive)
    pred, ok := li.Predict(7)
    if !ok || pred != SignPositive {
        t.Fatalf("expected +1 after two positives, got %v, ok=%v", pred, ok)
    }
    // now add two negatives to tie
    li.Learn(7, SignNegative)
    li.Learn(7, SignNegative)
    if _, ok := li.Predict(7); ok {
        t.Fatalf("expected abstain on tie")
    }
    // another negative should win
    li.Learn(7, SignNegative)
    pred, ok = li.Predict(7)
    if !ok || pred != SignNegative {
        t.Fatalf("expected -1 after majority negatives, got %v", pred)
    }
    // separate cue should not share counts; two observations are required
    li.Learn(3, SignNegative)
    li.Learn(3, SignNegative)
    pred, ok = li.Predict(3)
    if !ok || pred != SignNegative {
        t.Fatalf("expected -1 for cue 3")
    }
    // verify cue 7 still predicts negative
    pred, ok = li.Predict(7)
    if !ok || pred != SignNegative {
        t.Fatalf("expected -1 for cue 7 after updates")
    }
}

