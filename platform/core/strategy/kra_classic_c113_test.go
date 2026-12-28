package strategy

import (
	"fmt"
	"math"
	"math/rand"
	"reflect"
	"testing"
)

func c113Fixture() C113Config {
	return C113Config{SourceID: "fixture-tape", DatasetVersion: "synth-tape-v1", Market: "fixture", PriceTickUnit: "tick", QuantityLotUnit: "lot", TimeUnit: "UTC_UNIX_MS", Scope: "SYNTHETIC_ENGINEERING", InputMode: C113SyntheticTape, FrozenAt: 99, SessionStart: 100, SessionEnd: 110, Cutoff: 112, LowerTick: 100, UpperTickExclusive: 104, BinWidthTicks: 1, ExpectedTradesKnown: true, ExpectedTrades: 4}
}
func c113Row(id string, at, p, q int64) C113Trade {
	return C113Trade{ID: id, SourceID: "fixture-tape", DatasetVersion: "synth-tape-v1", Market: "fixture", PriceTickUnit: "tick", QuantityLotUnit: "lot", TimeUnit: "UTC_UNIX_MS", Scope: "SYNTHETIC_ENGINEERING", EventAt: at, AvailableAt: at, Known: true, PriceTick: p, QuantityLots: q}
}
func c113Check(t *testing.T, r C113Report) {
	t.Helper()
	var mass int64
	var n int
	for _, b := range r.Bins {
		mass += b.QuantityLots
		n += b.TradeCount
	}
	if mass != r.ObservedQuantityLots || n != r.KnownTrades || r.InputRows != r.KnownTrades+r.ObservedMissingRows+r.LateRows ||
		(r.ExpectedTradesKnown && r.ExpectedTrades != r.KnownTrades+r.MissingTrades) || r.TradingPermitted {
		t.Fatal("denominator/authority", r)
	}
}
func TestC113HandTapeBinsAndTies(t *testing.T) {
	c := c113Fixture()
	v := []C113Trade{c113Row("a", 100, 100, 2), c113Row("b", 100, 101, 7), c113Row("c", 105, 100, 5), c113Row("d", 109, 103, 1)}
	before := append([]C113Trade(nil), v...)
	r, e := CalculateC113VolumeProfile(c, v)
	if e != nil || r.Status != "COMPLETE_SYNTHETIC_VOLUME_PROFILE" || !r.POCKnown || r.POCLowerTick != 100 || r.POCUpperTickExclusive != 101 ||
		r.POCTieCount != 2 || r.ObservedQuantityLots != 15 || r.Bins[2].QuantityLots != 0 {
		t.Fatal(r, e)
	}
	for i, m := range []int64{7, 7, 0, 1} {
		if r.Bins[i].QuantityLots != m {
			t.Fatal(r.Bins)
		}
	}
	c113Check(t, r)
	// Equal timestamps have no transaction-order implication in volume sums.
	v2 := append([]C113Trade(nil), v...)
	v2[0], v2[1] = v2[1], v2[0]
	r2, e := CalculateC113VolumeProfile(c, v2)
	if e != nil || !reflect.DeepEqual(r, r2) || !reflect.DeepEqual(v, before) {
		t.Fatal("nondeterministic or mutated", r2, e)
	}
}
func TestC113OHLCVNodeAndUnknownDenominators(t *testing.T) {
	c := c113Fixture()
	c.InputMode = C113OHLCVOnly
	c.ExpectedTradesKnown = false
	c.ExpectedTrades = 0
	r, e := CalculateC113VolumeProfile(c, nil)
	if e != nil || r.Status != "UNKNOWN_OHLCV_NO_PRICE_LEVEL_TRADES" || r.Bins != nil || r.POCKnown || r.ExpectedTradesKnown || r.ObservedQuantityLots != 0 {
		t.Fatal(r, e)
	}
	if _, e := CalculateC113VolumeProfile(c, []C113Trade{c113Row("fake", 100, 101, 10)}); e == nil {
		t.Fatal("OHLCV-mode trade fabricated")
	}
	c.ExpectedTradesKnown = true
	if _, e := CalculateC113VolumeProfile(c, nil); e == nil {
		t.Fatal("OHLCV-mode expected trades fabricated")
	}
	c = c113Fixture()
	c.ExpectedTradesKnown = false
	c.ExpectedTrades = 0
	r, e = CalculateC113VolumeProfile(c, []C113Trade{c113Row("a", 101, 102, 3)})
	if e != nil || r.POCKnown || r.Status != "UNKNOWN_INCOMPLETE_TAPE" || r.ObservedQuantityLots != 3 || r.ExpectedTradesKnown {
		t.Fatal(r, e)
	}
	c113Check(t, r)
	c.ExpectedTradesKnown = true
	r, e = CalculateC113VolumeProfile(c, nil)
	if e != nil || r.Status != "EMPTY_CONFIRMED_SYNTHETIC_TAPE" || r.POCKnown || r.ObservedQuantityLots != 0 {
		t.Fatal(r, e)
	}
	c113Check(t, r)
}
func TestC113MissingLateAndNoFuturePayload(t *testing.T) {
	c := c113Fixture()
	c.Cutoff = 106
	late := c113Row("a", 103, math.MaxInt64, -1)
	late.AvailableAt = 107
	v := []C113Trade{c113Row("a", 101, 101, 5), {EventAt: 102}, late, c113Row("", 108, math.MinInt64, -5)}
	r, e := CalculateC113VolumeProfile(c, v)
	if e != nil || r.POCKnown || r.KnownTrades != 1 || r.ObservedMissingRows != 1 || r.LateRows != 0 || r.InputRows != 2 || r.MissingTrades != 3 || r.ObservedQuantityLots != 5 {
		t.Fatal(r, e)
	}
	c113Check(t, r)
	// Unknown count from missing entire rows cannot yield complete POC.
	c = c113Fixture()
	r, e = CalculateC113VolumeProfile(c, []C113Trade{c113Row("a", 101, 100, 1)})
	if e != nil || r.POCKnown || r.MissingTrades != 3 {
		t.Fatal(r, e)
	}
}
func TestC113RejectInvalid(t *testing.T) {
	c := c113Fixture()
	for _, v := range [][]C113Trade{
		{c113Row("a", 99, 100, 1)},
		{c113Row("a", 110, 100, 1)},
		{c113Row("a", 102, 100, 1), c113Row("b", 101, 100, 1)},
		{c113Row("a", 100, 100, 1), c113Row("a", 101, 100, 1)},
		{c113Row(" ", 100, 100, 1)},
		{c113Row("a", 100, 104, 1)},
		{c113Row("a", 100, 100, 0)},
		{c113Row("a", 100, 100, -1)},
		{c113Row("a", 100, 100, math.MaxInt64), c113Row("b", 101, 101, 1)},
		{{ID: "a", Known: true, EventAt: 101, AvailableAt: 100, PriceTick: 100, QuantityLots: 1}},
		{{EventAt: 101, QuantityLots: 1}},
	} {
		if r, e := CalculateC113VolumeProfile(c, v); e == nil || r.POCKnown {
			t.Fatal("invalid accepted", v, r, e)
		}
	}
	for _, mut := range []func(*C113Config){
		func(c *C113Config) { c.Scope = "REAL_DATA" }, func(c *C113Config) { c.TimeUnit = "seconds" },
		func(c *C113Config) { c.QuantityLotUnit = " " }, func(c *C113Config) { c.FrozenAt = c.SessionStart + 1 },
		func(c *C113Config) { c.BinWidthTicks = 3 }, func(c *C113Config) { c.ExpectedTradesKnown = false },
		func(c *C113Config) { c.ExpectedTrades = C113MaxTrades + 1 }, func(c *C113Config) { c.UpperTickExclusive = c.LowerTick + C113MaxBins + 1 },
	} {
		bad := c
		mut(&bad)
		if _, e := CalculateC113VolumeProfile(bad, nil); e == nil {
			t.Fatal("invalid config", bad)
		}
	}
	if _, e := CalculateC113VolumeProfile(c, make([]C113Trade, c.ExpectedTrades+1)); e == nil {
		t.Fatal("over expected count")
	}
	// Huge finite integer volume is valid when exact sum fits.
	c.ExpectedTrades = 1
	r, e := CalculateC113VolumeProfile(c, []C113Trade{c113Row("max", 100, 100, math.MaxInt64)})
	if e != nil || r.ObservedQuantityLots != math.MaxInt64 {
		t.Fatal(r, e)
	}
}
func TestC113IndependentPerLotReference(t *testing.T) {
	rng := rand.New(rand.NewSource(427))
	for k := 0; k < 128; k++ {
		c := c113Fixture()
		c.ExpectedTrades = 1 + rng.Intn(50)
		c.SessionEnd = c.SessionStart + int64(c.ExpectedTrades)
		c.Cutoff = c.SessionEnd
		v := make([]C113Trade, c.ExpectedTrades)
		want := make([]int64, 4)
		for i := range v {
			p := 100 + int64(rng.Intn(4))
			q := 1 + int64(rng.Intn(8))
			v[i] = c113Row(fmt.Sprint(i), c.SessionStart+int64(i), p, q)
			for j := int64(0); j < q; j++ {
				want[p-100]++
			}
		}
		r, e := CalculateC113VolumeProfile(c, v)
		if e != nil {
			t.Fatal(e)
		}
		var got []int64
		for _, b := range r.Bins {
			got = append(got, b.QuantityLots)
		}
		if !reflect.DeepEqual(want, got) {
			t.Fatal(want, got)
		}
		c113Check(t, r)
	}
}

