package strategy

import (
	"math"
	"reflect"
	"testing"
)

func c208Fixture() (C208Config, []C208Quote) {
	c := C208Config{DatasetVersion: "frozen", Source: "synthetic", Venue: "sim", StrikeUnit: "strike-ticks", SizeUnit: "contracts", Partition: "SYNTHETIC", Underlying: "X", OptionType: "CALL", PremiumUnit: "ticks", StrikeTicks: 100, AsOf: 100, Cutoff: 120, MaxAgeMillis: 10, ExpectedExpiries: []int64{100 + c208YearMS, 100 + 2*c208YearMS, 100 + 3*c208YearMS}}
	q := []C208Quote{{DatasetVersion: c.DatasetVersion, Partition: c.Partition, Source: c.Source, Venue: c.Venue, StrikeUnit: c.StrikeUnit, SizeUnit: c.SizeUnit, Underlying: c.Underlying, OptionType: c.OptionType, PremiumUnit: c.PremiumUnit, StrikeTicks: c.StrikeTicks, ExpiryAt: c.ExpectedExpiries[0], ObservedAt: 95, AvailableAt: 98, IVKnown: true, LiquidityKnown: true, IVBP: 3000, BidTicks: 10, AskTicks: 11, BidSize: 5, AskSize: 3}, {DatasetVersion: c.DatasetVersion, Partition: c.Partition, Source: c.Source, Venue: c.Venue, StrikeUnit: c.StrikeUnit, SizeUnit: c.SizeUnit, Underlying: c.Underlying, OptionType: c.OptionType, PremiumUnit: c.PremiumUnit, StrikeTicks: c.StrikeTicks, ExpiryAt: c.ExpectedExpiries[1], ObservedAt: 95, AvailableAt: 99, IVKnown: true, LiquidityKnown: true, IVBP: 2000, BidTicks: 8, AskTicks: 12, BidSize: 1, AskSize: 2}, {DatasetVersion: c.DatasetVersion, Partition: c.Partition, Source: c.Source, Venue: c.Venue, StrikeUnit: c.StrikeUnit, SizeUnit: c.SizeUnit, Underlying: c.Underlying, OptionType: c.OptionType, PremiumUnit: c.PremiumUnit, StrikeTicks: c.StrikeTicks, ExpiryAt: c.ExpectedExpiries[2], ObservedAt: 100, AvailableAt: 100, IVKnown: true, LiquidityKnown: true, IVBP: 1000, BidTicks: 0, AskTicks: 9, BidSize: 0, AskSize: 2}}
	return c, q
}
func TestC208SignedTermAndLiquidity(t *testing.T) {
	c, q := c208Fixture()
	before := append([]C208Quote(nil), q...)
	times := append([]int64(nil), c.ExpectedExpiries...)
	r, e := C208TermStructure(c, q)
	if e != nil || r.Expected != 3 || r.IVValid != 3 || r.LiquidityValid != 3 || r.TwoSided != 2 || !r.Near.Known || !r.Far.Known || r.Near.SignedFarMinusNearBP != -1000 || r.Far.SignedFarMinusNearBP != -1000 || math.Abs(r.Expiries[0].TotalVariance-.09) > 1e-14 || math.Abs(r.Near.SignedVarianceDifference-(-.01)) > 1e-14 || math.Abs(r.Far.SignedVarianceDifference-(-.05)) > 1e-14 || r.Expiries[0].SpreadTicks != 1 || r.Expiries[0].TwoSidedSize != 3 || r.Expiries[2].TwoSided || r.Expiries[2].SpreadTicks != 9 {
		t.Fatal(r, e)
	}
	if !reflect.DeepEqual(q, before) || !reflect.DeepEqual(c.ExpectedExpiries, times) {
		t.Fatal("mutated input")
	}
	q[0], q[2] = q[2], q[0]
	again, e := C208TermStructure(c, q)
	if e != nil || !reflect.DeepEqual(again, r) {
		t.Fatal(again, e)
	}
}
func TestC208MissingStaleLateAndZero(t *testing.T) {
	c, q := c208Fixture()
	r, e := C208TermStructure(c, []C208Quote{q[0], q[2]})
	if e != nil || r.IVValid != 2 || r.IVUnknown != 1 || r.Missing != 1 || r.Near.Known || r.Far.Known || len(r.Expiries) != 3 {
		t.Fatal(r, e)
	}
	q[0].ObservedAt = 89
	q[1].AvailableAt = 101
	q[2].IVBP = 0
	q[2].LiquidityKnown = false
	q[2].BidTicks = 0
	q[2].AskTicks = 0
	q[2].BidSize = 0
	q[2].AskSize = 0
	r, e = C208TermStructure(c, q)
	if e != nil || r.Stale != 1 || r.Late != 1 || r.IVValid != 1 || !r.Expiries[2].IVKnown || r.Expiries[2].IVBP != 0 || r.LiquidityValid != 0 || r.Near.Known || r.Far.Known {
		t.Fatal(r, e)
	}
}
func TestC208InvalidAndExtreme(t *testing.T) {
	for name, mut := range map[string]func(*C208Config, []C208Quote){
		"duplicate quote": func(c *C208Config, q []C208Quote) { q[1].ExpiryAt = q[0].ExpiryAt },
		"duplicate tenor": func(c *C208Config, q []C208Quote) { c.ExpectedExpiries[1] = c.ExpectedExpiries[0] },
		"unexpected":      func(c *C208Config, q []C208Quote) { q[0].ExpiryAt++ },
		"reversed": func(c *C208Config, q []C208Quote) {
			c.ExpectedExpiries[0], c.ExpectedExpiries[1] = c.ExpectedExpiries[1], c.ExpectedExpiries[0]
		},
		"negative iv":   func(c *C208Config, q []C208Quote) { q[0].IVBP = -1 },
		"over bound":    func(c *C208Config, q []C208Quote) { q[0].IVBP = c208MaxIVBP + 1 },
		"crossed quote": func(c *C208Config, q []C208Quote) { q[0].BidTicks = 20 },
		"zero bid size": func(c *C208Config, q []C208Quote) { q[0].BidTicks = 0 },
		"time":          func(c *C208Config, q []C208Quote) { q[0].AvailableAt = q[0].ObservedAt - 1 },
		"cutoff":        func(c *C208Config, q []C208Quote) { q[0].AvailableAt = 121 },
		"mixed strip":   func(c *C208Config, q []C208Quote) { q[0].StrikeTicks++ },
		"mixed unit":    func(c *C208Config, q []C208Quote) { q[0].PremiumUnit = "other" },
		"perpetual":     func(c *C208Config, q []C208Quote) { c.OptionType = "PERPETUAL" },
		"sealed":        func(c *C208Config, q []C208Quote) { c.Partition = "SEALED_TEST" },
		"hidden iv":     func(c *C208Config, q []C208Quote) { q[0].IVKnown = false },
	} {
		t.Run(name, func(t *testing.T) {
			c, q := c208Fixture()
			mut(&c, q)
			r, e := C208TermStructure(c, q)
			if e == nil || len(r.Expiries) > 0 {
				t.Fatal(r, e)
			}
		})
	}
	c, q := c208Fixture()
	q[0].IVBP = c208MaxIVBP
	q[1].IVBP = 0
	q[2].IVBP = c208MaxIVBP
	r, e := C208TermStructure(c, q)
	if e != nil || r.Near.SignedFarMinusNearBP != -c208MaxIVBP || r.Far.SignedFarMinusNearBP != c208MaxIVBP || math.IsInf(r.Far.SignedVarianceDifference, 0) {
		t.Fatal(r, e)
	}
}

func TestC208ExactVarianceAndIdentity(t *testing.T) {
	c, q := c208Fixture()
	c.ExpectedExpiries = []int64{c.AsOf + 100079961004, c.AsOf + 100099979999, c.AsOf + 100199979999}
	for i := range q {
		q[i].ExpiryAt = c.ExpectedExpiries[i]
	}
	q[0].IVBP = 10000
	q[1].IVBP = 9999
	r, e := C208TermStructure(c, q)
	want := -1.0 / (1e8 * float64(c208YearMS))
	if e != nil || !r.Near.Known || r.Near.SignedVarianceDifference != want {
		t.Errorf("exact variance: got %v want %v err %v", r.Near.SignedVarianceDifference, want, e)
	}
	for _, field := range []string{"DatasetVersion", "Source", "StrikeUnit", "SizeUnit", "Partition", "Venue"} {
		t.Run(field, func(t *testing.T) {
			c, q := c208Fixture()
			v := reflect.ValueOf(&q[0]).Elem().FieldByName(field)
			if !v.IsValid() {
				t.Fatal("unbound row identity", field)
			}
			v.SetString("mismatched")
			if _, e := C208TermStructure(c, q); e == nil {
				t.Fatal("mixed identity accepted")
			}
		})
	}
}
