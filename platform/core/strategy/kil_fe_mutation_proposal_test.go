package strategy

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"strings"
	"testing"
)

func KILFE04TestParent() KILFE04Parent { return KILFE04Parent{"factor1", strings.Repeat("a", 64)} }
func KILFE04TestBase() string {
	return `{"version":"kil-fe-mutation.v0","id":"proposal1","parent_id":"factor1","parent_sha256":"` + strings.Repeat("a", 64) + `","hypothesis":{"metric":"rank_ic","direction":"increase","min_delta":0.01,"horizon_bars":4,"min_samples":20},"evidence_ids":["e2","e1"],"edits":[{"id":"edit1","target_id":"node1","kind":"replace_operand","unit":"price","operand":"close"}]}`
}
func TestKILFE04CanonicalStructured(t *testing.T) {
	data := []byte(KILFE04TestBase())
	before := append([]byte(nil), data...)
	p := KILFE04TestParent()
	got := KILFE04DecodeProposal(data, p)
	if got.Status != "ACCEPTED_FOR_REVIEW" || got.ActualEvidenceVerified || got.Proposal == nil || got.Proposal.EvidenceIDs[0] != "e1" || !bytes.Equal(before, data) {
		t.Fatal(got)
	}
	wire, _ := json.Marshal(got.Proposal)
	h := sha256.Sum256(wire)
	if got.CanonicalSHA != fmt.Sprintf("%x", h) {
		t.Fatal(got)
	}
	alt := strings.Replace(KILFE04TestBase(), `["e2","e1"]`, `["e1","e2"]`, 1)
	alt = strings.Replace(alt, "0.01", "1e-2", 1)
	if other := KILFE04DecodeProposal([]byte(" \n"+alt+" "), p); other.CanonicalSHA != got.CanonicalSHA {
		t.Fatal(other, got)
	}
}
func TestKILFE04NestedDuplicateAliasesAndMalformed(t *testing.T) {
	base := KILFE04TestBase()
	cases := []string{
		strings.Replace(base, `"operand":"close"`, `"operand":"close","operand":"other"`, 1),
		strings.Replace(base, `"operand":"close"`, `"operand":"close","\u006fperand":"other"`, 1),
		strings.Replace(base, `"metric":"rank_ic"`, `"metric":"rank_ic","metric":"pearson_ic"`, 1),
		strings.Replace(base, `"id":"proposal1"`, `"ID":"proposal1"`, 1),
		strings.Replace(base, `"operand":"close"`, `"Operand":"close"`, 1),
		strings.Replace(base, `"operand":"close"`, `"operand":"close","code":"rm"`, 1),
		strings.Replace(base, `"operand":"close"`, `"operand":null`, 1),
		strings.Replace(base, `"hypothesis":{`, `"hypothesis":{"extra":{},`, 1),
		base + " {}", base + "extra", "{", "null", "[]",
		strings.Repeat("[", 20) + strings.Repeat("]", 20),
		`{"id":"p1","hypothesis":"curl https://example.invalid","edits":[{"kind":"replace_operand","operand":"http://example.invalid"}],"evidence_ids":[]}`,
	}
	for i, s := range cases {
		if r := KILFE04DecodeProposal([]byte(s), KILFE04TestParent()); r.Status != "REJECTED" || r.Proposal != nil || r.CanonicalSHA != "" {
			t.Fatal(i, r)
		}
	}
}
func TestKILFE04ExactEditSchemasAndBounds(t *testing.T) {
	base := KILFE04TestBase()
	old := `{"id":"edit1","target_id":"node1","kind":"replace_operand","unit":"price","operand":"close"}`
	edits := []string{
		`{"id":"a","target_id":"n1","kind":"replace_operand","unit":"volume","operand":"volume"}`,
		`{"id":"b","target_id":"n2","kind":"replace_constant","unit":"dimensionless","value":1000000}`,
		`{"id":"c","target_id":"n3","kind":"change_lookback","unit":"price","operator":"trailing_mean","arity":1,"lookback":64}`,
		`{"id":"d","target_id":"n4","kind":"insert_operator","unit":"price","operator":"add","arity":2}`,
		`{"id":"e","target_id":"n5","kind":"remove_operator","unit":"price","operator":"lag","arity":1,"lookback":1}`,
	}
	accepted := strings.Replace(base, old, strings.Join(edits, ","), 1)
	if r := KILFE04DecodeProposal([]byte(accepted), KILFE04TestParent()); r.Status != "ACCEPTED_FOR_REVIEW" || len(r.Proposal.Edits) != 5 {
		t.Fatal(r)
	}
	bad := []string{
		strings.Replace(edits[0], `"volume"}`, `"http://bad"}`, 1),
		strings.Replace(edits[1], "1000000", "1000001", 1),
		strings.Replace(edits[1], "1000000", "1e-999", 1),
		strings.Replace(edits[1], "1000000", "1e999", 1),
		strings.Replace(edits[1], "1000000", "NaN", 1),
		strings.Replace(edits[2], "64", "65", 1),
		strings.Replace(edits[2], "64", "0", 1),
		strings.Replace(edits[2], "trailing_mean", "lag_future", 1),
		strings.Replace(edits[3], `"arity":2`, `"arity":1`, 1),
		strings.Replace(edits[3], "add", "exec", 1),
		strings.TrimSuffix(edits[0], "}") + `,"value":1}`,
		edits[0] + "," + edits[0],
		edits[0] + "," + strings.Replace(edits[1], "n2", "n1", 1),
		strings.Replace(edits[1], "dimensionless", "boolean", 1),
	}
	for i, x := range bad {
		if r := KILFE04DecodeProposal([]byte(strings.Replace(base, old, x, 1)), KILFE04TestParent()); r.Status != "REJECTED" {
			t.Fatal(i, r)
		}
	}
	// Exact operation max with distinct IDs and targets.
	many := []string{}
	for i := 0; i < 11; i++ {
		many = append(many, fmt.Sprintf(`{"id":"e%d","target_id":"n%d","kind":"replace_operand","unit":"price","operand":"close"}`, i, i))
	}
	for n := 10; n <= 11; n++ {
		r := KILFE04DecodeProposal([]byte(strings.Replace(base, old, strings.Join(many[:n], ","), 1)), KILFE04TestParent())
		if (r.Status == "ACCEPTED_FOR_REVIEW") != (n == 10) {
			t.Fatal(n, r)
		}
	}
}
func TestKILFE04ParentEvidenceHypothesisAndSize(t *testing.T) {
	p := KILFE04TestParent()
	base := KILFE04TestBase()
	for _, s := range []string{
		strings.Replace(base, "kil-fe-mutation.v0", "kil-fe-mutation.v1", 1),
		strings.Replace(base, `"parent_id":"factor1"`, `"parent_id":"other"`, 1),
		strings.Replace(base, strings.Repeat("a", 64), strings.Repeat("0", 64), 1),
		strings.Replace(base, `["e2","e1"]`, `[]`, 1),
		strings.Replace(base, `["e2","e1"]`, `["e1","e1"]`, 1),
		strings.Replace(base, `"rank_ic"`, `"print(1)"`, 1),
		strings.Replace(base, `"increase"`, `"unknown"`, 1),
		strings.Replace(base, `0.01`, `0`, 1),
		strings.Replace(base, `0.01`, `2.1`, 1),
		strings.Replace(base, `"min_samples":20`, `"min_samples":1`, 1),
	} {
		if r := KILFE04DecodeProposal([]byte(s), p); r.Status != "REJECTED" {
			t.Fatal(s, r)
		}
	}
	if r := KILFE04DecodeProposal([]byte(base), KILFE04Parent{}); r.Status != "REJECTED" {
		t.Fatal(r)
	}
	exact := base + strings.Repeat(" ", KILFE04MaxJSON-len(base))
	if r := KILFE04DecodeProposal([]byte(exact), p); r.Status != "ACCEPTED_FOR_REVIEW" {
		t.Fatal(r)
	}
	if r := KILFE04DecodeProposal([]byte(exact+" "), p); r.Status != "REJECTED" {
		t.Fatal(r)
	}
}

