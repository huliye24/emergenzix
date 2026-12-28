package strategy

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
)

const KILPRN01Scope = "SYNTHETIC_RECEIPT_COMPOSITION_NOT_PROOF_VERIFICATION"

type KILPRN01LayerSpec struct{ Layer, Rule, Version, Category, CheckerID string }
type KILPRN01Plan struct {
	Scope, Snapshot, ActionID, Context string
	FrozenAt, Cutoff                   int64
	Layers                             [4]KILPRN01LayerSpec
}
type KILPRN01Receipt struct {
	Snapshot, ActionID, Context, Layer, Rule, Version, Decision, Category, Witness string
	ObservedAt, AvailableAt                                                        int64
	ReceiptSHA                                                                     string
}
type KILPRN01Check struct {
	Layer, ReceiptSHA, CheckerID string
	CheckedAt                    int64
}
type KILPRN01Decision struct {
	Scope, Snapshot, ActionID, Context, Action, FirstLayer, FirstRule, FirstVersion, FirstWitness string
	Reasons                                                                                       []KILPRN01Receipt
	Checks                                                                                        []KILPRN01Check
	Valid, Invalid, Unknown, BudgetExcluded, Heuristic                                            int
	ActualVerified                                                                                bool
}

func KILPRN01DigestOK(s string) bool {
	if len(s) != 64 {
		return false
	}
	x, e := hex.DecodeString(s)
	return e == nil && hex.EncodeToString(x) == s && s != "0000000000000000000000000000000000000000000000000000000000000000"
}
func KILPRN01Token(s string) bool {
	if len(s) == 0 || len(s) > 128 {
		return false
	}
	for _, c := range s {
		if !(c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || c == '_') {
			return false
		}
	}
	return true
}
func KILPRN01LayerOK(s string) bool {
	switch s {
	case "SYNTAX", "DIMENSION", "TEMPORAL", "DOMAIN_RESOURCE":
		return true
	}
	return false
}
func KILPRN01CategoryOK(layer, category string) bool {
	return category == "HARD" || layer == "DOMAIN_RESOURCE" && (category == "BUDGET" || category == "HEURISTIC")
}
func KILPRN01VerdictOK(category, decision string) bool {
	if decision == "UNKNOWN" || decision == "NEEDS_GUARD" {
		return true
	}
	return category != "HEURISTIC" && (decision == "PROVEN_VALID" || decision == "PROVEN_INVALID")
}
func KILPRN01ReceiptSHA(r KILPRN01Receipt) string {
	if !KILPRN01DigestOK(r.Snapshot) || !KILPRN01DigestOK(r.ActionID) || !KILPRN01DigestOK(r.Context) || !KILPRN01DigestOK(r.Witness) || r.ReceiptSHA != "" && !KILPRN01DigestOK(r.ReceiptSHA) || !KILPRN01LayerOK(r.Layer) || !KILPRN01Token(r.Rule) || !KILPRN01Token(r.Version) || !KILPRN01CategoryOK(r.Layer, r.Category) || !KILPRN01VerdictOK(r.Category, r.Decision) || r.ObservedAt <= 0 || r.AvailableAt < r.ObservedAt {
		return ""
	}
	r.ReceiptSHA = ""
	b, _ := json.Marshal(r)
	h := sha256.Sum256(append([]byte("KILPRN01/receipt/v1\x00"), b...))
	return hex.EncodeToString(h[:])
}

