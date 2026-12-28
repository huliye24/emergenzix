package strategy

import "testing"

func TestLeadLagAnalysisLead(t *testing.T) {
    x := []float64{1, 2, 3, 4, 5, 6}
    y := []float64{0, 1, 2, 3, 4, 5}
    lag, corr := LeadLagAnalysis(x, y)
    if lag != -1 {
        t.Fatalf("expected lag -1, got %d", lag)
    }
    if corr < 0.99 || corr > 1.0 {
        t.Fatalf("expected correlation ~1, got %v", corr)
    }
}

func TestLeadLagAnalysisZero(t *testing.T) {
    x := []float64{1, 2, 3, 4, 5}
    y := []float64{1, 2, 3, 4, 5}
    lag, corr := LeadLagAnalysis(x, y)
    if lag != 0 {
        t.Fatalf("expected lag 0, got %d", lag)
    }
    if corr < 0.99 || corr > 1.0 {
        t.Fatalf("expected correlation 1, got %v", corr)
    }
}
