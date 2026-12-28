package strategy

import (
	"reflect"
	"strings"
	"testing"
)

func c303fixture() (C303Plan, []C303Receipt) {
	p := C303Plan{Scope: "SYNTHETIC_ENGINEERING", Dataset: "d", Version: "v", Instrument: "synthetic", Venue: "fixture", Unit: "UTC_UNIX_MS", Split: "SYNTHETIC_DEV", FrozenAt: 1, Cutoff: 50, Events: []C303Expected{{"e1", "publication", "reviewer", 10}, {"e2", "publication", "reviewer", 30}}}
	x := C303Receipt{ID: "e1", PlanSHA: C303PlanSHA(p), Source: "publication", IndependentSource: "reviewer", EventAt: 10, PublishedAt: 11, AvailableAt: 12, VerifiedAt: 13, VerificationAvailableAt: 14, Known: true, Corroborated: true}
	x.PublicationSHA = C303PublicationSHA(x)
	x.VerificationSHA = C303VerificationSHA(x)
	return p, []C303Receipt{x}
}
func TestC303RiskNotRecommendation(t *testing.T) {
	p, v := c303fixture()
	r, e := C303Audit(p, v)
	if e != nil || r.Flagged != 1 || r.Unknown != 1 || r.Known != 1 || r.Flags[0].AvailableAt != 14 || r.ActualVerified || r.TradingPermitted || r.EconomicStatus != "UNKNOWN_NO_EXECUTION" {
		t.Fatal(r, e)
	}
	p.Cutoff = 12
	r, e = C303Audit(p, v)
	if e != nil || r.Flagged != 0 || r.Uncorroborated != 1 || r.NotDue != 1 || r.Flags[0].VerificationSHA != "" || r.Flags[0].AvailableAt != 12 {
		t.Fatal(r, e)
	}
}
func TestC303CutoffOmission(t *testing.T) {
	p, v := c303fixture()
	p.Cutoff = 12
	r, e := C303Audit(p, v)
	late := v[0]
	late.AvailableAt = 13
	late.ID = "bad"
	future := C303Receipt{EventAt: 30, ID: "bad"}
	got, e2 := C303Audit(p, append(v, late, future))
	if e != nil || e2 != nil || !reflect.DeepEqual(r, got) {
		t.Fatal(r, got, e, e2)
	}
	v[0].VerificationSHA = "bad"
	v[0].IndependentSource = "bad"
	got, e = C303Audit(p, v)
	if e != nil || !reflect.DeepEqual(r, got) {
		t.Fatal(r, got, e)
	}
}
func TestC303RejectAndImmutable(t *testing.T) {
	p, v := c303fixture()
	before := append([]C303Receipt(nil), v...)
	r, e := C303Audit(p, v)
	q, e2 := C303Audit(p, v)
	if e != nil || e2 != nil || !reflect.DeepEqual(r, q) || !reflect.DeepEqual(v, before) {
		t.Fatal(r, q, e, e2)
	}
	for _, f := range []func(*C303Receipt){func(x *C303Receipt) { x.VerificationSHA = x.PublicationSHA }, func(x *C303Receipt) { x.IndependentSource = x.Source }, func(x *C303Receipt) { x.PublishedAt = x.EventAt - 1 }, func(x *C303Receipt) { x.AvailableAt = x.PublishedAt - 1 }, func(x *C303Receipt) { x.VerificationSHA = strings.Repeat("0", 64) }} {
		_, x := c303fixture()
		f(&x[0])
		if _, e := C303Audit(p, x); e == nil {
			t.Fatal("invalid")
		}
	}
}

func TestC303StalePublicationAndVerifier(t *testing.T) {
	p, v := c303fixture()
	v[0].PublishedAt = v[0].EventAt
	if _, e := C303Audit(p, v); e == nil {
		t.Fatal("stale publication accepted")
	}
	p, v = c303fixture()
	v[0].VerifiedAt++
	v[0].VerificationAvailableAt++
	if _, e := C303Audit(p, v); e == nil {
		t.Fatal("stale verification accepted")
	}
}

func TestC303VerifierBoundToPublication(t *testing.T) {
	p, v := c303fixture()
	oldP, oldV := v[0].PublicationSHA, v[0].VerificationSHA
	v[0].AvailableAt++
	v[0].PublicationSHA = C303PublicationSHA(v[0])
	if oldP == v[0].PublicationSHA {
		t.Fatal("publication reused")
	}
	if _, e := C303Audit(p, v); e == nil {
		t.Fatal("old verification rebound")
	}
	v[0].VerificationSHA = C303VerificationSHA(v[0])
	if oldV == v[0].VerificationSHA {
		t.Fatal("verifier reused")
	}
	r, e := C303Audit(p, v)
	if e != nil || r.Flagged != 1 || r.Flags[0].PublicationAvailableAt != 13 || r.Flags[0].VerifiedAt != 13 || r.Flags[0].VerificationAvailableAt != 14 || r.Flags[0].AvailableAt != 14 {
		t.Fatal(r, e)
	}
}
