package strategy

import (
	"math"
)

// KILEV06Snapshot represents a portfolio snapshot at a point in time.
// Equity is the total equity value that weights are based on.
// Weights maps symbol identifiers to portfolio weights (sum expected to be 1 for fully invested positions).
// The weights are relative to the given equity.
// The implementation assumes fully invested portfolios unless otherwise specified.
//
// When computing turnover, the weight difference between consecutive snapshots is used.
type KILEV06Snapshot struct {
	Equity  float64            // total equity value
	Weights map[string]float64 // symbol -> weight
}

// KILEV06Fill represents a simulated executed trade that contributes to turnover.
// It contains the symbol traded and the notional value of the trade.
// Notional value should be positive for long and negative for short trades.
// In computations, the absolute value of the notional is used.
//
// The weight change associated with a fill is |Notional| / Equity.
// Therefore, the aggregate weight change from all fills is the sum of their absolute notional values divided by the equity of the snapshot at which the fill occurs.
//
// For simplicity, we assume all fills are provided at the same equity level (the equity of the preceding snapshot).
// If multiple equity levels are needed, the interface would need to be extended.
//
// Note: This package purposely does not depend on external state or network.
//
// The behavior is deterministic given the same input.
//
// When no fills are provided, the full weight change is attributed to market drift and cashflows.
//
// All calculations are performed in float64 with base-10 precision.

type KILEV06Fill struct {
	Symbol   string
	Notional float64
}

// KILEV06TurnoverReport contains a set of diagnostics derived from the snapshots and fills.
// The amounts are expressed in terms of the portfolio's equity.
// All numeric values are non-negative unless otherwise clearly indicated.
//
// GrossNotional is the sum of absolute fill notional values.
// HalfSumWeightChange is (1/2) * sum of absolute differences between successive snapshot weights.
// RebalanceWeightChange is the total weight change attributed to fills.
// DriftWeightChange is the residual weight change after accounting for rebalances.
// RebalanceFraction and DriftFraction express the proportion of the gross notional that contributed to each.
//
// These diagnostics can be used to compare turnover conventions across strategies.
//
// The struct is immutable; all fields are exported.

type KILEV06TurnoverReport struct {
	GrossNotional         float64
	HalfSumWeightChange   float64
	RebalanceWeightChange float64
	DriftWeightChange     float64
	RebalanceFraction     float64
	DriftFraction         float64
}

// KILEV06AuditTurnover computes a KILEV06TurnoverReport given a previous and current snapshot and a list of fills.
// It treats the equity value from the previous snapshot as the baseline for converting notional values to weight changes.
// The function is pure and deterministic.
//
// It validates that the equity in the previous snapshot is non-zero; if it is zero, the function will return a zeroed KILEV06TurnoverReport.
//
// The function does not modify its inputs.
func KILEV06AuditTurnover(prev, curr KILEV06Snapshot, fills []KILEV06Fill) KILEV06TurnoverReport {
	if prev.Equity <= 0 {
		return KILEV06TurnoverReport{}
	}

	// compute gross notional from fills
	grossNotional := 0.0
	for _, f := range fills {
		grossNotional += math.Abs(f.Notional)
	}

	// compute half-sum absolute weight change between snapshots
	diffSum := 0.0
	// iterate over all symbols present in either snapshot
	symSet := make(map[string]struct{})
	for s := range prev.Weights {
		symSet[s] = struct{}{}
	}
	for s := range curr.Weights {
		symSet[s] = struct{}{}
	}
	for s := range symSet {
		diffSum += math.Abs(curr.Weights[s] - prev.Weights[s])
	}
	halfSum := 0.5 * diffSum

	// weight change attributable to rebalances (fills)
	rebalanceWeightChange := grossNotional / prev.Equity

	// drift weight change: portion of weight change not explained by rebalances
	driftWeightChange := halfSum - rebalanceWeightChange
	if driftWeightChange < 0 {
		driftWeightChange = 0
	}

	report := KILEV06TurnoverReport{
		GrossNotional:         grossNotional,
		HalfSumWeightChange:   halfSum,
		RebalanceWeightChange: rebalanceWeightChange,
		DriftWeightChange:     driftWeightChange,
	}
	if grossNotional > 0 {
		report.RebalanceFraction = rebalanceWeightChange / grossNotional
		report.DriftFraction = driftWeightChange / grossNotional
	}

	return report
}
