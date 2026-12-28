package historical

import (
	"reflect"
	"testing"
)

func me277Fixture() (ME277Plan, []ME277Quote) {
	id := ME277Identity{"SYNTHETIC_ENGINEERING", "D", "V", "S", "ASSET", "VENUE", "PRICE_TICKS", "BASE_LOTS", "UTC_UNIX_MS"}
	p := ME277Plan{id, 9, 50, 100, []ME277Slot{{10, 1}, {20, 2}, {30, 3}, {40, 4}}}
	var v []ME277Quote
	for _, s := range p.Slots {
		v = append(v, ME277Quote{id, ME277PlanSHA(p), s.At, s.At, s.Sequence, true, true, 10, 20, 100, 20})
	}
	return p, v
}
func TestME277AllPriceMovesReference(t *testing.T) {
	for _, bid := range []int64{9, 10, 11} {
		for _, ask := range []int64{19, 20, 21} {
			p, v := me277Fixture()
			p.Slots = p.Slots[:2]
			v = v[:2]
			for i := range v {
				v[i].PlanSHA = ME277PlanSHA(p)
			}
			v[1].BidTick = bid
			v[1].AskTick = ask
			v[1].BidLots = 80
			v[1].AskLots = 30
			// Independent case table: bid down/stay/up = -100/-20/+80; ask down/stay/up = -30/-10/+20.
			want := map[int64]int64{9: -100, 10: -20, 11: 80}[bid] + map[int64]int64{19: -30, 20: -10, 21: 20}[ask]
			nom := map[int64]int64{9: -1000, 10: -200, 11: 880}[bid] + map[int64]int64{19: -570, 20: -200, 21: 400}[ask]
			r, e := ME277Flow(p, v)
			if e != nil || r.Rows[0].OFILots != want || r.Rows[0].NominalTickLots != nom || r.KnownPairs != 1 || r.TradingPermitted {
				t.Fatal(bid, ask, r, e)
			}
		}
	}
}
func TestME277GapCutoffAndTotals(t *testing.T) {
	p, v := me277Fixture()
	v[1].BidTick = 11
	v[2].BidTick = 10
	r, e := ME277Flow(p, v)
	if e != nil || r.ObservedOFILots != "0" || r.ObservedNominalTickLots != "0" || r.KnownPairs != 3 {
		t.Fatal(r, e)
	}
	q, e := ME277Flow(p, []ME277Quote{v[0], v[2], v[3]})
	if e != nil || q.KnownPairs != 1 || q.UnknownPairs != 2 {
		t.Fatal(q, e)
	}
	late := v[1]
	late.AvailableAt = 51
	late.BidLots = -1
	late.Sequence = 99
	w, e := ME277Flow(p, []ME277Quote{v[0], late, v[2], v[3]})
	if e != nil || !reflect.DeepEqual(q, w) {
		t.Fatal(q, w, e)
	}
	p.Cutoff = 20
	r, e = ME277Flow(p, v)
	if e != nil || r.NotDuePairs != 2 || r.KnownPairs != 1 || r.UnknownPairs != 0 {
		t.Fatal(r, e)
	}
}
func TestME277RejectInput(t *testing.T) {
	for _, mut := range []func(*ME277Quote){func(x *ME277Quote) { x.BidLots = 0 }, func(x *ME277Quote) { x.BidTick = x.AskTick }, func(x *ME277Quote) { x.Sequence = 99 }, func(x *ME277Quote) { x.Identity.Venue = "bad" }, func(x *ME277Quote) { x.AvailableAt-- }} {
		p, v := me277Fixture()
		mut(&v[0])
		if _, e := ME277Flow(p, v); e == nil {
			t.Fatal("invalid")
		}
	}
	p, v := me277Fixture()
	v[0], v[1] = v[1], v[0]
	if _, e := ME277Flow(p, v); e == nil {
		t.Fatal("order")
	}
	p, v = me277Fixture()
	if _, e := ME277Flow(p, append(v, v[1])); e == nil {
		t.Fatal("duplicate")
	}
}

func TestME277FuturePlaceholderOmission(t *testing.T) {
	p, v := me277Fixture()
	p.Cutoff = 20
	base, e := ME277Flow(p, v[:2])
	if e != nil {
		t.Fatal(e)
	}
	fake := ME277Quote{At: 30, Sequence: 999, PlanSHA: "bad", BidLots: -1}
	got, e := ME277Flow(p, append(append([]ME277Quote(nil), v[:2]...), fake))
	if e != nil || !reflect.DeepEqual(got, base) {
		t.Fatal("unseen placeholder changed as-of", got, e)
	}
	fake.At = 20
	if _, e := ME277Flow(p, append(v[:2], fake)); e == nil {
		t.Fatal("visible invalid placeholder accepted")
	}
}
