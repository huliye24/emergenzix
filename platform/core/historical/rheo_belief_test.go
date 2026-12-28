package historical

import (
	"math"
	"reflect"
	"testing"
	"time"
)

func beliefFixture() (RHEOBeliefConfig, time.Time) {
	return RHEOBeliefConfig{Version: "synthetic-v0", BaseAsset: "BTC", Retention: 1, Recovery: 0, Enter: .7, Exit: .3, Groups: map[string]string{"spot": "cal-spot"}, ConflictLogLR: .1}, time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
}
func beliefObs(group, id string, day time.Time, p, q float64) RHEOBeliefEvidence {
	return RHEOBeliefEvidence{Group: group, CalibrationID: id, BaseAsset: "BTC", Known: true, EventAt: day.Add(-time.Hour), AvailableAt: day.Add(-time.Minute), GivenThesis: p, GivenNotThesis: q}
}
func TestRHEOBeliefBayesAndHysteresis(t *testing.T) {
	c, d := beliefFixture()
	s, e := RHEONewBelief(c, d, .5)
	if e != nil {
		t.Fatal(e)
	}
	d1 := d.Add(24 * time.Hour)
	a, e := RHEOUpdateBelief(c, s, d1, []RHEOBeliefEvidence{beliefObs("spot", "cal-spot", d1, .75, .25)}, RHEOBeliefFlat, RHEOBeliefRiskClear)
	if e != nil || math.Abs(a.Posterior-.75) > 1e-12 || a.Action != RHEOBeliefEnter {
		t.Fatalf("%+v %v", a, e)
	}
	if len(s.LastEvent) != 0 {
		t.Fatal("mutated input")
	}
	d2 := d1.Add(24 * time.Hour)
	b, e := RHEOUpdateBelief(c, a.State, d2, []RHEOBeliefEvidence{beliefObs("spot", "cal-spot", d2, .4, .6)}, RHEOBeliefLong, RHEOBeliefRiskClear)
	if e != nil || math.Abs(b.Posterior-2.0/3) > 1e-12 || b.Action != RHEOBeliefKeep {
		t.Fatalf("%+v %v", b, e)
	}
	d3 := d2.Add(24 * time.Hour)
	z, e := RHEOUpdateBelief(c, b.State, d3, []RHEOBeliefEvidence{beliefObs("spot", "cal-spot", d3, .1, .9)}, RHEOBeliefLong, RHEOBeliefRiskClear)
	if e != nil || z.Posterior >= .3 || z.Action != RHEOBeliefExit {
		t.Fatalf("%+v %v", z, e)
	}
	if a.State.LastEvent["spot"] != d1.Add(-time.Hour) {
		t.Fatal("mutated old state")
	}
}
func TestRHEOBeliefConflictAndRisk(t *testing.T) {
	c, d := beliefFixture()
	c.Groups["perp"] = "cal-perp"
	s, e := RHEONewBelief(c, d, .8)
	if e != nil {
		t.Fatal(e)
	}
	n := d.Add(24 * time.Hour)
	ev := []RHEOBeliefEvidence{beliefObs("spot", "cal-spot", n, .75, .25), beliefObs("perp", "cal-perp", n, .25, .75)}
	a, e := RHEOUpdateBelief(c, s, n, ev, RHEOBeliefFlat, RHEOBeliefRiskClear)
	if e != nil || !a.Conflict || math.Abs(a.Posterior-.8) > 1e-12 || a.Action != RHEOBeliefWait {
		t.Fatalf("%+v %v", a, e)
	}
	b, e := RHEOUpdateBelief(c, s, n, []RHEOBeliefEvidence{ev[1], ev[0]}, RHEOBeliefFlat, RHEOBeliefRiskClear)
	if e != nil || !reflect.DeepEqual(a, b) {
		t.Fatalf("order dependent: %+v %+v", a, b)
	}
	k, e := RHEOUpdateBelief(c, s, n, ev, RHEOBeliefLong, RHEOBeliefRiskClear)
	if e != nil || k.Action != RHEOBeliefKeep {
		t.Fatalf("%+v %v", k, e)
	}
	x, e := RHEOUpdateBelief(c, s, n, nil, RHEOBeliefLong, RHEOBeliefRiskExit)
	if e != nil || x.Action != RHEOBeliefExit || len(x.Missing) != 2 {
		t.Fatalf("%+v %v", x, e)
	}
	u, e := RHEOUpdateBelief(c, s, n, nil, RHEOBeliefLong, RHEOBeliefRiskClear)
	if e != nil || u.Action != RHEOBeliefUnknown {
		t.Fatalf("%+v %v", u, e)
	}
	u, e = RHEOUpdateBelief(c, s, n, ev, RHEOBeliefLong, RHEOBeliefRiskUnknown)
	if e != nil || u.Action != RHEOBeliefUnknown {
		t.Fatalf("%+v %v", u, e)
	}
}
func TestRHEOBeliefTransitionAndNoNew(t *testing.T) {
	c, d := beliefFixture()
	c.Retention = .9
	c.Recovery = .2
	s, e := RHEONewBelief(c, d, .8)
	if e != nil {
		t.Fatal(e)
	}
	n := d.Add(24 * time.Hour)
	a, e := RHEOUpdateBelief(c, s, n, []RHEOBeliefEvidence{beliefObs("spot", "cal-spot", n, .5, .5)}, RHEOBeliefFlat, RHEOBeliefRiskNoNew)
	if e != nil || math.Abs(a.PredictedPrior-.76) > 1e-12 || math.Abs(a.Posterior-.76) > 1e-12 || a.Action != RHEOBeliefWait {
		t.Fatalf("%+v %v", a, e)
	}
}
func TestRHEOBeliefInvalidEvidence(t *testing.T) {
	c, d := beliefFixture()
	s, e := RHEONewBelief(c, d, .5)
	if e != nil {
		t.Fatal(e)
	}
	n := d.Add(24 * time.Hour)
	ok := beliefObs("spot", "cal-spot", n, .75, .25)
	bad := []RHEOBeliefEvidence{ok, ok, ok, ok, ok, ok, ok}
	bad[0].AvailableAt = n.Add(time.Second)
	bad[1].AvailableAt = d
	bad[2].EventAt = n.Add(time.Second)
	bad[3].GivenThesis = math.NaN()
	bad[4].GivenNotThesis = 0
	bad[5].CalibrationID = "wrong"
	bad[6].Group = "unknown"
	for i, x := range bad {
		if _, e := RHEOUpdateBelief(c, s, n, []RHEOBeliefEvidence{x}, RHEOBeliefFlat, RHEOBeliefRiskClear); e == nil {
			t.Fatalf("invalid accepted %d", i)
		}
	}
	if _, e := RHEOUpdateBelief(c, s, n, []RHEOBeliefEvidence{ok, ok}, RHEOBeliefFlat, RHEOBeliefRiskClear); e == nil {
		t.Fatal("duplicate accepted")
	}
	a, e := RHEOUpdateBelief(c, s, n, []RHEOBeliefEvidence{ok}, RHEOBeliefFlat, RHEOBeliefRiskClear)
	if e != nil {
		t.Fatal(e)
	}
	n2 := n.Add(24 * time.Hour)
	ok.AvailableAt = n2
	if _, e := RHEOUpdateBelief(c, a.State, n2, []RHEOBeliefEvidence{ok}, RHEOBeliefFlat, RHEOBeliefRiskClear); e == nil {
		t.Fatal("revised old event accepted")
	}
	c.Enter = .8
	if _, e := RHEOUpdateBelief(c, s, n, nil, RHEOBeliefFlat, RHEOBeliefRiskClear); e == nil {
		t.Fatal("config mutation accepted")
	}
	c.Enter = .7
	if _, e := RHEOUpdateBelief(c, s, n2, nil, RHEOBeliefFlat, RHEOBeliefRiskClear); e == nil {
		t.Fatal("gap accepted")
	}
	if _, e := RHEOUpdateBelief(c, s, n, nil, "", RHEOBeliefRiskClear); e == nil {
		t.Fatal("invalid position accepted")
	}
}
func TestRHEOBeliefBoundAndUnknown(t *testing.T) {
	c, d := beliefFixture()
	c.Groups["other"] = "other-v0"
	s, e := RHEONewBelief(c, d, 1-rheoBeliefEpsilon)
	if e != nil {
		t.Fatal(e)
	}
	n := d.Add(24 * time.Hour)
	ev := []RHEOBeliefEvidence{beliefObs("spot", "cal-spot", n, 1-rheoBeliefEpsilon, rheoBeliefEpsilon),
		beliefObs("other", "other-v0", n, 1-rheoBeliefEpsilon, rheoBeliefEpsilon)}
	a, e := RHEOUpdateBelief(c, s, n, ev, RHEOBeliefFlat, RHEOBeliefRiskClear)
	if e != nil || !a.Saturated || a.Posterior > 1-rheoBeliefEpsilon || a.Action != RHEOBeliefEnter {
		t.Fatalf("%+v %v", a, e)
	}
	b, e := RHEOUpdateBelief(c, s, n, ev[:1], RHEOBeliefFlat, RHEOBeliefRiskClear)
	if e != nil || b.Action != RHEOBeliefUnknown || len(b.Used) != 1 || len(b.Missing) != 1 {
		t.Fatalf("%+v %v", b, e)
	}
	// Explicit UNKNOWN does not consume a watermark or act as a negative record.
	ev[1].Known = false
	z, e := RHEOUpdateBelief(c, s, n, ev, RHEOBeliefFlat, RHEOBeliefRiskClear)
	if e != nil || !reflect.DeepEqual(b, z) {
		t.Fatalf("%+v %v", z, e)
	}
}

