package strategy

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io"
	"math"
	"math/big"
	"sort"
	"strconv"
	"strings"
	"unicode/utf8"
)

const KILFE04Version = "kil-fe-mutation.v0"
const KILFE04MaxJSON = 16384
const KILFE04MaxEdits = 10
const KILFE04MaxEvidence = 10
const KILFE04MaxLookback = 64
const KILFE04MaxAbsConstant = 1e6

type KILFE04Parent struct{ ID, SHA256 string }
type KILFE04Hypothesis struct {
	Metric      string  `json:"metric"`
	Direction   string  `json:"direction"`
	MinDelta    float64 `json:"min_delta"`
	HorizonBars int     `json:"horizon_bars"`
	MinSamples  int     `json:"min_samples"`
}
type KILFE04Edit struct {
	ID       string   `json:"id"`
	TargetID string   `json:"target_id"`
	Kind     string   `json:"kind"`
	Unit     string   `json:"unit"`
	Operand  string   `json:"operand,omitempty"`
	Value    *float64 `json:"value,omitempty"`
	Lookback *int     `json:"lookback,omitempty"`
	Operator string   `json:"operator,omitempty"`
	Arity    *int     `json:"arity,omitempty"`
}
type KILFE04Proposal struct {
	Version      string            `json:"version"`
	ID           string            `json:"id"`
	ParentID     string            `json:"parent_id"`
	ParentSHA256 string            `json:"parent_sha256"`
	Hypothesis   KILFE04Hypothesis `json:"hypothesis"`
	EvidenceIDs  []string          `json:"evidence_ids"`
	Edits        []KILFE04Edit     `json:"edits"`
}
type KILFE04Result struct {
	Status, Reason, CanonicalSHA string
	Proposal                     *KILFE04Proposal
	ActualEvidenceVerified       bool // always false; structural review eligibility only
}

func KILFE04ID(s string) bool {
	if len(s) == 0 || len(s) > 64 || s == "unknown" || s == "none" {
		return false
	}
	for i, c := range []byte(s) {
		if c >= 'a' && c <= 'z' || c >= '0' && c <= '9' {
			continue
		}
		if i > 0 && (c == '_' || c == '-' || c == '.') {
			continue
		}
		return false
	}
	return true
}
func KILFE04SHA(s string) bool {
	if len(s) != 64 || s == strings.Repeat("0", 64) {
		return false
	}
	for _, c := range []byte(s) {
		if !(c >= '0' && c <= '9' || c >= 'a' && c <= 'f') {
			return false
		}
	}
	return true
}
func KILFE04Unit(s string) bool {
	return s == "series" || s == "price" || s == "volume" || s == "dimensionless" || s == "boolean"
}
func KILFE04Arity(op string) (int, bool) {
	// Current causal typed-expression vocabulary only. No forward opcode
	// or arbitrary operator/function names. Actual target/type combination
	// requires independently accepted FE01 validation before implementation.
	switch op {
	case "add", "sub", "mul", "div", "eq", "neq", "lt", "le", "gt", "ge":
		return 2, false
	case "lag", "trailing_sum", "trailing_mean":
		return 1, true
	default:
		return 0, false
	}
}

// Walk every nested object with exact JSON-decoded keys (including escapes).
// The standard Go struct decoder alone accepts duplicate keys and case aliases.
func KILFE04Walk(d *json.Decoder, depth int, count *int) bool {
	if depth > 8 || *count >= 1024 {
		return false
	}
	*count++
	token, e := d.Token()
	if e != nil || token == nil {
		return false
	} // null is never part of this schema
	delim, ok := token.(json.Delim)
	if !ok {
		return true
	}
	switch delim {
	case '{':
		seen := map[string]bool{}
		for d.More() {
			k, e := d.Token()
			key, ok := k.(string)
			*count++
			if e != nil || !ok || seen[key] || *count >= 1024 {
				return false
			}
			seen[key] = true
			if !KILFE04Walk(d, depth+1, count) {
				return false
			}
		}
		end, e := d.Token()
		return e == nil && end == json.Delim('}')
	case '[':
		for d.More() {
			if !KILFE04Walk(d, depth+1, count) {
				return false
			}
		}
		end, e := d.Token()
		return e == nil && end == json.Delim(']')
	default:
		return false
	}
}
func KILFE04ExactObject(raw []byte, fields ...string) (map[string]json.RawMessage, bool) {
	var m map[string]json.RawMessage
	if json.Unmarshal(raw, &m) != nil || m == nil || len(m) != len(fields) {
		return nil, false
	}
	for _, key := range fields {
		if _, ok := m[key]; !ok {
			return nil, false
		}
	}
	return m, true
}

