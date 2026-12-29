package paper

import (
	"math"
	"testing"
)

func TestEvaluateVantaChallenge_Pass(t *testing.T) {
	initial := 100.0
	snaps := []Snapshot{
		{Timestamp: 0, Equity: 120},
		{Timestamp: 30000, Equity: 120},
		{Timestamp: 60000, Equity: 120},
		{Timestamp: 90000, Equity: 120},
		{Timestamp: 120000, Equity: 120},
		{Timestamp: 150000, Equity: 120},
		{Timestamp: 180000, Equity: 120},
		{Timestamp: 210000, Equity: 120},
	}
	res, err := EvaluateVantaChallenge(initial, snaps)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if res.Status != "passed" {
		t.Fatalf("expected passed, got %s", res.Status)
	}
	if res.EndTime != 180000 {
		t.Fatalf("expected end time 180000, got %d", res.EndTime)
	}
}

func TestEvaluateVantaChallenge_DailyLoss(t *testing.T) {
	initial := 100.0
	snaps := []Snapshot{
		{Timestamp: 0, Equity: 100},
		{Timestamp: 86400000, Equity: 96}, // 4% loss from previous day
	}
	res, err := EvaluateVantaChallenge(initial, snaps)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if res.Status != "eliminated" || res.Reason != "daily loss threshold exceeded" {
		t.Fatalf("expected elimination due to daily loss, got status %s reason %s", res.Status, res.Reason)
	}
	if res.EndTime != 86400000 {
		t.Fatalf("expected end time 86400000, got %d", res.EndTime)
	}
}

func TestEvaluateVantaChallenge_InitialLoss(t *testing.T) {
	initial := 100.0
	snaps := []Snapshot{
		{Timestamp: 0, Equity: 100},
		{Timestamp: 86400000, Equity: 94}, // 6% loss relative to initial
	}
	res, err := EvaluateVantaChallenge(initial, snaps)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if res.Status != "eliminated" || res.Reason != "initial loss threshold exceeded" {
		t.Fatalf("expected elimination due to initial loss, got status %s reason %s", res.Status, res.Reason)
	}
}

func TestEvaluateVantaChallenge_PassResetIncomplete(t *testing.T) {
	initial := 100.0
	snaps := []Snapshot{
		{Timestamp: 0, Equity: 120},
		{Timestamp: 30000, Equity: 120},
		{Timestamp: 60000, Equity: 120},
		{Timestamp: 90000, Equity: 120},
		{Timestamp: 120000, Equity: 105}, // reset
		{Timestamp: 150000, Equity: 120},
		{Timestamp: 180000, Equity: 120},
		{Timestamp: 210000, Equity: 120},
	}
	res, err := EvaluateVantaChallenge(initial, snaps)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if res.Status != "incomplete" {
		t.Fatalf("expected incomplete, got %s", res.Status)
	}
}

func TestEvaluateVantaChallenge_179Seconds(t *testing.T) {
	initial := 100.0
	snaps := []Snapshot{
		{Timestamp: 0, Equity: 120},
		{Timestamp: 100000, Equity: 120},
		{Timestamp: 179000, Equity: 120},
	}
	res, err := EvaluateVantaChallenge(initial, snaps)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if res.Status != "incomplete" {
		t.Fatalf("expected incomplete due to 179s, got %s", res.Status)
	}
}

func TestEvaluateVantaChallenge_OutOfOrder(t *testing.T) {
	initial := 100.0
	snaps := []Snapshot{
		{Timestamp: 0, Equity: 100},
		{Timestamp: 50000, Equity: 110},
		{Timestamp: 40000, Equity: 120}, // out of order
	}
	_, err := EvaluateVantaChallenge(initial, snaps)
	if err == nil {
		t.Fatalf("expected error for out of order snapshots")
	}
}

func TestEvaluateVantaChallenge_NonFiniteEquity(t *testing.T) {
	initial := 100.0
	snaps := []Snapshot{
		{Timestamp: 0, Equity: 100},
		{Timestamp: 50000, Equity: math.NaN()},
	}
	_, err := EvaluateVantaChallenge(initial, snaps)
	if err == nil {
		t.Fatalf("expected error for non‑finite equity")
	}
}

