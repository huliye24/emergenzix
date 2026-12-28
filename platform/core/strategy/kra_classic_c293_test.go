package strategy

import "testing"

func TestDiagnoseLagAndCorrelation(t *testing.T) {
    btc := []float64{10, 20, 30, 40, 50}
    nasdaq := []float64{5, 10, 20, 30, 40} // Nasdaq lags by 1 index
    diag := Diagnose(btc, nasdaq)
    if diag.Lag != 1 {
        t.Fatalf("expected lag 1, got %d", diag.Lag)
    }
    if diag.Correlation < 0.99 {
        t.Fatalf("expected high correlation, got %v", diag.Correlation)
    }
}

func TestDiagnoseZeroLagIdentical(t *testing.T) {
    seq := []float64{1, 2, 3, 4, 5}
    diag := Diagnose(seq, seq)
    if diag.Lag != 0 {
        t.Fatalf("expected lag 0 for identical series, got %d", diag.Lag)
    }
    if diag.Correlation < 0.999 {
        t.Fatalf("expected correlation 1.0, got %v", diag.Correlation)
    }
}
