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

// Positive contract tests use the full validator, not just the duration guard.
func TestKRASP02ValidIntervals(t *testing.T) {
	for _, cd := range []time.Duration{15 * time.Minute, time.Hour, 4 * time.Hour} {
		t0 := time.Date(2025, 2, 1, 0, 0, 0, 0, time.UTC)
		tc := KRASP02TimeContract{Cadence: cd, Warmup: 4 * cd, EvaluationWindow: 2 * cd, TargetInterval: 4 * cd, DecisionCadence: 4 * cd, ForecastHorizon: 8 * cd, Hold: 4 * cd, Exit: cd, Rebalance: 4 * cd, Anchor: t0.Add(-24 * cd), Cutoff: t0, Decision: t0, TargetStart: t0, TargetEnd: t0.Add(8 * cd), DifferentHold: true, AbstainOnGap: true, Features: []KRASP02Feature{{Resolution: cd, Lookback: cd, Closed: t0, Available: t0}}}
		if err := KRASP02Validate(tc); err != nil {
			t.Fatalf("cadence %v: %v", cd, err)
		}
	}
}
func TestKRASP02FractionalUnit(t *testing.T) {
	c := KRASP02Fixture()
	c.Cadence = 90 * time.Second
	c.Warmup = 6 * time.Minute
	c.EvaluationWindow = 6 * time.Minute
	c.TargetInterval = 3 * time.Minute
	c.DecisionCadence = 6 * time.Minute
	c.ForecastHorizon = 9 * time.Minute
	c.Hold = 6 * time.Minute
	c.Exit = 90 * time.Second
	c.Rebalance = 6 * time.Minute
	c.TargetEnd = c.Decision.Add(c.ForecastHorizon)
	c.Features = nil
	for _, res := range []time.Duration{90 * time.Second, 3 * time.Minute, 6 * time.Minute} {
		c.Features = append(c.Features, KRASP02Feature{Resolution: res, Lookback: res, Closed: c.Decision, Available: c.Decision})
	}
	if err := KRASP02Validate(c); err != nil {
		t.Fatal("aligned fractional cadence rejected", err)
	}
	c.Warmup += time.Second
	if err := KRASP02Validate(c); err != KRASP02Invalid {
		t.Fatal("misaligned duration accepted", err)
	}
}
func TestKRASP02ForecastHorizonMismatch(t *testing.T) {
	c := KRASP02Fixture()
	if err := KRASP02Validate(c); err != nil {
		t.Fatal("declared distinct hold rejected", err)
	}
	c.DifferentHold = false
	if err := KRASP02Validate(c); err != KRASP02Invalid {
		t.Fatal("undeclared hold mismatch accepted", err)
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

func TestKRASP02RejectOffTargetLattice(t *testing.T) {
	c := KRASP02Fixture()
	c.Decision = c.Anchor.Add(25 * time.Hour)
	c.Cutoff = c.Decision
	c.TargetInterval = 45 * time.Minute
	c.ForecastHorizon = 90 * time.Minute
	c.TargetStart = c.Decision
	c.TargetEnd = c.Decision.Add(c.ForecastHorizon)
	c.Features[0].Closed = c.Decision
	c.Features[0].Available = c.Decision
	c.Features[1].Closed = c.Decision
	c.Features[1].Available = c.Decision
	if err := KRASP02Validate(c); err != KRASP02Invalid {
		t.Fatalf("off-target lattice accepted: %v", err)
	}
}
func TestKRASP02RejectIncompleteAndMisalignedDeclaration(t *testing.T) {
	c := KRASP02Fixture()
	c.Warmup = time.Minute
	if err := KRASP02Intervals(c); err != KRASP02Invalid {
		t.Fatalf("misaligned warmup accepted: %v", err)
	}
	c = KRASP02Fixture()
	c.Hold = 0
	if err := KRASP02Intervals(c); err != KRASP02Invalid {
		t.Fatalf("missing hold accepted: %v", err)
	}
}
func TestKRASP02RejectSaturatedTargetEnd(t *testing.T) {
	c := KRASP02Fixture()
	d := time.Unix(int64(1<<63-1)-62135596800, 0).UTC()
	c.Anchor = d.Add(-24 * time.Hour)
	c.Decision = d
	c.Cutoff = d
	c.TargetStart = d
	c.TargetEnd = d.Add(c.ForecastHorizon)
	for i := range c.Features {
		c.Features[i].Closed = d
		c.Features[i].Available = d
	}
	if err := KRASP02Validate(c); err != KRASP02Invalid {
		t.Fatalf("saturated target end accepted: %v", err)
	}
}
