package historical

import (
	"math"
	"reflect"
	"testing"
	"time"
)

func currentFixture() (RHEOCurrentConfig, time.Time) {
	return RHEOCurrentConfig{Version: "synthetic", SpotSource: "spot", PerpSource: "perp", Quote: "USD", BaseAsset: "BTC", Step: 24 * time.Hour, DecisionLag: time.Hour, RhoTransient: .5, RhoBasis: .25, ProcessVariance: RHEOCurrentVector{.1, .1, .1, .1}, InitialVariance: RHEOCurrentVector{1, 1, 1, 1}, SpotVariance: 1, SpreadVariance: 1, RobustZ: 1e6}, time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
}
func currentObs(src string, t time.Time, p float64) RHEOCurrentObservation {
	return RHEOCurrentObservation{Known: true, Source: src, Quote: "USD", BaseAsset: "BTC", Price: p, EventAt: t, AvailableAt: t.Add(time.Minute)}
}
func currentPair(t time.Time, s, p float64) RHEOCurrentInput {
	return RHEOCurrentInput{Slot: t, Spot: currentObs("spot", t, s), Perp: currentObs("perp", t, p)}
}
func currentClose(a, b float64) bool { return math.Abs(a-b) < 1e-12 }
func TestRHEOCurrentScalarReference(t *testing.T) {
	c, d := currentFixture()
	st, e := RHEONewCurrent(c, currentPair(d, 1, 1))
	if e != nil {
		t.Fatal(e)
	}
	n := d.Add(c.Step)
	a, e := RHEOUpdateCurrent(c, st, RHEOCurrentInput{Slot: n, Spot: currentObs("spot", n, math.E)})
	if e != nil || a.Mode != RHEOCurrentPartialSpot || !a.InnovationKnown[0] || a.BasisObserved || a.InnovationKnown[1] {
		t.Fatalf("%+v %v", a, e)
	}
	// Predicted P_mm=2.1, P_v,m=1, P_uu=.35, S=3.45, innovation=1.
	want := RHEOCurrentVector{2.1 / 3.45, 1 / 3.45, .35 / 3.45, 0}
	for i, x := range want {
		if !currentClose(a.State.Mean[i], x) {
			t.Fatalf("%d got %.15f want %.15f", i, a.State.Mean[i], x)
		}
	}
	if !currentClose(st.Mean[0], 0) || !currentClose(st.Covariance[0][0], 1) || !rheoCurrentPD(a.State.Covariance) {
		t.Fatal("mutation or invalid covariance")
	}
}
func TestRHEOCurrentSeparateShockAndCorrelation(t *testing.T) {
	c, d := currentFixture()
	st, e := RHEONewCurrent(c, currentPair(d, 1, 1))
	if e != nil {
		t.Fatal(e)
	}
	n := d.Add(c.Step)
	a, e := RHEOUpdateCurrent(c, st, currentPair(n, 1, math.E))
	if e != nil || a.Mode != RHEOCurrentComplete || !a.BasisObserved || a.State.Mean[3] <= 0 {
		t.Fatalf("%+v %v", a, e)
	}
	for i := 0; i < 3; i++ {
		if a.State.Mean[i] != 0 {
			t.Fatalf("derivative-only independent shock changed shared state %+v", a.State.Mean)
		}
	}
	// Shared persistent/temporary allocation is uncertain; both observe shift.
	b, e := RHEOUpdateCurrent(c, st, currentPair(n, math.E, math.E))
	if e != nil || b.State.Mean[0] <= 0 || b.State.Mean[2] <= 0 || b.State.Mean[3] != 0 {
		t.Fatalf("%+v %v", b, e)
	}
	c.CrossCovariance = -.5
	ss, e := RHEONewCurrent(c, currentPair(d, 1, 1))
	if e != nil {
		t.Fatal(e)
	}
	z, e := RHEOUpdateCurrent(c, ss, currentPair(n, 1, math.E))
	if e != nil || reflect.DeepEqual(z.State.Mean, a.State.Mean) || !rheoCurrentPD(z.State.Covariance) {
		t.Fatalf("correlation lost %+v %v", z, e)
	}
}
func TestRHEOCurrentRobustAndPredictOnly(t *testing.T) {
	c, d := currentFixture()
	c.RobustZ = 3
	s, e := RHEONewCurrent(c, currentPair(d, 1, 1))
	if e != nil {
		t.Fatal(e)
	}
	n := d.Add(c.Step)
	k, e := RHEOUpdateCurrent(c, s, currentPair(n, math.Exp(20), math.Exp(20)))
	if e != nil || k.Inflation[0] <= 1 || !rheoCurrentPD(k.State.Covariance) {
		t.Fatalf("%+v %v", k, e)
	}
	plain := c
	plain.RobustZ = 1e6
	p, e := RHEONewCurrent(plain, currentPair(d, 1, 1))
	if e != nil {
		t.Fatal(e)
	}
	z, e := RHEOUpdateCurrent(plain, p, currentPair(n, math.Exp(20), math.Exp(20)))
	if e != nil || !(k.State.Mean[0] < z.State.Mean[0]) {
		t.Fatalf("outlier not attenuated %+v %+v", k, z)
	}
	abs, e := RHEOUpdateCurrent(c, s, RHEOCurrentInput{Slot: n, Perp: currentObs("perp", n, math.E)})
	if e != nil || abs.Mode != RHEOCurrentPredictOnly || abs.BasisObserved || abs.InnovationKnown[0] || abs.InnovationKnown[1] || abs.State.Mean != s.Mean {
		t.Fatalf("%+v %v", abs, e)
	}
}
func TestRHEOCurrentRejectsBadInputs(t *testing.T) {
	c, d := currentFixture()
	s, e := RHEONewCurrent(c, currentPair(d, 1, 1))
	if e != nil {
		t.Fatal(e)
	}
	n := d.Add(c.Step)
	bad := []RHEOCurrentInput{currentPair(n, 1, 1), currentPair(n, 1, 1), currentPair(n, 1, 1), currentPair(n, 1, 1), currentPair(n, math.NaN(), 1), currentPair(n.Add(time.Hour), 1, 1)}
	bad[0].Spot.AvailableAt = n.Add(2 * time.Hour)
	bad[1].Spot.EventAt = d
	bad[2].Perp.Source = "spot"
	bad[3].Spot.Quote = "USDT"
	for i, x := range bad {
		if _, e := RHEOUpdateCurrent(c, s, x); e == nil {
			t.Fatalf("bad input accepted %d", i)
		}
	}
	x := currentPair(n, 1, 1)
	x.Slot = x.Slot.In(time.FixedZone("zone", 0))
	if _, e := RHEOUpdateCurrent(c, s, x); e == nil {
		t.Fatal("non-UTC accepted")
	}
	changed := c
	changed.RhoBasis = .4
	if _, e := RHEOUpdateCurrent(changed, s, currentPair(n, 1, 1)); e == nil {
		t.Fatal("changed config accepted")
	}
	invalid := s
	invalid.Covariance[0][0] = -1
	if _, e := RHEOUpdateCurrent(c, invalid, currentPair(n, 1, 1)); e == nil {
		t.Fatal("invalid covariance accepted")
	}
	invalid = s
	invalid.Covariance[0][1] = .1
	if _, e := RHEOUpdateCurrent(c, invalid, currentPair(n, 1, 1)); e == nil {
		t.Fatal("asymmetry accepted")
	}
	changed = c
	changed.CrossCovariance = 2
	if _, e := RHEONewCurrent(changed, currentPair(d, 1, 1)); e == nil {
		t.Fatal("non-SPD R accepted")
	}
}
func TestRHEOCurrentReplayDeterministic(t *testing.T) {
	c, d := currentFixture()
	c.CrossCovariance = -.3
	c.RobustZ = 3
	s, e := RHEONewCurrent(c, currentPair(d, 100, 101))
	if e != nil {
		t.Fatal(e)
	}
	prefix := s
	for i := 1; i <= 50; i++ {
		n := d.Add(time.Duration(i) * c.Step)
		obs := currentPair(n, 100+float64(i), 101+float64(i))
		a, e := RHEOUpdateCurrent(c, s, obs)
		if e != nil {
			t.Fatal(e)
		}
		b, e := RHEOUpdateCurrent(c, s, obs)
		if e != nil || !reflect.DeepEqual(a, b) {
			t.Fatal("nondeterministic")
		}
		if !rheoCurrentPD(a.State.Covariance) {
			t.Fatal("lost SPD")
		}
		if i == 1 && !reflect.DeepEqual(s, prefix) {
			t.Fatal("input mutation")
		}
		s = a.State
	}
	// A later shock cannot affect the independently recomputed prefix.
	obs := currentPair(d.Add(c.Step), 101, 102)
	a, e := RHEOUpdateCurrent(c, prefix, obs)
	if e != nil {
		t.Fatal(e)
	}
	b, e := RHEOUpdateCurrent(c, prefix, obs)
	if e != nil || !reflect.DeepEqual(a, b) {
		t.Fatal("prefix changed")
	}
}

