package strategy

import (
	"math"
	"testing"
)

func KILFE11kilfe11Node(id string, order int, deps []string, types, units []string, val float64, tEvent, tAvail int64) KILFE11Node {
	return KILFE11Node{ID: id, Order: order, ExpressionHash: "expr-hash", Opcode: "op", Inputs: deps,
		InputTypes: types, InputUnits: units, OutputType: "num", OutputUnit: "price", OutputValue: val,
		EventTime: tEvent, AvailableTime: tAvail}
}

func TestKILFE11TraceRollingAndFingerprint(t *testing.T) {
	n1 := KILFE11kilfe11Node("x", 1, nil, nil, nil, 10, 100, 101)
	n2 := KILFE11kilfe11Node("roll", 2, []string{"x"}, []string{"num"}, []string{"price"}, 11, 110, 111)
	nodes := []KILFE11Node{n1, n2}
	before := append([]KILFE11Node(nil), nodes...)
	tr, err := KILFE11BuildTrace("expr-hash", 200, nodes, 10)
	if err != nil || tr.Status != KILFE11StatusOK || len(tr.Records) != 2 || tr.Fingerprint == "" {
		t.Fatalf("trace failed: %+v err=%v", tr, err)
	}
	tr2, _ := KILFE11BuildTrace("expr-hash", 200, nodes, 10)
	if tr2.Fingerprint != tr.Fingerprint {
		t.Fatal("fingerprint not deterministic")
	}
	if nodes[0].OutputValue != before[0].OutputValue || nodes[1].Inputs[0] != "x" {
		t.Fatal("input mutated")
	}
}

func TestKILFE11MissingValuesAndUnitTimeMismatch(t *testing.T) {
	n1 := KILFE11kilfe11Node("x", 1, nil, nil, nil, 10, 100, 101)
	n1.MissingReason = "no_bar"
	n2 := KILFE11kilfe11Node("y", 2, []string{"x"}, []string{"num"}, []string{"price"}, 1, 110, 111)
	tr, err := KILFE11BuildTrace("expr-hash", 200, []KILFE11Node{n1, n2}, 10)
	if err != nil || tr.Status != KILFE11StatusUnknown || !tr.Records[1].Missing {
		t.Fatalf("missing propagation wrong: %+v err=%v", tr, err)
	}
	badUnit := []KILFE11Node{KILFE11kilfe11Node("x", 1, nil, nil, nil, 10, 100, 101),
		KILFE11kilfe11Node("y", 2, []string{"x"}, []string{"num"}, []string{"volume"}, 1, 110, 111)}
	if _, err := KILFE11BuildTrace("expr-hash", 200, badUnit, 10); err == nil {
		t.Fatal("unit mismatch must reject")
	}
	futureInput := []KILFE11Node{KILFE11kilfe11Node("x", 1, nil, nil, nil, 10, 120, 121),
		KILFE11kilfe11Node("y", 2, []string{"x"}, []string{"num"}, []string{"price"}, 1, 110, 111)}
	if _, err := KILFE11BuildTrace("expr-hash", 200, futureInput, 10); err == nil {
		t.Fatal("future input must reject")
	}
	if _, err := KILFE11BuildTrace("expr-hash", 200, futureInput, 1); err == nil {
		t.Fatal("bounded trace count must reject")
	}
}

func TestKILFE11TokenConflictsAndInvalidOutput(t *testing.T) {
	n1 := KILFE11kilfe11Node("x", 1, nil, nil, nil, 10, 100, 101)
	n2 := KILFE11kilfe11Node("x", 2, nil, nil, nil, 10, 100, 101)
	if _, err := KILFE11BuildTrace("expr-hash", 200, []KILFE11Node{n1, n2}, 10); err == nil {
		t.Fatal("duplicate token ID must reject")
	}
	bad := KILFE11kilfe11Node("z", 1, nil, nil, nil, 1, 100, 101)
	bad.OutputValue = math.NaN()
	if _, err := KILFE11BuildTrace("expr-hash", 200, []KILFE11Node{bad}, 10); err == nil {
		t.Fatal("non-finite output without missing reason must reject")
	}
}