// KILPRN01Compose binds ordered caller-supplied synthetic verdicts. The
// receipt digest ties fields together; separate caller-pinned checked receipt
// metadata is required but is not an independent proof verifier;
// external acceptance must establish that witness and rule are authoritative.
// No syntax/domain algebra, resource evaluation or model execution occurs.
func KILPRN01Compose(p KILPRN01Plan, receipts []KILPRN01Receipt, checks []KILPRN01Check) (KILPRN01Decision, error) {
	fail := func() (KILPRN01Decision, error) {
		return KILPRN01Decision{}, fmt.Errorf("INVALID synthetic layer composition")
	}
	if p.Scope != "SYNTHETIC" || !KILPRN01DigestOK(p.Snapshot) || !KILPRN01DigestOK(p.ActionID) || !KILPRN01DigestOK(p.Context) || p.FrozenAt <= 0 || p.Cutoff < p.FrozenAt || len(receipts) != 4 || len(checks) != 4 {
		return fail()
	}
	names := [4]string{"SYNTAX", "DIMENSION", "TEMPORAL", "DOMAIN_RESOURCE"}
	for i, x := range p.Layers {
		if x.Layer != names[i] || !KILPRN01Token(x.Rule) || !KILPRN01Token(x.Version) || !KILPRN01CategoryOK(x.Layer, x.Category) || !KILPRN01DigestOK(x.CheckerID) || x.CheckerID == p.ActionID {
			return fail()
		}
	}
	by := map[string]KILPRN01Receipt{}
	for _, v := range receipts {
		if v.Snapshot != p.Snapshot || v.ActionID != p.ActionID || v.Context != p.Context || v.ObservedAt < p.FrozenAt || v.AvailableAt < v.ObservedAt || v.AvailableAt > p.Cutoff || !KILPRN01DigestOK(v.Witness) || !KILPRN01DigestOK(v.ReceiptSHA) || v.ReceiptSHA != KILPRN01ReceiptSHA(v) {
			return fail()
		}
		if _, ok := by[v.Layer]; ok {
			return fail()
		}
		by[v.Layer] = v
	}
	checked := map[string]KILPRN01Check{}
	for _, c := range checks {
		if !KILPRN01LayerOK(c.Layer) || !KILPRN01DigestOK(c.ReceiptSHA) || !KILPRN01DigestOK(c.CheckerID) {
			return fail()
		}
		v, ok := by[c.Layer]
		if !ok || c.ReceiptSHA != v.ReceiptSHA || !KILPRN01DigestOK(c.CheckerID) || c.CheckerID == p.ActionID || c.CheckedAt < v.AvailableAt || c.CheckedAt > p.Cutoff {
			return fail()
		}
		if _, ok := checked[c.Layer]; ok {
			return fail()
		}
		checked[c.Layer] = c
	}
	r := KILPRN01Decision{Scope: KILPRN01Scope, Snapshot: p.Snapshot, ActionID: p.ActionID, Context: p.Context, Action: "PROVEN_VALID"}
	for i, s := range p.Layers {
		v, ok := by[s.Layer]
		if !ok || v.Rule != s.Rule || v.Version != s.Version || v.Category != s.Category || checked[s.Layer].CheckerID != s.CheckerID {
			return fail()
		}
		switch v.Category {
		case "HARD":
			switch v.Decision {
			case "PROVEN_VALID":
				r.Valid++
			case "PROVEN_INVALID":
				r.Invalid++
				if r.FirstLayer == "" {
					r.FirstLayer = v.Layer
					r.FirstRule = v.Rule
					r.FirstVersion = v.Version
					r.FirstWitness = v.Witness
				}
			case "UNKNOWN", "NEEDS_GUARD":
				r.Unknown++
			default:
				return fail()
			}
		case "BUDGET":
			if i != 3 {
				return fail()
			}
			switch v.Decision {
			case "PROVEN_INVALID":
				r.BudgetExcluded++
			case "UNKNOWN", "NEEDS_GUARD", "PROVEN_VALID":
				r.Unknown++
			default:
				return fail()
			}
		case "HEURISTIC":
			if i != 3 || v.Decision != "UNKNOWN" && v.Decision != "NEEDS_GUARD" {
				return fail()
			}
			r.Heuristic++
			r.Unknown++
		default:
			return fail()
		}
		r.Reasons = append(r.Reasons, v)
		r.Checks = append(r.Checks, checked[s.Layer])
	}
	switch {
	case r.Invalid > 0:
		r.Action = "PROVEN_INVALID"
	case r.BudgetExcluded > 0:
		r.Action = "BUDGET_EXCLUDED"
	case r.Unknown > 0:
		r.Action = "UNKNOWN_NEEDS_GUARD"
	}
	return r, nil
}