func TestC113RowIdentityBinding(t *testing.T) {
	c := c113Fixture()
	c.ExpectedTrades = 1
	for _, mut := range []func(*C113Trade){
		func(x *C113Trade) { x.SourceID = "" }, func(x *C113Trade) { x.Market = "other" },
		func(x *C113Trade) { x.DatasetVersion = "v2" }, func(x *C113Trade) { x.PriceTickUnit = "other unit" },
		func(x *C113Trade) { x.QuantityLotUnit = "other lot" }, func(x *C113Trade) { x.TimeUnit = "seconds" }, func(x *C113Trade) { x.Scope = "REAL_DATA" },
	} {
		x := c113Row("a", 100, 101, 1)
		mut(&x)
		if r, e := CalculateC113VolumeProfile(c, []C113Trade{x}); e == nil || r.POCKnown {
			t.Fatal("unbound trade", r, e)
		}
	}
}

func TestC113InvisibleReceiptPrefixInvariant(t *testing.T) {
	c := c113Fixture()
	c.Cutoff = 106
	c.ExpectedTrades = 2
	rows := []C113Trade{c113Row("a", 101, 101, 5), c113Row("b", 102, 102, 7)}
	base, e := CalculateC113VolumeProfile(c, rows)
	if e != nil {
		t.Fatal(e)
	}
	future := C113Trade{ID: "a", EventAt: 99, AvailableAt: 107, Known: true, PriceTick: -5, QuantityLots: -1}
	for _, v := range [][]C113Trade{{rows[0], future, rows[1]}, {future, rows[0], rows[1]}, {rows[0], rows[1], future}} {
		got, e := CalculateC113VolumeProfile(c, v)
		if e != nil || !reflect.DeepEqual(got, base) {
			t.Errorf("future row changes cutoff prefix: %v %v", got, e)
		}
	}
	c.ExpectedTrades = 3
	base, e = CalculateC113VolumeProfile(c, rows)
	if e != nil {
		t.Fatal(e)
	}
	got, e := CalculateC113VolumeProfile(c, append(rows, future))
	if e != nil || !reflect.DeepEqual(got, base) {
		t.Errorf("future changes counts or ordering: %v %v", got, e)
	}
}

func TestC113CompleteProfileUnaffectedByFutureDuplicate(t *testing.T) {
	c := c113Fixture()
	c.ExpectedTrades = 1
	known := c113Row("a", 101, 101, 5)
	base, e := CalculateC113VolumeProfile(c, []C113Trade{known})
	if e != nil || !base.POCKnown {
		t.Fatal(base, e)
	}
	invisible := known
	invisible.AvailableAt = c.Cutoff + 1
	invisible.SourceID = ""
	invisible.QuantityLots = -1
	for _, v := range [][]C113Trade{{invisible, known}, {known, invisible}, {known, {EventAt: c.Cutoff + 1}}} {
		got, e := CalculateC113VolumeProfile(c, v)
		if e != nil || !reflect.DeepEqual(base, got) {
			t.Fatal(got, e)
		}
	}
	invisible.AvailableAt = c.Cutoff
	if _, e := CalculateC113VolumeProfile(c, []C113Trade{known, invisible}); e == nil {
		t.Fatal("visible duplicate accepted")
	}
}
