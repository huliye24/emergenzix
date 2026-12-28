package strategy

import (
	"math"
	"reflect"
	"testing"
)

func c293Fixture() (C293Plan, []C293Return) {
	p := C293Plan{Partition: "SYNTHETIC", MatchRuleID: "calendar-v1", BTC: C293Market{"BTC", "BTCUSDT", "sim-b", "src-b", "v1", "24x7-v1", "DECIMAL_RETURN_BP"}, Nasdaq: C293Market{"NASDAQ", "NDX", "sim-n", "src-n", "v2", "session-v1", "DECIMAL_RETURN_BP"}, FrozenAt: 1, Cutoff: 100, LagMillis: 2, MinAbsCorrelationBP: 8000, MinMatched: 3}
	var rows []C293Return
	for i := 0; i < 7; i++ {
		phase := "BASELINE"
		if i >= 4 {
			phase = "RECENT"
		}
		at := int64(10 + 10*i)
		id := string(rune('a' + i))
		s := C293Slot{id, phase, "cal-" + id, at, at + 2, at - 2, at, i != 3}
		p.Slots = append(p.Slots, s)
		x := int64(i%4 + 1)
		y := x
		if i >= 4 {
			y = -x
		}
		rows = append(rows, C293Return{id, p.BTC, s.BTCStart, s.BTCEnd, s.BTCEnd, x, true})
		if s.NasdaqOpen {
			rows = append(rows, C293Return{id, p.Nasdaq, s.NasdaqStart, s.NasdaqEnd, s.NasdaqEnd, y, true})
		}
	}
	return p, rows
}
func TestC293SignedBreakdownCalendar(t *testing.T) {
	p, r := c293Fixture()
	before := append([]C293Return(nil), r...)
	q, e := C293CalendarStudy(p, r)
	if e != nil || !q.BreakdownKnown || !q.Breakdown || !q.SignReversal || q.Baseline.ExpectedSlots != 4 || q.Baseline.CalendarClosed != 1 || q.Baseline.ExpectedPairs != 3 || q.Baseline.SignedCorrelation != 1 || q.Recent.SignedCorrelation != -1 || !q.Baseline.AboveThreshold || !q.Recent.AboveThreshold || q.Baseline.RelativeReturnSumBP != 0 || q.Recent.RelativeReturnSumBP != 12 || !reflect.DeepEqual(before, r) {
		t.Fatal(q, e)
	}
	r[0], r[len(r)-1] = r[len(r)-1], r[0]
	a, e := C293CalendarStudy(p, r)
	if e != nil || !reflect.DeepEqual(q, a) {
		t.Fatal(q, a, e)
	}
}
func TestC293MissingLateAndConstant(t *testing.T) {
	p, r := c293Fixture()
	r = r[1:]
	q, e := C293CalendarStudy(p, r)
	if e != nil || q.Baseline.MissingBTC != 1 || q.Baseline.Matched != 2 || q.Baseline.MatchedCorrelationKnown || q.BreakdownKnown {
		t.Fatal(q, e)
	}
	p, r = c293Fixture()
	r[0].AvailableAt = p.Cutoff + 1
	q, e = C293CalendarStudy(p, r)
	if e != nil || q.Baseline.LateBTC != 1 || q.BreakdownKnown {
		t.Fatal(q, e)
	}
	p, r = c293Fixture()
	for i := range r {
		if r[i].Market == p.Nasdaq {
			r[i].ReturnBP = 1
		}
	}
	q, e = C293CalendarStudy(p, r)
	if e != nil || q.Baseline.MatchedCorrelationKnown || q.Recent.MatchedCorrelationKnown || q.BreakdownKnown {
		t.Fatal(q, e)
	}
}
func TestC293ExactThresholdAndZero(t *testing.T) {
	var s c293Sums
	for i, x := range []int64{-1, 0, 1} {
		s.add(x, []int64{1, -2, 1}[i])
	}
	v, known, above, sign := s.corr(1)
	if !known || v != 0 || above || sign != 0 {
		t.Fatal(v, above, sign)
	}
	s = c293Sums{}
	for i, x := range []int64{999999, 0, -999999} {
		s.add(x, []int64{999999, 0, -999998}[i])
	}
	v, known, above, sign = s.corr(10000)
	if !known || v >= 1 || above || sign != 1 || math.IsNaN(v) {
		t.Fatal(v, above, sign)
	}
}
func TestC293Invalid(t *testing.T) {
	for name, f := range map[string]func(*C293Plan, []C293Return){"wrong lag": func(p *C293Plan, r []C293Return) { p.LagMillis++ }, "cross venue": func(p *C293Plan, r []C293Return) { r[0].Market.Venue = "other" }, "early": func(p *C293Plan, r []C293Return) { r[0].AvailableAt = r[0].End - 1 }, "wrong time": func(p *C293Plan, r []C293Return) { r[0].Start++ }, "dup": func(p *C293Plan, r []C293Return) { r[1] = r[0] }, "closed bogus": func(p *C293Plan, r []C293Return) { p.Slots[0].NasdaqOpen = false }, "calendar duplicate": func(p *C293Plan, r []C293Return) { p.Slots[1].CalendarSessionID = p.Slots[0].CalendarSessionID }, "sealed": func(p *C293Plan, r []C293Return) { p.Partition = "SEALED" }, "bad units": func(p *C293Plan, r []C293Return) { p.BTC.ReturnUnit = "USD" }, "overflow": func(p *C293Plan, r []C293Return) { r[0].ReturnBP = c293MaxReturnBP + 1 }, "hidden": func(p *C293Plan, r []C293Return) { r[0].Known = false }} {
		t.Run(name, func(t *testing.T) {
			p, r := c293Fixture()
			f(&p, r)
			q, e := C293CalendarStudy(p, r)
			if e == nil || q.Scope != "" {
				t.Fatal(q, e)
			}
		})
	}
}

