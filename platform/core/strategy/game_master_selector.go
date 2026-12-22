package strategy

import (
	"sort"
)

// GameMasterSelectResult represents the outcome of a deterministic selection.
// Status is one of "FIELD","HOLD","NO_PARTICIPATE","UNKNOWN".
// For a successful "FIELD" status, ID and Version identify the chosen strategy.
// Reasons records the ordered rejection codes when no strategy is selected.
// The fields are kept minimal to keep test focus on logic.
type GameMasterSelectResult struct {
	Status  string
	ID      string
	Version int
	Reasons []string
}

// Select deterministically picks a suitable strategy from the provided library
// based on the context. No external calls or side effects occur.
// It returns:
//   - FIELD with ID/Version when a single eligible strategy is found.
//   - UNKNOWN when the environment kill switch is engaged.
//   - HOLD if none satisfy the predicates.
func Select(ctx GameMasterContext, lib *StrategyLibrary) GameMasterSelectResult {
	// Kill switch overrides all other decisions.
	if ctx.KillSwitch {
		return GameMasterSelectResult{Status: "UNKNOWN", Reasons: []string{"KillSwitch"}}
	}

	eligible := []StrategyLibraryRecord{}
	// Gather eligible records.
	for _, r := range lib.List() {
		if ok, _ := isEligible(r, ctx); ok {
			eligible = append(eligible, r)
		}
	}
	if len(eligible) == 0 {
		return GameMasterSelectResult{Status: "HOLD", Reasons: []string{"NoEligibleStrategy"}}
	}
	// deterministic tie-break: stable strategy id then version.
	sort.Slice(eligible, func(i, j int) bool {
		if eligible[i].ID != eligible[j].ID {
			return eligible[i].ID < eligible[j].ID
		}
		return eligible[i].Version < eligible[j].Version
	})
	chosen := eligible[0]
	return GameMasterSelectResult{Status: "FIELD", ID: chosen.ID, Version: chosen.Version}
}

// isEligible applies the filtering predicates described in the specification.
func isEligible(r StrategyLibraryRecord, ctx GameMasterContext) (bool, []string) {
	reasons := []string{}
	// owner approval
	if r.OwnerApproved && !ctx.OwnerApproved {
		reasons = append(reasons, "OwnerApprovalRequired")
		return false, reasons
	}
	// feature mask and symbol
	if r.FeatureMask != 0 && (ctx.FeatureMask&r.FeatureMask) == 0 {
		reasons = append(reasons, "FeatureMaskMismatch")
		return false, reasons
	}
	if len(r.Symbols) > 0 && !contains(r.Symbols, ctx.Symbol) {
		reasons = append(reasons, "SymbolNotMatched")
		return false, reasons
	}
	// divergence score bounds
	if ctx.DivergenceScore < r.DivergenceMin || ctx.DivergenceScore > r.DivergenceMax {
		reasons = append(reasons, "DivergenceOutOfBounds")
		return false, reasons
	}
	// consensus phase
	if len(r.ConsensusPhases) > 0 && !contains(r.ConsensusPhases, ctx.ConsensusPhase) {
		reasons = append(reasons, "ConsensusPhaseMismatch")
		return false, reasons
	}
	// language events
	if len(r.LanguageEvents) > 0 && !anyMatch(ctx.LanguageEvents, r.LanguageEvents) {
		reasons = append(reasons, "LanguageEventsMismatch")
		return false, reasons
	}
	// reflexivity
	if len(r.Reflexivity) > 0 && ctx.ReflexivityStage != "" && !contains(r.Reflexivity, ctx.ReflexivityStage) {
		reasons = append(reasons, "ReflexivityMismatch")
		return false, reasons
	}
	return true, reasons
}

// helper contains checks if slice contains a string.
func contains(slice []string, val string) bool {
	for _, s := range slice {
		if s == val {
			return true
		}
	}
	return false
}

// helper anyMatch returns true if any element of s1 is present in s2.
func anyMatch(s1 []string, s2 []string) bool {
	for _, a := range s1 {
		if contains(s2, a) {
			return true
		}
	}
	return false
}
