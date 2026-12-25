package historical

import "errors"

// SignFlipResult holds the enumeration outcome.
// If AssumptionStatus is non-empty, the inference is considered invalid.
// Numerator/Denominator represent the tail count and total assignments.
// ObservedSum is the sum of the original signed differences.
// N is the number of block differences processed.
// AssumeSymmetry indicates whether independence/symmetry was assumed.
// When AssumeSymmetry is false, the statistics are undefined.
// The function does not mutate the input slice.
//
// Example usage:
//  vals := []int64{1, -1}
//  res, err := EnumerateSignFlip(vals, true)
//  if err != nil { ... }
//  if res.AssumptionStatus == "" { // valid
//      fmt.Printf("p=%.4f\n", float64(res.Numerator)/float64(res.Denominator))
//  }

type SignFlipResult struct {
    Numerator        uint64
    Denominator      uint64
    ObservedSum      int64
    N                int
    AssumptionStatus string
}

// EnumerateSignFlip enumerates all 2^n sign assignments of the input values.
// It returns a SignFlipResult containing the tail count where the absolute sum
// is greater than or equal to the absolute observed sum. The caller declares
// whether independence/symmetry assumptions hold via assumeSymmetry.
// If assumeSymmetry is false, the result reflects an undefined inference
// and the statistic components are zero.
//
// Preconditions:
//   * n must be in [1,18].
//   * abs(value) <= 1e9 for each element.
// Errors are returned for violations.
func EnumerateSignFlip(values []int64, assumeSymmetry bool) (*SignFlipResult, error) {
    n := len(values)
    if n == 0 {
        return nil, errors.New("no values provided")
    }
    if n > 18 {
        return nil, errors.New("n exceeds maximum 18")
    }
    for _, v := range values {
        if v > 1_000_000_000 || v < -1_000_000_000 {
            return nil, errors.New("value out of allowed bounds")
        }
    }

    // Compute observed sum.
    var observedSum int64
    for _, v := range values {
        observedSum += v
    }

    absObserved := absInt64(observedSum)

    if !assumeSymmetry {
        // Inference cannot be made.
        return &SignFlipResult{
            Numerator:        0,
            Denominator:      0,
            ObservedSum:      observedSum,
            N:                n,
            AssumptionStatus: "invalid assumption",
        }, nil
    }

    total := uint64(1) << n
    var numerator uint64

    // Identify indices that are non-zero.
    var nonZeroIdx []int
    for i, v := range values {
        if v != 0 {
            nonZeroIdx = append(nonZeroIdx, i)
        }
    }

    if len(nonZeroIdx) == 0 {
        // All values zero: every assignment satisfies criterion.
        numerator = total
    } else if len(nonZeroIdx) == n {
        // No zeros: evaluate all assignments.
        var count uint64
        for mask := uint64(0); mask < total; mask++ {
            var sum int64
            for i, v := range values {
                if (mask>>i)&1 == 1 {
                    sum -= v
                } else {
                    sum += v
                }
            }
            if absInt64(sum) >= absObserved {
                count++
            }
        }
        numerator = count
    } else {
        // Some zeros present: enumerate only over non-zero indices.
        m := len(nonZeroIdx)
        totalNonZero := uint64(1) << m
        for mask := uint64(0); mask < totalNonZero; mask++ {
            var sum int64
            for i, idx := range nonZeroIdx {
                v := values[idx]
                if (mask>>i)&1 == 1 {
                    sum -= v
                } else {
                    sum += v
                }
            }
            // Zero values do not affect sum.
            if absInt64(sum) >= absObserved {
                numerator++
            }
        }
        // Each assignment of the non-zero values has 2^(zero count)
        // equivalent assignments once zeros (which never affect the sum) are
        // included in the full 2^n enumeration.
        numerator *= uint64(1) << uint(n-m)
    }

    return &SignFlipResult{
        Numerator:        numerator,
        Denominator:      total,
        ObservedSum:      observedSum,
        N:                n,
        AssumptionStatus: "",
    }, nil
}

func absInt64(v int64) int64 {
    if v < 0 {
        return -v
    }
    return v
}