// Bounds apply to the exact JSON decimal prior to binary64 conversion.
// Limit lexeme and exponent before rational parsing to bound allocation,
// including zero with an otherwise irrelevant huge exponent. The caller
// has already validated JSON syntax and excluded null and quoted values.
func kilFE04BoundedNumber(raw json.RawMessage, maxAbs int64) (float64, bool) {
	if len(raw) == 0 || len(raw) > 128 {
		return 0, false
	}
	s := string(raw)
	if i := strings.IndexAny(s, "eE"); i >= 0 {
		exp, e := strconv.Atoi(s[i+1:])
		if e != nil || exp < -400 || exp > 400 {
			return 0, false
		}
	}
	exact, ok := new(big.Rat).SetString(s)
	if !ok || new(big.Rat).Abs(exact).Cmp(new(big.Rat).SetInt64(maxAbs)) > 0 {
		return 0, false
	}
	v, e := strconv.ParseFloat(s, 64)
	if e != nil || math.IsNaN(v) || math.IsInf(v, 0) {
		return 0, false
	}
	if v == 0 {
		// JSON permits tiny decimal exponents. Do not silently turn a
		// nonzero mantissa into a zero edit through binary64 underflow.
		for _, c := range raw {
			if c == 'e' || c == 'E' {
				break
			}
			if c >= '1' && c <= '9' {
				return 0, false
			}
		}
		return 0, true // canonical signed zero
	}
	return v, true
}

