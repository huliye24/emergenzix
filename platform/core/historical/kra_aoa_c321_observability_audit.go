package historical

import "fmt"

// KRAAOAC321Category represents the observed status of a layer.
// KRAAOAC321Observed indicates the evidence covers the layer.
// DERIVED indicates the layer is inferred from other evidence.
// UNSUPPORTED indicates the layer has no supporting evidence.
// UNKNOWN indicates insufficient data to decide.
//
// These values mirror the acceptance requirements of T900.1105.
//
// The order matches the documentation for easy printing.
//
// The string representations are provided for convenience.

type KRAAOAC321Category int

const (
	KRAAOAC321Observed KRAAOAC321Category = iota
	DERIVED
	UNSUPPORTED
	UNKNOWN
)

func (c KRAAOAC321Category) String() string {
	switch c {
	case KRAAOAC321Observed:
		return "KRAAOAC321Observed"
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

// KRAAOAC321Layer identifies the evidential domains.
type KRAAOAC321Layer string

const (
	KRAAOAC321LayerFill           KRAAOAC321Layer = "fill"
	KRAAOAC321LayerOrder          KRAAOAC321Layer = "order"
	KRAAOAC321LayerPosition       KRAAOAC321Layer = "position"
	KRAAOAC321LayerWallet         KRAAOAC321Layer = "wallet"
	KRAAOAC321LayerMarketContext  KRAAOAC321Layer = "market-context"
	KRAAOAC321LayerUnfilled       KRAAOAC321Layer = "unfilled/cancel"
	KRAAOAC321LayerDecisionIntent KRAAOAC321Layer = "decision-intent"
)

// KRAAOAC321Evidence represents the normalized evidence set.
// Each field is true if evidence for that layer exists.
// Fields are immutable; callers should not modify after construction.
// The size of this struct is intentionally small for deterministic ordering.
//
// Users should use the constructor if additional validation is needed.
//
// A field omitted (false) denotes lack of evidence.
//
// Example: evidence := KRAAOAC321Evidence{Fill:true, Order:true}
//
//	-> fill and order evidence exists.
type KRAAOAC321Evidence struct {
	Fill           bool
	Order          bool
	Position       bool
	Wallet         bool
	MarketContext  bool
	Unfilled       bool
	DecisionIntent bool
}

// KRAAOAC321AuditResult aggregates the categories for each layer and the counts.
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
type KRAAOAC321AuditResult struct {
	Categories          map[KRAAOAC321Layer]KRAAOAC321Category
	Count               map[KRAAOAC321Layer]int
	CoverageDenominator map[KRAAOAC321Layer]int
}

// KRAAOAC321PerformAudit performs the observability audit on the provided evidence.
// It returns the per-layer categories and simple coverage counts.
// The function enforces immutability of the input evidence.
func KRAAOAC321PerformAudit(e KRAAOAC321Evidence) KRAAOAC321AuditResult {
	cats := map[KRAAOAC321Layer]KRAAOAC321Category{}
	counts := map[KRAAOAC321Layer]int{}
	denoms := map[KRAAOAC321Layer]int{}

	// Helper to set categories.
	set := func(l KRAAOAC321Layer, has bool, derived bool) {
		counts[l] = 0
		if has {
			counts[l] = 1
			if derived {
				cats[l] = DERIVED
			} else {
				cats[l] = KRAAOAC321Observed
			}
		} else {
			// No evidence, default to UNKNOWN.
			cats[l] = UNKNOWN
		}
		// For this simple audit we consider denominator equal to counts.
		denoms[l] = counts[l]
	}

	set(KRAAOAC321LayerFill, e.Fill, false)
	set(KRAAOAC321LayerOrder, e.Order, true)
	set(KRAAOAC321LayerPosition, e.Position, true)
	set(KRAAOAC321LayerWallet, e.Wallet, true)
	set(KRAAOAC321LayerMarketContext, e.MarketContext, true)
	set(KRAAOAC321LayerUnfilled, e.Unfilled, true)
	set(KRAAOAC321LayerDecisionIntent, e.DecisionIntent, true)

	return KRAAOAC321AuditResult{Categories: cats, Count: counts, CoverageDenominator: denoms}
}

// String provides a readable representation of the audit result.
func (ar KRAAOAC321AuditResult) String() string {
	out := ""
	for _, l := range []KRAAOAC321Layer{KRAAOAC321LayerFill, KRAAOAC321LayerOrder, KRAAOAC321LayerPosition, KRAAOAC321LayerWallet, KRAAOAC321LayerMarketContext, KRAAOAC321LayerUnfilled, KRAAOAC321LayerDecisionIntent} {
		cat := ar.Categories[l]
		out += string(l) + ": " + cat.String() + " (count=" + fmt.Sprint(ar.Count[l]) + "/" + fmt.Sprint(ar.CoverageDenominator[l]) + ")\n"
	}
	return out
}
