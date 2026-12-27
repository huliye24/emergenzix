package historical

import (
	"math"
	"testing"
)

func TestKILDAPDA04ComputeReportBasic(t *testing.T) {
	receipts := []KILDAPDA04Receipt{
		{Source: "src1", BatchID: "b1", Quantity: 10, Currency: "USD", Cost: 100},
		{Source: "src2", BatchID: "b1", Quantity: 20, Currency: "USD", Cost: 200},
	}
	assets := []KILDAPDA04Asset{
		{ID: "a1", Grade: "S", Accepted: true, ValidationStatus: "validated"},
		{ID: "a2", Grade: "A", Accepted: false, ValidationStatus: "validated"},
		{ID: "a3", Grade: "B", Accepted: true, ValidationStatus: "validated"},
		{ID: "a4", Grade: "X", Accepted: false, ValidationStatus: "invalid"},
	}
	rpt, err := KILDAPDA04ComputeReport(receipts, assets)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if rpt.BatchID != "b1" || rpt.TotalQuantity != 30 || rpt.TotalCost != 300 || rpt.Currency != "USD" {
		t.Errorf("wrong totals: %+v", rpt)
	}
	if rpt.CandidateCount != 4 {
		t.Errorf("candidate count expected 4 got %d", rpt.CandidateCount)
	}
	if rpt.AcceptedCount != 2 {
		t.Errorf("accepted count expected 2 got %d", rpt.AcceptedCount)
	}
	if rpt.InvalidCount != 1 {
		t.Errorf("invalid count expected 1 got %d", rpt.InvalidCount)
	}
	if got, want := rpt.GradeBreakdown["S"], 1; got != want {
		t.Errorf("grade S expected %d got %d", want, got)
	}
	if got, want := rpt.GradeBreakdown["A"], 1; got != want {
		t.Errorf("grade A expected %d got %d", want, got)
	}
	if got, want := rpt.GradeBreakdown["B"], 1; got != want {
		t.Errorf("grade B expected %d got %d", want, got)
	}
	if got, want := rpt.GradeBreakdown["UNKNOWN"], 1; got != want {
		t.Errorf("grade UNKNOWN expected %d got %d", want, got)
	}
}

func TestKILDAPDA04ComputeReportDuplicateReceipts(t *testing.T) {
	receipts := []KILDAPDA04Receipt{
		{Source: "src1", BatchID: "b1", Quantity: 5, Currency: "USD", Cost: 50},
		{Source: "src1", BatchID: "b1", Quantity: 5, Currency: "USD", Cost: 50}, // duplicate
		{Source: "src2", BatchID: "b1", Quantity: 10, Currency: "USD", Cost: 100},
	}
	assets := []KILDAPDA04Asset{}
	rpt, err := KILDAPDA04ComputeReport(receipts, assets)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if rpt.TotalQuantity != 15 || rpt.TotalCost != 150 {
		t.Errorf("duplicate receipts not removed: totals %+v", rpt)
	}
}

func TestKILDAPDA04ComputeReportMixedCurrencies(t *testing.T) {
	receipts := []KILDAPDA04Receipt{
		{Source: "s1", BatchID: "b1", Quantity: 1, Currency: "USD", Cost: 10},
		{Source: "s2", BatchID: "b1", Quantity: 2, Currency: "EUR", Cost: 20},
	}
	_, err := KILDAPDA04ComputeReport(receipts, []KILDAPDA04Asset{})
	if err == nil {
		t.Fatalf("expected error for mixed currencies")
	}
}

func TestKILDAPDA04ComputeReportMixedBatchIDs(t *testing.T) {
	receipts := []KILDAPDA04Receipt{
		{Source: "s1", BatchID: "b1", Quantity: 1, Currency: "USD", Cost: 10},
		{Source: "s2", BatchID: "b2", Quantity: 2, Currency: "USD", Cost: 20},
	}
	_, err := KILDAPDA04ComputeReport(receipts, []KILDAPDA04Asset{})
	if err == nil {
		t.Fatalf("expected error for mixed batch IDs")
	}
}

func TestKILDAPDA04ComputeReportOverflow(t *testing.T) {
	receipts := []KILDAPDA04Receipt{
		{Source: "s1", BatchID: "b1", Quantity: math.MaxFloat64, Currency: "USD", Cost: 1},
		{Source: "s2", BatchID: "b1", Quantity: 1, Currency: "USD", Cost: 1},
	}
	rpt, err := KILDAPDA04ComputeReport(receipts, []KILDAPDA04Asset{})
	if err != nil {
		t.Fatalf("unexpected error on overflow: %v", err)
	}
	if !math.IsNaN(rpt.TotalQuantity) {
		t.Errorf("expected NaN for overflow quantity, got %v", rpt.TotalQuantity)
	}
}
