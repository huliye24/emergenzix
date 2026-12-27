package historical

import (
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"
)

// KILRDAPRD04Data represents a synthetic model data payload.
// The fields are intentionally simple to focus on canonical semantics.
// All exported identifiers must use the KILRDAPRD04 prefix.
//
// The struct is immutable once constructed.
// Users should copy values when modification is required.
type KILRDAPRD04Data struct {
	ID    string
	Name  string
	Units string
	Value float64
	Flags []string
}

// KILRDAPRD04JSONAdapter serializes/deserializes KILRDAPRD04Data to/from JSON.
// It is a minimal wrapper over encoding/json to enforce error checking.
type KILRDAPRD04JSONAdapter struct{}

// EncodeData serializes a KILRDAPRD04Data instance into a JSON string.
func (KILRDAPRD04JSONAdapter) EncodeData(d KILRDAPRD04Data) (string, error) {
	b, err := json.Marshal(d)
	if err != nil {
		return "", fmt.Errorf("KILRDAPRD04JSONAdapter encode: %w", err)
	}
	return string(b), nil
}

// DecodeData deserializes a JSON string into a KILRDAPRD04Data instance.
func (KILRDAPRD04JSONAdapter) DecodeData(s string) (KILRDAPRD04Data, error) {
	var d KILRDAPRD04Data
	if err := json.Unmarshal([]byte(s), &d); err != nil {
		return KILRDAPRD04Data{}, fmt.Errorf("KILRDAPRD04JSONAdapter decode: %w", err)
	}
	// Basic validation: all required fields present
	if d.ID == "" || d.Name == "" || d.Units == "" {
		return KILRDAPRD04Data{}, errors.New("KILRDAPRD04JSONAdapter decode: missing required field")
	}
	return d, nil
}

// KILRDAPRD04CustomAdapter serializes/deserializes KILRDAPRD04Data into a plain string format.
// The format is: ID|Name|Units|Value|Flags
// Flags are comma-separated; an empty Flags list is represented by an empty string.
// This adapter emulates a hypothetical legacy protocol.
type KILRDAPRD04CustomAdapter struct{}

// EncodeData serializes a KILRDAPRD04Data instance into the custom string format.
func (KILRDAPRD04CustomAdapter) EncodeData(d KILRDAPRD04Data) (string, error) {
	// Ensure all required fields are present
	if d.ID == "" || d.Name == "" || d.Units == "" {
		return "", errors.New("KILRDAPRD04CustomAdapter encode: missing required field")
	}
	// Format Flags as comma-separated list
	flags := strings.Join(d.Flags, ",")
	// Use a pipe separator; Value is stringified with full precision
	return fmt.Sprintf("%s|%s|%s|%s|%s", d.ID, d.Name, d.Units, strconv.FormatFloat(d.Value, 'g', -1, 64), flags), nil
}

// DecodeData parses a custom string format into a KILRDAPRD04Data instance.
func (KILRDAPRD04CustomAdapter) DecodeData(s string) (KILRDAPRD04Data, error) {
	parts := strings.SplitN(s, "|", 5)
	if len(parts) != 5 {
		return KILRDAPRD04Data{}, errors.New("KILRDAPRD04CustomAdapter decode: payload malformed")
	}
	value, err := strconv.ParseFloat(parts[3], 64)
	if err != nil {
		return KILRDAPRD04Data{}, fmt.Errorf("KILRDAPRD04CustomAdapter decode: invalid value: %w", err)
	}
	var flags []string
	if parts[4] != "" {
		flags = strings.Split(parts[4], ",")
	}
	d := KILRDAPRD04Data{ID: parts[0], Name: parts[1], Units: parts[2], Value: value, Flags: flags}
	// Basic validation: required fields non-empty
	if d.ID == "" || d.Name == "" || d.Units == "" {
		return KILRDAPRD04Data{}, errors.New("KILRDAPRD04CustomAdapter decode: missing required field")
	}
	return d, nil
}

// KILRDAPRD04Compare compares two KILRDAPRD04Data instances for canonical equality.
// It returns the first field difference or nil if they are equal.
func KILRDAPRD04Compare(a, b KILRDAPRD04Data) error {
	if a.ID != b.ID {
		return fmt.Errorf("ID mismatch: %s != %s", a.ID, b.ID)
	}
	if a.Name != b.Name {
		return fmt.Errorf("Name mismatch: %s != %s", a.Name, b.Name)
	}
	if a.Units != b.Units {
		return fmt.Errorf("Units mismatch: %s != %s", a.Units, b.Units)
	}
	if a.Value != b.Value {
		return fmt.Errorf("Value mismatch: %v != %v", a.Value, b.Value)
	}
	if len(a.Flags) != len(b.Flags) {
		return fmt.Errorf("Flags length mismatch: %d != %d", len(a.Flags), len(b.Flags))
	}
	for i := range a.Flags {
		if a.Flags[i] != b.Flags[i] {
			return fmt.Errorf("Flags[%d] mismatch: %s != %s", i, a.Flags[i], b.Flags[i])
		}
	}
	return nil
}

// KILRDAPRD04MaskUnknownMask sets unknown fields to a sentinel value.
// This function demonstrates how unsupported features are masked.
func KILRDAPRD04MaskUnknownMask(d *KILRDAPRD04Data) {
	if d == nil {
		return
	}
	// In this synthetic example we don't have unknown fields.
	// The function exists to satisfy the requirement of masking unknown data.
	// A real implementation would scrub any unknown JSON keys.
}
