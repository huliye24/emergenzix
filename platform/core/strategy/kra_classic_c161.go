package strategy

import (
	"fmt"
)

// KRAClassicC161 implements a basic offline diagnostic that flags
// fundamental deterioration events which exceed a configurable threshold.
// It is intentionally simple and purely deterministic – no external deps.
//
// The Threshold is a numeric score where higher values mean weaker fundamentals.
// If any event’s Score is strictly greater than the Threshold the strategy signals
// exclusion.
//
// This mirrors the research hypothesis described in issue #475: "basic
// fundamental deterioration exclusion."
//
// The API intentionally stays in the core strategy package so it can
// be imported by tests without needing to touch the registry or other
// infrastructure.
//
// Usage example are in the accompanying test file.

type KRAC161KRAClassicC161 struct {
	Threshold float64
}

// FundamentalEvent represents an independent assessment of a symbol’s
// fundamentals. In a live system the data would probably come from
// an external data provider or from a prior analytical stage.
//
// Only the Symbol and Score fields are required for the offline
// diagnostic – all other metrics are omitted for clarity.

type KRAC161FundamentalEvent struct {
	Symbol string
	Score  float64
}

// ExclusionDecision expresses whether any of the supplied events
// warrant exclusion and provides a human‑readable reason list.
//
// Excluded is true if at least one event exceeds the configured threshold.
// Reasons holds one entry per offending event.

type KRAC161ExclusionDecision struct {
	Excluded bool
	Reasons  []string
}

// Evaluate inspects a slice of FundamentalEvent and determines
// if any event should trigger exclusion. It is deterministic and
// side‑effect free.
func (k *KRAC161KRAClassicC161) Evaluate(events []KRAC161FundamentalEvent) KRAC161ExclusionDecision {
	if len(events) == 0 || k == nil {
		return KRAC161ExclusionDecision{Excluded: false}
	}
	var reasons []string
	for _, e := range events {
		if e.Score > k.Threshold {
			reasons = append(reasons, fmt.Sprintf("%s has score %.3f exceeding threshold %.3f", e.Symbol, e.Score, k.Threshold))
		}
	}
	return KRAC161ExclusionDecision{Excluded: len(reasons) > 0, Reasons: reasons}
}
