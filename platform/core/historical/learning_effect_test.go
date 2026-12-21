package historical

import (
	"testing"
)

func TestLearningEffect_Golden(t *testing.T) {
	tests := []struct {
		name        string
		gaps        NetBPMap
		wantErosion int
		wantPlacebo int
	}{
		{
			name: "golden 10/9/3",
			gaps: NetBPMap{
				OppFrozen:   10,
				OppSham:     9,
				OppLearning: 3,
			},
			wantErosion: 6,
			wantPlacebo: 1,
		},
		{
			name: "negative reversal",
			gaps: NetBPMap{
				OppFrozen:   -10,
				OppSham:     -9,
				OppLearning: -3,
			},
			wantErosion: -6,
			wantPlacebo: -1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			le, err := NewLearningEffect(tt.gaps)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if le.Erosion != tt.wantErosion {
				t.Errorf("expected erosion %d, got %d", tt.wantErosion, le.Erosion)
			}
			if le.Placebo != tt.wantPlacebo {
				t.Errorf("expected placebo %d, got %d", tt.wantPlacebo, le.Placebo)
			}
		})
	}
}

func TestLearningEffect_MissingOrMixedKeys(t *testing.T) {
	cases := []struct {
		name string
		gaps NetBPMap
	}{
		{
			name: "missing learning",
			gaps: NetBPMap{
				OppFrozen: 10,
				OppSham:   5,
			},
		},
		{
			name: "mixed key",
			gaps: NetBPMap{
				OppFrozen:           10,
				OppSham:             9,
				OppLearning:         3,
				Opponent("invalid"): 0,
			},
		},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if _, err := NewLearningEffect(c.gaps); err == nil {
				t.Errorf("expected error for case %s, got nil", c.name)
			}
		})
	}
}
