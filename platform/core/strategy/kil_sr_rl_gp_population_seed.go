package strategy

import (
	"errors"
	"sort"
	"strconv"
	"strings"
)

// KILSR10Seed represents a candidate genetic programming seed.
// A seed may come from random baseline, RL proposal, or GPT-OSS proposal.
// The Source field indicates where it originated: "random", "rl", "gpt".
// For learned seeds (source rl or gpt), a non‑zero Score must be supplied.
// Family denotes the provenance family; diversity checks rely on distinct families.
// ID is an optional identifier used for provenance tracking.
// Formula holds the typed expression. Duplicate formulas are rejected.

type KILSR10Seed struct {
	ID      string
	Source  string
	Formula string
	Score   float64
	Family  string
}

// KILSR10Population holds the finalized list of seeds and provenance metadata.
// Provenance contains a concise description of the population creation.
// The Seeds slice is guaranteed to have unique formulas and to satisfy
// the caller‑supplied constraints.

type KILSR10Population struct {
	Seeds      []KILSR10Seed
	Provenance string
}

// NewKILSR10Population validates and builds a KILSR10Population from the supplied seeds.
// Parameters:
//   - seeds: the raw candidate seeds.
//   - budget: maximum number of seeds to retain in the population.
//   - diversity: minimum number of distinct families required.
//
// Errors are returned for any constraint violation.
func NewKILSR10Population(seeds []KILSR10Seed, budget int, diversity int) (KILSR10Population, error) {
	if budget <= 0 {
		return KILSR10Population{}, errors.New("budget must be positive")
	}
	// 1. detect duplicates and track families
	formulas := make(map[string]struct{})
	families := make(map[string]struct{})
	for _, s := range seeds {
		if s.Formula == "" {
			return KILSR10Population{}, errors.New("formula cannot be empty")
		}
		if _, exists := formulas[s.Formula]; exists {
			return KILSR10Population{}, errors.New("duplicate formula detected")
		}
		formulas[s.Formula] = struct{}{}
		if s.Family != "" {
			families[s.Family] = struct{}{}
		}
		// 2. source‑specific checks
		switch strings.ToLower(s.Source) {
		case "rl", "gpt":
			if s.Score <= 0 {
				return KILSR10Population{}, errors.New("learned seed score missing or zero")
			}
		}
		// 3. fixed and sealed source rejections
		if strings.Contains(strings.ToLower(s.Formula), "fixed") {
			return KILSR10Population{}, errors.New("fixed seed formula rejected")
		}
		if strings.HasPrefix(strings.ToLower(s.Formula), "sealed:") {
			return KILSR10Population{}, errors.New("sealed source seed rejected")
		}
	}
	// 3. diversity check
	if diversity > 0 && len(families) < diversity {
		return KILSR10Population{}, errors.New("insufficient family diversity")
	}
	// 4. budget enforcement with deterministic tie‑breaking
	if len(seeds) > budget {
		sort.Slice(seeds, func(i, j int) bool {
			if seeds[i].Score == seeds[j].Score {
				return seeds[i].Formula < seeds[j].Formula
			}
			return seeds[i].Score > seeds[j].Score
		})
		seeds = seeds[:budget]
	}
	prov := "population built with " + strconv.Itoa(len(seeds)) + " seeds"
	return KILSR10Population{Seeds: seeds, Provenance: prov}, nil
}
