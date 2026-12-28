package historical

import (
	"math"
	"testing"
	"time"
)

func me03VerifyFloatEq(a, b, tol float64) bool {
	if math.IsNaN(a) && math.IsNaN(b) {
		return true
	}
	return math.Abs(a-b) <= tol
}

func TestComputePathEfficiencyMonotoneUp(t *testing.T) {
	prices := []float64{100, 110, 120}
	res, err := ComputePathEfficiency(prices)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if res.NetChange != 20 {
		t.Errorf("net change expected 20 got %v", res.NetChange)
	}
	if res.TotalAbsChange != 20 {
		t.Errorf("total abs change expected 20 got %v", res.TotalAbsChange)
	}
	if !me03VerifyFloatEq(res.UpEfficiency, 1.0, 1e-12) {
		t.Errorf("up efficiency expected 1 got %v", res.UpEfficiency)
	}
	if res.DownEfficiency != 0 {
		t.Errorf("down efficiency expected 0 got %v", res.DownEfficiency)
	}
	if res.Flat {
		t.Errorf("flat should be false")
	}
}

func TestComputePathEfficiencyMonotoneDown(t *testing.T) {
	prices := []float64{120, 110, 100}
	res, err := ComputePathEfficiency(prices)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if res.NetChange != -20 {
		t.Errorf("net change expected -20 got %v", res.NetChange)
	}
	if res.TotalAbsChange != 20 {
		t.Errorf("total abs change expected 20 got %v", res.TotalAbsChange)
	}
	if !me03VerifyFloatEq(res.DownEfficiency, 1.0, 1e-12) {
		t.Errorf("down efficiency expected 1 got %v", res.DownEfficiency)
	}
	if res.UpEfficiency != 0 {
		t.Errorf("up efficiency expected 0 got %v", res.UpEfficiency)
	}
	if res.Flat {
		t.Errorf("flat should be false")
	}
}

func TestComputePathEfficiencyOscillate(t *testing.T) {
	prices := []float64{100, 110, 90, 110}
	res, err := ComputePathEfficiency(prices)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if res.NetChange != 10 {
		t.Errorf("net change expected 10 got %v", res.NetChange)
	}
	if res.TotalAbsChange != 50 {
		t.Errorf("total abs change expected 50 got %v", res.TotalAbsChange)
	}
	if !me03VerifyFloatEq(res.UpEfficiency, 0.2, 1e-12) {
		t.Errorf("up efficiency expected 0.2 got %v", res.UpEfficiency)
	}
	if res.DownEfficiency != 0 {
		t.Errorf("down efficiency expected 0 got %v", res.DownEfficiency)
	}
}

func TestComputePathEfficiencyFlat(t *testing.T) {
	prices := []float64{100, 100, 100}
	res, err := ComputePathEfficiency(prices)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !res.Flat {
		t.Errorf("flat should be true")
	}
	if !math.IsNaN(res.UpEfficiency) || !math.IsNaN(res.DownEfficiency) {
		t.Errorf("efficiencies should be undefined (NaN)")
	}
	if res.TotalAbsChange != 0 {
		t.Errorf("total abs change expected 0 got %v", res.TotalAbsChange)
	}
}

func TestComputePathEfficiencyDifferentNetSameLength(t *testing.T) {
	prices1 := []float64{100, 120, 110} // net 10, sumAbs 30
	prices2 := []float64{100, 130, 110} // net 10, sumAbs 50
	res1, err1 := ComputePathEfficiency(prices1)
	res2, err2 := ComputePathEfficiency(prices2)
	if err1 != nil || err2 != nil {
		t.Fatalf("unexpected error: %v %v", err1, err2)
	}
	if !me03VerifyFloatEq(res1.UpEfficiency, 10.0/30.0, 1e-12) {
		t.Errorf("res1 up efficiency expected %v got %v", 10.0/30.0, res1.UpEfficiency)
	}
	if !me03VerifyFloatEq(res2.UpEfficiency, 10.0/50.0, 1e-12) {
		t.Errorf("res2 up efficiency expected %v got %v", 10.0/50.0, res2.UpEfficiency)
	}
}

func TestComputePathEfficiencyMirror(t *testing.T) {
	up := []float64{100, 110, 120}
	down := []float64{120, 110, 100}
	resUp, _ := ComputePathEfficiency(up)
	resDown, _ := ComputePathEfficiency(down)
	if !me03VerifyFloatEq(resUp.NetChange, -resDown.NetChange, 1e-12) {
		t.Errorf("net change mirror mismatch %v vs %v", resUp.NetChange, resDown.NetChange)
	}
	if !me03VerifyFloatEq(resUp.TotalAbsChange, resDown.TotalAbsChange, 1e-12) {
		t.Errorf("total abs change mirror mismatch")
	}
}

func TestComputePathEfficiencyInvalidInput(t *testing.T) {
	// insufficient points
	if _, err := ComputePathEfficiency([]float64{100}); err == nil {
		t.Errorf("expected error for single point, got nil")
	}
	// negative price
	if _, err := ComputePathEfficiency([]float64{100, -10, 120}); err == nil {
		t.Errorf("expected error for negative price, got nil")
	}
	// zero price
	if _, err := ComputePathEfficiency([]float64{100, 0, 120}); err == nil {
		t.Errorf("expected error for zero price, got nil")
	}
	// NaN price
	if _, err := ComputePathEfficiency([]float64{100, math.NaN(), 120}); err == nil {
		t.Errorf("expected error for NaN price, got nil")
	}
	// Inf price
	if _, err := ComputePathEfficiency([]float64{100, math.Inf(1), 120}); err == nil {
		t.Errorf("expected error for Inf price, got nil")
	}
}

