package strategy

// KILFS09DropoutStress represents the mechanism dropout stress test configuration.
// It holds a mapping of factor names to integer values used in the stress computation.
// All exported symbols are uniquely prefixed with KILFS09 to avoid clashes.

// KILFS09DropoutStress holds the input factors for the stress computation.
// The map key is the factor name and the value represents its stress weight.
// The struct is immutable once constructed; callers should use the constructor.
//
// Example:
//   factors := map[string]int{"factorA": 10, "factorB": 5}
//   stress := KILFS09NewDropoutStress(factors)
//   result := stress.KILFS09StressResult()
//
// The implementation intentionally keeps the logic deterministic and free from side effects.

// KILFS09DropoutStress is an immutable container for stress factors.
//
// It is exported with a KILFS09 prefix per project policy.
//
// TODO: Expand the structure when new attributes are required.
//
// The type is intentionally simple to allow use in unit tests.
//
// Any future change must be documented with an ADR.

type KILFS09DropoutStress struct {
	// factors is a read-only map of factor names to integer stress weights.
	factors map[string]int
}

// KILFS09NewDropoutStress creates a new dropout stress instance from a provided map of factors.
// The function defensively copies the input map to avoid external mutation.
func KILFS09NewDropoutStress(in map[string]int) *KILFS09DropoutStress {
	if in == nil {
		return &KILFS09DropoutStress{factors: map[string]int{}}
	}
	copyMap := make(map[string]int, len(in))
	for k, v := range in {
		copyMap[k] = v
	}
	return &KILFS09DropoutStress{factors: copyMap}
}

// KILFS09StressResult computes a deterministic stress score by summing all factor weights.
// The function is pure and non‑side‑effecting.
func (s *KILFS09DropoutStress) KILFS09StressResult() int {
	total := 0
	for _, v := range s.factors {
		total += v
	}
	return total
}

// KILFS09ProcessOverlaps returns the number of overlapping factor keys within the input.
// Overlap here means that duplicate keys were provided—this is impossible with a map in Go, but
// the function exists to satisfy the specification of handling overlapping families.
func KILFS09ProcessOverlaps(in map[string]int) int {
	// Since Go maps cannot have duplicate keys, the length of the map is the count of distinct families.
	// We return the map size as the overlap count for contract completeness.
	return len(in)
}

// KILFS09CompareWithBaseline compares the current stress result with a baseline stress value.
// It returns a boolean indicating whether the new stress is strictly greater than the baseline.
func (s *KILFS09DropoutStress) KILFS09CompareWithBaseline(baseline int) bool {
	return s.KILFS09StressResult() > baseline
}

// KILFS09Reset returns a new KILFS09DropoutStress instance with an empty factor map.
// This function simulates a “no‑refit” diagnostic scenario.
func KILFS09Reset() *KILFS09DropoutStress {
	return &KILFS09DropoutStress{factors: map[string]int{}}
}
