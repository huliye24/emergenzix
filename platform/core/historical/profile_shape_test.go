package historical

import "testing"

func TestProfileShape(t *testing.T) {
	tests := []struct {
		name         string
		returns      []int
		wantRuns     []int
		wantFlips    int
		wantNeutrals int
		wantDD       int
		wantRecover  int
		wantCens     bool
	}{
		{
			name:         "flat",
			returns:      []int{0, 0, 0, 0, 0},
			wantRuns:     []int{},
			wantFlips:    0,
			wantNeutrals: 5,
			wantDD:       0,
			wantRecover:  0,
			wantCens:     false,
		},
		{
			name:         "monotone",
			returns:      []int{10, 10, 10, 10, 10},
			wantRuns:     []int{5},
			wantFlips:    0,
			wantNeutrals: 0,
			wantDD:       0,
			wantRecover:  0,
			wantCens:     false,
		},
		{
			name:         "whipsaw",
			returns:      []int{10, -10, 10, -10},
			wantRuns:     []int{1, 1, 1, 1},
			wantFlips:    3,
			wantNeutrals: 0,
			wantDD:       10,
			wantRecover:  0,
			wantCens:     true,
		},
		{
			name:         "late_recovery",
			returns:      []int{10, 10, 10, 10, -5, -5, -5, -5, 15, 15},
			wantRuns:     []int{4, 4, 2},
			wantFlips:    2,
			wantNeutrals: 0,
			wantDD:       20,
			wantRecover:  0,
			wantCens:     false,
		},
		{
			name:         "no_recovery",
			returns:      []int{10, 10, 10, 10, -5, -5, -5},
			wantRuns:     []int{4, 3},
			wantFlips:    1,
			wantNeutrals: 0,
			wantDD:       15,
			wantRecover:  0,
			wantCens:     true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			runs, flips, neutrals, dd, rec, cens := ProfileShape(tt.returns)
			if !equalSlices(runs, tt.wantRuns) {
				t.Fatalf("runs %v, want %v", runs, tt.wantRuns)
			}
			if flips != tt.wantFlips {
				t.Fatalf("flips %d, want %d", flips, tt.wantFlips)
			}
			if neutrals != tt.wantNeutrals {
				t.Fatalf("neutrals %d, want %d", neutrals, tt.wantNeutrals)
			}
			if dd != tt.wantDD {
				t.Fatalf("drawdown %d, want %d", dd, tt.wantDD)
			}
			if rec != tt.wantRecover {
				t.Fatalf("recover %d, want %d", rec, tt.wantRecover)
			}
			if cens != tt.wantCens {
				t.Fatalf("censored %v, want %v", cens, tt.wantCens)
			}
		})
	}
}

func equalSlices(a, b []int) bool {
	if len(a) != len(b) {
		return false
	}
	for i, v := range a {
		if v != b[i] {
			return false
		}
	}
	return true
}