func TestEvaluateVantaChallenge_DuplicateTimestamp(t *testing.T) {
	initial := 100.0
	snaps := []Snapshot{
		{Timestamp: 0, Equity: 100},
		{Timestamp: 50000, Equity: 110},
		{Timestamp: 50000, Equity: 120}, // duplicate timestamp
	}
	_, err := EvaluateVantaChallenge(initial, snaps)
	if err == nil {
		t.Fatalf("expected error for duplicate timestamp")
	}
}

func TestEvaluateVantaChallengeV2(t *testing.T) {
	const day = int64(86400000)
	base := VantaChallengeV2Input{InitialEquity: 100, DayOpen: map[int64]float64{0: 100, day: 110}, MaxSampleIntervalMillis: 90000, NetOfFees: true}
	cases := []struct {
		name   string
		points []Snapshot
		want   string
	}{
		{"179", []Snapshot{{1000, 110}, {90000, 110}, {180000, 110}}, "incomplete"},
		{"180", []Snapshot{{1000, 110}, {91000, 110}, {181000, 110}}, "passed"},
		{"gap", []Snapshot{{1000, 120}, {91001, 120}, {181000, 120}}, "incomplete"},
		{"reset", []Snapshot{{1000, 120}, {61000, 120}, {121000, 109}, {181000, 120}, {241000, 120}}, "incomplete"},
		{"risk_first", []Snapshot{{1000, 110}, {91000, 110}, {181000, 94}}, "eliminated"},
		{"intraday_loss", []Snapshot{{1000, 100}, {2000, 97}}, "eliminated"},
		{"cross_day", []Snapshot{{day - 60000, 110}, {day, 110}, {day + 60000, 110}, {day + 120000, 110}}, "passed"},
		{"day2_loss", []Snapshot{{day - 1000, 110}, {day, 110}, {day + 1000, 106.7}}, "eliminated"},
		{"initial_loss", []Snapshot{{1000, 95}}, "eliminated"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			in := base
			in.Snapshots = tc.points
			r, e := EvaluateVantaChallengeV2(in)
			if e != nil || r.Status != tc.want {
				t.Fatal(r, e)
			}
		})
	}
	missing := base
	missing.Snapshots = []Snapshot{{day*2 + 1000, 110}}
	if r, e := EvaluateVantaChallengeV2(missing); e == nil || r.Status != "incomplete" {
		t.Fatal("missing day open must remain unknown", r, e)
	}
	for _, points := range [][]Snapshot{{{1000, 100}, {1000, 100}}, {{2000, 100}, {1000, 100}}, {{1000, math.Inf(1)}}, {{-1, 100}}, {{0, 120}}} {
		in := base
		in.Snapshots = points
		if _, e := EvaluateVantaChallengeV2(in); e == nil {
			t.Fatal("invalid samples accepted", points)
		}
	}
	in := base
	in.Snapshots = []Snapshot{{1000, 100}}
	in.InitialEquity = 0
	if _, e := EvaluateVantaChallengeV2(in); e == nil {
		t.Fatal("invalid initial accepted")
	}
	in.InitialEquity = 100
	in.MaxSampleIntervalMillis = 0
	if _, e := EvaluateVantaChallengeV2(in); e == nil {
		t.Fatal("missing interval accepted")
	}
}

func TestVantaChallengeV2InteriorDayOpenLoss(t *testing.T) {
	const day = int64(86400000)
	in := VantaChallengeV2Input{InitialEquity: 100, DayOpen: map[int64]float64{0: 100, day: 90}, MaxSampleIntervalMillis: 60000, NetOfFees: true,
		Snapshots: []Snapshot{{day - 30000, 110}, {day + 30000, 110}, {day + 90000, 110}, {day + 150000, 110}, {day + 210000, 110}}}
	r, e := EvaluateVantaChallengeV2(in)
	if e != nil || r.Status != "eliminated" || r.EndTime != day {
		t.Fatal("interior midnight loss must terminate", r, e)
	}
	// Earlier day-open is a denominator only, never a synthetic challenge start.
	in.DayOpen = map[int64]float64{day: 90}
	in.Snapshots = []Snapshot{{day + 30000, 110}, {day + 90000, 110}, {day + 150000, 110}, {day + 210000, 110}}
	r, e = EvaluateVantaChallengeV2(in)
	if e != nil || r.Status != "passed" || r.EndTime != day+210000 {
		t.Fatal("pre-window day-open must not terminate", r, e)
	}
}