func TestC293ReviewerIdentityAndReturnDomain(t *testing.T) {
	p, r := c293Fixture()
	p.Nasdaq = p.BTC
	p.Nasdaq.Role = "NASDAQ"
	for i := range r {
		if r[i].Market.Role == "NASDAQ" {
			r[i].Market = p.Nasdaq
		}
	}
	if q, e := C293CalendarStudy(p, r); e == nil {
		t.Errorf("duplicate market identity across roles accepted: %+v", q)
	}
	p, r = c293Fixture()
	p.Nasdaq.Instrument = p.BTC.Instrument
	for i := range r {
		if r[i].Market.Role == "NASDAQ" {
			r[i].Market = p.Nasdaq
		}
	}
	if q, e := C293CalendarStudy(p, r); e == nil {
		t.Errorf("same canonical instrument across roles accepted: %+v", q)
	}
	p, r = c293Fixture()
	r[0].ReturnBP = -10001
	if q, e := C293CalendarStudy(p, r); e == nil {
		t.Errorf("nonleveraged return below -100%% accepted: %+v", q)
	}
	p, r = c293Fixture()
	r[0].ReturnBP = -10000
	if q, e := C293CalendarStudy(p, r); e != nil || q.Baseline.Matched != 3 {
		t.Errorf("valid domain endpoint rejected: %+v %v", q, e)
	}
}

func TestC293ReviewerBenchmarkIdentity(t *testing.T) {
	for _, pair := range [][2]string{{"ETHUSDT", "SPX"}, {"ETHUSDT", "NDX"}, {"BTCUSDT", "SPX"}, {"btcUSDT", "NDX"}, {"BTCUSDT", "QQQ"}} {
		p, r := c293Fixture()
		p.BTC.Instrument = pair[0]
		p.Nasdaq.Instrument = pair[1]
		for i := range r {
			if r[i].Market.Role == "BTC" {
				r[i].Market = p.BTC
			} else {
				r[i].Market = p.Nasdaq
			}
		}
		if q, e := C293CalendarStudy(p, r); e == nil {
			t.Errorf("unsupported canonical instrument pair %v accepted: %+v", pair, q)
		}
	}
	p, r := c293Fixture()
	p.BTC.Instrument = "BTCUSD"
	p.Nasdaq.Instrument = "IXIC"
	for i := range r {
		if r[i].Market.Role == "BTC" {
			r[i].Market = p.BTC
		} else {
			r[i].Market = p.Nasdaq
		}
	}
	if q, e := C293CalendarStudy(p, r); e != nil || !q.BreakdownKnown {
		t.Errorf("supported synthetic benchmark pair rejected: %+v %v", q, e)
	}
}
