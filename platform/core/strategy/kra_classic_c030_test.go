package strategy

import (
	"math"
	"reflect"
	"testing"

	"github.com/huliye24/emergenzix/platform/core/domain"
)

func TestT900x343DonchianBreakout(t *testing.T) {
	period := 3
	bars := []domain.Bar{
		{Close: 100, High: 102, Low: 98, Volume: 10},
		{Close: 105, High: 106, Low: 104, Volume: 15},
		{Close: 103, High: 104, Low: 102, Volume: 12},
		{Close: 110, High: 110, Low: 109, Volume: 20}, // breakout up
	}
	breakout, dir := T900x343DonchianBreakout(bars, period)
	if !breakout {
		t.Fatalf("expected breakout but got none")
	}
	if dir != "up" {
		t.Fatalf("expected up breakout got %s", dir)
	}
	if !T900x343VolumeAboveHistoricalAverage(bars, period) {
		t.Fatalf("expected volume above average but was not true")
	}
}

func TestT900x343NoBreakout(t *testing.T) {
	period := 3
	bars := []domain.Bar{
		{Close: 100, High: 102, Low: 98, Volume: 10},
		{Close: 105, High: 106, Low: 104, Volume: 15},
		{Close: 103, High: 104, Low: 102, Volume: 12},
		{Close: 101, High: 101, Low: 100, Volume: 8}, // within channel
	}
	breakout, dir := T900x343DonchianBreakout(bars, period)
	if breakout {
		t.Fatalf("expected no breakout but got one, dir %s", dir)
	}
	if dir != "" {
		t.Fatalf("expected empty direction but got %s", dir)
	}
	if T900x343VolumeAboveHistoricalAverage(bars, period) {
		t.Fatalf("expected volume not above average for non-breakout")
	}
}

func TestT900x343BreakoutConfirmed(t *testing.T) {
	period := 3
	bars := []domain.Bar{
		{Close: 100, High: 102, Low: 98, Volume: 10},
		{Close: 105, High: 106, Low: 104, Volume: 15},
		{Close: 103, High: 104, Low: 102, Volume: 12},
		{Close: 110, High: 110, Low: 109, Volume: 20}, // breakout up
	}
	if !T900x343BreakoutConfirmed(bars, period) {
		t.Fatalf("breakout should be confirmed with volume")
	}
	// modify last volume to be below average
	bars[3].Volume = 9
	if T900x343BreakoutConfirmed(bars, period) {
		t.Fatalf("breakout should not be confirmed when volume below average")
	}
}

func TestT900x343InsufficientData(t *testing.T) {
	period := 3
	bars := []domain.Bar{{Close: 100, High: 102, Low: 98, Volume: 10}}
	if breakout, _ := T900x343DonchianBreakout(bars, period); breakout {
		t.Fatalf("expected no breakout with insufficient data")
	}
	if T900x343VolumeAboveHistoricalAverage(bars, period) {
		t.Fatalf("expected volume check to be false with insufficient data")
	}
	if T900x343BreakoutConfirmed(bars, period) {
		t.Fatalf("expected breakout confirmed to be false with insufficient data")
	}
}
func TestC030OriginalCounterexample(t *testing.T) {
	b := []domain.Bar{{High: 10, Low: 8, Close: 9, Volume: 2}, {High: 13, Low: 12, Close: 12, Volume: 4}}
	defer func() {
		if x := recover(); x != nil {
			t.Errorf("invalid period panic: %v", x)
		}
	}()
	if ok, _ := T900x343DonchianBreakout(b, -2); ok {
		t.Error("invalid negative period")
	}
	if ok, _ := T900x343DonchianBreakout(b, math.MaxInt); ok {
		t.Error("invalid max period")
	}
}

