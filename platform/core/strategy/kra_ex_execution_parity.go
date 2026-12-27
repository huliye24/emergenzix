package strategy

import "fmt"

// Receipt represents a frozen market execution snapshot used for parity checks.
// All monetary values are expressed in the same unit (e.g., USD) and all
// percentages are fractional (e.g., 0.01 for 1%).
// The struct intentionally omits fields that are irrelevant for parity
// verification and focuses on the core assumptions required by the task.
// Future extensions can embed additional metadata.
// Example usage:
//  r1 := &Receipt{Fees:0.001, Funding:0.0, LatencyMs:10, SlippagePct:0.002, FillOrdering:"round-trip", Timestamp:1640995200, MarkData:45000}
//  r2 := &Receipt{…}
//  err := ParityCheck(r1, r2)
//  if err != nil {
//      // parity differs
//  }

type KRAEX05Receipt struct {
	Fees         float64
	Funding      float64
	LatencyMs    int64
	SlippagePct  float64
	FillOrdering string
	Timestamp    int64
	MarkData     float64
}

// ParityCheck verifies that two receipts were generated under identical
// execution assumptions. It reports mismatches as an error.
func KRAEX05ParityCheck(r1, r2 *KRAEX05Receipt) error {
	if r1 == nil || r2 == nil {
		return fmt.Errorf("nil receipt provided")
	}
	if r1.Fees != r2.Fees {
		return fmt.Errorf("fees mismatch: %.6f vs %.6f", r1.Fees, r2.Fees)
	}
	if r1.Funding != r2.Funding {
		return fmt.Errorf("funding mismatch: %.6f vs %.6f", r1.Funding, r2.Funding)
	}
	if r1.LatencyMs != r2.LatencyMs {
		return fmt.Errorf("latency mismatch: %d vs %d", r1.LatencyMs, r2.LatencyMs)
	}
	if r1.SlippagePct != r2.SlippagePct {
		return fmt.Errorf("slippage mismatch: %.4f vs %.4f", r1.SlippagePct, r2.SlippagePct)
	}
	if r1.FillOrdering != r2.FillOrdering {
		return fmt.Errorf("fill ordering mismatch: %s vs %s", r1.FillOrdering, r2.FillOrdering)
	}
	if r1.Timestamp != r2.Timestamp {
		return fmt.Errorf("timestamp mismatch: %d vs %d", r1.Timestamp, r2.Timestamp)
	}
	if r1.MarkData != r2.MarkData {
		return fmt.Errorf("mark data mismatch: %.6f vs %.6f", r1.MarkData, r2.MarkData)
	}
	return nil
}
