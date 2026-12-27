package strategy

import (
	"testing"
)

func TestKILMT13EvaluateSignedDiversityReward_SimplePositive(t *testing.T) {
	f1 := NewKILMT13Factor("A", 1.0, map[string]float64{"B": 0.0})
	f2 := NewKILMT13Factor("B", 0.0, map[string]float64{"A": 0.0})
	score, err := KILMT13EvaluateSignedDiversityReward([]KILMT13Factor{f1, f2})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if score != 1.0 {
		t.Fatalf("expected 1.0, got %v", score)
	}
}

func TestKILMT13EvaluateSignedDiversityReward_NegativeIC(t *testing.T) {
	f1 := NewKILMT13Factor("A", -1.0, map[string]float64{"B": 0.0})
	f2 := NewKILMT13Factor("B", 0.0, map[string]float64{"A": 0.0})
	score, err := KILMT13EvaluateSignedDiversityReward([]KILMT13Factor{f1, f2})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if score != -1.0 {
		t.Fatalf("expected -1.0, got %v", score)
	}
}

func TestKILMT13EvaluateSignedDiversityReward_ZeroIC(t *testing.T) {
	f1 := NewKILMT13Factor("A", 0.0, map[string]float64{"B": 0.0})
	f2 := NewKILMT13Factor("B", 0.0, map[string]float64{"A": 0.0})
	score, err := KILMT13EvaluateSignedDiversityReward([]KILMT13Factor{f1, f2})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if score != 0.0 {
		t.Fatalf("expected 0.0, got %v", score)
	}
}

func TestKILMT13EvaluateSignedDiversityReward_ConditionalUseful(t *testing.T) {
	// Correlation 0.5, both ICs positive.
	f1 := NewKILMT13Factor("A", 1.0, map[string]float64{"B": 0.5})
	f2 := NewKILMT13Factor("B", 1.0, map[string]float64{"A": 0.5})
	score, err := KILMT13EvaluateSignedDiversityReward([]KILMT13Factor{f1, f2})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	// Expected score: 2 -0.5 +0.5 = 2
	if score != 2.0 {
		t.Fatalf("expected 2.0, got %v", score)
	}
}

func TestKILMT13EvaluateSignedDiversityReward_MissingSupport(t *testing.T) {
	f1 := NewKILMT13Factor("A", 1.0, map[string]float64{}) // missing correlation to B
	f2 := NewKILMT13Factor("B", 0.0, map[string]float64{"A": 0.0})
	_, err := KILMT13EvaluateSignedDiversityReward([]KILMT13Factor{f1, f2})
	if err == nil {
		t.Fatalf("expected correlation missing error, got nil")
	}
}

func TestKILMT13EvaluateSignedDiversityReward_Determinism(t *testing.T) {
	f1 := NewKILMT13Factor("A", 1.0, map[string]float64{"B": 0.3})
	f2 := NewKILMT13Factor("B", 1.0, map[string]float64{"A": 0.3})
	score1, err1 := KILMT13EvaluateSignedDiversityReward([]KILMT13Factor{f1, f2})
	if err1 != nil {
		t.Fatalf("unexpected error: %v", err1)
	}
	score2, err2 := KILMT13EvaluateSignedDiversityReward([]KILMT13Factor{f1, f2})
	if err2 != nil {
		t.Fatalf("unexpected error: %v", err2)
	}
	if score1 != score2 {
		t.Fatalf("scores differ: %v vs %v", score1, score2)
	}
}