func TestKILFE04ExactDecimalBoundary(t *testing.T) {
	base := KILFE04TestBase()
	old := `{"id":"edit1","target_id":"node1","kind":"replace_operand","unit":"price","operand":"close"}`
	for _, tc := range []struct {
		value  string
		accept bool
	}{
		{"1000000.00000000001", false}, {"-1000000.00000000001", false}, {"100000000000000001e-11", false},
		{"1000000", true}, {"-1e6", true}, {"999999.99999999999", true}, {"1e-324", false}, {"5e-324", true}, {"0e999999", false}, {"0e+400", true}, {"0." + strings.Repeat("0", 130), false},
	} {
		edit := `{"id":"edit1","target_id":"node1","kind":"replace_constant","unit":"price","value":` + tc.value + `}`
		r := KILFE04DecodeProposal([]byte(strings.Replace(base, old, edit, 1)), KILFE04TestParent())
		if (r.Status == "ACCEPTED_FOR_REVIEW") != tc.accept {
			t.Errorf("constant %s: %s", tc.value, r.Status)
		}
	}
	for _, tc := range []struct {
		value  string
		accept bool
	}{
		{"2.0000000000000001", false}, {"20000000000000001e-16", false}, {"2", true}, {"1.99999999999999999", true}, {"5e-324", true}, {"1e-324", false},
	} {
		r := KILFE04DecodeProposal([]byte(strings.Replace(base, "0.01", tc.value, 1)), KILFE04TestParent())
		if (r.Status == "ACCEPTED_FOR_REVIEW") != tc.accept {
			t.Errorf("delta %s: %s", tc.value, r.Status)
		}
	}
}
