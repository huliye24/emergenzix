package strategy

import (
	"crypto/sha256"
	"encoding/hex"
	"reflect"
	"strings"
	"testing"
)

func KILFE01Fixture() []KILFE01Feature {
	return []KILFE01Feature{{"p", KILFE01Price}, {"q", KILFE01Price}, {"v", KILFE01Volume}, {"s", KILFE01Series}, {"d", KILFE01Dimensionless}, {"b", KILFE01Boolean}}
}
func KILFE01F(id string, t KILFE01Type) KILFE01Token { return KILFE01Token{Type: t, FeatureID: id} }
func KILFE01L(v string, t KILFE01Type) KILFE01Token  { return KILFE01Token{Type: t, Literal: v} }
func KILFE01O(op KILFE01Opcode, p int) KILFE01Token  { return KILFE01Token{Op: op, Param: p} }
func TestKILFE01HandCheckedRPN(t *testing.T) {
	f := KILFE01Fixture()
	p := KILFE01F("p", KILFE01Price)
	q := KILFE01F("q", KILFE01Price)
	expr := []KILFE01Token{p, q, KILFE01O(KILFE01Sub, 0), KILFE01O(KILFE01Lag, 3), KILFE01O(KILFE01TrailingMean, 4), KILFE01L("2", KILFE01Dimensionless), KILFE01O(KILFE01Mul, 0)}
	a, e := KILFE01Compile(KILFE01Version, f, expr)
	if e != nil || a.KILFE01Result() != (KILFE01StackItem{KILFE01Price, true, 6}) {
		t.Fatal(a, e)
	}
	expr = append(expr, p, KILFE01O(KILFE01Gt, 0))
	b, e := KILFE01Compile(KILFE01Version, f, expr)
	if e != nil || b.KILFE01Result() != (KILFE01StackItem{KILFE01Boolean, true, 6}) || a.KILFE01ID() == b.KILFE01ID() {
		t.Fatal(b, e)
	}
}
func TestKILFE01ExactIdentityReference(t *testing.T) {
	f := KILFE01Fixture()
	in := []KILFE01Token{KILFE01F("p", KILFE01Price)}
	a, e := KILFE01Compile(KILFE01Version, f, in)
	if e != nil {
		t.Fatal(e)
	}
	// Independently hand assemble length/version/token/typed feature and result.
	expected := []byte{0, 17}
	expected = append(expected, []byte("KILFE01/typed-RPN")...)
	expected = append(expected, 0, 2, 'v', '0', 0, 1, 0, 2, 1, 0, 1, 'p', 2, 1, 0, 0)
	h := sha256.Sum256(expected)
	if a.KILFE01ID() != "v0:"+hex.EncodeToString(h[:]) {
		t.Fatal(a.KILFE01ID())
	}
	b, e := KILFE01Compile(KILFE01Version, []KILFE01Feature{{"p", KILFE01Price}}, in)
	if e != nil || b.KILFE01ID() != a.KILFE01ID() {
		t.Fatal(b, e)
	}
	in[0].FeatureID = "q"
	ret := a.KILFE01Tokens()
	ret[0].FeatureID = "v"
	f[0].Type = KILFE01Volume
	if a.KILFE01Tokens()[0].FeatureID != "p" || a.KILFE01ID() != b.KILFE01ID() {
		t.Fatal("alias")
	}
	for _, v := range []string{"1", "1.0", "1e0"} {
		x, e := KILFE01Compile(KILFE01Version, nil, []KILFE01Token{KILFE01L(v, KILFE01Dimensionless)})
		y, e2 := KILFE01Compile(KILFE01Version, nil, []KILFE01Token{KILFE01L("1", KILFE01Dimensionless)})
		if e != nil || e2 != nil || x.KILFE01ID() != y.KILFE01ID() {
			t.Fatal(v, e, e2)
		}
	}
}
func TestKILFE01RejectedGrammar(t *testing.T) {
	f := KILFE01Fixture()
	p := KILFE01F("p", KILFE01Price)
	v := KILFE01F("v", KILFE01Volume)
	b := KILFE01F("b", KILFE01Boolean)
	cases := [][]KILFE01Token{
		{p, KILFE01O(KILFE01LagFuture, 1)}, {p, p, KILFE01O(KILFE01Mul, 0)}, {p, v, KILFE01O(KILFE01Add, 0)},
		{KILFE01L("invalid", KILFE01Boolean)}, {p, p, KILFE01O(KILFE01Add, 1)}, {b, b, KILFE01O(KILFE01Gt, 0)},
		{b, KILFE01O(KILFE01TrailingSum, 2)}, {p, KILFE01O(KILFE01Lag, 0)}, {p, KILFE01O(KILFE01Lag, -1)}, {p, KILFE01O(KILFE01Lag, 65)},
		{p, KILFE01O(KILFE01Lag, 64), KILFE01O(KILFE01TrailingMean, 2)},
		{p, KILFE01O(255, 0)}, {p, v}, {KILFE01O(KILFE01Add, 0)}, {KILFE01F("unknown", KILFE01Price)},
		{KILFE01F("v", KILFE01Price)}, {{Type: KILFE01Price, FeatureID: "p", Literal: "1"}}, {{Type: KILFE01Price, FeatureID: "p", Param: 1}},
		{p, {Type: KILFE01Price, Op: KILFE01Lag, Param: 1}}, {KILFE01L("NaN", KILFE01Dimensionless)},
		{KILFE01L("1e309", KILFE01Dimensionless)}, {KILFE01L("1e-400", KILFE01Dimensionless)},
		{KILFE01L("0x1p0", KILFE01Dimensionless)}, {KILFE01L(strings.Repeat("9", 65), KILFE01Dimensionless)},
		{KILFE01L("1", KILFE01Price), KILFE01O(KILFE01Lag, 1)},
	}
	for i, x := range cases {
		if got, e := KILFE01Compile(KILFE01Version, f, x); e == nil || got != nil {
			t.Fatal(i, x, got, e)
		}
	}
}
func TestKILFE01BoundaryAndIdentityDistinction(t *testing.T) {
	f := KILFE01Fixture()
	p := KILFE01F("p", KILFE01Price)
	q := KILFE01F("q", KILFE01Price)
	a, e := KILFE01Compile(KILFE01Version, f, []KILFE01Token{p, q, KILFE01O(KILFE01Div, 0)})
	if e != nil || a.KILFE01Result().Type != KILFE01Dimensionless {
		t.Fatal(a, e)
	}
	b, e := KILFE01Compile(KILFE01Version, f, []KILFE01Token{q, p, KILFE01O(KILFE01Div, 0)})
	if e != nil || b.KILFE01ID() == a.KILFE01ID() {
		t.Fatal(b, e)
	}
	tokens := []KILFE01Token{p}
	for i := 0; i < 63; i++ {
		tokens = append(tokens, KILFE01O(KILFE01Lag, 1))
	}
	before := append([]KILFE01Token(nil), tokens...)
	c, e := KILFE01Compile(KILFE01Version, f, tokens)
	if e != nil || c.KILFE01Result().Lookback != 63 || !reflect.DeepEqual(tokens, before) {
		t.Fatal(c, e)
	}
	if c, e = KILFE01Compile(KILFE01Version, f, append(tokens, KILFE01O(KILFE01Lag, 1))); e == nil || c != nil {
		t.Fatal(c, e)
	}
	if c, e = KILFE01Compile(KILFE01Version, f, []KILFE01Token{p, KILFE01O(KILFE01Lag, 64)}); e != nil || c.KILFE01Result().Lookback != 64 {
		t.Fatal(c, e)
	}
	if c, e = KILFE01Compile("v1", f, []KILFE01Token{p}); e == nil || c != nil {
		t.Fatal(c, e)
	}
	if c, e = KILFE01Compile(KILFE01Version, append(f, f[0]), []KILFE01Token{p}); e == nil || c != nil {
		t.Fatal(c, e)
	}
}
