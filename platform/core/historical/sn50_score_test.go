package historical

import (
	"testing"
	"time"
)

func TestScoreSynthCrypto_ZeroScore(t *testing.T) {
	s := ScoreSynthCrypto{}
	sim := []float64{100, 101, 102, 103, 104}
	settled := []float64{100, 101, 102, 103, 104}
	res, err := s.Score(sim, settled, time.Now())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if res.TotalPctError != 0 {
		t.Fatalf("expected zero percent error, got %v", res.TotalPctError)
	}
}

func TestScoreSynthCrypto_NonZeroScore(t *testing.T) {
	s := ScoreSynthCrypto{}
	sim := []float64{100, 101, 102, 103, 104}
	settled := []float64{100, 102, 101, 105, 104}
	res, err := s.Score(sim, settled, time.Now())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if res.TotalPctError <= 0 {
		t.Fatalf("expected non‑zero percent error, got %v", res.TotalPctError)
	}
}

func TestScoreSynthCrypto_ErrorLength(t *testing.T) {
	s := ScoreSynthCrypto{}
	sim := []float64{100, 101, 102}
	settled := []float64{100, 101}
	_, err := s.Score(sim, settled, time.Now())
	if err == nil {
		t.Fatalf("expected error for mismatched lengths")
	}
}

func TestScoreSynthCrypto_ErrorZeroSettled(t *testing.T) {
	s := ScoreSynthCrypto{}
	sim := []float64{100, 101, 102}
	settled := []float64{100, 0, 102}
	_, err := s.Score(sim, settled, time.Now())
	if err == nil {
		t.Fatalf("expected error for zero settled price")
	}
}
