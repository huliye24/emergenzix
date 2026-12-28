package strategy

import (
	"math"
	"reflect"
	"testing"
)

func TestC301LegacyFailClosed(t *testing.T) {
	if !math.IsNaN(TokenConcentrationHHI(map[string]float64{"a": 10, "b": -1})) || !math.IsNaN(TokenConcentrationTopNShare(map[string]float64{"a": 1, "b": math.Inf(1)}, 1)) {
		t.Fatal("invalid legacy accepted")
	}
	if TokenConcentrationHHI(map[string]float64{"a": 1, "b": 1}) != .5 || TokenConcentrationTopNShare(map[string]float64{"a": 10, "b": 5, "c": 5}, 2) != .75 {
		t.Fatal("legacy math")
	}
}
func c301Fixture() (C301Plan, []C301Account) {
	p := C301Plan{Scope: "SYNTHETIC_ENGINEERING", Dataset: "d", Version: "v", Source: "fixture", Asset: "SYNTH_ASSET", Unit: "TOKEN_LOTS", Split: "SYNTHETIC_DEV", FrozenAt: 1, SnapshotAt: 10, Cutoff: 20, SupplyLots: 100, TopN: 2, Expected: []string{"SYNTH_C", "SYNTH_A", "SYNTH_B"}}
	v := []C301Account{{ID: "SYNTH_C", Role: "CUSTODY_DECLARED", Lots: 60}, {ID: "SYNTH_A", Role: "DIRECT_DECLARED", OwnerGroup: "SYNTH_G", Lots: 30}, {ID: "SYNTH_B", Role: "DIRECT_DECLARED", OwnerGroup: "SYNTH_G", Lots: 10}}
	for i := range v {
		v[i].Known = true
		v[i].Source = p.Source
		v[i].At = 10
		v[i].AvailableAt = 11
		v[i].PlanSHA = C301PlanSHA(p)
		v[i].ReceiptSHA = C301ReceiptSHA(v[i])
	}
	return p, v
}
func TestC301CustodyAndDirect(t *testing.T) {
	p, v := c301Fixture()
	r, e := C301Audit(p, v)
	if e != nil || r.AccountHHI != "23/50" || r.TopNAccountShare != "9/10" || r.CustodySupplyShare != "3/5" || r.DirectSupplyShare != "2/5" || r.DirectGroupHHI != "1" || r.BeneficialOwnershipStatus != "UNKNOWN_NOT_AUTHENTICATED" || r.ActualVerified || r.TradingPermitted {
		t.Fatal(r, e)
	}
	v[2].OwnerGroup = "SYNTH_H"
	v[2].ReceiptSHA = C301ReceiptSHA(v[2])
	r, e = C301Audit(p, v)
	if e != nil || r.DirectGroupHHI != "5/8" {
		t.Fatal(r, e)
	}
}
func TestC301MissingAndBinding(t *testing.T) {
	p, v := c301Fixture()
	r, e := C301Audit(p, v[:2])
	if e != nil || r.UnobservedLots != 10 || r.Missing != 1 || r.AccountHHI != "" {
		t.Fatal(r, e)
	}
	v[2].AvailableAt = 21
	v[2].Role = "bad"
	q, e := C301Audit(p, v)
	if e != nil || !reflect.DeepEqual(r, q) {
		t.Fatal(r, q, e)
	}
	p, v = c301Fixture()
	v[0].Lots--
	if _, e = C301Audit(p, v); e == nil {
		t.Fatal("stale digest")
	}
	p, v = c301Fixture()
	v[0].Lots++
	v[0].ReceiptSHA = C301ReceiptSHA(v[0])
	if _, e = C301Audit(p, v); e == nil {
		t.Fatal("oversupply")
	}
}
func TestC301DeterministicNoMutation(t *testing.T) {
	p, v := c301Fixture()
	before := append([]string(nil), p.Expected...)
	r, e := C301Audit(p, v)
	v[0], v[2] = v[2], v[0]
	q, e2 := C301Audit(p, v)
	if e != nil || e2 != nil || !reflect.DeepEqual(r, q) || !reflect.DeepEqual(before, p.Expected) {
		t.Fatal(r, q, e, e2)
	}
}

func TestC301PartialSharesUnknown(t *testing.T) {
	p, v := c301Fixture()
	r, e := C301Audit(p, v[:2])
	if e != nil || r.UnobservedLots != 10 || r.CustodySupplyShare != "" || r.DirectSupplyShare != "" || r.UnclassifiedSupplyShare != "" {
		t.Fatal("partial classification was presented as exact supply share", r, e)
	}
}

func TestC301LowerBoundAndUnclassified(t *testing.T) {
	p, v := c301Fixture()
	r, e := C301Audit(p, v[:2])
	if e != nil || r.RoleShareStatus != "UNKNOWN_INCOMPLETE_SYNTHETIC_ROLE_CENSUS" || r.ObservedCustodySupplyShareLowerBound != "3/5" || r.ObservedDirectSupplyShareLowerBound != "3/10" || r.ObservedUnclassifiedSupplyShareLowerBound != "0" || r.UnclassifiedSupplyShare != "" {
		t.Fatal(r, e)
	}
	v[2].Role = "UNCLASSIFIED"
	v[2].OwnerGroup = ""
	v[2].ReceiptSHA = C301ReceiptSHA(v[2])
	r, e = C301Audit(p, v)
	if e != nil || r.RoleShareStatus != "COMPLETE_CALLER_DECLARED_SYNTHETIC_ROLE_CENSUS" || r.UnclassifiedSupplyShare != "1/10" || r.DirectSupplyShare != "3/10" {
		t.Fatal(r, e)
	}
}