func c030Fixture() (C030Plan, []C030Bar) {
	z := C030Identity{"SYNTHETIC_ONLY", "frozen", "v1", "fixture", "BTC", "USD/BTC", "BTC", "UTC-ms"}
	p := C030Plan{z, 1, 10, 10, 1, 61, 6, 2, 1, 10}
	a := []C030Bar{}
	for i, c := range []float64{10, 10, 13, 12, 8, 9} {
		at := 10 + int64(i)*10
		v := []float64{1, 2, 4, 1, 1, 2}[i]
		a = append(a, C030Bar{z, at, at + 1, c + 1, c - 1, c, v, true})
	}
	return p, a
}
func TestC030MatchedFrozen(t *testing.T) {
	p, a := c030Fixture()
	before := append([]C030Bar(nil), a...)
	r, e := C030Audit(p, a)
	s := r.Summary
	if e != nil || r.Status != "SYNTHETIC_COMPARISON_ONLY" || s.Eligible != 3 || s.Missing != 0 || s.BareBreakouts != 2 || s.ConfirmedBreakouts != 1 || s.RejectedBreakouts != 1 || s.NoBreakout != 1 || r.Rows[2].Bare != "UP" || r.Rows[2].Confirmed != "UP" || r.Rows[4].Bare != "DOWN" || r.Rows[4].Confirmed != "NONE" || math.Abs(s.IncrementMeanNet-(.125+.001)/3) > 1e-12 || r.Empirical != "HOLD" || !reflect.DeepEqual(a, before) {
		t.Fatal(r, e)
	}
	// A missing outcome for the last eligible origin suppresses aggregate means.
	q, e := C030Audit(p, a[:5])
	if e != nil || q.Summary.MeanKnown || q.Summary.Missing != 1 || q.Rows[4].OutcomeKnown {
		t.Fatal(q, e)
	}
	b := append([]C030Bar(nil), a...)
	b[3].Close = 11
	q, e = C030Audit(p, b)
	if e != nil || q.Rows[2].Bare != r.Rows[2].Bare || q.Rows[2].Confirmed != r.Rows[2].Confirmed || q.Rows[2].RawForwardReturn == r.Rows[2].RawForwardReturn {
		t.Fatal(q, e)
	}
	bad := append([]C030Bar(nil), a...)
	bad[3].AvailableAt += 1
	if q, e = C030Audit(p, bad); e == nil || q.Status != "INVALID" {
		t.Fatal(q, e)
	}
}
func TestC030ZeroVolumeAndLegacy(t *testing.T) {
	p, a := c030Fixture()
	a[0].Volume = 0
	a[1].Volume = 0
	r, e := C030Audit(p, a)
	if e != nil || r.Rows[2].Bare != "UP" || r.Rows[2].Confirmed != "UNKNOWN" || r.Summary.MeanKnown {
		t.Fatal(r, e)
	}
	b := []domain.Bar{{High: 10, Low: 8, Close: 9, Volume: 2, Instrument: "BTC"}, {High: 13, Low: 12, Close: 12, Volume: 4, Instrument: "ETH"}}
	if ok, _ := T900x343DonchianBreakout(b, 1); ok {
		t.Fatal("mixed instrument")
	}
	b[1].Instrument = "BTC"
	b[1].Close = math.Inf(1)
	if ok, _ := T900x343DonchianBreakout(b, 1); ok {
		t.Fatal("nonfinite")
	}
}
func TestC030UnavailableOutcomeNumericRange(t *testing.T) {
	p, a := c030Fixture()
	tiny := math.SmallestNonzeroFloat64
	big := math.MaxFloat64
	a[2].High, a[2].Low, a[2].Close = tiny, tiny, tiny
	a[3].High, a[3].Low, a[3].Close = big, big, big
	r, e := C030Audit(p, a)
	if e != nil || r.Rows[2].OutcomeKnown || r.Rows[2].RawForwardReturn != 0 || r.Rows[2].CommonKnown || r.Summary.MeanKnown {
		t.Fatal("unrepresentable outcome must be UNKNOWN without payload", r, e)
	}
}
