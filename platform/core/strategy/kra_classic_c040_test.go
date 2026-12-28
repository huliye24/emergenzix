package strategy

import (
	"math"
	"reflect"
	"testing"
)

func c040Fixture() (C040Plan, C040IV, []C040Price) {
	id := C040Identity{"SYNTHETIC_OFFLINE", "v1", "BTC", "sim", "spot", "iv", "call-1", "CALL", "ticks", "ANNUAL_DECIMAL_365D_BP", "RMS_LOG_RETURN_365D"}
	p := C040Plan{Identity: id, FrozenAt: 1, Start: 100, ExpiryAt: 100 + 2*c040YearMS/365, Cutoff: 100 + 3*c040YearMS/365, StepMS: c040YearMS / 365, MaxIVAgeMS: 10, ExpectedPrices: 3, StressSide: 1, VarianceNotionalAtoms: 100, InitialMarginAtoms: 100, MaintenanceAtoms: 50, TailLossAtoms: 30, Stress: []C040StressCase{{"low", true, 1000, 1, 2, 0}, {"high", true, 10000, 1, 2, 0}, {"unknown", false, 0, 0, 0, 0}}}
	iv := C040IV{id, p.ExpiryAt, 95, 98, 2000, true}
	rows := []C040Price{{id, p.Start, p.Start, 100, true}, {id, p.Start + p.StepMS, p.Start + p.StepMS, 110, true}, {id, p.ExpiryAt, p.ExpiryAt, 100, true}}
	return p, iv, rows
}
func TestC040FrozenAnnualAndStressReference(t *testing.T) {
	p, iv, r := c040Fixture()
	before := append([]C040Price(nil), r...)
	q, e := C040VolatilityStudy(p, iv, r)
	want := math.Log(1.1) * math.Sqrt(365)
	if e != nil || !q.PremiumKnown || q.ObservedAdjacentReturns != 2 || math.Abs(q.RVAnnual-want) > 1e-13 || math.Abs(q.IVMinusRV-(.2-want)) > 1e-13 || q.Stress[0].NetNumerator != 0 || q.Stress[1].NetNumerator != -9900000000 || q.KnownStress != 2 || q.UnknownStress != 1 || q.TailLossStress != 1 || q.MaintenanceBreachStress != 1 || q.WorstNetNumerator != -9900000000 || !reflect.DeepEqual(before, r) {
		t.Fatal(q, e)
	}
	r[0], r[2] = r[2], r[0]
	again, e := C040VolatilityStudy(p, iv, r)
	if e != nil || !reflect.DeepEqual(q, again) {
		t.Fatal(q, again, e)
	}
}
func TestC040MissingLateAndStaleIV(t *testing.T) {
	p, iv, r := c040Fixture()
	r = r[:2]
	q, e := C040VolatilityStudy(p, iv, r)
	if e != nil || q.RVKnown || q.PremiumKnown || q.MissingPrices != 1 || q.ObservedAdjacentReturns != 1 || q.KnownStress != 2 {
		t.Fatal(q, e)
	}
	p, iv, r = c040Fixture()
	iv.AvailableAt = p.Start + 1
	iv.AnnualBP = -1
	q, e = C040VolatilityStudy(p, iv, r)
	if e != nil || q.IVKnown || q.PremiumKnown || q.KnownStress != 0 || q.UnknownStress != 3 {
		t.Fatal(q, e)
	}
	p, iv, r = c040Fixture()
	r[1].AvailableAt = p.Cutoff + 1
	r[1].Price = math.NaN()
	q, e = C040VolatilityStudy(p, iv, r)
	if e != nil || q.RVKnown || q.LatePrices != 1 || q.ObservedAdjacentReturns != 0 {
		t.Fatal(q, e)
	}
	p, iv, r = c040Fixture()
	p.StressSide = -1
	q, e = C040VolatilityStudy(p, iv, r)
	if e != nil || q.Stress[1].NetNumerator != 9300000000 || q.TailLossStress != 0 {
		t.Fatal(q, e)
	}
}
func TestC040LegacyFiniteAndReference(t *testing.T) {
	c := T900x350KRAClassicC040{ImpliedVol: .2}
	got, e := c.RealizedVol([]float64{10, 11, 9, 12})
	x := []float64{math.Log(11.0 / 10), math.Log(9.0 / 11), math.Log(12.0 / 9)}
	mean := (x[0] + x[1] + x[2]) / 3
	want := math.Sqrt(((x[0]-mean)*(x[0]-mean) + (x[1]-mean)*(x[1]-mean) + (x[2]-mean)*(x[2]-mean)) / 3)
	if e != nil || math.Abs(got-want) > 1e-14 || math.IsNaN(got) {
		t.Fatal(got, e)
	}
	if _, e = c.RealizedVol([]float64{10, math.NaN(), 12}); e == nil {
		t.Fatal("NaN accepted")
	}
	if v, e := c.RealizedVol([]float64{math.SmallestNonzeroFloat64, math.MaxFloat64, math.SmallestNonzeroFloat64}); e != nil || !c040Positive(v) {
		t.Fatal(v, e)
	}
	if _, e = c.Premium([]float64{10, 11, 12}); e == nil {
		t.Fatal("unlabeled horizon premium")
	}
}
func TestC040Invalid(t *testing.T) {
	for name, f := range map[string]func(*C040Plan, *C040IV, []C040Price){"expiry": func(p *C040Plan, i *C040IV, r []C040Price) { i.ExpiryAt++ }, "unit": func(p *C040Plan, i *C040IV, r []C040Price) { p.Identity.RVConvention = "OTHER" }, "future correction": func(p *C040Plan, i *C040IV, r []C040Price) { r[0].AvailableAt = r[0].At - 1 }, "NaN": func(p *C040Plan, i *C040IV, r []C040Price) { r[0].Price = math.NaN() }, "bad IV": func(p *C040Plan, i *C040IV, r []C040Price) { i.AnnualBP = -1 }, "wrong grid": func(p *C040Plan, i *C040IV, r []C040Price) { r[1].At++ }, "duplicate": func(p *C040Plan, i *C040IV, r []C040Price) { r[1] = r[0] }, "negative cost": func(p *C040Plan, i *C040IV, r []C040Price) { p.Stress[0].FeeAtoms = -1 }, "bad margin": func(p *C040Plan, i *C040IV, r []C040Price) { p.MaintenanceAtoms = p.InitialMarginAtoms + 1 }, "perpetual": func(p *C040Plan, i *C040IV, r []C040Price) { p.Identity.OptionType = "PERPETUAL" }} {
		t.Run(name, func(t *testing.T) {
			p, i, r := c040Fixture()
			f(&p, &i, r)
			q, e := C040VolatilityStudy(p, i, r)
			if e == nil || q.Scope != "" {
				t.Fatal(q, e)
			}
		})
	}
}
