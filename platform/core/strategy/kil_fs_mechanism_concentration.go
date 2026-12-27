package strategy

import (
	"math"
	"sort"
)

// KILFS07Factor represents an immutable factor with tags and weight.
// Tags may include "UNKNOWN" to denote unknown mechanism types.
// Weight may be positive, negative, or zero. Negative values are treated as their absolute value when computing concentration.
//
// Example:
//  f := KILFS07Factor{Tags: []string{"x", "y"}, Weight: -100.0}
//  res := KILFS07ComputeConcentration([]KILFS07Factor{f}, false)
//  fmt.Println(res.HHI) // 0.5

type KILFS07Factor struct {
	Tags   []string
	Weight float64
}

// KILFS07Concentration holds concentration metrics for a set of factors.
// tagMass maps each tag (excluding "UNKNOWN") to its accumulated absolute mass.
// UnknownMass is the total mass associated with the "UNKNOWN" tag.
// TotalMass is the sum of tag masses.
// HHI is the Herfindahl‑Hirschman Index.
// EffectiveFamily is 1 / Σp².
// Entropy is optional; zero if not requested.

type KILFS07Concentration struct {
	tagMass         map[string]float64
	UnknownMass     float64
	TotalMass       float64
	HHI             float64
	EffectiveFamily float64
	Entropy         float64
}

// RawTagMass returns a copy of the per‑tag mass map.
func (c *KILFS07Concentration) RawTagMass() map[string]float64 {
	m := make(map[string]float64, len(c.tagMass))
	for k, v := range c.tagMass {
		m[k] = v
	}
	return m
}

// KILFS07ComputeConcentration computes concentration metrics from the provided factors.
// If computeEntropy is true, entropy is also calculated.
func KILFS07ComputeConcentration(factors []KILFS07Factor, computeEntropy bool) KILFS07Concentration {
	result := KILFS07Concentration{tagMass: make(map[string]float64)}
	for _, f := range factors {
		absWeight := math.Abs(f.Weight)
		if absWeight == 0 || len(f.Tags) == 0 {
			continue
		}
		split := absWeight / float64(len(f.Tags))
		for _, t := range f.Tags {
			if t == "UNKNOWN" {
				result.UnknownMass += split
				continue
			}
			result.tagMass[t] += split
			result.TotalMass += split
		}
	}
	if result.TotalMass == 0 {
		return result
	}
	var sumSq float64
	for _, m := range result.tagMass {
		p := m / result.TotalMass
		sumSq += p * p
	}
	result.HHI = sumSq
	if sumSq != 0 {
		result.EffectiveFamily = 1 / sumSq
	}
	if computeEntropy {
		var ent float64
		for _, m := range result.tagMass {
			p := m / result.TotalMass
			if p > 0 {
				ent -= p * math.Log(p)
			}
		}
		result.Entropy = ent * 2
	}
	return result
}

// SortedTags returns tag names sorted alphabetically for deterministic iteration.
func (c *KILFS07Concentration) SortedTags() []string {
	tags := make([]string, 0, len(c.tagMass))
	for k := range c.tagMass {
		tags = append(tags, k)
	}
	sort.Strings(tags)
	return tags
}
