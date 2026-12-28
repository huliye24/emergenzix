package state64

import (
	"crypto/sha256"
	"fmt"
	"github.com/huliye24/emergenzix/platform/core/domain"
	"math"
	"reflect"
	"testing"
)

const ksl143End int64 = 1800000000000

func ksl143Hash() string { return fmt.Sprintf("%x", sha256.Sum256([]byte("synthetic fixture"))) }
func ksl143Bars(n int, interval string, step, end int64, base, slope float64) []domain.Bar {
	r := make([]domain.Bar, n)
	for i := range r {
		at := end - int64(n-1-i)*step
		c := base + slope*float64(i)
		r[i] = domain.Bar{Instrument: "BTCUSDT", Interval: interval, OpenTime: at - step, CloseTime: at, Open: c, High: c + 1, Low: c - 1, Close: c, Volume: 100, QuoteVolume: 100, TakerBuyQuote: 50}
	}
	return r
}
func TestKSL143DirectionAndCompute(t *testing.T) {
	for _, v := range []struct {
		name      string
		slope     float64
		side      domain.Side
		tr, label string
		state     int
	}{{"rising", 1, domain.Long, "up", "111000", 56}, {"falling", -1, domain.Short, "down", "000000", 0}, {"range", 0, domain.Flat, "range", "000000", 0}} {
		t.Run(v.name, func(t *testing.T) {
			h := ksl143Bars(300, "4h", 14400000, ksl143End, 1000, v.slope)
			d := ksl143Bars(300, "1d", 86400000, ksl143End, 1000, v.slope)
			hc, dc := append([]domain.Bar(nil), h...), append([]domain.Bar(nil), d...)
			s, e := Compute(h, d, ksl143End)
			if e != nil {
				t.Fatal(e)
			}
			o, e := BuildKSLClosedObservation("BTCUSDT", h, d, ksl143End, "synthetic", ksl143Hash())
			w := domain.KSLClosedObservation{Instrument: "BTCUSDT", AsOfMs: ksl143End, CloseMs: s.Last4HCloseMs, State: s.State, Label: s.Label, Side: s.Side(), Trend1D: s.Trend1D, Trend4H: s.Trend4H, Source: "synthetic", DataHash: ksl143Hash(), ContractVersion: domain.ContractVersionKslClosedObservation}
			if e != nil || o != w || o.State != v.state || o.Label != v.label || o.Side != v.side || o.Trend1D != v.tr || o.Trend4H != v.tr || !reflect.DeepEqual(h, hc) || !reflect.DeepEqual(d, dc) {
				t.Fatal(o, w, e)
			}
		})
	}
}
func TestKSL143UnknownTrendAndFuture(t *testing.T) {
	h := ksl143Bars(220, "4h", 14400000, ksl143End, 1000, 1)
	d := ksl143Bars(220, "1d", 86400000, ksl143End, 1000, 1)
	o, e := BuildKSLClosedObservation("BTCUSDT", h, d, ksl143End, "synthetic", ksl143Hash())
	if e != nil || o.Trend1D != "unknown" || o.Trend4H != "unknown" || o.Side != domain.Flat {
		t.Fatal(o, e)
	}
	h = append(h, domain.Bar{Instrument: "BTCUSDT", Interval: "4h", CloseTime: ksl143End + 14400000, Close: math.NaN()})
	d = append(d, domain.Bar{Instrument: "BTCUSDT", Interval: "1d", CloseTime: ksl143End + 86400000, Close: math.Inf(1)})
	got, e := BuildKSLClosedObservation("BTCUSDT", h, d, ksl143End, "synthetic", ksl143Hash())
	if e != nil || got != o {
		t.Fatal(got, o, e)
	}
}
func TestKSL143Invalid(t *testing.T) {
	h := ksl143Bars(300, "4h", 14400000, ksl143End, 1000, 1)
	d := ksl143Bars(300, "1d", 86400000, ksl143End, 1000, 1)
	check := func(h, d []domain.Bar, at int64, source, hash string) {
		t.Helper()
		o, e := BuildKSLClosedObservation("BTCUSDT", h, d, at, source, hash)
		if e == nil || o != (domain.KSLClosedObservation{}) {
			t.Fatal(o, e)
		}
	}
	check(h[:219], d, ksl143End, "synthetic", ksl143Hash())
	check(h, d, 0, "synthetic", ksl143Hash())
	check(h, d, ksl143End, "live", ksl143Hash())
	check(h, d, ksl143End, "synthetic", "bad")
	for _, mut := range []func([]domain.Bar){func(x []domain.Bar) { x[0].Instrument = "ETHUSDT" }, func(x []domain.Bar) { x[0].Interval = "1d" }, func(x []domain.Bar) { x[0].Close = math.NaN() }, func(x []domain.Bar) { x[0].High = x[0].Low - 1 }, func(x []domain.Bar) { x[0].TakerBuyQuote = 101 }, func(x []domain.Bar) { x[1] = x[0] }, func(x []domain.Bar) { x[0].OpenTime = x[0].CloseTime }} {
		x := append([]domain.Bar(nil), h...)
		mut(x)
		check(x, d, ksl143End, "synthetic", ksl143Hash())
	}
}

func TestKSL143RejectOverlappingOrGappedHistory(t *testing.T) {
	h := ksl143Bars(300, "4h", 14400000, ksl143End, 1000, 1)
	d := ksl143Bars(300, "1d", 86400000, ksl143End, 1000, 1)
	for _, rows := range [][]domain.Bar{append(append([]domain.Bar(nil), h[:150]...), h[151:]...), append([]domain.Bar(nil), h...)} {
		if len(rows) == 300 {
			rows[1].OpenTime++
			rows[1].CloseTime++
		}
		o, e := BuildKSLClosedObservation("BTCUSDT", rows, d, ksl143End, "synthetic", ksl143Hash())
		if e == nil || o != (domain.KSLClosedObservation{}) {
			t.Fatal(o, e)
		}
	}
}

func TestKSL143ReviewerDailyCloseCannotBackdate(t *testing.T) {
	h := ksl143Bars(300, "4h", 14400000, ksl143End, 1000, 1)
	d := ksl143Bars(300, "1d", 86400000, ksl143End+1, 1000, 1)
	s, e := Compute(h, d, ksl143End+1)
	if e != nil || s.Last4HCloseMs != ksl143End || s.Last1DCloseMs != ksl143End+1 {
		t.Fatal("review fixture invalid", s, e)
	}
	o, e := BuildKSLClosedObservation("BTCUSDT", h, d, ksl143End+1, "synthetic", ksl143Hash())
	if e == nil || o != (domain.KSLClosedObservation{}) {
		t.Errorf("later daily close backdated to H4: %+v %v", o, e)
	}
	// Later processing time itself is fine when both consumed close timestamps
	// are at or before the emitted H4 event.
	d = ksl143Bars(300, "1d", 86400000, ksl143End, 1000, 1)
	o, e = BuildKSLClosedObservation("BTCUSDT", h, d, ksl143End+1, "synthetic", ksl143Hash())
	if e != nil || o.CloseMs != ksl143End || o.AsOfMs != ksl143End+1 {
		t.Fatal(o, e)
	}
}