func TestRHEOBeliefNeutralBoundary(t *testing.T) {
	c, d := beliefFixture()
	for i := 1; i < 99; i++ {
		p := float64(i) / 100
		c.Enter = p
		c.Exit = p / 2
		s, err := RHEONewBelief(c, d, p)
		if err != nil {
			t.Fatal(err)
		}
		next := d.Add(24 * time.Hour)
		a, err := RHEOUpdateBelief(c, s, next, []RHEOBeliefEvidence{beliefObs("spot", "cal-spot", next, .5, .5)}, RHEOBeliefFlat, RHEOBeliefRiskClear)
		if err != nil || a.Posterior != p || a.Action != RHEOBeliefEnter {
			t.Fatalf("neutral evidence changed %g to %.18g: %v", p, a.Posterior, err)
		}
	}
	c.Version = string([]byte{255})
	if _, err := RHEONewBelief(c, d, .5); err == nil {
		t.Fatal("invalid model ID")
	}
}

func TestRHEOBeliefBTCOnly(t *testing.T) {
	c, d := beliefFixture()
	c.BaseAsset = "ETH"
	if _, err := RHEONewBelief(c, d, .5); err == nil {
		t.Fatal("non-BTC configuration accepted")
	}
	c.BaseAsset = ""
	if _, err := RHEONewBelief(c, d, .5); err == nil {
		t.Fatal("missing asset accepted")
	}
	c.BaseAsset = "BTC"
	s, err := RHEONewBelief(c, d, .5)
	if err != nil {
		t.Fatal(err)
	}
	n := d.Add(24 * time.Hour)
	ev := beliefObs("spot", "cal-spot", n, .75, .25)
	for _, asset := range []string{"ETH", "", "btc"} {
		ev.BaseAsset = asset
		if _, err := RHEOUpdateBelief(c, s, n, []RHEOBeliefEvidence{ev}, RHEOBeliefFlat, RHEOBeliefRiskClear); err == nil {
			t.Fatalf("invalid asset %q accepted", asset)
		}
	}
	ev.BaseAsset = "BTC"
	out, err := RHEOUpdateBelief(c, s, n, []RHEOBeliefEvidence{ev}, RHEOBeliefFlat, RHEOBeliefRiskClear)
	if err != nil || out.Action != RHEOBeliefEnter {
		t.Fatalf("BTC rejected: %+v %v", out, err)
	}
}

func TestRHEOBeliefWrappedUnix(t *testing.T) {
	c, d := beliefFixture()
	s, err := RHEONewBelief(c, d, .5)
	if err != nil {
		t.Fatal(err)
	}
	n := d.Add(24 * time.Hour)
	ev := beliefObs("spot", "cal-spot", n, .75, .25)
	ev.EventAt = time.Unix(math.MaxInt64, 0).UTC()
	if !ev.EventAt.Before(d) {
		t.Fatal("fixture must be wrapped before prior cutoff")
	}
	if _, err := RHEOUpdateBelief(c, s, n, []RHEOBeliefEvidence{ev}, RHEOBeliefFlat, RHEOBeliefRiskClear); err == nil {
		t.Fatal("wrapped Unix observation accepted")
	}
}
