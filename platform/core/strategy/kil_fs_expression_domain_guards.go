package strategy

import (
	"math"
)

// KILFS03Interval represents a mathematical kilfs03Interval with optional open endpoints and an unknown flag.
// All kilfs03Interval endpoints are finite float64 values unless Unknown is true, in which case the kilfs03Interval
// is treated as an arbitrary or unbounded value and safety checks return UNKNOWN.
// The kilfs03Interval may be open or closed on either endpoint.
// Example: [1,2] is {Min:1, Max:2, MinOpen:false, MaxOpen:false, Unknown:false}
// Example: (0,10] is {Min:0, Max:10, MinOpen:true, MaxOpen:false, Unknown:false}
// Example: unknown kilfs03Interval is {Unknown:true}.
//
// The struct is intentionally simple: endpoints may be negative, zero, or positive.
// The safety checks below treat math.Inf or NaN as unknown.
//
// KILFS03SafetyResult is an enumeration of safety states that result from evaluating
// an operator applied to one or more intervals.
//
//    KILFS03_PROVEN_SAFE   – The operation is guaranteed to be safe with respect to
//                              domain rules (no division by zero, log of
//                              non‑positive, etc.).
//    KILFS03_PROVEN_INVALID – The operation is provably invalid: e.g., log of a
//                              negative number, sqrt of a negative number, etc.
//    KILFS03_NEEDS_GUARD   – The operation potentially crosses a domain boundary
//                              (e.g., division by an kilfs03Interval that may contain zero,
//                              log of an kilfs03Interval spanning zero).  A guard is
//                              required.
//    KILFS03_UNKNOWN       – The safety of the operation cannot be determined
//                              because the input kilfs03Interval(s) are unknown or contain
//                              infinite/NaN values.
//
// This file focuses on a conservative subset of arithmetic operators and does not
// implement full kilfs03Interval arithmetic.

// KILFS03Interval represents a bounded or unbounded kilfs03Interval.
type KILFS03Interval struct {
	Min     float64
	Max     float64
	MinOpen bool
	MaxOpen bool
	Unknown bool
}

// KILFS03SafetyResult describes the outcome of a domain check.
type KILFS03SafetyResult int

const (
	KILFS03_PROVEN_SAFE    KILFS03SafetyResult = iota // Safe: no domain violations.
	KILFS03_PROVEN_INVALID                            // Invalid: proven violation (e.g., log of negative).
	KILFS03_NEEDS_GUARD                               // Guard required.
	KILFS03_UNKNOWN                                   // Unknown safety.
)

// KILFS03CheckExpressionDomain checks the safety of applying the binary operator {
// op} to one or two KILFS03Interval operands. Supported operators are:
//
//	"+"  "-"  "*"  "/"  "log"  "sqrt"
//
// If the input kilfs03Interval(s) contain UNKNOWN values or infinite/NaN endpoints, the
// result is KILFS03_UNKNOWN.
// The function is conservative: if it cannot prove safety it returns NEEDS_GUARD
// instead of attempting approximate inference.
func KILFS03CheckExpressionDomain(op string, operands ...KILFS03Interval) KILFS03SafetyResult {
	if len(operands) == 0 {
		return KILFS03_UNKNOWN
	}

	// Reject when any operand is unknown or contains infinite or NaN values.
	for _, iv := range operands {
		if iv.Unknown {
			return KILFS03_UNKNOWN
		}
		if math.IsInf(iv.Min, 0) || math.IsInf(iv.Max, 0) || math.IsNaN(iv.Min) || math.IsNaN(iv.Max) {
			return KILFS03_UNKNOWN
		}
	}

	// Helper to determine whether zero lies within the kilfs03Interval.
	includesZero := func(iv KILFS03Interval) bool {
		// Zero inside if open boundaries exclude it but endpoints equal zero.
		if !iv.MinOpen && iv.Min == 0 {
			return true
		}
		if !iv.MaxOpen && iv.Max == 0 {
			return true
		}
		return iv.Min < 0 && iv.Max > 0
	}

	switch op {
	case "/":
		// Only two operands: numerator / denominator
		if len(operands) != 2 {
			return KILFS03_UNKNOWN
		}
		denom := operands[1]
		if includesZero(denom) {
			return KILFS03_NEEDS_GUARD
		}
		return KILFS03_PROVEN_SAFE

	case "sqrt":
		if len(operands) != 1 {
			return KILFS03_UNKNOWN
		}
		a := operands[0]
		if a.Max < 0 || (a.Max == 0 && !a.MaxOpen) {
			return KILFS03_PROVEN_INVALID
		}
		if a.Min < 0 && !(a.Min == 0 && !a.MinOpen) {
			return KILFS03_NEEDS_GUARD
		}
		return KILFS03_PROVEN_SAFE

	case "log":
		if len(operands) != 1 {
			return KILFS03_UNKNOWN
		}
		a := operands[0]
		if a.Max <= 0 && (a.Max < 0 || !a.MaxOpen) {
			return KILFS03_PROVEN_INVALID
		}
		if a.Min > 0 {
			return KILFS03_PROVEN_SAFE
		}
		// Interval crosses zero or includes zero
		if includesZero(a) {
			return KILFS03_NEEDS_GUARD
		}
		// Excludes zero but Min <=0 < Max? Actually covered by includesZero.
		return KILFS03_NEEDS_GUARD

	case "+", "-", "*":
		if len(operands) != 2 {
			return KILFS03_UNKNOWN
		}
		a, b := operands[0], operands[1]
		// Conservative overflow check: if either kilfs03Interval can produce a value
		// beyond the representable range, request guard.
		overflow := false
		// Use a simple heuristic: if any endpoint magnitude > 0.9*math.MaxFloat64
		threshold := 0.9 * math.MaxFloat64
		if math.Abs(a.Min) > threshold || math.Abs(a.Max) > threshold || math.Abs(b.Min) > threshold || math.Abs(b.Max) > threshold {
			overflow = true
		}
		// Evaluate explicit overflow using inf result
		switch {
		case op == "+":
			sumMin := a.Min + b.Min
			sumMax := a.Max + b.Max
			if math.IsInf(sumMin, 0) || math.IsInf(sumMax, 0) {
				overflow = true
			}
		case op == "-":
			diffMin := a.Min - b.Max
			diffMax := a.Max - b.Min
			if math.IsInf(diffMin, 0) || math.IsInf(diffMax, 0) {
				overflow = true
			}
		case op == "*":
			prod1 := a.Min * b.Min
			prod2 := a.Min * b.Max
			prod3 := a.Max * b.Min
			prod4 := a.Max * b.Max
			if math.IsInf(prod1, 0) || math.IsInf(prod2, 0) || math.IsInf(prod3, 0) || math.IsInf(prod4, 0) {
				overflow = true
			}
		}
		if overflow {
			return KILFS03_NEEDS_GUARD
		}
		return KILFS03_PROVEN_SAFE

	default:
		return KILFS03_UNKNOWN
	}
}

// The following helpers are small utilities used only within the test suite.
// They are not exported because the task specification asks for unique
// KILFS03-prefixed symbols.

// kilfs03Interval creates a closed kilfs03Interval [min,max].
func kilfs03Interval(min, max float64) KILFS03Interval {
	return KILFS03Interval{Min: min, Max: max, MinOpen: false, MaxOpen: false, Unknown: false}
}

// kilfs03UnknownInterval returns an kilfs03Interval marked unknown.
func kilfs03UnknownInterval() KILFS03Interval {
	return KILFS03Interval{Unknown: true}
}
