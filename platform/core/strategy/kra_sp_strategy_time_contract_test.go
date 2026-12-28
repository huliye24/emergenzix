package strategy

import (
	"testing"
	"time"
)

func TestKRASP02Validate(t *testing.T) {
	tests := []struct {
		name   string
		tc     KRASP02TimeContract
		wantOk bool
	}{
		{
			name:   "default valid",
			tc:     KRASP02Default(),
			wantOk: true,
		},
		{
			name: "cadence zero",
			tc: KRASP02TimeContract{
				Cadence:          0,
				Warmup:           time.Minute,
				EvaluationWindow: time.Minute * 5,
				TargetInterval:   time.Minute * 10,
				DecisionCadence:  time.Minute * 10,
				ForecastHorizon:  time.Minute * 20,
			},
			wantOk: false,
		},
		{
			name: "evaluation < cadence",
			tc: KRASP02TimeContract{
				Cadence:          time.Minute * 5,
				Warmup:           time.Minute,
				EvaluationWindow: time.Minute * 3,
				TargetInterval:   time.Minute * 10,
				DecisionCadence:  time.Minute * 10,
				ForecastHorizon:  time.Minute * 20,
			},
			wantOk: false,
		},
		{
			name: "target < cadence",
			tc: KRASP02TimeContract{
				Cadence:          time.Minute * 5,
				Warmup:           time.Minute,
				EvaluationWindow: time.Minute * 10,
				TargetInterval:   time.Minute * 3,
				DecisionCadence:  time.Minute * 10,
				ForecastHorizon:  time.Minute * 20,
			},
			wantOk: false,
		},
		{
			name: "forecast zero",
			tc: KRASP02TimeContract{
				Cadence:          time.Minute * 5,
				Warmup:           time.Minute,
				EvaluationWindow: time.Minute * 10,
				TargetInterval:   time.Minute * 15,
				DecisionCadence:  time.Minute * 15,
				ForecastHorizon:  0,
			},
			wantOk: false,
		},
		{
			name: "decision < cadence",
			tc: KRASP02TimeContract{
				Cadence:          time.Minute * 5,
				Warmup:           time.Minute,
				EvaluationWindow: time.Minute * 10,
				TargetInterval:   time.Minute * 15,
				DecisionCadence:  0,
				ForecastHorizon:  time.Minute * 20,
			},
			wantOk: false,
		},
		{
			name: "decision < target",
			tc: KRASP02TimeContract{
				Cadence:          time.Minute * 5,
				Warmup:           time.Minute,
				EvaluationWindow: time.Minute * 10,
				TargetInterval:   time.Minute * 15,
				DecisionCadence:  time.Minute * 10,
				ForecastHorizon:  time.Minute * 20,
			},
			wantOk: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := KRASP02Validate(tt.tc)
			if (err == nil) != tt.wantOk {
				t.Fatalf("expected ok=%v, got error=%v", tt.wantOk, err)
			}
		})
	}
}

// TestValidIntervals ensures the contract validates for common interval combinations
func TestValidIntervals(t *testing.T) {
	intervals := []time.Duration{time.Minute * 15, time.Hour, time.Hour * 4}
	for _, cd := range intervals {
		tc := KRASP02TimeContract{
			Cadence:          cd,
			Warmup:           time.Minute,
			EvaluationWindow: cd * 2,
			TargetInterval:   cd * 4,
			DecisionCadence:  cd * 4,
			ForecastHorizon:  cd * 6,
		}
		if err := KRASP02Validate(tc); err != nil {
			t.Fatalf("interval %v unexpectedly invalid: %v", cd, err)
		}
	}
}

// TestNonIntegerCadence verifies that a fractional cadence is accepted
func TestNonIntegerCadence(t *testing.T) {
	tc := KRASP02TimeContract{
		Cadence:          90 * time.Second, // 1.5 minutes
		Warmup:           time.Minute,
		EvaluationWindow: 5 * time.Minute,
		TargetInterval:   10 * time.Minute,
		DecisionCadence:  10 * time.Minute,
		ForecastHorizon:  20 * time.Minute,
	}
	if err := KRASP02Validate(tc); err != nil {
		t.Fatalf("non-integer cadence invalid: %v", err)
	}
}

// TestForecastHorizonMismatch allows the horizon to differ from target interval
func TestForecastHorizonMismatch(t *testing.T) {
	tc := KRASP02TimeContract{
		Cadence:          time.Minute * 5,
		Warmup:           time.Minute,
		EvaluationWindow: time.Minute * 20,
		TargetInterval:   time.Minute * 15,
		DecisionCadence:  time.Minute * 20,
		ForecastHorizon:  time.Minute * 5, // intentionally different
	}
	if err := KRASP02Validate(tc); err != nil {
		t.Fatalf("forecast horizon mismatch should still be valid: %v", err)
	}
}