func TestRHEOCurrentRejectsSingularTransitionAtInitialization(t *testing.T) {
	for _, axis := range []int{2, 3} {
		c, d := currentFixture()
		if axis == 2 {
			c.RhoTransient = 0
		} else {
			c.RhoBasis = 0
		}
		c.ProcessVariance[axis] = 0
		if _, err := RHEONewCurrent(c, currentPair(d, 1, 1)); err == nil {
			t.Errorf("axis %d: configuration guarantees singular next prediction but initialization accepted it", axis)
		}
		c.ProcessVariance[axis] = .1
		st, err := RHEONewCurrent(c, currentPair(d, 1, 1))
		if err != nil {
			t.Fatalf("memoryless state with positive process variance: %v", err)
		}
		if _, err = RHEOUpdateCurrent(c, st, currentPair(d.Add(c.Step), 1, 1)); err != nil {
			t.Fatal(err)
		}
	}
}

func TestRHEOCurrentObservationCovarianceExactBoundary(t *testing.T) {
	c, d := currentFixture()
	c.SpotVariance, c.SpreadVariance = 2, 2
	for _, cross := range []float64{2, -2} {
		c.CrossCovariance = cross
		if _, err := RHEONewCurrent(c, currentPair(d, 1, 1)); err == nil {
			t.Errorf("singular R accepted: %g", cross)
		}
	}
	c.CrossCovariance = math.Nextafter(2, 0)
	if _, err := RHEONewCurrent(c, currentPair(d, 1, 1)); err != nil {
		t.Fatal("valid near-boundary R rejected", err)
	}
}

