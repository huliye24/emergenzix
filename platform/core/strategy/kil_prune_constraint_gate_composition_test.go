package strategy

import (
	"crypto/sha256"
	"encoding/hex"
	"reflect"
	"strings"
	"testing"
)

func KILPRN01Fixture() (KILPRN01Plan, []KILPRN01Receipt) {
	h := func(s string) string { v := sha256.Sum256([]byte(s)); return hex.EncodeToString(v[:]) }
	p := KILPRN01Plan{Scope: "SYNTHETIC", Snapshot: h("snap"), ActionID: h("action"), Context: h("context"), FrozenAt: 10, Cutoff: 20, Layers: [4]KILPRN01LayerSpec{{"SYNTAX", "SYN", "V1", "HARD", h("synthetic checker")}, {"DIMENSION", "DIM", "V1", "HARD", h("synthetic checker")}, {"TEMPORAL", "TIME", "V1", "HARD", h("synthetic checker")}, {"DOMAIN_RESOURCE", "DOM", "V1", "HARD", h("synthetic checker")}}}
	var r []KILPRN01Receipt
	for _, s := range p.Layers {
		v := KILPRN01Receipt{Snapshot: p.Snapshot, ActionID: p.ActionID, Context: p.Context, Layer: s.Layer, Rule: s.Rule, Version: s.Version, Decision: "PROVEN_VALID", Category: "HARD", Witness: h(s.Rule), ObservedAt: 12, AvailableAt: 13}
		v.ReceiptSHA = KILPRN01ReceiptSHA(v)
		r = append(r, v)
	}
	return p, r
}
func KILPRN01Set(r []KILPRN01Receipt, i int, decision, category string) {
	r[i].Decision = decision
	r[i].Category = category
	r[i].ReceiptSHA = KILPRN01ReceiptSHA(r[i])
}
func KILPRN01Checks(r []KILPRN01Receipt) []KILPRN01Check {
	h := sha256.Sum256([]byte("synthetic checker"))
	var out []KILPRN01Check
	for _, v := range r {
		out = append(out, KILPRN01Check{v.Layer, v.ReceiptSHA, hex.EncodeToString(h[:]), 14})
	}
	return out
}
func TestKILPRN01ComposeReference(t *testing.T) {
	for _, x := range []struct {
		d           [4]string
		c           string
		want, first string
	}{
		{[4]string{"PROVEN_VALID", "PROVEN_VALID", "PROVEN_VALID", "PROVEN_VALID"}, "HARD", "PROVEN_VALID", ""},
		{[4]string{"PROVEN_VALID", "PROVEN_INVALID", "PROVEN_VALID", "NEEDS_GUARD"}, "HARD", "PROVEN_INVALID", "DIMENSION"},
		{[4]string{"PROVEN_INVALID", "PROVEN_INVALID", "PROVEN_VALID", "PROVEN_INVALID"}, "HARD", "PROVEN_INVALID", "SYNTAX"},
		{[4]string{"PROVEN_VALID", "PROVEN_VALID", "UNKNOWN", "PROVEN_VALID"}, "HARD", "UNKNOWN_NEEDS_GUARD", ""},
		{[4]string{"PROVEN_VALID", "PROVEN_VALID", "PROVEN_VALID", "NEEDS_GUARD"}, "HARD", "UNKNOWN_NEEDS_GUARD", ""},
		{[4]string{"PROVEN_VALID", "PROVEN_VALID", "PROVEN_VALID", "PROVEN_INVALID"}, "BUDGET", "BUDGET_EXCLUDED", ""},
		{[4]string{"PROVEN_VALID", "PROVEN_VALID", "PROVEN_VALID", "PROVEN_VALID"}, "BUDGET", "UNKNOWN_NEEDS_GUARD", ""},
		{[4]string{"PROVEN_VALID", "PROVEN_VALID", "PROVEN_VALID", "UNKNOWN"}, "HEURISTIC", "UNKNOWN_NEEDS_GUARD", ""},
	} {
		p, r := KILPRN01Fixture()
		for i, d := range x.d {
			c := "HARD"
			if i == 3 {
				c = x.c
				p.Layers[i].Category = c
			}
			KILPRN01Set(r, i, d, c)
		}
		before := append([]KILPRN01Receipt(nil), r...)
		q, e := KILPRN01Compose(p, r, KILPRN01Checks(r))
		if e != nil || q.Action != x.want || q.FirstLayer != x.first || len(q.Reasons) != 4 || q.ActualVerified || !reflect.DeepEqual(r, before) {
			t.Fatal(q, e)
		}
		r[0], r[3] = r[3], r[0]
		v, e := KILPRN01Compose(p, r, KILPRN01Checks(r))
		if e != nil || !reflect.DeepEqual(q, v) {
			t.Fatal(v, e)
		}
	}
}
func TestKILPRN01RejectMalformed(t *testing.T) {
	for _, f := range []func(*KILPRN01Plan, []KILPRN01Receipt) []KILPRN01Receipt{
		func(p *KILPRN01Plan, r []KILPRN01Receipt) []KILPRN01Receipt { return r[:3] },
		func(p *KILPRN01Plan, r []KILPRN01Receipt) []KILPRN01Receipt { r[0] = r[1]; return r },
		func(p *KILPRN01Plan, r []KILPRN01Receipt) []KILPRN01Receipt {
			r[0].Decision = "PROVEN_INVALID"
			return r
		},
		func(p *KILPRN01Plan, r []KILPRN01Receipt) []KILPRN01Receipt {
			r[0].Version = "V2"
			r[0].ReceiptSHA = KILPRN01ReceiptSHA(r[0])
			return r
		},
		func(p *KILPRN01Plan, r []KILPRN01Receipt) []KILPRN01Receipt {
			r[2].AvailableAt = p.Cutoff + 1
			r[2].ReceiptSHA = KILPRN01ReceiptSHA(r[2])
			return r
		},
		func(p *KILPRN01Plan, r []KILPRN01Receipt) []KILPRN01Receipt {
			KILPRN01Set(r, 0, "PROVEN_INVALID", "BUDGET")
			return r
		},
		func(p *KILPRN01Plan, r []KILPRN01Receipt) []KILPRN01Receipt {
			r[0].Witness = ""
			r[0].ReceiptSHA = KILPRN01ReceiptSHA(r[0])
			return r
		},
		func(p *KILPRN01Plan, r []KILPRN01Receipt) []KILPRN01Receipt { p.ActionID = p.Context; return r },
	} {
		p, r := KILPRN01Fixture()
		checks := KILPRN01Checks(r)
		q, e := KILPRN01Compose(p, f(&p, r), checks)
		if e == nil || len(q.Reasons) != 0 || q.Action != "" {
			t.Fatal(q, e)
		}
	}
}

func TestKILPRN01FrozenCheckerAndCategory(t *testing.T) {
	p, r := KILPRN01Fixture()
	checks := KILPRN01Checks(r)
	alt := sha256.Sum256([]byte("replacement checker"))
	checks[3].CheckerID = hex.EncodeToString(alt[:])
	if q, e := KILPRN01Compose(p, r, checks); e == nil || q.Action != "" {
		t.Errorf("replacement checker admitted: %s", q.Action)
	}
	p, r = KILPRN01Fixture()
	KILPRN01Set(r, 3, "PROVEN_INVALID", "BUDGET")
	if q, e := KILPRN01Compose(p, r, KILPRN01Checks(r)); e == nil || q.Action != "" {
		t.Errorf("receipt reclassified frozen hard rule as budget: %s", q.Action)
	}
	p, r = KILPRN01Fixture()
	r[0].Layer = strings.Repeat("X", 129)
	if KILPRN01ReceiptSHA(r[0]) != "" {
		t.Errorf("oversized receipt hashed")
	}
	p, r = KILPRN01Fixture()
	r[0].Decision = "Y"
	if KILPRN01ReceiptSHA(r[0]) != "" {
		t.Errorf("unknown verdict hashed")
	}
}
