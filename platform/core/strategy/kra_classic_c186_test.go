package strategy

import (
	"github.com/huliye24/emergenzix/platform/core/domain"
	"math"
	"reflect"
	"testing"
)

func c186Fixture() (C186Plan, []C186Row) {
	id := C186Identity{"SYNTHETIC_OFFLINE", "v1", "BTC", "sim", "src", "ticks", "body-confirm", "receipt"}
	s := C186Scenario{"a", 900000, 1800000, 2100000, 2400000, 1}
	p := C186Plan{Identity: id, FrozenAt: 1, Cutoff: 2500000, ShortStep: 60000, ShortCount: 5, Scenarios: []C186Scenario{s}}
	parent := C186Bar{id, s.ID, s.ParentOpen, s.ParentClose, s.ParentClose + 1000, 100, 110, 99, 108, true}
	var bars []C186Bar
	for i := 0; i < p.ShortCount; i++ {
		a := s.ParentClose + int64(i)*p.ShortStep
		b := a + p.ShortStep
		op, cl := int64(108), int64(107)
		if i >= 2 {
			cl = 110
		}
		bars = append(bars, C186Bar{id, s.ID, a, b, b + 1000, op, 111, 106, cl, true})
	}
	direct := C186Receipt{id, s.ID, "DIRECT", C186Filled, parent.CloseAt, parent.AvailableAt, parent.AvailableAt + 1, parent.AvailableAt + 2, 109, 2}
	b := bars[2]
	confirm := C186Receipt{id, s.ID, "CONFIRMED", C186Filled, b.CloseAt, b.AvailableAt, b.AvailableAt + 1, b.AvailableAt + 2, 113, 2}
	return p, []C186Row{{s.ID, parent, bars, direct, confirm}}
}
func TestC186DelaySlippageReference(t *testing.T) {
	p, r := c186Fixture()
	old := append([]C186Bar(nil), r[0].Short...)
	q, e := C186LowerFrameStudy(p, r)
	if e != nil || q.MatchedFills != 1 || q.MatchedOutcomes != 1 || q.Results[0].SkippedPreSignal != 1 || q.Results[0].CloseDelayMS != 180000 || q.Results[0].AvailabilityDelayMS != 180000 || q.Results[0].Direct.AdverseSlippageTicks != 1 || q.Results[0].Confirmed.AdverseSlippageTicks != 3 || q.MatchedSlippageDeltaTicks != 2 || q.Results[0].Confirmed.DelayFromSignalMS != 1 || q.Results[0].Confirmed.DelayFromParentMS != 180001 || !reflect.DeepEqual(r[0].Short, old) {
		t.Fatal(q, e)
	}
}
func TestC186MissingLateNoFillAndNoSignal(t *testing.T) {
	p, r := c186Fixture()
	r[0].Short = append(r[0].Short[:1], r[0].Short[2:]...)
	r[0].Confirmed = C186Receipt{Status: C186Unknown}
	q, e := C186LowerFrameStudy(p, r)
	if e != nil || q.Results[0].MissingShort != 1 || q.Results[0].Confirmation.Status != C186Unknown || q.MatchedFills != 0 || q.Results[0].Direct.Status != C186Filled {
		t.Fatal(q, e)
	}
	p, r = c186Fixture()
	r[0].Short[1].AvailableAt = p.Cutoff + 1
	r[0].Short[1].High = -999
	r[0].Confirmed = C186Receipt{Status: C186Unknown}
	q, e = C186LowerFrameStudy(p, r)
	if e != nil || q.Results[0].LateShort != 1 || q.Results[0].Confirmation.Status != C186Unknown {
		t.Fatal(q, e)
	}
	p, r = c186Fixture()
	f := &r[0].Confirmed
	f.Status = C186NoFill
	f.At = 0
	f.AvailableAt = p.Scenarios[0].EntryDeadline
	f.Price = 0
	f.FeePerUnit = 0
	q, e = C186LowerFrameStudy(p, r)
	if e != nil || q.ConfirmedNoFill != 1 || q.MatchedOutcomes != 1 || q.MatchedFills != 0 {
		t.Fatal(q, e)
	}
	p, r = c186Fixture()
	r[0].Parent.Close = 99
	r[0].Direct = C186Receipt{Status: C186Unknown}
	r[0].Confirmed = C186Receipt{Status: C186Unknown}
	q, e = C186LowerFrameStudy(p, r)
	if e != nil || q.DirectNoSignal != 1 || q.ConfirmedNoSignal != 1 || q.MatchedOutcomes != 1 {
		t.Fatal(q, e)
	}
}
func TestC186AvailabilityPrefixAndMirror(t *testing.T) {
	p, r := c186Fixture()
	r[0].Short[1].AvailableAt = r[0].Short[2].AvailableAt + 10
	r[0].Confirmed.SignalKnownAt += 10
	r[0].Confirmed.At += 10
	r[0].Confirmed.AvailableAt += 10
	q, e := C186LowerFrameStudy(p, r)
	if e != nil || q.Results[0].AvailabilityDelayMS != 180010 || q.Results[0].Confirmed.DelayFromSignalMS != 1 {
		t.Fatal(q, e)
	}
	p, r = c186Fixture()
	p.Scenarios[0].Side = -1
	mirror := func(b *C186Bar) {
		b.Open = 200 - b.Open
		b.Close = 200 - b.Close
		b.High, b.Low = 200-b.Low, 200-b.High
	}
	mirror(&r[0].Parent)
	for i := range r[0].Short {
		mirror(&r[0].Short[i])
	}
	r[0].Direct.Price = 200 - r[0].Direct.Price
	r[0].Confirmed.Price = 200 - r[0].Confirmed.Price
	q, e = C186LowerFrameStudy(p, r)
	if e != nil || q.MatchedSlippageDeltaTicks != 2 {
		t.Fatal(q, e)
	}
}
func TestC186InvalidLegacy(t *testing.T) {
	if CheckConfirmation([]domain.Bar{{CloseTime: 2}, {CloseTime: 1}}, 0) || CheckConfirmation([]domain.Bar{{CloseTime: 1}, {CloseTime: 1}}, 0) || CheckConfirmation(nil, math.MaxInt) {
		t.Fatal("unsafe ordinal confirmation")
	}
	for name, f := range map[string]func(*C186Plan, []C186Row){"wrong frame": func(p *C186Plan, r []C186Row) { p.ShortStep = 70000 }, "duplicate": func(p *C186Plan, r []C186Row) { r[0].Short[1] = r[0].Short[0] }, "partial bar": func(p *C186Plan, r []C186Row) { r[0].Short[0].OpenAt++ }, "early availability": func(p *C186Plan, r []C186Row) {
		r[0].Parent.AvailableAt--
		r[0].Parent.AvailableAt = r[0].Parent.OpenAt
	}, "same time fill": func(p *C186Plan, r []C186Row) { r[0].Confirmed.At = r[0].Confirmed.SignalKnownAt }, "bad receipt": func(p *C186Plan, r []C186Row) { r[0].Confirmed.SignalAt++ }, "bad price": func(p *C186Plan, r []C186Row) { r[0].Parent.High = 0 }, "wrong source": func(p *C186Plan, r []C186Row) { r[0].Short[0].Identity.Source = "other" }, "wrong plan": func(p *C186Plan, r []C186Row) { p.Identity.Scope = "SEALED" }, "negative fee": func(p *C186Plan, r []C186Row) { r[0].Direct.FeePerUnit = -1 }} {
		t.Run(name, func(t *testing.T) {
			p, r := c186Fixture()
			f(&p, r)
			q, e := C186LowerFrameStudy(p, r)
			if e == nil || q.Expected != 0 {
				t.Fatal(q, e)
			}
		})
	}
}
