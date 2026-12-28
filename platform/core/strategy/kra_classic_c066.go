package strategy

// Snapshot represents a market snapshot containing open interest (OI) and
// traded volume. Timestamp is provided for reference but is not used in the
// current logic. All numeric fields are in units matching the underlying
// exchange (e.g., contract size for OI, quote volume for Volume).
//
// The struct is deliberately simple so unit tests can provide deterministic
// values without external dependencies.
//
// "OI change rate与成交量分离" – The strategy isolates open interest (OI)
// changes from the traded volume metric, categorising the underlying market
// activity so that OI growth is not automatically interpreted as a cash
// inflow. The returned classification can be consumed by higher‑level
// risk‑checks or research diagnostics.
//
// This file contains only pure data structures and a tiny helper; no exchange
// interaction, state persistence, or global side‑effects.
//
// The implementation follows the Acceptance criteria from the issue: we
// separate position‑increase, deleverage, turnover, and unchanged cases.
//
// No interaction with external APIs or mutable state ensures the
// implementation is fully testable and repeatable.

// Snapshot stores the metrics needed for the OI‑volume separation.
// The timestamp is an absolute time (e.g., Unix nano epoch). It is kept for
// completeness but omitted from any calculations.
type KRAC066Snapshot struct {
	Timestamp int64   // UTC epoch time in nanoseconds
	OI        float64 // Open interest in units of contract
	Volume    float64 // Traded volume in quote currency
}

// PositionChange represents the classification of how the market moved
// between two consecutive snapshots.
//
//	Unchanged      – no OI or volume change.
//	Turnover       – OI unchanged, volume increased. Indicates purely
//	                 traded volume without new contracts.
//	Increase       – net increase in OI. New contracts were created.
//	Deleverage      – net decrease in OI. Contracts were closed.
//
// The enumeration is intentionally tiny to keep the AST tidy and is
// documented so tests can refer to it directly.
//
// This type is used only in the unit tests; it serves as a clear contract
// for the classification logic.
//
// The raw underlying value is not exported to prevent accidental misuse.
type KRAC066PositionChange int

const (
	KRAC066PositionChangeUnchanged  KRAC066PositionChange = iota // 0
	KRAC066PositionChangeTurnover                                // 1
	KRAC066PositionChangeIncrease                                // 2
	KRAC066PositionChangeDeleverage                              // 3
)

// Classify examines two consecutive snapshots and returns a PositionChange.
// It uses pure numeric differences and does not depend on external state.
//
// The logic is intentionally simple: OI change dominates the decision.
// If OI increased (>0) we classify as Increase. If OI decreased (<0)
// we classify as Deleverage. When OI is unchanged, an increase in Volume
// marks Turnover, otherwise Unchanged.
func KRAC066Classify(prev, curr KRAC066Snapshot) KRAC066PositionChange {
	deltaOi := curr.OI - prev.OI
	if deltaOi > 0 {
		return KRAC066PositionChangeIncrease
	}
	if deltaOi < 0 {
		return KRAC066PositionChangeDeleverage
	}
	// OI unchanged – the volume tells if we traded.
	if curr.Volume-prev.Volume > 0 {
		return KRAC066PositionChangeTurnover
	}
	return KRAC066PositionChangeUnchanged
}
