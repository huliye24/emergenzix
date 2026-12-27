package strategy

import (
	"reflect"
	"testing"
)

func TestKILDSL04ParseLiteralNum(t *testing.T) {
	expr, err := KILDSL04ParseFormula("123")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	num, ok := expr.(KILDSL04LiteralNum)
	if !ok {
		t.Fatalf("expected LiteralNum, got %T", expr)
	}
	if num.Value != 123 {
		t.Fatalf("expected 123, got %v", num.Value)
	}
}

func TestKILDSL04ParseDuration(t *testing.T) {
	expr, err := KILDSL04ParseFormula("15m")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	dur, ok := expr.(KILDSL04LiteralDur)
	if !ok {
		t.Fatalf("expected LiteralDur, got %T", expr)
	}
	if dur.Value != "15m" {
		t.Fatalf("expected '15m', got %s", dur.Value)
	}
}

func TestKILDSL04ParseFunction(t *testing.T) {
	expr, err := KILDSL04ParseFormula("sum(1,2)")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	fc, ok := expr.(KILDSL04FuncCall)
	if !ok {
		t.Fatalf("expected FuncCall, got %T", expr)
	}
	if fc.Name != "sum" || len(fc.Args) != 2 {
		t.Fatalf("unexpected function call %+v", fc)
	}
}

func TestKILDSL04CanonicalWhitespaceOmission(t *testing.T) {
	num, _ := KILDSL04ParseFormula(" sum ( 1 , 2 ) ")
	canonical := KILDSL04Canonical(num)
	if canonical != "sum(1,2)" {
		t.Fatalf("expected canonical 'sum(1,2)', got %s", canonical)
	}
}

func TestKILDSL04UnknownFunction(t *testing.T) {
	_, err := KILDSL04ParseFormula("foo(1)")
	if err == nil {
		t.Fatalf("expected error for unknown function")
	}
}

func TestKILDSL04DepthLimit(t *testing.T) {
	// create nesting depth 11
	expr := "1"
	for i := 0; i < 11; i++ {
		expr = "sum(" + expr + ")"
	}
	_, err := KILDSL04ParseFormula(expr)
	if err == nil {
		t.Fatalf("expected depth exceeded error")
	}
}

func TestKILDSL04Roundtrip(t *testing.T) {
	expr, err := KILDSL04ParseFormula("sum(1, mul(2,3))")
	if err != nil {
		t.Fatalf("parse error: %v", err)
	}
	canon := KILDSL04Canonical(expr)
	expr2, err := KILDSL04ParseFormula(canon)
	if err != nil {
		t.Fatalf("parse canonical error: %v", err)
	}
	if !reflect.DeepEqual(expr, expr2) {
		t.Fatalf("roundtrip mismatch: %v vs %v", expr, expr2)
	}
}

func TestKILDSL04InvalidSyntax(t *testing.T) {
	_, err := KILDSL04ParseFormula("sum(1,2")
	if err == nil {
		t.Fatalf("expected syntax error for missing parenthesis")
	}
}

func TestKILDSL04InvalidUnit(t *testing.T) {
	_, err := KILDSL04ParseFormula("5x")
	if err == nil {
		t.Fatalf("expected syntax error for invalid unit")
	}
}

func TestKILDSL04SemicolonInjection(t *testing.T) {
	_, err := KILDSL04ParseFormula("1;2")
	if err == nil {
		t.Fatalf("expected error for semicolon injection")
	}
}