func TestComputePathEfficiencyExtremeFloats(t *testing.T) {
	prices := []float64{1e308, math.Nextafter(1e308, math.Inf(1))}
	res, err := ComputePathEfficiency(prices)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	// net should be 1, sumAbs should also be 1
	if !me03VerifyFloatEq(res.NetChange, prices[1]-prices[0], 1e-6) {
		t.Errorf("net change expected 1 got %v", res.NetChange)
	}
	if !me03VerifyFloatEq(res.TotalAbsChange, prices[1]-prices[0], 1e-6) {
		t.Errorf("total abs change expected 1 got %v", res.TotalAbsChange)
	}
	if !me03VerifyFloatEq(res.UpEfficiency, 1.0, 1e-12) {
		t.Errorf("up efficiency expected 1 got %v", res.UpEfficiency)
	}
}

func TestComputePathEfficiencyTwoPoints(t *testing.T) {
	prices := []float64{100, 200}
	res, err := ComputePathEfficiency(prices)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if res.NetChange != 100 {
		t.Errorf("net change expected 100 got %v", res.NetChange)
	}
	if res.TotalAbsChange != 100 {
		t.Errorf("total abs change expected 100 got %v", res.TotalAbsChange)
	}
	if !me03VerifyFloatEq(res.UpEfficiency, 1.0, 1e-12) {
		t.Errorf("up efficiency expected 1 got %v", res.UpEfficiency)
	}
}

func TestME03OriginalOverflow(t *testing.T) {
	if s, e := ComputePathEfficiency([]float64{math.MaxFloat64, 1, math.MaxFloat64}); e == nil {
		t.Errorf("overflow accepted %+v", s)
	}
}

func TestME03TypedGridAndMissing(t *testing.T) {
	start := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	p := ME03Plan{Scope: ME03SyntheticScope, Source: "fixture", DatasetVersion: "v1", Asset: "BTC", PriceUnit: "USD/BTC", FrozenAt: start.Add(-time.Hour), FirstClose: start, Step: time.Hour, ExpectedPrices: 4, Cutoff: start.Add(4 * time.Hour)}
	rows := make([]ME03Observation, 4)
	for i, x := range []float64{100, 110, 90, 110} {
		at := start.Add(time.Duration(i) * time.Hour)
		rows[i] = ME03Observation{Scope: p.Scope, Source: p.Source, DatasetVersion: p.DatasetVersion, Asset: p.Asset, PriceUnit: p.PriceUnit, CloseAt: at, AvailableAt: at.Add(time.Minute), Known: true, Price: x}
	}
	r, e := AuditME03PathEfficiency(p, rows)
	if e != nil || r.ValidPrices != 4 || r.ValidSteps != 3 || r.MissingPrices != 0 || r.UpWindows != 1 || r.Result == nil || r.Result.Efficiency != .2 {
		t.Fatalf("%+v %v", r, e)
	}
	r, e = AuditME03PathEfficiency(p, []ME03Observation{rows[0], rows[2], rows[3]})
	if e != nil || r.Status != "UNKNOWN" || r.ValidPrices != 3 || r.ValidSteps != 1 || r.Result != nil {
		t.Fatalf("missing %+v %v", r, e)
	}
	for _, mut := range []func(*ME03Observation){func(x *ME03Observation) { x.Asset = "ETH" }, func(x *ME03Observation) { x.PriceUnit = "BTC/USD" }, func(x *ME03Observation) { x.AvailableAt = p.Cutoff.Add(time.Second) }, func(x *ME03Observation) { x.CloseAt = x.CloseAt.Add(time.Second) }, func(x *ME03Observation) { x.Known = false }} {
		bad := append([]ME03Observation(nil), rows...)
		mut(&bad[1])
		if r, e := AuditME03PathEfficiency(p, bad); e == nil || r.Result != nil {
			t.Fatalf("invalid %+v %v", r, e)
		}
	}
	if rows[1].Price != 110 || rows[1].Asset != "BTC" {
		t.Fatal("mutated")
	}
	for i := range rows {
		rows[i].Price = 100
	}
	r, e = AuditME03PathEfficiency(p, rows)
	if e != nil || r.Status != "UNKNOWN_FLAT_PATH" || r.FlatWindows != 1 || r.Result.EfficiencyKnown {
		t.Fatalf("%+v %v", r, e)
	}
}
func TestME03IndependentIntegerPaths(t *testing.T) {
	for k := 0; k < 256; k++ {
		x := make([]float64, 9)
		for i := range x {
			x[i] = float64(1 + (k*(i+3)+i*i)%17)
		}
		before := append([]float64(nil), x...)
		var path float64
		for i := 1; i < len(x); i++ {
			path += math.Abs(x[i] - x[i-1])
		}
		net := x[len(x)-1] - x[0]
		r, e := ComputePathEfficiency(x)
		if e != nil || r.NetChange != net || r.TotalAbsChange != path || r.Count != 9 || r.StepCount != 8 {
			t.Fatal(r, e)
		}
		if path > 0 && (!r.EfficiencyKnown || math.Abs(r.Efficiency-math.Abs(net)/path) > 1e-15) {
			t.Fatal(r)
		}
		for i := range x {
			if x[i] != before[i] {
				t.Fatal("mutated")
			}
		}
	}
	r, e := ComputePathEfficiency([]float64{1, 2, 1})
	if e != nil || r.Flat || !r.EfficiencyKnown || r.Direction != "ROUNDTRIP" || r.Efficiency != 0 {
		t.Fatal(r, e)
	}
}
