package strategy

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
)

const KILPRN03MaxCases = 64
const KILPRN03Scope = "SYNTHETIC_REFERENCE_MATRIX_NOT_UNIT_ALGEBRA"

type KILPRN03Descriptor struct {
	Asset, Quote, Venue, Kind, Unit, Mark string
	EventAt, AvailableAt, Cadence         int64
}
type KILPRN03Case struct {
	ID, Operation, Declaration  string
	Left, Right                 KILPRN03Descriptor
	Cutoff                      int64
	Expected, Reason, Economics string
}
type KILPRN03Observation struct {
	CaseID, CaseSHA, Decision, Reason string
}
type KILPRN03Row struct {
	Fixture                               KILPRN03Case
	CaseSHA, Decision, Reason, Comparison string
	Observed                              bool
}
type KILPRN03Report struct {
	Scope                                                                    string
	Expected, Observed, Match, Mismatch, Unknown, FalsePrune, FalseAdmission int
	Rows                                                                     []KILPRN03Row
	ActualVerified                                                           bool
}

func KILPRN03CaseSHA(c KILPRN03Case) string {
	// Only fixed fixture identities can be hashed. Bound every caller string
	// before equality comparisons or allocation for canonical encoding.
	if !KILPRN03CaseIDOK(c.ID) {
		return ""
	}
	for _, v := range []string{c.Operation, c.Declaration, c.Expected, c.Reason, c.Economics, c.Left.Asset, c.Left.Quote, c.Left.Venue, c.Left.Kind, c.Left.Unit, c.Left.Mark, c.Right.Asset, c.Right.Quote, c.Right.Venue, c.Right.Kind, c.Right.Unit, c.Right.Mark} {
		if !KILPRN03Token(v) {
			return ""
		}
	}
	found := false
	for _, v := range KILPRN03Cases() {
		if c == v {
			found = true
			break
		}
	}
	if !found {
		return ""
	}
	b, _ := json.Marshal(c)
	h := sha256.Sum256(append([]byte("KILPRN03/reference/v1\x00"), b...))
	return hex.EncodeToString(h[:])
}

