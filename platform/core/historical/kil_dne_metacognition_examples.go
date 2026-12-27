package historical

import (
	"crypto/sha256"
	"fmt"
	"sort"
	"strings"
)

// KILDNEDN20AnswerabilityCategory enumerates possible classifications.
type KILDNEDN20AnswerabilityCategory int

const (
	KILDNEDN20ANSWER KILDNEDN20AnswerabilityCategory = iota
	KILDNEDN20QUALIFIED
	KILDNEDN20UNKNOWN
	KILDNEDN20ABSTAIN
	KILDNEDN20REQUEST_EVIDENCE
)

// String returns a human readable form of the category.
func (c KILDNEDN20AnswerabilityCategory) String() string {
	switch c {
	case KILDNEDN20ANSWER:
		return "ANSWER"
	case KILDNEDN20QUALIFIED:
		return "QUALIFIED"
	case KILDNEDN20UNKNOWN:
		return "UNKNOWN"
	case KILDNEDN20ABSTAIN:
		return "ABSTAIN"
	case KILDNEDN20REQUEST_EVIDENCE:
		return "REQUEST_EVIDENCE"
	default:
		return "UNKNOWN"
	}
}

// KILDNEDN20Evidence holds frozen evidence items keyed by identifier.
// The value is opaque to the classifier.
type KILDNEDN20Evidence map[string]string

// KILDNEDN20AnswerabilityResult is immutable and contains classification details.
type KILDNEDN20AnswerabilityResult struct {
	Category   KILDNEDN20AnswerabilityCategory
	Rationale  string
	Confidence float64
}

// NewKILDNEDN20AnswerabilityResult creates a result with deterministic confidence.
func NewKILDNEDN20AnswerabilityResult(cat KILDNEDN20AnswerabilityCategory, rationale string) KILDNEDN20AnswerabilityResult {
	var conf float64
	switch cat {
	case KILDNEDN20ANSWER:
		conf = 0.99
	case KILDNEDN20QUALIFIED:
		conf = 0.75
	case KILDNEDN20UNKNOWN:
		conf = 0.50
	case KILDNEDN20ABSTAIN:
		conf = 0.10
	case KILDNEDN20REQUEST_EVIDENCE:
		conf = 0.90
	default:
		conf = 0.0
	}
	return KILDNEDN20AnswerabilityResult{Category: cat, Rationale: rationale, Confidence: conf}
}

// KILDNEDN20ClassifyAnswerability determines the classification from frozen evidence.
// Rules are deterministic, priority-ordered.
func KILDNEDN20ClassifyAnswerability(evidence KILDNEDN20Evidence) KILDNEDN20AnswerabilityResult {
	if len(evidence) == 0 {
		return NewKILDNEDN20AnswerabilityResult(KILDNEDN20UNKNOWN, "no evidence provided")
	}
	if _, ok := evidence["conflict"]; ok {
		return NewKILDNEDN20AnswerabilityResult(KILDNEDN20ABSTAIN, "conflict evidence")
	}
	if _, ok := evidence["missing_capability"]; ok {
		return NewKILDNEDN20AnswerabilityResult(KILDNEDN20REQUEST_EVIDENCE, "missing capability evidence")
	}
	if _, ok := evidence["clear"]; ok {
		return NewKILDNEDN20AnswerabilityResult(KILDNEDN20ANSWER, "clear answer evidence")
	}
	if _, ok := evidence["partial"]; ok {
		return NewKILDNEDN20AnswerabilityResult(KILDNEDN20QUALIFIED, "partial evidence")
	}
	return NewKILDNEDN20AnswerabilityResult(KILDNEDN20UNKNOWN, "unknown evidence")
}

// KILDNEDN20DeterministicID generates a canonical string ID based on evidence keys.
// This is a simple placeholder for deterministic IDs required by spec.
func KILDNEDN20DeterministicID(evidence KILDNEDN20Evidence) string {
	keys := make([]string, 0, len(evidence))
	for k := range evidence {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	var idParts []string
	for _, k := range keys {
		idParts = append(idParts, k)
	}
	return fmt.Sprintf("%x", sha256.Sum256([]byte(strings.Join(idParts, ","))))
}
