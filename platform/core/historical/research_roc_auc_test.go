package historical

import (
	"math"
	"testing"
)

// r175BruteForceAUC computes ROC AUC using the all‑pairs approach.
func r175BruteForceAUC(scores, labels []float64) (float64, int) {
	n := len(scores)
	nPos, nNeg := 0, 0
	for _, l := range labels {
		if l == 1 {
			nPos++
		} else if l == 0 {
			nNeg++
		}
	}
	if nPos == 0 || nNeg == 0 {
		return math.NaN(), 0
	}
	wins, ties := 0, 0
	for i := 0; i < n; i++ {
		for j := i + 1; j < n; j++ {
			if labels[i] == 1 && labels[j] == 0 {
				if scores[i] > scores[j] {
					wins++
				} else if scores[i] == scores[j] {
					ties++
				}
			} else if labels[i] == 0 && labels[j] == 1 {
				if scores[j] > scores[i] {
					wins++
				} else if scores[j] == scores[i] {
					ties++
				}
			}
		}
	}
	denom := nPos * nNeg
	return (float64(wins) + 0.5*float64(ties)) / float64(denom), ties
}

func TestRocAucSampleLimit(t *testing.T) {
	scores := make([]float64, MaxROCAUCN+1)
	labels := make([]float64, MaxROCAUCN+1)
	if _, err := RocAuc(scores, labels); err == nil {
		t.Fatal("sample above MaxROCAUCN was accepted")
	}
}

func TestRocAuc(t *testing.T) {
	tests := []struct {
		name    string
		scores  []float64
		labels  []float64
		wantErr bool
	}{
		{
			name:   "perfect 1",
			scores: []float64{4, 3, 2, 1},
			labels: []float64{1, 1, 0, 0},
		},
		{
			name:   "reverse",
			scores: []float64{1, 2, 3, 4},
			labels: []float64{1, 1, 0, 0},
		},
		{
			name:   "all tied",
			scores: []float64{0.5, 0.5, 0.5, 0.5},
			labels: []float64{1, 1, 0, 0},
		},
		{
			name:   "mixed ties",
			scores: []float64{3, 3, 2, 2, 1, 1},
			labels: []float64{1, 0, 1, 0, 1, 0},
		},
		{
			name:   "imbalance high",
			scores: []float64{5, 4, 3, 2},
			labels: []float64{1, 0, 0, 0},
		},
		{
			name:   "imbalance low",
			scores: []float64{2, 3, 4, 5},
			labels: []float64{1, 0, 0, 0},
		},
		{
			name:    "one class pos",
			scores:  []float64{1, 2, 3},
			labels:  []float64{1, 1, 1},
			wantErr: true,
		},
		{
			name:    "invalid label",
			scores:  []float64{1, 2},
			labels:  []float64{1, 2},
			wantErr: true,
		},
		{
			name:    "nonfinite score",
			scores:  []float64{math.NaN(), 2},
			labels:  []float64{1, 0},
			wantErr: true,
		},
		{
			name:   "invariance shuffle",
			scores: []float64{3, 2, 1, 4, 5, 0},
			labels: []float64{1, 0, 1, 0, 1, 0},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			res, err := RocAuc(tt.scores, tt.labels)
			if tt.wantErr {
				if err == nil {
					t.Fatalf("expected error, got nil")
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			expected, expectedTies := r175BruteForceAUC(tt.scores, tt.labels)
			if math.Abs(res.AUC-expected) > 1e-12 {
				t.Fatalf("expected AUC %v, got %v", expected, res.AUC)
			}
			if res.Ties != expectedTies {
				t.Fatalf("expected ties %d, got %d", expectedTies, res.Ties)
			}
			if res.NPositive != len(r175FilterLabels(tt.labels, 1)) || res.NNegative != len(r175FilterLabels(tt.labels, 0)) {
				t.Fatalf("class counts mismatch")
			}
		})
	}
}

// r175FilterLabels counts occurrences of target label (0 or 1)
func r175FilterLabels(labels []float64, target float64) []float64 {
	var res []float64
	for _, l := range labels {
		if l == target {
			res = append(res, l)
		}
	}
	return res
}

func TestROCAUCRecoveryShuffleImmutableAndDenominator(t *testing.T) {
	scores := []float64{3, 2, 1, 4, 5, 0, 2}
	labels := []float64{1, 0, 1, 0, 1, 0, 1}
	beforeScores, beforeLabels := append([]float64(nil), scores...), append([]float64(nil), labels...)
	a, e := RocAuc(scores, labels)
	if e != nil || a.Denominator != 12 || a.NPositive != 4 || a.NNegative != 3 {
		t.Fatalf("%+v %v", a, e)
	}
	for i := range scores {
		if scores[i] != beforeScores[i] || labels[i] != beforeLabels[i] {
			t.Fatal("mutated")
		}
	}
	for _, perm := range [][]int{{6, 5, 4, 3, 2, 1, 0}, {1, 6, 3, 0, 5, 2, 4}} {
		x, y := make([]float64, len(scores)), make([]float64, len(scores))
		for i, j := range perm {
			x[i], y[i] = scores[j], labels[j]
		}
		b, e := RocAuc(x, y)
		if e != nil || *a != *b {
			t.Fatalf("shuffled %+v %+v %v", a, b, e)
		}
	}
}
func TestROCAUCRecoveryLargeTiedDenominator(t *testing.T) {
	if ^uint(0)>>32 == 0 {
		t.Skip("original API uses int denominators; 64-bit target required")
	}
	x, y := make([]float64, 100000), make([]float64, 100000)
	for i := 0; i < 50000; i++ {
		y[i] = 1
	}
	a, e := RocAuc(x, y)
	if e != nil || int64(a.Denominator) != 2500000000 || int64(a.Ties) != 2500000000 || a.AUC != .5 {
		t.Fatalf("%+v %v", a, e)
	}
}
