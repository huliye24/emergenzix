package strategy

import (
	"strings"
	"testing"
)

func TestParityCheckSuccess(t *testing.T) {
	r1 := &Receipt{Fees: 0.001, Funding: 0.0, LatencyMs: 5, SlippagePct: 0.002, FillOrdering: "round-trip", Timestamp: 1640995200, MarkData: 45000}
	r2 := &Receipt{Fees: 0.001, Funding: 0.0, LatencyMs: 5, SlippagePct: 0.002, FillOrdering: "round-trip", Timestamp: 1640995200, MarkData: 45000}
	if err := ParityCheck(r1, r2); err != nil {
		t.Fatalf("expected parity, got %v", err)
	}
}

func TestParityCheckFeeMismatch(t *testing.T) {
	r1 := &Receipt{Fees: 0.001, Funding: 0.0, LatencyMs: 5, SlippagePct: 0.002, FillOrdering: "round-trip", Timestamp: 1640995200, MarkData: 45000}
	r2 := &Receipt{Fees: 0.002, Funding: 0.0, LatencyMs: 5, SlippagePct: 0.002, FillOrdering: "round-trip", Timestamp: 1640995200, MarkData: 45000}
	if err := ParityCheck(r1, r2); err == nil {
		t.Fatalf("expected fee mismatch error, got nil")
	} else if !strings.Contains(err.Error(), "fees mismatch") {
		t.Fatalf("unexpected error message %q", err.Error())
	}
}

func TestParityCheckOrderingMismatch(t *testing.T) {
	r1 := &Receipt{Fees: 0.001, Funding: 0.0, LatencyMs: 5, SlippagePct: 0.002, FillOrdering: "per-side", Timestamp: 1640995200, MarkData: 45000}
	r2 := &Receipt{Fees: 0.001, Funding: 0.0, LatencyMs: 5, SlippagePct: 0.002, FillOrdering: "round-trip", Timestamp: 1640995200, MarkData: 45000}
	if err := ParityCheck(r1, r2); err == nil {
		t.Fatalf("expected ordering mismatch error, got nil")
	} else if !strings.Contains(err.Error(), "fill ordering mismatch") {
		t.Fatalf("unexpected error message %q", err.Error())
	}
}
