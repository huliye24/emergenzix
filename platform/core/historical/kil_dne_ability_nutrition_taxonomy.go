package historical

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"strings"
)

// KILDNEDN13NutritionCategory enumerates owner nutrition abilities.
//
// The list is intentionally immutable; add new categories in future releases
// by extending the constants.
//
// Unknown represents an unsupported or malformed skill.
// It is used as the sentinel value for unrecognized tags.
type KILDNEDN13NutritionCategory int

const (
	NutritionFact KILDNEDN13NutritionCategory = iota
	NutritionLogic
	NutritionCausal
	NutritionExperiential
	NutritionNegative
	NutritionEngineering
	NutritionMetacognitive
	NutritionUnknown
)

func (n KILDNEDN13NutritionCategory) String() string {
	switch n {
	case NutritionFact:
		return "Fact"
	case NutritionLogic:
		return "Logic"
	case NutritionCausal:
		return "Causal"
	case NutritionExperiential:
		return "Experiential"
	case NutritionNegative:
		return "Negative"
	case NutritionEngineering:
		return "Engineering"
	case NutritionMetacognitive:
		return "Metacognitive"
	default:
		return "Unknown"
	}
}

// KILDNEDN13EvidenceGrade represents the quality of a supporting evidence source.
// S is the highest quality, D indicates quarantine.
// Unknown is used for unsupported grades.
type KILDNEDN13EvidenceGrade string

const (
	EvidenceS       KILDNEDN13EvidenceGrade = "S"
	EvidenceA       KILDNEDN13EvidenceGrade = "A"
	EvidenceB       KILDNEDN13EvidenceGrade = "B"
	EvidenceC       KILDNEDN13EvidenceGrade = "C"
	EvidenceD       KILDNEDN13EvidenceGrade = "D"
	EvidenceUnknown KILDNEDN13EvidenceGrade = "UNKNOWN"
)

// KILDNEDN13Ability represents a trained unit/task for a nutrition skill.
// All fields are immutable after construction.
//
// The struct is deliberately minimal: it contains the parsed and validated
// values used by the taxonomy and subsequently consumed by experiment
// and quality evaluation layers.
//
// All identifiers are deterministic – the ID is the SHA256 of a JSON
// encoding of the canonical representation.
type KILDNEDN13Ability struct {
	Skill                   KILDNEDN13NutritionCategory
	Primary                 bool
	Tag                     string
	KILDNEDN13EvidenceGrade KILDNEDN13EvidenceGrade
	Task                    string
	Provenance              string
	Rubric                  string
	Synthetic               bool
	Quarantined             bool
	ID                      string
}

// NewKILDNEDN13Ability creates an KILDNEDN13Ability instance from the raw data supplied by the
// owner. The function validates the tag, evidence, and skill, returning an
// error when any of the inputs is unsupported. The ID is computed deterministically
// from the canonical representation.
func NewKILDNEDN13Ability(skillStr string, tagStr string, evidenceStr string, task string, provenance string, rubric string) (*KILDNEDN13Ability, error) {
	skill := kildnedn13ParseNutritionCategory(strings.TrimSpace(strings.ToLower(skillStr)))
	if skill == NutritionUnknown {
		return nil, fmt.Errorf("unsupported skill: %s", skillStr)
	}

	// Parse tag: expect "primary:Fact" or "secondary:Fact"
	keyVal := strings.SplitN(tagStr, ":", 2)
	if len(keyVal) != 2 {
		return nil, fmt.Errorf("malformed tag: %s", tagStr)
	}
	key := strings.TrimSpace(strings.ToLower(keyVal[0]))
	val := strings.TrimSpace(strings.ToLower(keyVal[1]))
	if key != "primary" && key != "secondary" {
		return nil, fmt.Errorf("unsupported tag key: %s", key)
	}
	primary := key == "primary"
	if val != strings.ToLower(skill.String()) {
		return nil, fmt.Errorf("skill mismatch in tag: %s", tagStr)
	}

	// Parse evidence: optionally prefixed by "synthetic:" or "empirical:".
	var gradeStr string
	lowerE := strings.ToLower(strings.TrimSpace(evidenceStr))
	if strings.HasPrefix(lowerE, "synthetic:") {
		gradeStr = strings.TrimSpace(evidenceStr[len("synthetic:"):])
	} else if strings.HasPrefix(lowerE, "empirical:") {
		gradeStr = strings.TrimSpace(evidenceStr[len("empirical:"):])
	} else {
		gradeStr = evidenceStr
	}
	eg := kildnedn13ParseEvidenceGrade(strings.ToUpper(strings.TrimSpace(gradeStr)))
	if eg == EvidenceUnknown {
		return nil, fmt.Errorf("unsupported evidence grade: %s", gradeStr)
	}
	quar := eg == EvidenceD

	synth := strings.HasPrefix(lowerE, "synthetic:")

	// Build a canonical record for hashing. The order of fields must be
	// stable to guarantee deterministic IDs.
	record := struct {
		Skill                   KILDNEDN13NutritionCategory
		Primary                 bool
		Tag                     string
		KILDNEDN13EvidenceGrade KILDNEDN13EvidenceGrade
		Task                    string
		Provenance              string
		Rubric                  string
		Synthetic               bool
		Quarantined             bool
	}{
		Skill:                   skill,
		Primary:                 primary,
		Tag:                     tagStr,
		KILDNEDN13EvidenceGrade: eg,
		Task:                    task,
		Provenance:              provenance,
		Rubric:                  rubric,
		Synthetic:               synth,
		Quarantined:             quar,
	}
	raw, _ := json.Marshal(record)
	hash := sha256.Sum256(raw)
	id := fmt.Sprintf("%X", hash)

	a := &KILDNEDN13Ability{
		Skill:                   skill,
		Primary:                 primary,
		Tag:                     tagStr,
		KILDNEDN13EvidenceGrade: eg,
		Task:                    task,
		Provenance:              provenance,
		Rubric:                  rubric,
		Synthetic:               synth,
		Quarantined:             quar,
		ID:                      id,
	}
	return a, nil
}

func kildnedn13ParseNutritionCategory(s string) KILDNEDN13NutritionCategory {
	switch strings.ToLower(s) {
	case "fact":
		return NutritionFact
	case "logic":
		return NutritionLogic
	case "causal":
		return NutritionCausal
	case "experiential":
		return NutritionExperiential
	case "negative":
		return NutritionNegative
	case "engineering":
		return NutritionEngineering
	case "metacognitive":
		return NutritionMetacognitive
	default:
		return NutritionUnknown
	}
}

func kildnedn13ParseEvidenceGrade(s string) KILDNEDN13EvidenceGrade {
	switch s {
	case "S":
		return EvidenceS
	case "A":
		return EvidenceA
	case "B":
		return EvidenceB
	case "C":
		return EvidenceC
	case "D":
		return EvidenceD
	default:
		return EvidenceUnknown
	}
}

// String returns a human‑readable summary of the KILDNEDN13Ability.
func (a *KILDNEDN13Ability) String() string {
	if a == nil {
		return "<nil>"
	}
	return fmt.Sprintf("%s(%s) [%s]%s%s", a.Skill.String(), a.Task, a.KILDNEDN13EvidenceGrade, a.Rubric, a.Provenance)
}
