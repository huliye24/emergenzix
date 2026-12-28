package strategy

import (
	"math"
	"testing"
)

func TestT900x347C034SizeFactorQualityAndConstraints(t *testing.T) {
	assets := []T900x347C034Asset{
		{ID: "A", Size: 1, Quality: 0.1, Liquidity: 10, Return: 0.4, Tradable: true},
		{ID: "B", Size: 2, Quality: 0.9, Liquidity: 10, Return: 0.1, Tradable: true},
		{ID: "C", Size: 3, Quality: 0.9, Liquidity: 10, Return: 0.2, Tradable: true},
		{ID: "D", Size: 100, Quality: 0.9, Liquidity: 10, Return: 0.05, Tradable: true},
		{ID: "E", Size: 200, Quality: 0.9, Liquidity: 10, Return: 0.05, Tradable: true},
		{ID: "F", Size: 0.5, Quality: 0.9, Liquidity: 0.1, Return: 0.9, Tradable: true},
		{ID: "G", Size: 0.4, Quality: 0.9, Liquidity: 10, Return: 0.9, Tradable: false},
	}
	before := append([]T900x347C034Asset(nil), assets...)
	res, err := T900x347C034SizeFactor(assets, 1, 10)
	if err != nil || res.Status != "INSUFFICIENT_QUALITY" || res.N != 5 || math.Abs(res.Uncontrolled-0.15) > 1e-9 {
		t.Fatalf("size factor wrong: %+v err=%v", res, err)
	}
	for i := range assets {
		if assets[i] != before[i] {
			t.Fatal("input mutated")
		}
	}
}

func TestT900x347C034SizeFactorInsufficientAndInvalid(t *testing.T) {
	low, err := T900x347C034SizeFactor([]T900x347C034Asset{{ID: "A", Size: 1, Quality: 0.1, Liquidity: 10, Return: 0.1, Tradable: true}, {ID: "B", Size: 2, Quality: 0.9, Liquidity: 10, Return: 0.2, Tradable: true}}, 1, 0)
	if err != nil || low.Status != "INSUFFICIENT_QUALITY" {
		t.Fatalf("insufficient quality wrong: %+v err=%v", low, err)
	}
	if _, err := T900x347C034SizeFactor([]T900x347C034Asset{{ID: "A", Size: math.NaN(), Tradable: true}}, 0, 0); err == nil {
		t.Fatal("NaN size must reject")
	}
	if _, err := T900x347C034SizeFactor(nil, 0, 0); err == nil {
		t.Fatal("empty input must reject")
	}
}

func TestC034OldZeroLiquidityAndOverflow(t *testing.T) {
	v := []T900x347C034Asset{{ID: "a", Size: 1, Quality: .9, Liquidity: 0, Return: 1, Tradable: true}, {ID: "b", Size: 2, Quality: .9, Liquidity: 1, Return: 0, Tradable: true}}
	r, e := T900x347C034SizeFactor(v, 0, 0)
	if e != nil || r.N > 1 {
		t.Errorf("zero liquidity admitted: %+v %v", r, e)
	}
	v = []T900x347C034Asset{{ID: "a", Size: 1, Quality: .9, Liquidity: 1, Return: math.MaxFloat64, Tradable: true}, {ID: "b", Size: 2, Quality: .1, Liquidity: 1, Return: -math.MaxFloat64, Tradable: true}}
	if r, e := T900x347C034SizeFactor(v, 0, 0); e == nil {
		t.Errorf("overflow accepted: %+v", r)
	}
}

func TestC034MatchedFrozenStrata(t *testing.T) {
	id := C034ID{"SYNTHETIC_ENGINEERING", "D", "V", "S", "VENUE", "CAPITAL_TICKS", "BASIS_POINTS", "BASE_LOTS", "BASIS_POINTS", "UTC_UNIX_MS"}
	p := C034Plan{Identity: id, FrozenAt: 10, OOSStart: 20, OOSEnd: 30, Cutoff: 35, SizeCut: 50, QualityCutBP: 5000, MinLiquidity: 1, CostBP: 5}
	for i, x := range [][3]int64{{1, 1, 10}, {2, 9000, 10}, {3, 9000, 10}, {100, 10, 10}, {101, 9000, 10}, {5, 9000, 0}} {
		p.Assets = append(p.Assets, C034Asset{string(rune('a' + i)), 8, 9, x[0], x[1], x[2], true, true})
	}
	rows := []C034Outcome{}
	for i, v := range []int64{100, 30, 30, 0, 20, 999} {
		rows = append(rows, C034Outcome{id, p.Assets[i].ID, C034PlanSHA(p), 20, 30, 31, v, true})
	}
	r, e := C034Audit(p, rows)
	if e != nil || r.Eligible != 5 || r.Ineligible != 1 || r.ExpectedCells != ([4]int{1, 2, 1, 1}) || r.RawBP != "130/3" || r.ControlledBP != "55" || r.ControlledNetBP != "50" || r.TradingPermitted {
		t.Fatal(r, e)
	}
	late := rows[0]
	late.AvailableAt = 36
	late.Identity.Source = "bad"
	r, e = C034Audit(p, append(rows[1:], late))
	if e != nil || r.Missing != 1 || r.ControlledBP != "" {
		t.Fatal(r, e)
	}
	p.SizeCut = 60
	if _, e := C034Audit(p, rows); e == nil {
		t.Fatal("posthoc changed groups")
	}
}

func TestC034InvalidUTF8PlanIdentity(t *testing.T) {
	id := C034ID{"SYNTHETIC_ENGINEERING", "D", "V", "S", "VENUE", "CAPITAL_TICKS", "BASIS_POINTS", "BASE_LOTS", "BASIS_POINTS", "UTC_UNIX_MS"}
	p := C034Plan{Identity: id, FrozenAt: 10, OOSStart: 20, OOSEnd: 30, Cutoff: 35, SizeCut: 50, QualityCutBP: 5000, MinLiquidity: 1, CostBP: 5, Assets: []C034Asset{{ID: "a", FeatureAt: 8, AvailableAt: 9, Size: 1, QualityBP: 1, Liquidity: 1, Known: true, Tradable: true}}}
	p.Assets[0].ID = string([]byte{0xff})
	if C034PlanSHA(p) != "" {
		t.Error("malformed asset ID hashed rather than rejected")
	}
	p.Assets[0].ID = "a"
	p.Identity.Source = string([]byte{0xfe})
	if C034PlanSHA(p) != "" {
		t.Error("malformed source ID hashed rather than rejected")
	}
	if _, e := T900x347C034SizeFactor([]T900x347C034Asset{{ID: string([]byte{0xff}), Size: 1, Liquidity: 1, Tradable: true}}, 0, 0); e == nil {
		t.Error("legacy malformed ID accepted")
	}
}
