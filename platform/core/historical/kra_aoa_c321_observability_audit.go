package historical

import "fmt"

// Category represents the observed status of a layer.
// OBSERVED indicates the evidence covers the layer.
// DERIVED indicates the layer is inferred from other evidence.
// UNSUPPORTED indicates the layer has no supporting evidence.
// UNKNOWN indicates insufficient data to decide.
//
// These values mirror the acceptance requirements of T900.1105.
//
// The order matches the documentation for easy printing.
//
// The string representations are provided for convenience.

type Category int

const (
	OBSERVED Category = iota
	DERIVED
	UNSUPPORTED
	UNKNOWN
)

func (c Category) String() string {
	switch c {
	case OBSERVED:
		return "OBSERVED"
	case DERIVED:
		return "DERIVED"
	case UNSUPPORTED:
		return "UNSUPPORTED"
	case UNKNOWN:
		return "UNKNOWN"
	default:
		return "UNKNOWN"
	}
}

// Layer identifies the evidential domains.
type Layer string

const (
	LayerFill           Layer = "fill"
	LayerOrder          Layer = "order"
	LayerPosition       Layer = "position"
	LayerWallet         Layer = "wallet"
	LayerMarketContext  Layer = "market-context"
	LayerUnfilled       Layer = "unfilled/cancel"
	LayerDecisionIntent Layer = "decision-intent"
)

// Evidence represents the normalized evidence set.
// Each field is true if evidence for that layer exists.
// Fields are immutable; callers should not modify after construction.
// The size of this struct is intentionally small for deterministic ordering.
//
// Users should use the constructor if additional validation is needed.
//
// A field omitted (false) denotes lack of evidence.
//
// Example: evidence := Evidence{Fill:true, Order:true}
//
//	-> fill and order evidence exists.
type Evidence struct {
	Fill           bool
	Order          bool
	Position       bool
	Wallet         bool
	MarketContext  bool
	Unfilled       bool
	DecisionIntent bool
}

// AuditResult aggregates the categories for each layer and the counts.
// The Count map contains the number of evidence items per layer.
// The CoverageDenominator map contains the total possible evidence items per layer.
// For this simplified implementation, CoverageDenominator is just the number of true fields.
// In a real implementation, this could represent denominator like total orders in the window.
//
// This struct is serialisable to JSON if needed.
//
// Methods are provided for convenience.
//
// The fields are exported for test access.
type AuditResult struct {
	Categories          map[Layer]Category
	Count               map[Layer]int
	CoverageDenominator map[Layer]int
}

// KRAAOAC321PerformAudit performs the observability audit on the provided evidence.
// It returns the per-layer categories and simple coverage counts.
// The function enforces immutability of the input evidence.
func KRAAOAC321PerformAudit(e Evidence) AuditResult {
	cats := map[Layer]Category{}
	counts := map[Layer]int{}
	denoms := map[Layer]int{}

	// Helper to set categories.
	set := func(l Layer, has bool, derived bool) {
		counts[l] = 0
		if has {
			counts[l] = 1
			if derived {
				cats[l] = DERIVED
			} else {
				cats[l] = OBSERVED
			}
		} else {
			// No evidence, default to UNKNOWN.
			cats[l] = UNKNOWN
		}
		// For this simple audit we consider denominator equal to counts.
		denoms[l] = counts[l]
	}

	set(LayerFill, e.Fill, false)
	set(LayerOrder, e.Order, true)
	set(LayerPosition, e.Position, true)
	set(LayerWallet, e.Wallet, true)
	set(LayerMarketContext, e.MarketContext, true)
	set(LayerUnfilled, e.Unfilled, true)
	set(LayerDecisionIntent, e.DecisionIntent, true)

	return AuditResult{Categories: cats, Count: counts, CoverageDenominator: denoms}
}

// String provides a readable representation of the audit result.
func (ar AuditResult) String() string {
	out := ""
	for _, l := range []Layer{LayerFill, LayerOrder, LayerPosition, LayerWallet, LayerMarketContext, LayerUnfilled, LayerDecisionIntent} {
		cat := ar.Categories[l]
		out += string(l) + ": " + cat.String() + " (count=" + fmt.Sprint(ar.Count[l]) + "/" + fmt.Sprint(ar.CoverageDenominator[l]) + ")\n"
	}
	return out
}
