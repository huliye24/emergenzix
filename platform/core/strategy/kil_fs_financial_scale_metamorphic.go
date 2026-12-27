package strategy

import "math"

// KILFS05TransformSpec defines a transformation that the auditor can apply.
// The Factor field is the conversion factor that should be applied to the
// "before" value to produce the expected "after" value.
// The Name is for debugging purposes only.
//
// This primitive focuses on symmetric unit-to-unit transformations such as
// price scale changes or base denomination conversion. It performs a
// simple dimensional ratio sanity check.
//
// All values are expected to be non-zero floats; a zero value indicates an
// invalid test case.
//
// The tolerance controls acceptable floating point drift.
//
// The decision whether the invariance should hold is implicit: if the
// factor is non-zero you expect the ratio after/before to equal factor
// within the tolerance.  The function returns false if the check fails
// or the input is invalid.
//
// The caller cannot change global state – the function is effectively
// pure and deterministic.

type KILFS05TransformSpec struct {
	Name   string
	Factor float64
}

// KILFS05CheckInvariant determines if a before/after pair respects the
// transformation described by spec within the provided tolerance.
// It returns (true, nil) when the ratio after/before matches spec.Factor
// within tolerance.  When the ratio deviates outside tolerance it returns
// (false, nil).  Any malformed inputs produce a non‑nil error.
//
// The function is thread‑safe and has no side effects.
func KILFS05CheckInvariant(spec KILFS05TransformSpec, before, after, tolerance float64) (bool, error) {
	if spec.Factor == 0 {
		return false, KILFS05ErrUndefinedFactor
	}
	if before == 0 {
		return false, KILFS05ErrZeroBefore
	}
	ratio := after / before
	if math.Abs(ratio-spec.Factor) <= tolerance {
		return true, nil
	}
	return false, nil
}

// KILFS05ErrUndefinedFactor signifies that the spec lacked a conversion factor.
// This is not a fatal error but indicates that the caller supplied an
// incomplete transformation.
var KILFS05ErrUndefinedFactor = kilfs05ErrorString("undefined conversion factor")

// KILFS05ErrZeroBefore indicates a zero "before" value, which is meaningless for
// ratio calculation.
var KILFS05ErrZeroBefore = kilfs05ErrorString("before value is zero")

// kilfs05ErrorString implements the error interface for static error values.
// It avoids heap allocations for these small, immutable errors.
//
// The standard library's errors.New would do the same but this keeps the
// style consistent with other primitives in the repo.
//
// TODO: replace with fmt.Errorf when more context is needed.
func kilfs05ErrorString(str string) error { return kilfs05ErrorImpl(str) }

// kilfs05ErrorImpl is a very small implementation of error which stores a static string.
// This pattern is used elsewhere in the repository for lightweight errors.
// It is intentionally implemented directly here to avoid importing fmt.
// It satisfies the built‑in error interface.
type kilfs05ErrorImpl string

func (e kilfs05ErrorImpl) Error() string { return string(e) }
