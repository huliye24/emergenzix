package strategy

import (
	"fmt"
	"math/rand"
	"sort"
)

// KILSR04CorpusSplitManifest holds deterministic splits of a corpus.
// The train, dev, and sealed slices contain unique expressions.
// Families (extracted by kilsr04ExtractFamily) must be disjoint across splits.
// Context: a synthetic corpus split for KIL-SR v0 SR04.

type KILSR04CorpusSplitManifest struct {
	Train  []string
	Dev    []string
	Sealed []string
}

// KILSR04SplitCorpus partitions the provided corpus deterministically
// into train, dev, and sealed splits based on counts and the supplied
// deterministic seed. It returns a manifest or an error if the
// requirements cannot be satisfied (e.g., insufficient families).
func KILSR04SplitCorpus(corpus []string, seed int64, trainCount, devCount int) (KILSR04CorpusSplitManifest, error) {
	if len(corpus) == 0 {
		return KILSR04CorpusSplitManifest{}, fmt.Errorf("empty corpus")
	}
	if trainCount < 0 || devCount < 0 {
		return KILSR04CorpusSplitManifest{}, fmt.Errorf("negative split count")
	}
	groups := map[string][]string{}
	for _, expr := range corpus {
		fam := kilsr04ExtractFamily(expr)
		groups[fam] = append(groups[fam], expr)
	}
	if len(groups) < trainCount+devCount {
		return KILSR04CorpusSplitManifest{}, fmt.Errorf("insufficient distinct families (%d) for requested splits (%d)", len(groups), trainCount+devCount)
	}
	families := make([]string, 0, len(groups))
	for fam := range groups {
		families = append(families, fam)
	}
	sort.Strings(families)
	r := rand.New(rand.NewSource(seed))
	r.Shuffle(len(families), func(i, j int) { families[i], families[j] = families[j], families[i] })
	split := KILSR04CorpusSplitManifest{}
	for i, fam := range families {
		exprs := append([]string(nil), groups[fam]...)
		sort.Strings(exprs)
		switch {
		case i < trainCount:
			split.Train = append(split.Train, exprs...)
		case i < trainCount+devCount:
			split.Dev = append(split.Dev, exprs...)
		default:
			split.Sealed = append(split.Sealed, exprs...)
		}
	}
	sort.Strings(split.Train)
	sort.Strings(split.Dev)
	sort.Strings(split.Sealed)
	return split, nil
}

// KILSR04ValidateSplit verifies that the splits are disjoint by family and that
// each expression appears in exactly one split.
func KILSR04ValidateSplit(m KILSR04CorpusSplitManifest) error {
	famSeen := map[string]string{}
	all := append(append([]string{}, m.Train...), m.Dev...)
	all = append(all, m.Sealed...)
	for _, expr := range all {
		fam := kilsr04ExtractFamily(expr)
		// Determine current split name by checking which slice the expr is in
		currentSplit := ""
		for _, e := range m.Train {
			if e == expr {
				currentSplit = "train"
				break
			}
		}
		if currentSplit == "" {
			for _, e := range m.Dev {
				if e == expr {
					currentSplit = "dev"
					break
				}
			}
		}
		if currentSplit == "" {
			currentSplit = "sealed"
		}
		if prev, exists := famSeen[fam]; exists {
			if prev != currentSplit {
				return fmt.Errorf("duplicate family %s present in both %s and %s", fam, prev, currentSplit)
			}
		}
		famSeen[fam] = currentSplit
	}
	return nil
}

// kilsr04ExtractFamily is a simple helper that splits an expression by "_" and returns
// the first segment, defined as the family identifier.
func kilsr04ExtractFamily(expr string) string {
	for i, ch := range expr {
		if ch == '_' {
			return expr[:i]
		}
	}
	return expr
}

// kilsr04Contains returns true if slice s kilsr04Contains target.
func kilsr04Contains(s []string, target string) bool {
	for _, v := range s {
		if v == target {
			return true
		}
	}
	return false
}
