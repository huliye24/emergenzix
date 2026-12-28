package strategy

import (
	"errors"
	"fmt"
	"strings"
	"time"
)

// Allowed effect directions.
const (
	KILFE14KILFEEffectPositive KILFE14KILFEEffect = "positive"
	KILFE14KILFEEffectNegative KILFE14KILFEEffect = "negative"
	KILFE14KILFEEffectNeutral  KILFE14KILFEEffect = "neutral"
)

// Allowed comparator operations.
const (
	KILFE14KILFEComparatorAbove KILFE14KILFEComparator = "above"
	KILFE14KILFEComparatorBelow KILFE14KILFEComparator = "below"
	KILFE14KILFEComparatorEqual KILFE14KILFEComparator = "equal"
)

// KILFEEffect is a typed string representing the expected directional effect.
type KILFE14KILFEEffect string

// KILFEComparator is a typed string for metric comparison.
type KILFE14KILFEComparator string

// KILFEHypothesisContract defines the immutable packet for a GPT‑OSS factor candidate.
// All fields are required and validated on construction.
// The contract is intentionally lightweight – it holds only the metadata and
// validation logic. Any deep evidence referencing or runtime analysis is
// performed by callers such as the EvidenceRegistry.
//
// NOTE: Fields are exported for convenience but are treated as immutable;
// modification should be avoided after construction.
type KILFE14KILFEHypothesisContract struct {
	Hash             string
	ParentHash       string
	Statement        string
	Effect           KILFE14KILFEEffect
	Comparator       KILFE14KILFEComparator
	StartWindow      time.Time
	EndWindow        time.Time
	MetricThresholds map[string]float64
	FailureCriteria  string
	SampleCap        int
	EvidenceIDs      []string
}

var KILFE14allowedMetrics = map[string]struct{}{
	"risk":       {},
	"return":     {},
	"volatility": {},
}

// NewKILFEHypothesisContract constructs a validated contract.
func KILFE14NewKILFEHypothesisContract(
	hash, parentHash string,
	statement string,
	effect KILFE14KILFEEffect,
	comparator KILFE14KILFEComparator,
	start, end time.Time,
	metrics map[string]float64,
	failureCriteria string,
	sampleCap int,
	evidenceIDs []string,
) (*KILFE14KILFEHypothesisContract, error) {
	h := &KILFE14KILFEHypothesisContract{
		Hash:             strings.TrimSpace(hash),
		ParentHash:       strings.TrimSpace(parentHash),
		Statement:        strings.TrimSpace(statement),
		Effect:           effect,
		Comparator:       comparator,
		StartWindow:      start,
		EndWindow:        end,
		MetricThresholds: metrics,
		FailureCriteria:  strings.TrimSpace(failureCriteria),
		SampleCap:        sampleCap,
		EvidenceIDs:      evidenceIDs,
	}
	if err := h.validate(); err != nil {
		return nil, err
	}
	return h, nil
}

func (h *KILFE14KILFEHypothesisContract) validate() error {
	if h.Hash == "" || len(h.Hash) != 64 {
		return errors.New("hash must be a 64‑character string")
	}
	if h.ParentHash == "" || len(h.ParentHash) != 64 {
		return errors.New("parent hash must be a 64‑character string")
	}
	if h.Statement == "" {
		return errors.New("statement cannot be empty")
	}
	if _, ok := KILFE14allowedEffects[string(h.Effect)]; !ok {
		return fmt.Errorf("invalid effect %q", h.Effect)
	}
	if _, ok := KILFE14allowedComparators[string(h.Comparator)]; !ok {
		return fmt.Errorf("invalid comparator %q", h.Comparator)
	}
	if h.StartWindow.IsZero() || h.EndWindow.IsZero() {
		return errors.New("start or end window must be set")
	}
	if !h.StartWindow.Before(h.EndWindow) {
		return errors.New("start window must precede end window")
	}
	if h.MetricThresholds == nil || len(h.MetricThresholds) == 0 {
		return errors.New("metric thresholds cannot be empty")
	}
	for key, val := range h.MetricThresholds {
		if _, ok := KILFE14allowedMetrics[key]; !ok {
			return fmt.Errorf("unknown metric key %q", key)
		}
		if val < 0 {
			return fmt.Errorf("negative threshold for metric %q", key)
		}
	}
	if h.SampleCap <= 0 {
		return errors.New("sample cap must be > 0")
	}
	if len(h.EvidenceIDs) == 0 {
		return errors.New("evidence identifiers cannot be empty")
	}
	if _, err := duplicates(h.EvidenceIDs); err != nil {
		return fmt.Errorf("duplicate evidence IDs: %w", err)
	}
	return nil
}

// allowed effects map for quick lookup.
var KILFE14allowedEffects = map[string]struct{}{
	string(KILFE14KILFEEffectPositive): {},
	string(KILFE14KILFEEffectNegative): {},
	string(KILFE14KILFEEffectNeutral):  {},
}

// allowed comparators map.
var KILFE14allowedComparators = map[string]struct{}{
	string(KILFE14KILFEComparatorAbove): {},
	string(KILFE14KILFEComparatorBelow): {},
	string(KILFE14KILFEComparatorEqual): {},
}
