package strategy

import (
	"crypto/sha256"
	"fmt"
	"reflect"
	"testing"
)

func c308TestSHA(s string) string { return fmt.Sprintf("%x", sha256.Sum256([]byte(s))) }
func c308Fixture() (C308Plan, []C308Permission, C308Concentration, []C308Pin) {
	h := c308TestSHA
	p := C308Plan{"SYNTHETIC_DEFENSIVE_ONLY", h("dataset"), h("version"), h("asset"), h("authority"), h("concentration"), h("rule"), "SYNTHETIC_BASE_UNITS", 10, 20, 30, 1000}
	r := []C308Permission{}
	pins := []C308Pin{}
	for i, k := range C308Kinds() {
		st, mode, group := "PRESENT", "SINGLE_CONTROL", h("abstract")
		if i >= 2 {
			st, mode, group = "ABSENT", "NONE", ""
		}
		x := C308Permission{h(k), C308PlanSHA(p), k, p.AssetSHA, p.AuthoritySourceSHA, h("artifact" + k), st, mode, group, "", 20, 21}
		x.ReceiptSHA = C308PermissionSHA(x)
		r = append(r, x)
		pins = append(pins, C308Pin{x.ID, x.ReceiptSHA, h("checker"), 22})
	}
	c := C308Concentration{h("conc"), C308PlanSHA(p), p.AssetSHA, p.ConcentrationSourceSHA, h("artifact conc"), p.Unit, "", 20, 21, 1000, 400, true}
	c.ReceiptSHA = C308ConcentrationSHA(c)
	pins = append(pins, C308Pin{c.ID, c.ReceiptSHA, h("checker"), 22})
	return p, r, c, pins
}
func TestC308AuthorityAndConcentration(t *testing.T) {
	p, r, c, pins := c308Fixture()
	g, e := C308Audit(p, r, &c, pins)
	if e != nil || g.PresentPermissions != 2 || g.AbsentPermissions != 2 || g.SingleControlPermissions != 2 || g.MaxSharedGroupPermissions != 2 || !g.ConcentrationKnown || g.LargestGroupShare != "2/5" || g.ActualSafety != "UNKNOWN_NOT_AUTHENTICATED" || !g.ManualReview || g.ActualVerified || g.TradingPermitted || g.IndependentAlpha {
		t.Fatal(g, e)
	}
}
func TestC308MissingAndLate(t *testing.T) {
	p, r, c, pins := c308Fixture()
	g, e := C308Audit(p, r[:1], nil, nil)
	if e != nil || g.UnknownPermissions != 4 || g.ConcentrationKnown || g.ActualSafety != "UNKNOWN_NOT_AUTHENTICATED" {
		t.Fatal(g, e)
	}
	a, e := C308Audit(p, r[1:], &c, pins[1:])
	r[0].AvailableAt = 31
	r[0].ArtifactSHA = "bad"
	pins[0].CheckedAt = 32
	pins[0].ReceiptSHA = "bad"
	g, e = C308Audit(p, r, &c, pins)
	if e != nil || !reflect.DeepEqual(a, g) {
		t.Fatal(a, g, e)
	}
}
func TestC308MalformedAndUnknownControl(t *testing.T) {
	p, r, c, pins := c308Fixture()
	c.LargestAbstractGroupUnits = 1001
	if q, e := C308Audit(p, r, &c, pins); e == nil || !reflect.DeepEqual(q, C308Report{}) {
		t.Fatal(q, e)
	}
	p, r, c, pins = c308Fixture()
	r[0].ControlMode = "UNKNOWN"
	r[0].AbstractGroupSHA = ""
	r[0].ReceiptSHA = C308PermissionSHA(r[0])
	pins[0].ReceiptSHA = r[0].ReceiptSHA
	g, e := C308Audit(p, r, &c, pins)
	if e != nil || g.Status == "COMPLETE_SYNTHETIC_DECLARATIONS_ONLY" || g.ActualVerified {
		t.Fatal(g, e)
	}
}