func TestRHEOCurrentBTCOnlyAndExactTemporalBoundaries(t *testing.T) {
	c, d := currentFixture()
	wrong := c
	wrong.BaseAsset = "ETH"
	if _, err := RHEONewCurrent(wrong, currentPair(d, 1, 1)); err == nil {
		t.Fatal("ETH configuration accepted")
	}
	st, err := RHEONewCurrent(c, currentPair(d, 1, 1))
	if err != nil {
		t.Fatal(err)
	}
	n := d.Add(c.Step)
	wrongAsset := currentPair(n, 1, 1)
	wrongAsset.Perp.BaseAsset = "ETH"
	futureEvent := currentPair(n, 1, 1)
	futureEvent.Spot.EventAt = n.Add(time.Minute)
	skipped := currentPair(n.Add(c.Step), 1, 1)
	for i, x := range []RHEOCurrentInput{wrongAsset, futureEvent, skipped} {
		if _, err := RHEOUpdateCurrent(c, st, x); err == nil {
			t.Fatalf("invalid asset/time case %d accepted", i)
		}
	}
}

func TestRHEOCurrentSingularState(t *testing.T) {
	c, d := currentFixture()
	st, err := RHEONewCurrent(c, currentPair(d, 1, 1))
	if err != nil {
		t.Fatal(err)
	}
	st.Covariance = RHEOCurrentCovariance{{2, 2, 0, 0}, {2, 2, 0, 0}, {0, 0, 1, 0}, {0, 0, 0, 1}}
	if _, err = RHEOUpdateCurrent(c, st, currentPair(d.Add(c.Step), 1, 1)); err == nil {
		t.Fatal("accepted rank-deficient prior")
	}
	c.SpotSource = string([]byte{255})
	if _, err = rheoCurrentConfigID(c); err == nil {
		t.Fatal("invalid source ID")
	}
}

func TestRHEOCurrentRejectsSaturatedClock(t *testing.T) {
	c, _ := currentFixture()
	c.Step = time.Second
	c.DecisionLag = 0
	d := time.Unix(int64(1<<63-1)-62135596800, 0).UTC()
	in := currentPair(d, 1, 1)
	in.Spot.AvailableAt = d
	in.Perp.AvailableAt = d
	st, e := RHEONewCurrent(c, in)
	if e != nil {
		t.Fatal("valid initial zero-lag slot", e)
	}
	if _, e = RHEOUpdateCurrent(c, st, in); e == nil {
		t.Error("saturation allowed duplicate time slot")
	}
	c.DecisionLag = time.Millisecond
	if _, e = RHEONewCurrent(c, in); e != nil {
		t.Fatal("representable subsecond cutoff rejected", e)
	}
	c.Step = 62299 * time.Second
	c.DecisionLag = time.Second
	if d.Unix()%int64(c.Step/time.Second) != 0 || d.Add(c.DecisionLag).After(d) {
		t.Fatal("fixture must be aligned and saturate")
	}
	if _, e = RHEONewCurrent(c, in); e == nil {
		t.Error("saturation allowed unrepresentable positive cutoff")
	}
}

func TestRHEOCurrentRejectsWrappedUnixGrid(t *testing.T) {
	c, _ := currentFixture()
	c.Step = 7 * time.Second
	c.DecisionLag = 0
	d := time.Unix(1<<63-1, 0).UTC()
	if !d.Before(time.Unix(0, 0).UTC()) || d.Unix() <= 0 || d.Unix()%7 != 0 || !time.Unix(d.Unix(), 0).UTC().Equal(d) {
		t.Fatal("fixture must demonstrate wrapped Unix representation")
	}
	in := currentPair(d, 1, 1)
	in.Spot.AvailableAt = d
	in.Perp.AvailableAt = d
	if _, err := RHEONewCurrent(c, in); err == nil {
		t.Fatal("accepted wrapped Unix time grid")
	}
}
