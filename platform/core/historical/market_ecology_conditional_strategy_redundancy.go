package historical

import (
	"fmt"
	"sort"
	"strings"
)

// redundancyKey generates a deterministic key for a strategy record used to
// determine redundancy. It considers all fields that define the strategy's
// behaviour but ignores ID and version.
func ME32redundancyKey(r ME32StrategyRecord) string {
	parts := []string{r.Family, fmt.Sprintf("%d", r.FeatureMask)}
	syms := append([]string(nil), r.Symbols...)
	sort.Strings(syms)
	parts = append(parts, syms...)
	phases := append([]string(nil), r.ConsensusPhases...)
	sort.Strings(phases)
	parts = append(parts, phases...)
	lang := append([]string(nil), r.LanguageEvents...)
	sort.Strings(lang)
	parts = append(parts, lang...)
	ref := append([]string(nil), r.Reflexivity...)
	sort.Strings(ref)
	parts = append(parts, ref...)
	return strings.Join(parts, "|")
}

// RedundantPair represents two strategy records that are considered redundant
// according to the market‑ecology analysis rules.
type ME32StrategyRecord struct {
	ID              string
	Version         int
	Family          string
	Symbols         []string
	FeatureMask     uint64
	ConsensusPhases []string
	LanguageEvents  []string
	Reflexivity     []string
	OwnerApproved   bool
	State           string
}

type ME32RedundantPair struct {
	One ME32StrategyRecord
	Two ME32StrategyRecord
}

// FindRedundantStrategyPairs scans the provided list of strategy records and
// returns all pairs of records that are identical according to the criteria in
// redundancyKey. Identities that differ only in ID or version are considered
// redundant.
func ME32FindRedundantStrategyPairs(records []ME32StrategyRecord) []ME32RedundantPair {
	byKey := make(map[string][]ME32StrategyRecord)
	for _, r := range records {
		key := ME32redundancyKey(r)
		byKey[key] = append(byKey[key], r)
	}
	var pairs []ME32RedundantPair
	for _, group := range byKey {
		if len(group) < 2 {
			continue
		}
		// generate all unique pairs within the group
		for i := 0; i < len(group); i++ {
			for j := i + 1; j < len(group); j++ {
				// skip if ID and version identical (exact duplicate)
				if group[i].ID == group[j].ID && group[i].Version == group[j].Version {
					continue
				}
				pairs = append(pairs, ME32RedundantPair{One: group[i], Two: group[j]})
			}
		}
	}
	return pairs
}

// TotalRedundancyCount returns the number of redundant pairs found.
func ME32TotalRedundancyCount(records []ME32StrategyRecord) int {
	return len(ME32FindRedundantStrategyPairs(records))
}

// Example usage: this function is not exported but demonstrates how callers may
// invoke the redundancy detection.
func ME32exampleUsage() {
	// In real code, records would come from a StrategyLibrary.
}
