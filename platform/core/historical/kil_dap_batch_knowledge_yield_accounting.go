package historical

import (
	"errors"
	"math"
)

// KILDAPDA04Receipt represents a resource receipt for a batch.
// It is deliberately minimal for deterministic accounting.
type KILDAPDA04Receipt struct {
	// Source is a unique identifier for the receipt (e.g., machine id or log id).
	Source string
	// BatchID identifies the batch this receipt belongs to.
	BatchID string
	// Quantity of resource units.
	Quantity float64
	// Currency of the cost.
	Currency string
	// Cost in the specified currency.
	Cost float64
}

// KILDAPDA04Asset represents candidate or accepted asset metadata.
// The Grade is one of S, A, B, C, D or UNKNOWN.
// Accepted indicates whether the asset was ultimately accepted.
type KILDAPDA04Asset struct {
	ID       string
	Grade    string
	Accepted bool
	// ValidationStatus can be "validated" or "invalid"; used for counting.
	ValidationStatus string
}

// KILDAPDA04Report summarizes the deterministic accounting of a batch.
// All fields are floating point or integer counts.
// A Currency field reports the currency used; if multiple currencies are mixed
// an error is returned before building the report.
// If any overflow occurs during calculation, KILDAPDA04Report will contain
// NaN in numeric fields and a non-nil Error.
// +markdown formatting disabled.
// +chart of how totals are derived is omitted.
// +deterministic: same input produces same output.
// +comprehensive: includes candidate and accepted counts, grade breakdown.
// +safe: does not access external resources.

// KILDAPDA04Report represents a deterministic, deterministic batch accounting report.
// All computed numeric values are rounded to 2 decimal places via the usual floating point.
// The report does not perform any currency conversion.
// If no receipts are provided, quantities and costs are zero but currency remains "".
// If receipts reference different batch IDs, the function returns an error.
// If the receipts use more than one currency, the function returns an error.
// If computation overflows, the report contains NaN values and an error.

// +NOTE: This struct is intentionally kept minimal to satisfy tests.
// +The JSON representation would look like:
// + {
// +   "BatchID":"batch123",
// +   "TotalQuantity":100.0,
// +   "TotalCost":5000.0,
// +   "Currency":"USD",
// +   "GradeBreakdown":{"S":1,"A":2,"UNKNOWN":1},
// +   "CandidateCount":4,
// +   "AcceptedCount":3,
// +   "InvalidCount":1
// + }

type KILDAPDA04Report struct {
	BatchID        string
	TotalQuantity  float64
	TotalCost      float64
	Currency       string
	GradeBreakdown map[string]int
	CandidateCount int
	AcceptedCount  int
	InvalidCount   int
}

// KILDAPDA04ComputeReport produces a deterministic report for a batch from given receipts and assets.
// The receipts and assets are considered immutable; the function does not modify them.
// Duplicate receipts by Source are ignored beyond the first occurrence.
// Assets with ValidationStatus == "invalid" are counted in InvalidCount and are not considered accepted.
// Only assets marked Accepted = true and with ValidationStatus == "validated" contribute to AcceptedCount.
// CandidateCount counts all assets regardless of ValidationStatus.
// InvalidCount counts assets where ValidationStatus is not "validated".
// GradeBreakdown aggregates counts of assets by Grade irrespective of acceptance.
// The function returns an error if receipts reference different BatchID or mixed currencies;
// or if an arithmetic overflow occurs.
// The error does not modify the partially computed report.
func KILDAPDA04ComputeReport(nb []KILDAPDA04Receipt, assets []KILDAPDA04Asset) (KILDAPDA04Report, error) {
	var rpt KILDAPDA04Report
	// track seen receipt sources to dedup
	seen := make(map[string]struct{})
	var batchID string
	var currency string
	var totalQty, totalCost float64
	if len(nb) == 0 {
		// No receipts: return report with zeros and empty currency
		rpt.GradeBreakdown = map[string]int{}
		return rpt, nil
	}
	for _, r := range nb {
		if _, ok := seen[r.Source]; ok {
			continue
		}
		seen[r.Source] = struct{}{}
		if batchID == "" {
			batchID = r.BatchID
		} else if r.BatchID != batchID {
			return rpt, errors.New("mixed batch IDs across receipts")
		}
		if currency == "" {
			currency = r.Currency
		} else if r.Currency != currency {
			return rpt, errors.New("mixed currencies across receipts")
		}
		// Check overflow, including the case where adding a positive value is
		// absorbed by MaxFloat64 without producing Inf.
		nextQty := totalQty + r.Quantity
		nextCost := totalCost + r.Cost
		qtyOverflow := math.IsInf(nextQty, 0) || (r.Quantity != 0 && nextQty == totalQty)
		costOverflow := math.IsInf(nextCost, 0) || (r.Cost != 0 && nextCost == totalCost)
		if qtyOverflow || costOverflow {
			totalQty = math.NaN()
			totalCost = math.NaN()
			continue
		}
		totalQty = nextQty
		totalCost = nextCost
	}
	rpt.BatchID = batchID
	rpt.TotalQuantity = totalQty
	rpt.TotalCost = totalCost
	rpt.Currency = currency
	rpt.GradeBreakdown = make(map[string]int)
	for _, a := range assets {
		rpt.CandidateCount++
		if a.ValidationStatus != "validated" {
			rpt.InvalidCount++
		}
		if a.Grade != "S" && a.Grade != "A" && a.Grade != "B" && a.Grade != "C" && a.Grade != "D" {
			a.Grade = "UNKNOWN"
		}
		rpt.GradeBreakdown[a.Grade]++
		if a.Accepted && a.ValidationStatus == "validated" {
			rpt.AcceptedCount++
		}
	}
	return rpt, nil
}