// KILPRN03Cases returns independent fresh fixture values, not an arithmetic
// evaluator. Rules are explicitly declared synthetic expectations, not
// inferred market suitability or source verification.
func KILPRN03Cases() []KILPRN03Case {
	p := KILPRN03Descriptor{"BTC", "USD", "V", "PRICE", "USD_PER_BTC", "SPOT", 100, 101, 0}
	q := p
	q.Quote = "EUR"
	q.Unit = "EUR_PER_BTC"
	eth := p
	eth.Asset = "ETH"
	eth.Unit = "USD_PER_ETH"
	stock := p
	stock.Kind = "VOLUME_STOCK"
	stock.Unit = "BTC"
	stock.Mark = "BALANCE"
	flow := stock
	flow.Kind = "VOLUME_FLOW"
	flow.Unit = "BTC_PER_SLOT"
	flow.Cadence = 10
	contract := stock
	contract.Kind = "CONTRACT_QUANTITY"
	contract.Unit = "CONTRACT_LOTS"
	mark := p
	mark.Mark = "MARK"
	index := p
	index.Mark = "INDEX"
	ret := p
	ret.Kind = "RETURN"
	ret.Unit = "DIMENSIONLESS"
	ret.Quote = "NONE"
	ret.Mark = "RETURN"
	f := ret
	f.Kind = "FUNDING"
	f.Mark = "FUNDING"
	f.Cadence = 28800
	f2 := f
	f2.Cadence = 3600
	settle := p
	settle.Kind = "SETTLEMENT"
	settle.Unit = "USD"
	settle.Mark = "CASH"
	late := p
	late.AvailableAt = 111
	return []KILPRN03Case{
		{"same_price_add", "ADD", "SAME_DESCRIPTOR", p, p, 110, "PROVEN_VALID", "SAME_IDENTITY_DIMENSION", "UNTESTED"},
		{"currency_mismatch", "ADD", "NO_CONVERSION", p, q, 110, "PROVEN_INVALID", "QUOTE_MISMATCH", "NOT_APPLICABLE"},
		{"asset_mismatch", "ADD", "NO_NORMALIZATION", p, eth, 110, "PROVEN_INVALID", "ASSET_UNIT_MISMATCH", "NOT_APPLICABLE"},
		{"price_volume", "ADD", "NO_TRANSFORM", p, flow, 110, "PROVEN_INVALID", "DIMENSION_MISMATCH", "NOT_APPLICABLE"},
		{"stock_flow", "SUB", "NO_INTERVAL_CONVERSION", stock, flow, 110, "PROVEN_INVALID", "STOCK_FLOW_MISMATCH", "NOT_APPLICABLE"},
		{"base_contract", "ADD", "NO_CONTRACT_CONVERSION", stock, contract, 110, "PROVEN_INVALID", "BASE_CONTRACT_MISMATCH", "NOT_APPLICABLE"},
		{"mark_index_declared", "SUB", "EXPLICIT_MARK_INDEX_COMPARISON", mark, index, 110, "PROVEN_VALID", "DECLARED_COMPARISON", "UNTESTED"},
		{"mark_index_undeclared", "SUB", "NO_COMPARISON_DECLARATION", mark, index, 110, "UNKNOWN", "COMPARISON_GUARD", "UNTESTED"},
		{"normalized_price", "NORMALIZED_DIFFERENCE", "SAME_PRICE_POSITIVE_DENOMINATOR", p, p, 110, "PROVEN_VALID", "DECLARED_NORMALIZATION", "UNTESTED"},
		{"normalized_guard", "NORMALIZED_DIFFERENCE", "DENOMINATOR_UNPROVEN", p, p, 110, "UNKNOWN", "DOMAIN_GUARD", "UNTESTED"},
		{"funding_cadence", "ADD", "NO_CADENCE_CONVERSION", f, f2, 110, "PROVEN_INVALID", "CADENCE_MISMATCH", "NOT_APPLICABLE"},
		{"settlement_price", "ADD", "NO_CONVERSION", settle, p, 110, "PROVEN_INVALID", "SETTLEMENT_PRICE_MISMATCH", "NOT_APPLICABLE"},
		{"dimensionless_novel", "PRODUCT", "UNEXPLORED_DIMENSIONLESS_HYPOTHESIS", ret, ret, 110, "PROVEN_VALID", "DIMENSIONLESS_ADMISSIBLE", "ECONOMICALLY_UNTESTED"},
		{"future_receipt", "ADD", "SAME_DESCRIPTOR", p, late, 110, "UNKNOWN", "UNAVAILABLE_AT_CUTOFF", "UNTESTED"},
	}
}
func KILPRN03CaseIDOK(s string) bool {
	if len(s) == 0 || len(s) > 64 {
		return false
	}
	for _, c := range s {
		if !(c >= 'a' && c <= 'z' || c >= '0' && c <= '9' || c == '_') {
			return false
		}
	}
	return true
}
func KILPRN03SHAOK(s string) bool {
	if len(s) != 64 {
		return false
	}
	b, e := hex.DecodeString(s)
	return e == nil && hex.EncodeToString(b) == s
}
func KILPRN03Token(s string) bool {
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
func KILPRN03Evaluate(supplied []KILPRN03Observation) (KILPRN03Report, error) {
	fail := func() (KILPRN03Report, error) {
		return KILPRN03Report{}, fmt.Errorf("INVALID synthetic matrix receipt")
	}
	cases := KILPRN03Cases()
	if len(supplied) > len(cases) || len(cases) > KILPRN03MaxCases {
		return fail()
	}
	byID := map[string]KILPRN03Case{}
	for _, c := range cases {
		byID[c.ID] = c
	}
	by := map[string]KILPRN03Observation{}
	for _, s := range supplied {
		if !KILPRN03CaseIDOK(s.CaseID) || !KILPRN03SHAOK(s.CaseSHA) || !KILPRN03Token(s.Reason) {
			return fail()
		}
		c, ok := byID[s.CaseID]
		if !ok || s.CaseSHA != KILPRN03CaseSHA(c) || !KILPRN03Token(s.Reason) {
			return fail()
		}
		if _, ok := by[s.CaseID]; ok {
			return fail()
		}
		switch s.Decision {
		case "PROVEN_VALID", "PROVEN_INVALID", "UNKNOWN":
		default:
			return fail()
		}
		by[s.CaseID] = s
	}
	r := KILPRN03Report{Scope: KILPRN03Scope, Expected: len(cases), Observed: len(by)}
	for _, c := range cases {
		row := KILPRN03Row{Fixture: c, CaseSHA: KILPRN03CaseSHA(c), Decision: "UNKNOWN", Reason: "MISSING_RECEIPT", Comparison: "UNKNOWN"}
		if s, ok := by[c.ID]; ok {
			row.Observed = true
			row.Decision = s.Decision
			row.Reason = s.Reason
			if s.Decision == c.Expected && s.Reason == c.Reason {
				row.Comparison = "MATCH"
				r.Match++
			} else {
				row.Comparison = "MISMATCH"
				r.Mismatch++
			}
			if c.Expected != "PROVEN_INVALID" && s.Decision == "PROVEN_INVALID" {
				r.FalsePrune++
			}
			if c.Expected != "PROVEN_VALID" && s.Decision == "PROVEN_VALID" {
				r.FalseAdmission++
			}
		}
		if row.Decision == "UNKNOWN" {
			r.Unknown++
		}
		r.Rows = append(r.Rows, row)
	}
	return r, nil
}
