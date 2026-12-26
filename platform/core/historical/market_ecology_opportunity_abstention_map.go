package historical

// OpportunityCategory represents the classification of an outcome for a given market
// signal evaluation window.  The values are exported with a descriptive prefix to
// avoid name collisions and to provide a stable API for consumers and tests.
//
// The semantics implied by the task description are:
//   * NoSignal – a window where the strategy could not produce a signal.
//   * Missing – data required for evaluation is missing.
//   * RiskReject – the window was rejected due to a risk condition.
//   * ValidOpportunity – the window represents a viable strategy opportunity.
//   * DuplicateReason – two or more reasons were conflated for the same window.
//   * UnknownStatus – the window status could not be determined.
//   * CrossCoinMisalignment – metadata indicates a coin / market state mismatch.
//
// These categorizations are mutually exclusive by definition.

type OpportunityCategory string

const (
	CategoryNoSignal          OpportunityCategory = "NoSignal"
	CategoryMissing           OpportunityCategory = "Missing"
	CategoryRiskReject        OpportunityCategory = "RiskReject"
	CategoryValidOpportunity  OpportunityCategory = "ValidOpportunity"
	CategoryDuplicateReason   OpportunityCategory = "DuplicateReason"
	CategoryUnknownStatus     OpportunityCategory = "UnknownStatus"
	CategoryCrossCoinMisalign OpportunityCategory = "CrossCoinMisalignment"
)

// OpportunityInput describes a single evaluation window and its outcome.
// Consumers should populate only the Category field – the other fields are
// present for extensibility but are ignored by the implementation.
//
// Future fields may include identifiers for the market, the status or other
// metadata, but the core logic relies solely on the Category.
//
// The struct is intentionally lightweight to keep the implementation testable
// and free of I/O.

type OpportunityInput struct {
	Category OpportunityCategory
}

// OpportunityAbstentionMap aggregates the counts of every category, types
// the total number of windows examined (the denominator) and calculates the
// proportion of each category.
//
// The Ratios map contains a value in [0,1] for each category, computed as
// count/Denominator.  When the denominator is zero each ratio is zero.
//
// All returned maps contain every defined category key – this guarantees
// deterministic ordering and ease of comparison for unit tests.

type OpportunityAbstentionMap struct {
	Denominator int
	Counts      map[OpportunityCategory]int
	Ratios      map[OpportunityCategory]float64
}

// MarketEcologyOpportunityAbstentionMap is the public entry point that
// performs the aggregation.
//
// The function is deliberately pure – it performs no I/O, no external
// dependencies, and can be invoked repeatedly with the same input set.
//
// Parameters
//
//	inputs – a slice of OpportunityInput describing each evaluation
//	         window.
//
// Returns
//
//	OpportunityAbstentionMap containing the aggregated statistics.
func MarketEcologyOpportunityAbstentionMap(inputs []OpportunityInput) OpportunityAbstentionMap {
	result := OpportunityAbstentionMap{
		Denominator: len(inputs),
		Counts:      make(map[OpportunityCategory]int, 7),
		Ratios:      make(map[OpportunityCategory]float64, 7),
	}

	// Initialise all counts to zero to provide a stable set of keys.
	for _, k := range []OpportunityCategory{
		CategoryNoSignal,
		CategoryMissing,
		CategoryRiskReject,
		CategoryValidOpportunity,
		CategoryDuplicateReason,
		CategoryUnknownStatus,
		CategoryCrossCoinMisalign,
	} {
		result.Counts[k] = 0
	}

	for _, inp := range inputs {
		// Silently ignore empty categories – they are treated as unknown.
		if inp.Category == "" {
			result.Counts[CategoryUnknownStatus]++
			continue
		}
		if _, ok := result.Counts[inp.Category]; !ok {
			// Category not recognised – treat as unknown.
			result.Counts[CategoryUnknownStatus]++
			continue
		}
		result.Counts[inp.Category]++
	}

	// Compute ratios; guard against division by zero.
	if result.Denominator > 0 {
		for k, c := range result.Counts {
			result.Ratios[k] = float64(c) / float64(result.Denominator)
		}
	} else {
		for k := range result.Counts {
			result.Ratios[k] = 0
		}
	}

	return result
}
