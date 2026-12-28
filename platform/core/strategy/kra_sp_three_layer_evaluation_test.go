package strategy

import (
	"crypto/sha256"
	"fmt"
	"reflect"
	"testing"
)

func kRASP05TestHash(s string) string { return fmt.Sprintf("%x", sha256.Sum256([]byte(s))) }
func kRASP05Fixture() (KRASP05Plan, KRASP05Factor, KRASP05Combination, KRASP05Execution) {
	h := kRASP05TestHash
	p := KRASP05Plan{"SYNTHETIC_PERPETUAL_DEVELOPMENT", "BTC-PERP", "SIM", h("d"), h("obs"), h("target"), h("world"), h("support"), h("baseline"), h("cost"), h("risk"), 10, 20, 30, 40, 4, 0, "ATOM"}
	i := KRASP05Identity{KRASP05Digest(p), p.ObservationSHA, p.TargetSHA, p.WorldSHA, p.SupportSHA, 35, 4}
	return p, KRASP05Factor{i, "VALID", true, 100000}, KRASP05Combination{i, p.BaselineSHA, "PAIRED_MEAN_LOSS_ATOMS", true, 3, 5}, KRASP05Execution{i, p.CostSHA, p.RiskSHA, "ATOM", 2, 2, 0, true, true, true, 5, 7, 3, true}
}
func TestKRASP05EdgeLoss(t *testing.T) {
	p, f, c, x := kRASP05Fixture()
	r, e := KRASP05Audit(p, &f, &c, &x)
	if e != nil || r.Factor != "PASS" || r.Combination != "PASS" || r.Execution != "HOLD" || r.NetAtoms != -2 || r.FirstLossOfEdge != "EXECUTION" || r.CausalAttribution || r.DeploymentPermitted {
		t.Fatal(r, e)
	}
	x.GrossAtoms = 10
	f.ICPPM = -1
	r, e = KRASP05Audit(p, &f, &c, &x)
	if e != nil || r.Factor != "HOLD" || r.Execution != "PASS" || r.Overall != "HOLD" || r.FirstLossOfEdge != "FACTOR" {
		t.Fatal(r, e)
	}
}
func TestKRASP05InvalidDataAndMissing(t *testing.T) {
	p, f, c, x := kRASP05Fixture()
	f.DataStatus = "INVALID"
	x.GrossAtoms = 10
	r, e := KRASP05Audit(p, &f, &c, &x)
	if e != nil || r.Combination != "HOLD" || r.LossImprovement != 2 || r.Execution != "HOLD" {
		t.Fatal(r, e)
	}
	f.DataStatus = "VALID"
	x.CostKnown = false
	x.CostAtoms = 0
	r, e = KRASP05Audit(p, &f, &c, &x)
	if e != nil || r.Execution != "UNKNOWN" || r.NetKnown {
		t.Fatal(r, e)
	}
	x.CostKnown = true
	x.Fills = 0
	x.NoFills = 4
	x.GrossAtoms = 0
	r, e = KRASP05Audit(p, &f, &c, &x)
	if e != nil || r.Execution != "HOLD" {
		t.Fatal(r, e)
	}
}
func TestKRASP05MismatchedAndLate(t *testing.T) {
	p, f, c, x := kRASP05Fixture()
	c.Identity.Count = 3
	if r, e := KRASP05Audit(p, &f, &c, &x); e == nil || !reflect.DeepEqual(r, KRASP05Report{}) {
		t.Fatal(r, e)
	}
	c.Identity.AvailableAt = 41
	c.CandidateLoss = -1
	r, e := KRASP05Audit(p, &f, &c, &x)
	q, e2 := KRASP05Audit(p, &f, nil, &x)
	if e != nil || e2 != nil || !reflect.DeepEqual(r, q) {
		t.Fatal(r, q, e, e2)
	}
}

func TestKRASP05ReviewerMissingExecution(t *testing.T) {
	p, f, c, x := kRASP05Fixture()
	r, e := KRASP05Audit(p, &f, &c, nil)
	if e != nil || r.ExecutionUnknown != p.Expected || r.NetKnown || r.FirstLossOfEdge != "" {
		t.Errorf("absence converted to census or edge loss: %+v %v", r, e)
	}
	x.Identity.AvailableAt = p.Cutoff + 1
	x.Fills = -1
	q, e := KRASP05Audit(p, &f, &c, &x)
	if e != nil || !reflect.DeepEqual(r, q) {
		t.Errorf("late receipt changes omitted result")
	}
}

func TestKRASP05ReviewerSupportAndNonpass(t *testing.T) {
	p, f, c, x := kRASP05Fixture()
	r, e := KRASP05Audit(p, &f, &c, nil)
	if e != nil || r.Support != 4 || r.FactorSupport != 4 || r.CombinationSupport != 4 || r.ExecutionSupport != 0 || r.FirstNotPassed != "EXECUTION" || r.FirstLossOfEdge != "" {
		t.Fatal(r, e)
	}
	r, e = KRASP05Audit(p, &f, &c, &x)
	if e != nil || r.ExecutionSupport != 4 || r.FirstLossOfEdge != "EXECUTION" {
		t.Fatal(r, e)
	}
	f.DataStatus = "INVALID"
	r, e = KRASP05Audit(p, &f, &c, &x)
	if e != nil || r.FirstNotPassed != "FACTOR" || r.FirstLossOfEdge != "" {
		t.Fatal(r, e)
	}
}
