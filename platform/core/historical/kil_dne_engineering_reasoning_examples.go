package historical

import (
	"errors"
	"fmt"
	"regexp"
)

// KILDNEDN19Evidence represents a single evidence-backed engineering decision.
// All instances are immutable after creation.
// The struct is intentionally simple so it can be reused across model-agnostic code.
//
// The “ID“ field must be a canonical string of the form "KIL-ID-<num>-<name>",
// e.g. "KIL-ID-1057-ENGINEERING-DECISION".
// The “Label“ field can be any human readable description.
// The “Narrative“ field contains the reasoning or supporting data.
//
// Example usage:
//
//	dec, err := NewKILDNEDN19Evidence("KIL-ID-1057-DEC1", "Decision One", "Tested with ...")
//	if err != nil { ... }
//	_ = dec
type KILDNEDN19Evidence struct {
	ID        string
	Label     string
	Narrative string
}

var kildnedn19IDPattern = regexp.MustCompile(`^KIL-ID-\d+-[A-Z0-9_]+$`)

// NewKILDNEDN19Evidence constructs a new evidence instance.
// It validates the identifier against the canonical form.
func NewKILDNEDN19Evidence(id, label, narrative string) (*KILDNEDN19Evidence, error) {
	if !kildnedn19IDPattern.MatchString(id) {
		return nil, fmt.Errorf("invalid ID %q; must match %v", id, kildnedn19IDPattern)
	}
	if label == "" {
		return nil, errors.New("label must not be empty")
	}
	// Narrative can be empty but is recommended.
	return &KILDNEDN19Evidence{ID: id, Label: label, Narrative: narrative}, nil
}

// ID returns the canonical identifier.
func (k *KILDNEDN19Evidence) IDValue() string { return k.ID }

// Label returns the human readable label.
func (k *KILDNEDN19Evidence) LabelValue() string { return k.Label }

// Narrative returns the full reasoning narrative.
func (k *KILDNEDN19Evidence) NarrativeValue() string { return k.Narrative }

// String implements fmt.Stringer for debugging.
func (k *KILDNEDN19Evidence) String() string {
	return fmt.Sprintf("KILDNEDN19Evidence{ID:%q,Label:%q,Narrative:%q}", k.ID, k.Label, k.Narrative)
}

// Validate ensures the evidence obeys invariants such as non-empty fields.
func (k *KILDNEDN19Evidence) Validate() error {
	if !kildnedn19IDPattern.MatchString(k.ID) {
		return fmt.Errorf("invalid ID %q", k.ID)
	}
	if k.Label == "" {
		return errors.New("label must not be empty")
	}
	return nil
}

// KILDNEDN19ExampleAlternative encapsulates a decision alternative with associated evidence.
// This is a light-weight helper for concrete test cases.
type KILDNEDN19ExampleAlternative struct {
	Description string
	Evidence    *KILDNEDN19Evidence
}

// NewKILDNEDN19ExampleAlternative creates a new alternative with a validation step.
func NewKILDNEDN19ExampleAlternative(description string, evidence *KILDNEDN19Evidence) (*KILDNEDN19ExampleAlternative, error) {
	if description == "" {
		return nil, errors.New("description must not be empty")
	}
	if evidence == nil {
		return nil, errors.New("evidence must be provided")
	}
	if err := evidence.Validate(); err != nil {
		return nil, fmt.Errorf("invalid evidence: %w", err)
	}
	return &KILDNEDN19ExampleAlternative{Description: description, Evidence: evidence}, nil
}

// Copy returns a deep copy of the alternative.
func (a *KILDNEDN19ExampleAlternative) Copy() *KILDNEDN19ExampleAlternative {
	return &KILDNEDN19ExampleAlternative{
		Description: a.Description,
		Evidence:    &KILDNEDN19Evidence{ID: a.Evidence.ID, Label: a.Evidence.Label, Narrative: a.Evidence.Narrative},
	}
}

// Equals checks deep equality.
func (a *KILDNEDN19ExampleAlternative) Equals(other *KILDNEDN19ExampleAlternative) bool {
	if a == nil || other == nil {
		return a == other
	}
	return a.Description == other.Description &&
		a.Evidence.ID == other.Evidence.ID &&
		a.Evidence.Label == other.Evidence.Label &&
		a.Evidence.Narrative == other.Evidence.Narrative
}
