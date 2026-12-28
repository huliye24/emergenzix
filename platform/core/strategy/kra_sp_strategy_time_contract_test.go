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
			tc:     KRASP02Fixture(),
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

// TestKRASP02ValidIntervals ensures the contract validates for common interval combinations
func TestKRASP02ValidIntervals(t *testing.T) {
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
		if err := KRASP02Intervals(tc); err != nil {
			t.Fatalf("interval %v unexpectedly invalid: %v", cd, err)
		}
	}
}

// TestKRASP02FractionalUnit verifies that a fractional cadence is accepted
func TestKRASP02FractionalUnit(t *testing.T) {
	tc := KRASP02TimeContract{
		Cadence:          90 * time.Second, // 1.5 minutes
		Warmup:           time.Minute,
		EvaluationWindow: 5 * time.Minute,
		TargetInterval:   10 * time.Minute,
		DecisionCadence:  10 * time.Minute,
		ForecastHorizon:  20 * time.Minute,
	}
	if err := KRASP02Intervals(tc); err != nil {
		t.Fatalf("non-integer cadence invalid: %v", err)
	}
}

// TestKRASP02ForecastHorizonMismatch allows the horizon to differ from target interval
func TestKRASP02ForecastHorizonMismatch(t *testing.T) {
	tc := KRASP02TimeContract{
		Cadence:          time.Minute * 5,
		Warmup:           time.Minute,
		EvaluationWindow: time.Minute * 20,
		TargetInterval:   time.Minute * 15,
		DecisionCadence:  time.Minute * 20,
		ForecastHorizon:  time.Minute * 5, // intentionally different
	}
	if err := KRASP02Intervals(tc); err != nil {
		t.Fatalf("forecast horizon mismatch should still be valid: %v", err)
	}
}

func KRASP02Fixture() KRASP02TimeContract {
	t := time.Date(2025, 2, 1, 0, 0, 0, 0, time.UTC)
	c := KRASP02TimeContract{Cadence: 15 * time.Minute, DecisionCadence: time.Hour, TargetInterval: time.Hour, EvaluationWindow: 4 * time.Hour, Warmup: 4 * time.Hour, ForecastHorizon: 2 * time.Hour, Hold: time.Hour, Exit: 15 * time.Minute, Rebalance: time.Hour, DifferentHold: true, AbstainOnGap: true, Anchor: t.Add(-24 * time.Hour), Decision: t, Cutoff: t, TargetStart: t, TargetEnd: t.Add(2 * time.Hour)}
	for _, res := range []time.Duration{15 * time.Minute, time.Hour, 4 * time.Hour} {
		c.Features = append(c.Features, KRASP02Feature{Resolution: res, Lookback: res, Closed: t, Available: t})
	}
	return c
}
func TestKRASP02Evidence(t *testing.T) {
	c := KRASP02Fixture()
	if e := KRASP02Validate(c); e != nil {
		t.Fatal(e)
	}
	for _, test := range []struct {
		name   string
		change func(*KRASP02TimeContract)
		want   error
	}{
		{"missing clock", func(c *KRASP02TimeContract) { c.Decision = time.Time{} }, KRASP02Unknown},
		{"delay", func(c *KRASP02TimeContract) { c.Features[1].Available = c.Cutoff.Add(time.Second) }, KRASP02Unknown},
		{"unclosed", func(c *KRASP02TimeContract) {
			f := &c.Features[2]
			f.Closed = f.Closed.Add(4 * time.Hour)
			f.Available = f.Closed
		}, KRASP02Unknown},
		{"gap", func(c *KRASP02TimeContract) { c.Features[0].Gap = true }, KRASP02Unknown},
		{"alignment", func(c *KRASP02TimeContract) { c.Rebalance += time.Minute }, KRASP02Invalid},
		{"mismatch", func(c *KRASP02TimeContract) { c.DifferentHold = false }, KRASP02Invalid},
		{"label visible", func(c *KRASP02TimeContract) { c.TargetEnd = c.Decision }, KRASP02Invalid},
		{"cutoff leakage", func(c *KRASP02TimeContract) { c.Cutoff = c.Decision.Add(time.Hour) }, KRASP02Invalid},
		{"overflow", func(c *KRASP02TimeContract) { c.Warmup = 1<<63 - 1 }, KRASP02Invalid},
		{"zone", func(c *KRASP02TimeContract) { c.Anchor = c.Anchor.In(time.FixedZone("offset", 3600)) }, KRASP02Invalid},
		{"unbounded", func(c *KRASP02TimeContract) { c.Features = make([]KRASP02Feature, 257) }, KRASP02Invalid},
	} {
		t.Run(test.name, func(t *testing.T) {
			x := KRASP02Fixture()
			test.change(&x)
			if err := KRASP02Validate(x); err != test.want {
				t.Fatal(err)
			}
		})
	}
}
