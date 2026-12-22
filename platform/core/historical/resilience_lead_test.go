package historical

import (
	"math"
	"testing"
)

func TestResilienceLeadMetrics(t *testing.T) {
	tests := []struct {
		name           string
		adv            []float64
		expAdapt       int
		expErosion     int
		expRecovery    bool
		expPersistence bool
		expGross       float64
		expNet         float64
		expCompute     int
	}{
		{
			name:           "No imitator",
			adv:            []float64{1.0, 1.5, 1.2, 1.3},
			expAdapt:       -1,
			expErosion:     -1,
			expRecovery:    false,
			expPersistence: false,
			expGross:       0.3,
			expNet:         0.3,
			expCompute:     4,
		},
		{
			name:           "One-round rebound failing persistence",
			adv:            []float64{1.2, 0.8, 0.4, -0.1, -0.3},
			expAdapt:       3,
			expErosion:     1,
			expRecovery:    true,
			expPersistence: false,
			expGross:       -1.5,
			expNet:         -1.5,
			expCompute:     5,
		},
		{
			name:           "Recovery then relapse",
			adv:            []float64{1.0, 0.5, -0.2, 0.3, -0.1},
			expAdapt:       2,
			expErosion:     1,
			expRecovery:    true,
			expPersistence: false,
			expGross:       -1.1,
			expNet:         -1.1,
			expCompute:     5,
		},
		{
			name:           "Premature budget end",
			adv:            []float64{1.0, 0.8, 0.6, 0.4},
			expAdapt:       -1,
			expErosion:     1,
			expRecovery:    true,
			expPersistence: true,
			expGross:       -0.6,
			expNet:         -0.6,
			expCompute:     4,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rl := New(tt.adv)
			if got := rl.FirstObservableAdaptation(); got != tt.expAdapt {
				t.Fatalf("FirstObservableAdaptation: expected %d, got %d", tt.expAdapt, got)
			}
			if got := rl.FirstSupportedErosion(); got != tt.expErosion {
				t.Fatalf("FirstSupportedErosion: expected %d, got %d", tt.expErosion, got)
			}
			if got := rl.RecoveryAfterResponse(); got != tt.expRecovery {
				t.Fatalf("RecoveryAfterResponse: expected %v, got %v", tt.expRecovery, got)
			}
			if got := rl.PersistenceAgainstAnotherUpdate(); got != tt.expPersistence {
				t.Fatalf("PersistenceAgainstAnotherUpdate: expected %v, got %v", tt.expPersistence, got)
			}
			if got := rl.GrossImprovement(); math.Abs(got-tt.expGross) > 1e-9 {
				t.Fatalf("GrossImprovement: expected %f, got %f", tt.expGross, got)
			}
			if got := rl.NetImprovement(); math.Abs(got-tt.expNet) > 1e-9 {
				t.Fatalf("NetImprovement: expected %f, got %f", tt.expNet, got)
			}
			if got := rl.ComputeUsedSeparately(); got != tt.expCompute {
				t.Fatalf("ComputeUsedSeparately: expected %d, got %d", tt.expCompute, got)
			}
		})
	}
}
