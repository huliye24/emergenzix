package strategy

import (
	"errors"
	"fmt"
	"sort"
	"strings"
)

// KILFS06Confidence represents the confidence level of a mechanism hypothesis.
// It is deliberately limited to a closed set for deterministic handling.
// UNKNOWN indicates evidence is missing or inconclusive.
// KNOWN indicates sufficient evidence exists.
// The string values are lowercase for stable comparison.

type KILFS06Confidence string

const (
	KILFS06ConfidenceUnknown KILFS06Confidence = "unknown"
	KILFS06ConfidenceKnown   KILFS06Confidence = "known"
)

// KILFS06Mechanism catalogs a single factor mechanism hypothesis.
// The struct is immutable after construction.
// All fields are exported so tests and consumers can inspect them.
// The canonical ID is deterministically derived from the sorted labels, source, and version.
// The ID is formatted as: "<label1>-<label2>-…-@<source>:<version>".
// Example: labels {"reversal", "momentum"}, source "FE14", version "v1" =>
// "momentum-reversal@fe14:v1".

type KILFS06Mechanism struct {
	ID         string
	Labels     []string
	Source     string
	Version    string
	Lineage    []string
	Evidence   []string
	Confidence KILFS06Confidence
}

// kilfs06AllowedLabels contains the stable vocabulary approved by the taxonomy.
// The list is kept lowercase to simplify normalization.
var kilfs06AllowedLabels = map[string]struct{}{
	"trend":       {},
	"momentum":    {},
	"reversal":    {},
	"basis":       {},
	"funding":     {},
	"oi":          {},
	"positioning": {},
	"liquidity":   {},
	"orderflow":   {},
	"volatility":  {},
	"crossasset":  {},
}

// KILFS06NewMechanism creates a new immutable mechanism hypothesis.
// It validates input, normalises labels, and computes a stable ID.
// Validation errors are descriptive and returned as error.
func KILFS06NewMechanism(labels []string, source, version string, lineage, evidence []string, confidence KILFS06Confidence) (*KILFS06Mechanism, error) {
	// Normalise labels: trim, lowercase, ensure uniqueness and validity.
	norm := make([]string, 0, len(labels))
	seen := make(map[string]struct{})
	for _, l := range labels {
		l = strings.TrimSpace(strings.ToLower(l))
		if l == "" {
			continue
		}
		if _, ok := kilfs06AllowedLabels[l]; !ok {
			return nil, fmt.Errorf("label %q is not part of the allowed taxonomy", l)
		}
		if _, dup := seen[l]; dup {
			return nil, fmt.Errorf("duplicate label %q", l)
		}
		seen[l] = struct{}{}
		norm = append(norm, l)
	}
	if len(norm) == 0 {
		return nil, errors.New("at least one label is required")
	}

	// Validate source.
	source = strings.TrimSpace(strings.ToLower(source))
	if source == "" {
		return nil, errors.New("source must not be empty")
	}

	// Validate version.
	version = strings.TrimSpace(strings.ToLower(version))
	if version == "" {
		return nil, errors.New("version must not be empty")
	}

	// Validate confidence.
	if confidence != KILFS06ConfidenceKnown && confidence != KILFS06ConfidenceUnknown {
		return nil, fmt.Errorf("confidence %q is not allowed", confidence)
	}

	// Evidence required.
	if len(evidence) == 0 {
		return nil, errors.New("at least one evidence item is required")
	}

	// Sanitize evidence by trimming whitespace.
	ev := make([]string, 0, len(evidence))
	for _, e := range evidence {
		e = strings.TrimSpace(e)
		if e != "" {
			ev = append(ev, e)
		}
	}
	if len(ev) == 0 {
		return nil, errors.New("evidence items must not be empty strings")
	}

	// Sort labels deterministically.
	sort.Strings(norm)

	// Construct canonical ID.
	id := fmt.Sprintf("%s@%s:%s", strings.Join(norm, "-"), source, version)

	// Copy lineage (may be nil) normalised.
	lin := make([]string, 0, len(lineage))
	for _, l := range lineage {
		l = strings.TrimSpace(l)
		if l != "" {
			lin = append(lin, l)
		}
	}

	return &KILFS06Mechanism{
		ID:         id,
		Labels:     norm,
		Source:     source,
		Version:    version,
		Lineage:    lin,
		Evidence:   ev,
		Confidence: confidence,
	}, nil
}
