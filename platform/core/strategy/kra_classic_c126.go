package strategy

// KRAC126Strategy encapsulates a minimal rule for KRA C126 – an
// episodic pivot event. The rule is intentionally deterministic and has no
// external dependencies, making it suitable for offline unit tests.
// The strategy simply looks for a language event named "pivot_event" and
// signals that the market has been pivoted.
//
// The implementation mirrors the pattern used by other strategy
// implementations in this repository: a public type with only the
// fields that are required for the rule and a Trigger method.
//
// No attempt is made to perform real order placement; the method only
// returns true to indicate that the pivot condition has been met.

// KRAC126Strategy is a lightweight struct used only for grouping
// the Trigger method.
type KRAC126Strategy struct{}

// Trigger inspects the provided GameMasterContext. It returns true if
// any language event equals "pivot_event", which signifies that the
// pricing engine should trigger a pivot. The function is
// case‑sensitive to match the conventional event naming.
func (k *KRAC126Strategy) Trigger(ctx *GameMasterContext) bool {
	if ctx == nil {
		return false
	}

	for _, ev := range ctx.LanguageEvents {
		if ev == "pivot_event" {
			return true
		}
	}

	return false
}