// KILFE04DecodeProposal accepts the data-only strict JSON wire protocol.
// Falsifiability is a typed hypothesis (metric, direction, minimum delta,
// horizon and minimum support), not untrusted executable instructions or
// narrative claims. Caller must authenticate the frozen parent/evidence;
// no self-certified pass, model call, interpretation, execution or edit apply.
func KILFE04DecodeProposal(data []byte, parent KILFE04Parent) KILFE04Result {
	reject := func(reason string) KILFE04Result { return KILFE04Result{Status: "REJECTED", Reason: reason} }
	if len(data) == 0 || len(data) > KILFE04MaxJSON || !utf8.Valid(data) {
		return reject("INVALID_SIZE_OR_UTF8")
	}
	if !KILFE04ID(parent.ID) || !KILFE04SHA(parent.SHA256) {
		return reject("MISSING_FROZEN_PARENT")
	}
	d := json.NewDecoder(bytes.NewReader(data))
	d.UseNumber()
	count := 0
	if !KILFE04Walk(d, 0, &count) {
		return reject("MALFORMED_DUPLICATE_NULL_OR_LIMIT")
	}
	if _, e := d.Token(); e != io.EOF {
		return reject("TRAILING_JSON")
	}
	top, ok := KILFE04ExactObject(data, "version", "id", "parent_id", "parent_sha256", "hypothesis", "evidence_ids", "edits")
	if !ok {
		return reject("UNKNOWN_OR_MISSING_TOP_FIELD")
	}
	h, ok := KILFE04ExactObject(top["hypothesis"], "metric", "direction", "min_delta", "horizon_bars", "min_samples")
	if !ok {
		return reject("INVALID_HYPOTHESIS_SCHEMA")
	}
	var editRaw []json.RawMessage
	if json.Unmarshal(top["edits"], &editRaw) != nil || len(editRaw) == 0 || len(editRaw) > KILFE04MaxEdits {
		return reject("INVALID_EDIT_COUNT")
	}
	var p KILFE04Proposal
	if json.Unmarshal(data, &p) != nil {
		return reject("INVALID_TYPED_VALUE")
	}
	if p.Version != KILFE04Version || !KILFE04ID(p.ID) || p.ParentID != parent.ID || p.ParentSHA256 != parent.SHA256 {
		return reject("VERSION_ID_OR_PARENT_MISMATCH")
	}
	delta, ok := kilFE04BoundedNumber(h["min_delta"], KILFE04MaxAbsConstant)
	if !ok || delta <= 0 || p.Hypothesis.HorizonBars < 1 || p.Hypothesis.HorizonBars > KILFE04MaxLookback || p.Hypothesis.MinSamples < 2 || p.Hypothesis.MinSamples > 1_000_000 ||
		(p.Hypothesis.Direction != "increase" && p.Hypothesis.Direction != "decrease") {
		return reject("INVALID_FALSIFIABLE_HYPOTHESIS")
	}
	switch p.Hypothesis.Metric {
	case "rank_ic", "pearson_ic":
		if _, exactOK := kilFE04BoundedNumber(h["min_delta"], 2); !exactOK {
			return reject("METRIC_DELTA_OUT_OF_RANGE")
		}
	case "turnover_bps", "error_bps":
		if delta > KILFE04MaxAbsConstant {
			return reject("METRIC_DELTA_OUT_OF_RANGE")
		}
	default:
		return reject("METRIC_NOT_ALLOWLISTED")
	}
	p.Hypothesis.MinDelta = delta
	if len(p.EvidenceIDs) == 0 || len(p.EvidenceIDs) > KILFE04MaxEvidence {
		return reject("INVALID_EVIDENCE_COUNT")
	}
	ev := map[string]bool{}
	for _, id := range p.EvidenceIDs {
		if !KILFE04ID(id) || ev[id] {
			return reject("INVALID_OR_DUPLICATE_EVIDENCE_ID")
		}
		ev[id] = true
	}
	sort.Strings(p.EvidenceIDs)
	ids, targets := map[string]bool{}, map[string]bool{}
	for i, e := range p.Edits {
		if !KILFE04ID(e.ID) || !KILFE04ID(e.TargetID) || ids[e.ID] || targets[e.TargetID] || !KILFE04Unit(e.Unit) {
			return reject("INVALID_OR_CONFLICTING_EDIT_ID")
		}
		ids[e.ID] = true
		targets[e.TargetID] = true
		fields := []string{"id", "target_id", "kind", "unit"}
		switch e.Kind {
		case "replace_operand":
			fields = append(fields, "operand")
			if !KILFE04ID(e.Operand) {
				return reject("INVALID_OPERAND_ID")
			}
		case "replace_constant":
			fields = append(fields, "value")
			if e.Value == nil || e.Unit == "boolean" || e.Unit == "series" {
				return reject("INVALID_CONSTANT_TYPE")
			}
		case "change_lookback":
			fields = append(fields, "operator", "arity", "lookback")
			arity, window := KILFE04Arity(e.Operator)
			if !window || e.Arity == nil || *e.Arity != arity || e.Lookback == nil || *e.Lookback < 1 || *e.Lookback > KILFE04MaxLookback ||
				(e.Unit == "boolean" && e.Operator != "lag") {
				return reject("INVALID_CAUSAL_LOOKBACK")
			}
		case "insert_operator", "remove_operator":
			fields = append(fields, "operator", "arity")
			arity, window := KILFE04Arity(e.Operator)
			if arity == 0 || e.Arity == nil || *e.Arity != arity {
				return reject("OPERATOR_NOT_ALLOWLISTED_OR_ARITY")
			}
			// Unit is the declared edited node result; rule out impossible
			// output units before the later complete typed-expression check.
			if arity == 2 {
				cmp := e.Operator == "eq" || e.Operator == "neq" || e.Operator == "lt" || e.Operator == "le" || e.Operator == "gt" || e.Operator == "ge"
				if cmp != (e.Unit == "boolean") {
					return reject("OPERATOR_RESULT_UNIT_MISMATCH")
				}
			}
			if window {
				fields = append(fields, "lookback")
				if e.Lookback == nil || *e.Lookback < 1 || *e.Lookback > KILFE04MaxLookback ||
					(e.Unit == "boolean" && e.Operator != "lag") {
					return reject("INVALID_CAUSAL_LOOKBACK")
				}
			}
		default:
			return reject("EDIT_KIND_NOT_ALLOWLISTED")
		}
		m, ok := KILFE04ExactObject(editRaw[i], fields...)
		if !ok {
			return reject("UNKNOWN_MISSING_OR_CONFLICTING_EDIT_FIELD")
		}
		if e.Kind == "replace_constant" {
			v, ok := kilFE04BoundedNumber(m["value"], KILFE04MaxAbsConstant)
			if !ok || math.Abs(v) > KILFE04MaxAbsConstant {
				return reject("CONSTANT_OUT_OF_RANGE")
			}
			p.Edits[i].Value = &v
		}
	}
	wire, e := json.Marshal(p)
	if e != nil {
		return reject("CANONICAL_ENCODING_FAILED")
	}
	hash := sha256.Sum256(wire)
	return KILFE04Result{Status: "ACCEPTED_FOR_REVIEW", Reason: "STRUCTURAL_ONLY_PARENT_AND_EVIDENCE_AUTHENTICATION_REQUIRED", CanonicalSHA: hex.EncodeToString(hash[:]), Proposal: &p}
}
