package historical

import (
	"math"
	"reflect"
	"testing"
	"time"
)

func jlm02Float(x float64) *float64                { return &x }
func jlm02Duration(x time.Duration) *time.Duration { return &x }
func jlm02Fixture() (JLM02Plan, []JLM02Evidence) {
	start := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	p := JLM02Plan{Schema: JLM02Schema, ID: "plan", Symbol: "BTC", Timeframe: "fixture", DataID: "frozen", EvidenceDefinitionID: "example.v1", FrozenAt: start.Add(-time.Hour),
		Thresholds: JLM02Thresholds{MinBreakoutClose: .6, MinPullbackClose: .5, MaxPullbackDepth: .2, MinParticipation: .5, MinActiveBuy: .55, MinDepthRecovery: .4, RequireDepthRecovery: true, MinPullbackDuration: time.Second, MaxPullbackDuration: time.Minute, MinDemandDuration: 10 * time.Second, MaxDemandGap: 15 * time.Second, MaxEvidenceAge: time.Hour, MinDemandSamples: 2}}
	kinds := []JLM02Kind{JLM02Observation, JLM02Breakout, JLM02Support, JLM02Pullback, JLM02Demand, JLM02Demand}
	var rows []JLM02Evidence
	for i, k := range kinds {
		at := start.Add(time.Duration(i) * 10 * time.Second)
		id := string(rune('a' + i))
		p.Expected = append(p.Expected, JLM02Expected{id, at})
		x := JLM02Evidence{PlanID: p.ID, ID: id, DataID: p.DataID, SourceID: "fixture-source", EventAt: at, ObservedAt: at, AvailableAt: at, ValidUntil: at.Add(time.Hour), Kind: k}
		switch k {
		case JLM02Breakout:
			x.ClosePosition = jlm02Float(.8)
		case JLM02Support:
			x.Participation = jlm02Float(.7)
			x.DepthRecovery = jlm02Float(.6)
		case JLM02Pullback:
			x.ClosePosition = jlm02Float(.6)
			x.PullbackDepth = jlm02Float(.1)
			x.PullbackDuration = jlm02Duration(10 * time.Second)
		case JLM02Demand:
			x.Participation = jlm02Float(.7)
			x.ActiveBuy = jlm02Float(.6)
			x.DepthRecovery = jlm02Float(.5)
		}
		rows = append(rows, x)
	}
	p.Cutoff = rows[len(rows)-1].EventAt
	return p, rows
}
func TestJLM02OrderedConfirmation(t *testing.T) {
	p, rows := jlm02Fixture()
	want := []JLM02Stage{JLM02ObserveStage, JLM02CandidateStage, JLM02WaitingStage, JLM02HeldStage, JLM02DemandStage, JLM02ConfirmedStage}
	for i, w := range want {
		cp := p
		cp.Cutoff = rows[i].EventAt
		r, e := JLM02Audit(cp, rows)
		if e != nil || r.Stage != w || r.Due != i+1 || r.Observed != i+1 || r.NotDue != len(rows)-i-1 {
			t.Fatal(i, w, r, e)
		}
	}
	r, e := JLM02Audit(p, rows)
	if e != nil || r.Status != JLM01Confirmed || r.DemandSamples != 2 || r.DemandSpan != 10*time.Second || len(r.EvidenceIncrements) != 5 {
		t.Fatal(r, e)
	}
	again, e := JLM02Audit(p, rows)
	if e != nil || !reflect.DeepEqual(r, again) {
		t.Fatal("nondeterministic")
	}
}
func TestJLM02SingleSpikeAndNoSupport(t *testing.T) {
	p, rows := jlm02Fixture()
	p.Cutoff = rows[1].EventAt
	rows[1].Participation = jlm02Float(1)
	rows[1].ActiveBuy = jlm02Float(1)
	rows[1].DepthRecovery = jlm02Float(1)
	r, e := JLM02Audit(p, rows)
	if e != nil || r.Stage != JLM02CandidateStage || r.Status == JLM01Confirmed {
		t.Fatal(r, e)
	}
	p.Cutoff = rows[2].EventAt
	r, e = JLM02Audit(p, rows[:2])
	if e != nil || r.Stage != JLM02UnknownStage || r.LastSupportedStage != JLM02CandidateStage || r.Missing != 1 {
		t.Fatal(r, e)
	}
	p, rows = jlm02Fixture()
	rows[1].ClosePosition = jlm02Float(.1)
	r, e = JLM02Audit(p, rows)
	if e != nil || r.Status == JLM01Confirmed || len(r.EvidenceIncrements) != 0 {
		t.Fatal("false breakout confirmed", r, e)
	}
}
func TestJLM02FailuresAndMissing(t *testing.T) {
	cases := []struct {
		name  string
		mut   func([]JLM02Evidence)
		stage JLM02Stage
	}{
		{"support loss", func(x []JLM02Evidence) { x[2].Participation = jlm02Float(.1) }, JLM02InvalidatedStage},
		{"pullback loss", func(x []JLM02Evidence) { x[3].PullbackDepth = jlm02Float(.3) }, JLM02InvalidatedStage},
		{"demand disappears", func(x []JLM02Evidence) { x[5].ActiveBuy = jlm02Float(0) }, JLM02InvalidatedStage},
		{"missing support", func(x []JLM02Evidence) { x[2].DepthRecovery = nil }, JLM02UnknownStage},
		{"missing duration", func(x []JLM02Evidence) { x[3].PullbackDuration = nil }, JLM02UnknownStage},
		{"missing demand", func(x []JLM02Evidence) { x[5].ActiveBuy = nil }, JLM02UnknownStage},
		{"explicit failure", func(x []JLM02Evidence) { x[3].Kind = JLM02PullbackFailed }, JLM02InvalidatedStage},
		{"wrong sequence", func(x []JLM02Evidence) { x[2].Kind = JLM02Demand }, JLM02CandidateStage},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			p, x := jlm02Fixture()
			tc.mut(x)
			r, e := JLM02Audit(p, x)
			if e != nil || r.Stage != tc.stage {
				t.Fatal(r, e)
			}
		})
	}
	p, x := jlm02Fixture()
	p.Thresholds.RequireDepthRecovery = false
	x[2].DepthRecovery = nil
	x[4].DepthRecovery = nil
	x[5].DepthRecovery = nil
	r, e := JLM02Audit(p, x)
	if e != nil || r.Stage != JLM02ConfirmedStage || r.Slots[2].Known.DepthRecovery || !r.Slots[2].Known.Participation || r.Thresholds.RequireDepthRecovery {
		t.Fatal("optional depth blocked or missingness lost", r, e)
	}
	p, x = jlm02Fixture()
	x[2].Participation = jlm02Float(0)
	r, e = JLM02Audit(p, x)
	if e != nil || r.Stage != JLM02InvalidatedStage || r.UnknownEvidence != 0 {
		t.Fatal("known zero not missing", r, e)
	}
}
func TestJLM02ExpiryGapAndThresholds(t *testing.T) {
	p, x := jlm02Fixture()
	x[1].ValidUntil = x[2].AvailableAt
	r, e := JLM02Audit(p, x)
	if e != nil || r.Stage != JLM02UnknownStage || r.Stale != 1 {
		t.Fatal(r, e)
	}
	p, x = jlm02Fixture()
	p.Thresholds.MaxDemandGap = 9 * time.Second
	r, e = JLM02Audit(p, x)
	if e != nil || r.Stage != JLM02UnknownStage || r.Reason != "DEMAND_GAP" {
		t.Fatal(r, e)
	}
	p, x = jlm02Fixture()
	p.Thresholds.MinDemandDuration = 11 * time.Second
	r, e = JLM02Audit(p, x)
	if e != nil || r.Stage != JLM02DemandStage {
		t.Fatal(r, e)
	}
	p, x = jlm02Fixture()
	p.Thresholds.MinDemandSamples = 1
	if r, e := JLM02Audit(p, x); e == nil || r.Reason != "INVALID" {
		t.Fatal("single sample threshold", r, e)
	}
	p, x = jlm02Fixture()
	p.Thresholds.MinActiveBuy = 0
	if r, e := JLM02Audit(p, x); e == nil || r.Reason != "INVALID" {
		t.Fatal("zero demand threshold", r, e)
	}
}
func TestJLM02PITAsOfInvariant(t *testing.T) {
	p, x := jlm02Fixture()
	want, e := JLM02Audit(p, x)
	if e != nil {
		t.Fatal(e)
	}
	future := x[2]
	future.AvailableAt = p.Cutoff.Add(time.Second)
	future.Participation = jlm02Float(math.NaN())
	unknown := future
	unknown.ID = "unknown-future"
	unknown.PlanID = "future"
	for _, rows := range [][]JLM02Evidence{append(append([]JLM02Evidence(nil), x...), future), {x[0], x[1], future, x[2], x[3], x[4], x[5]}, append(append([]JLM02Evidence(nil), x...), unknown)} {
		got, e := JLM02Audit(p, rows)
		if e != nil || !reflect.DeepEqual(got, want) {
			t.Fatal("future receipt changed as-of", got, e)
		}
	}
	want, e = JLM02Audit(p, nil)
	if e != nil {
		t.Fatal(e)
	}
	got, e := JLM02Audit(p, []JLM02Evidence{future, unknown})
	if e != nil || !reflect.DeepEqual(got, want) {
		t.Fatal("future-only altered receipt", got, e)
	}
}
func TestJLM02MalformedVisible(t *testing.T) {
	p, rows := jlm02Fixture()
	for _, mut := range []func([]JLM02Evidence){
		func(x []JLM02Evidence) { x[2] = x[1] },
		func(x []JLM02Evidence) { x[1], x[2] = x[2], x[1] },
		func(x []JLM02Evidence) { x[2].Participation = jlm02Float(math.Inf(1)) },
		func(x []JLM02Evidence) { x[2].Participation = jlm02Float(math.NaN()) },
		func(x []JLM02Evidence) { x[3].PullbackDepth = jlm02Float(math.MaxFloat64) },
		func(x []JLM02Evidence) { x[3].AvailableAt = x[2].EventAt },
		func(x []JLM02Evidence) { x[3].EventAt = p.Cutoff.Add(time.Second); x[3].AvailableAt = p.Cutoff },
		func(x []JLM02Evidence) { x[3].AvailableAt = x[3].EventAt.In(time.FixedZone("wrong", 0)) },
		func(x []JLM02Evidence) { x[3].ID = "undeclared" },
	} {
		x := append([]JLM02Evidence(nil), rows...)
		mut(x)
		if r, e := JLM02Audit(p, x); e == nil || r.Reason != "INVALID" {
			t.Fatal(r, e)
		}
	}
	p.Expected[1].EventAt = p.Expected[0].EventAt
	if r, e := JLM02Audit(p, nil); e == nil || r.Reason != "INVALID" {
		t.Fatal("duplicate roster event", r, e)
	}
}

