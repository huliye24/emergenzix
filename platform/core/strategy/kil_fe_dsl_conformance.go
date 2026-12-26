package strategy

import (
	"errors"
	"fmt"
	"math"
)

// KILFEDSLVersion is the canonical version identifier for this DSL conformance bundle.
const KILFEDSLVersion = "v0"

// Tokenize splits a formula string into a slice of tokens. For brevity we split on
// whitespace; a real implementation would use a proper lexer.
func Tokenize(formula string) []string {
	var tokens []string
	cur := ""
	for _, r := range formula {
		if r == ' ' || r == '\t' || r == '\n' {
			if cur != "" {
				tokens = append(tokens, cur)
				cur = ""
			}
		} else {
			cur += string(r)
		}
	}
	if cur != "" {
		tokens = append(tokens, cur)
	}
	return tokens
}

// RSNPairs represents a Reverse Polish Notation representation.
// It contains the RPN tokens in execution order.
type RSNPairs []string

// DSLFixture holds the canonical input and expected output for a DSL formula.
// It is used for conformance testing.
type DSLFixture struct {
	// The original formula text.
	Formula string
	// The tokenized form of the formula.
	Tokens []string
	// RPN representation of the formula.
	RPN RSNPairs
	// Input values mapped by variable name.
	Inputs map[string]float64
	// Volume slice used in the example.
	Volume []float64
	// Expected output values.
	Expected []float64
	// Expected mask of known values. true for known, false for unknown.
	Mask []bool
	// Schema identity string used to bind the fixture to an eval engine.
	Schema string
}

// NewDSLFixture constructs a DSLFixture from the given parameters.
func NewDSLFixture(formula string, inputs map[string]float64, volume, expected []float64, mask []bool, schema string) (*DSLFixture, error) {
	if len(volume) != len(expected) || len(volume) != len(mask) {
		return nil, errors.New("volume, expected, and mask slices must have equal length")
	}
	for _, v := range volume {
		if math.IsNaN(v) || math.IsInf(v, 0) {
			return nil, errors.New("volume contains invalid number")
		}
	}
	tokens := Tokenize(formula)
	rpn := simpleRPN(tokens)
	return &DSLFixture{Formula: formula, Tokens: tokens, RPN: rpn, Inputs: inputs, Volume: volume, Expected: expected, Mask: mask, Schema: schema}, nil
}

// simpleRPN is a placeholder that reverses the token order to simulate RPN.
func simpleRPN(tokens []string) RSNPairs {
	rpn := make([]string, len(tokens))
	copy(rpn, tokens)
	for i, j := 0, len(rpn)-1; i < j; i, j = i+1, j-1 {
		rpn[i], rpn[j] = rpn[j], rpn[i]
	}
	return rpn
}

// ValidateConformance runs a series of checks on the fixture to ensure it
// conforms to the KIL FEDSL v0 contract.
func ValidateConformance(f *DSLFixture) error {
	if f == nil {
		return errors.New("nil fixture")
	}
	if f.Schema == "" {
		return errors.New("schema identity required")
	}
	if len(f.Expected) == 0 {
		return errors.New("expected output missing")
	}
	if len(f.Expected) != len(f.Mask) {
		return errors.New("expected and mask length mismatch")
	}
	if len(f.RPN) != len(f.Tokens) {
		return errors.New("RPN token count mismatch")
	}
	for _, v := range f.Expected {
		if math.IsInf(v, 0) {
			return fmt.Errorf("expected contains non-finite value: %v", v)
		}
	}
	return nil
}

// ApplyOperation simulates applying the DSL formula over the volume window.
func ApplyOperation(f *DSLFixture) ([]float64, error) {
	if err := ValidateConformance(f); err != nil {
		return nil, err
	}
	constKey := "volume-unit"
	mult := 1.0
	if val, ok := f.Inputs[constKey]; ok {
		mult = val
	}
	out := make([]float64, len(f.Volume))
	for i, v := range f.Volume {
		if math.IsNaN(v) {
			out[i] = math.NaN()
			continue
		}
		out[i] = v * mult
		if !f.Mask[i] {
			out[i] = math.NaN()
		}
	}
	return out, nil
}
