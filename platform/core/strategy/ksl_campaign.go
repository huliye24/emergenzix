package strategy

import (
	"fmt"
	"strings"
	"time"
)

// KSLCampaign represents an immutable campaign used for multi‑candidate
// rollouts. The struct is intentionally lightweight and purely
// deterministic – it contains only public fields and no methods other than
// the constructor. Validation is performed in NewKSLCampaign; once a
// campaign is constructed it is treated as read‑only.
//
// The fields are documented to match the acceptance criteria:
//  * ID – unique identifier for the campaign.
//  * Candidates – a mapping from symbol code to the list of candidate
//    identifiers. Candidates are represented simply as string IDs; the
//    caller is responsible for ensuring each candidate is valid elsewhere.
//  * HorizonVariants – optional mapping of symbol to a horizon label.
//  * TrainingWindow – duration used for training data.
//  * ValidationWindow – duration used for validation data.
//  * TrialCap – maximum number of trials across all symbols.
//  * ComputeBudget – nominal budget in arbitrary units; a value of 0 is
//    considered over‑budget.
//  * Falsifiers – list of falsifier identifiers.
//  * NegativeControls – list of negative‑control identifiers.
//
// The constructor enforces the following rules, mirroring the
// acceptance description:
//   * ID must not be empty and cannot contain the substrings
//     "sealed", "live", or "private‑rival" (case‑insensitive).
//   * Duplicate candidate IDs across any symbol trigger an error.
//   * An empty Candidates map or a map with an empty key/value pair is
//     considered a no‑op and returns an error.
//   * TrialCap must be positive.
//   * ComputeBudget must be greater than zero.
//   * TrainingWindow and ValidationWindow must be non‑zero.
//   * Falsifiers and NegativeControls are optional but may not contain
//     duplicates within each slice.
//
// In case of violation the constructor returns a descriptive error and
// no campaign instance.
//
// The campaign is immutable – all exported fields are never modified
// after construction.
//
// The package deliberately avoids any external dependencies other than
// the Go standard library.
//
// NOTE: This implementation purposefully keeps behaviour minimal. Future
// extensions should preserve the interface and contract.

// KSLCampaign is an immutable representation of a multi‑candidate rollout
// plan.
type KSLCampaign struct {
	ID               string
	Candidates       map[string][]string
	HorizonVariants  map[string]string
	TrainingWindow   time.Duration
	ValidationWindow time.Duration
	TrialCap         int
	ComputeBudget    int
	Falsifiers       []string
	NegativeControls []string
}

// NewKSLCampaign validates the provided parameters and returns an
// immutable KSLCampaign instance or an error.
func NewKSLCampaign(
	id string,
	candidates map[string][]string,
	horizonVariants map[string]string,
	trainingWindow, validationWindow time.Duration,
	trialCap, computeBudget int,
	falsifiers, negativeControls []string,
) (*KSLCampaign, error) {
	// Basic ID validation.
	trimmed := strings.TrimSpace(id)
	if trimmed == "" {
		return nil, fmt.Errorf("campaign id is empty")
	}
	lc := strings.ToLower(trimmed)
	for _, bad := range []string{"sealed", "live", "private-rival"} {
		if strings.Contains(lc, bad) {
			return nil, fmt.Errorf("campaign id contains prohibited substring %q", bad)
		}
	}

	// Candidates non‑empty validation.
	if len(candidates) == 0 {
		return nil, fmt.Errorf("no candidates provided")
	}

	// Duplicate candidate detection across all symbols.
	seen := make(map[string]struct{})
	for sym, ids := range candidates {
		if strings.TrimSpace(sym) == "" {
			return nil, fmt.Errorf("symbol key is empty")
		}
		if len(ids) == 0 {
			return nil, fmt.Errorf("symbol %q has empty candidate list", sym)
		}
		for _, cid := range ids {
			if strings.TrimSpace(cid) == "" {
				return nil, fmt.Errorf("symbol %q contains empty candidate id", sym)
			}
			if _, exists := seen[cid]; exists {
				return nil, fmt.Errorf("duplicate candidate id %q", cid)
			}
			seen[cid] = struct{}{}
		}
	}

	// Structural limits.
	if trialCap <= 0 {
		return nil, fmt.Errorf("trial cap must be > 0")
	}
	if computeBudget <= 0 {
		return nil, fmt.Errorf("compute budget must be > 0")
	}
	if trainingWindow <= 0 || validationWindow <= 0 {
		return nil, fmt.Errorf("windows must be > 0")
	}

	// Duplicate checks within falsifiers and negative controls.
	if dup, err := hasDuplicates(falsifiers); dup {
		return nil, fmt.Errorf("duplicate falsifier %w", err)
	}
	if dup, err := hasDuplicates(negativeControls); dup {
		return nil, fmt.Errorf("duplicate negative control %w", err)
	}

	// Immutable copy of slices/maps to preserve immutability.
	candidatesCopy := make(map[string][]string, len(candidates))
	for k, v := range candidates {
		cp := make([]string, len(v))
		copy(cp, v)
		candidatesCopy[k] = cp
	}
	variantsCopy := make(map[string]string, len(horizonVariants))
	for k, v := range horizonVariants {
		variantsCopy[k] = v
	}
	falsifiersCopy := append([]string(nil), falsifiers...)
	negativeCopy := append([]string(nil), negativeControls...)

	camp := &KSLCampaign{
		ID:               trimmed,
		Candidates:       candidatesCopy,
		HorizonVariants:  variantsCopy,
		TrainingWindow:   trainingWindow,
		ValidationWindow: validationWindow,
		TrialCap:         trialCap,
		ComputeBudget:    computeBudget,
		Falsifiers:       falsifiersCopy,
		NegativeControls: negativeCopy,
	}
	return camp, nil
}

// hasDuplicates checks a slice for duplicate entries.
func hasDuplicates(vals []string) (bool, error) {
	seen := make(map[string]struct{}, len(vals))
	for _, v := range vals {
		if strings.TrimSpace(v) == "" {
			continue
		}
		if _, ok := seen[v]; ok {
			return true, fmt.Errorf("%q", v)
		}
		seen[v] = struct{}{}
	}
	return false, nil
}
