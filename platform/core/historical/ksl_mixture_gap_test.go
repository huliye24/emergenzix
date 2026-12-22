package historical

import (
	"math"
	"testing"
)

func TestKSLMixtureGapAcceptance(t *testing.T) {
	// Two common-coverage groups: game means 10,0; historical means 5,0.
	// Game weights 80/20, historical weights 20/80.
	G, R, H, diffR, diffH, err := KSLMixtureGap(
		[]float64{10, 0}, []float64{0.8, 0.2},
		[]float64{5, 0}, []float64{0.2, 0.8},
	)
	if err != nil {
		t.Fatal(err)
	}
	if math.Abs(G-8) > 1e-9 || math.Abs(R-2) > 1e-9 || math.Abs(H-1) > 1e-9 {
		t.Fatalf("expected G=8 R=2 H=1, got G=%v R=%v H=%v", G, R, H)
	}
	if math.Abs(diffR-(-6)) > 1e-9 || math.Abs(diffH-(-1)) > 1e-9 {
		t.Fatalf("expected diffR=-6 diffH=-1, got %v %v", diffR, diffH)
	}
}

func TestKSLMixtureGapRejectsInvalidWeights(t *testing.T) {
	cases := []struct {
		name string
		aW   []float64
		hW   []float64
	}{
		{"bad game weights", []float64{0.5, 0.2}, []float64{0.2, 0.8}},
		{"bad historical weights", []float64{0.8, 0.2}, []float64{0.5, 0.2}},
		{"missing coverage", []float64{1}, []float64{1}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, _, _, _, _, err := KSLMixtureGap([]float64{10, 0}, tc.aW, []float64{5, 0}, tc.hW); err == nil {
				t.Fatal("expected validation error")
			}
		})
	}
}
