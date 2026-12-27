package strategy

import (
	"strings"
	"testing"
)

func TestKRAEX05ParityCheckSuccess(t *testing.T) {
	r1 := &KRAEX05Receipt{Fees: 0.001, Funding: 0.0, LatencyMs: 5, SlippagePct: 0.002, FillOrdering: "round-trip", Timestamp: 1640995200, MarkData: 45000}
	r2 := &KRAEX05Receipt{Fees: 0.001, Funding: 0.0, LatencyMs: 5, SlippagePct: 0.002, FillOrdering: "round-trip", Timestamp: 1640995200, MarkData: 45000}
	if err := KRAEX05ParityCheck(r1, r2); err != nil {
		t.Fatalf("expected parity, got %v", err)
	}
}

func TestKRAEX05ParityCheckFeeMismatch(t *testing.T) {
	r1 := &KRAEX05Receipt{Fees: 0.001, Funding: 0.0, LatencyMs: 5, SlippagePct: 0.002, FillOrdering: "round-trip", Timestamp: 1640995200, MarkData: 45000}
	r2 := &KRAEX05Receipt{Fees: 0.002, Funding: 0.0, LatencyMs: 5, SlippagePct: 0.002, FillOrdering: "round-trip", Timestamp: 1640995200, MarkData: 45000}
	if err := KRAEX05ParityCheck(r1, r2); err == nil {
		t.Fatalf("expected fee mismatch error, got nil")
	} else if !strings.Contains(err.Error(), "fees mismatch") {
		t.Fatalf("unexpected error message %q", err.Error())
	}
}

func TestKRAEX05ParityCheckOrderingMismatch(t *testing.T) {
	r1 := &KRAEX05Receipt{Fees: 0.001, Funding: 0.0, LatencyMs: 5, SlippagePct: 0.002, FillOrdering: "per-side", Timestamp: 1640995200, MarkData: 45000}
	r2 := &KRAEX05Receipt{Fees: 0.001, Funding: 0.0, LatencyMs: 5, SlippagePct: 0.002, FillOrdering: "round-trip", Timestamp: 1640995200, MarkData: 45000}
	if err := KRAEX05ParityCheck(r1, r2); err == nil {
		t.Fatalf("expected ordering mismatch error, got nil")
	} else if !strings.Contains(err.Error(), "fill ordering mismatch") {
		t.Fatalf("unexpected error message %q", err.Error())
	}
}