// Insert an independently identified, chronologically valid additional event.
func jlm02Insert(p *JLM02Plan, rows []JLM02Evidence, i int, x JLM02Evidence) []JLM02Evidence {
	at := rows[i-1].EventAt.Add(5 * time.Second)
	x.ID = "extra"
	x.EventAt = at
	x.ObservedAt = at
	x.AvailableAt = at
	x.ValidUntil = at.Add(time.Hour)
	p.Expected = append(append(append([]JLM02Expected(nil), p.Expected[:i]...), JLM02Expected{ID: x.ID, EventAt: at}), p.Expected[i:]...)
	return append(append(append([]JLM02Evidence(nil), rows[:i]...), x), rows[i:]...)
}

func TestJLM02RepeatedSupportPullbackContradictions(t *testing.T) {
	for _, tc := range []struct {
		name          string
		index, source int
		mut           func(*JLM02Evidence)
		want          JLM02Stage
	}{
		{"held then loss", 4, 3, func(x *JLM02Evidence) { x.PullbackDepth = jlm02Float(.9); x.ClosePosition = jlm02Float(.1) }, JLM02InvalidatedStage},
		{"waiting then weak support", 3, 2, func(x *JLM02Evidence) { x.Participation = jlm02Float(.1) }, JLM02InvalidatedStage},
		{"held then missing pullback", 4, 3, func(x *JLM02Evidence) { x.PullbackDepth = nil }, JLM02UnknownStage},
		{"waiting then missing support", 3, 2, func(x *JLM02Evidence) { x.Participation = nil }, JLM02UnknownStage},
		{"repeated strong support", 3, 2, func(x *JLM02Evidence) {}, JLM02ConfirmedStage},
		{"repeated held pullback", 4, 3, func(x *JLM02Evidence) {}, JLM02ConfirmedStage},
	} {
		t.Run(tc.name, func(t *testing.T) {
			p, rows := jlm02Fixture()
			x := rows[tc.source]
			tc.mut(&x)
			rows = jlm02Insert(&p, rows, tc.index, x)
			r, e := JLM02Audit(p, rows)
			if e != nil || r.Stage != tc.want {
				t.Fatal(r.Stage, r.Reason, e)
			}
			if tc.want == JLM02ConfirmedStage && r.Slots[tc.index].Outcome != "RETAINED" {
				t.Fatal("strong repeated evidence must retain stage only", r.Slots[tc.index])
			}
		})
	}
}
