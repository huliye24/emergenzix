package historical

import (
    "errors"
    "fmt"
    "math"
    "sort"
)

// Pearson returns the Pearson correlation coefficient between two equally‑sized
// float64 slices.  It returns NaN if the correlation is undefined due to a
// constant vector or infinite/NaN values.
func Pearson(x, y []float64) float64 {
    if len(x) != len(y) || len(x) == 0 {
        return math.NaN()
    }
    n := float64(len(x))
    // compute means
    var sumX, sumY float64
    for i := 0; i < len(x); i++ {
        sumX += x[i]
        sumY += y[i]
    }
    meanX := sumX / n
    meanY := sumY / n
    var cov, varX, varY float64
    for i := 0; i < len(x); i++ {
        dx := x[i] - meanX
        dy := y[i] - meanY
        cov += dx * dy
        varX += dx * dx
        varY += dy * dy
    }
    denom := math.Sqrt(varX * varY)
    if math.IsNaN(cov) || denom == 0 || math.IsInf(denom, 0) {
        return math.NaN()
    }
    r := cov / denom
    if math.IsNaN(r) || math.IsInf(r, 0) {
        return math.NaN()
    }
    return r
}

// PlaceboResult holds the outcome of a placebo sensitivity calculation.
// Shifts contains the sorted candidate shifts.  Observed is the Pearson
// correlation at shift 0.
// Placebo holds the correlation for each shift in the same order as Shifts.
// Min and Max are the minimum and maximum defined correlations across the
// shifts.  Fraction is the proportion of shifts whose absolute correlation
// is greater than or equal to the absolute observed correlation.
// Undefined correlations (NaN) are ignored for min/max and fraction
// calculations.
// The zero shift is not included in the Placebo slice.

type PlaceboResult struct {
    Shifts     []int
    Observed   float64
    Placebo    []float64
    Min, Max   float64
    Fraction   float64
}

// ComputePlacebo calculates the placebo correlations for a paired finite
// sequence x,y and a list of explicitly provided circular shift values.
// Preconditions: len(x) == len(y) >= 3, shifts are unique and each lies in
// 1..n-1. The result contains the sorted shifts and corresponding
// correlations, plus descriptive statistics.
const MaxPlaceboWork = int64(10_000_000)

func ComputePlacebo(x, y []float64, shifts []int) (*PlaceboResult, error) {
    n := len(x)
    if n < 3 || len(x) != len(y) {
        return nil, errors.New("inputs must be equal length and at least 3")
    }
    if int64(n) > MaxPlaceboWork/int64(max(1, len(shifts))) {
        return nil, errors.New("placebo work exceeds bounded maximum")
    }
    for i := 0; i < n; i++ {
        if math.IsNaN(x[i]) || math.IsInf(x[i], 0) || math.IsNaN(y[i]) || math.IsInf(y[i], 0) {
            return nil, errors.New("inputs must be finite")
        }
    }
    // verify shifts
    seen := make(map[int]bool)
    for _, s := range shifts {
        if s < 1 || s >= n {
            return nil, fmt.Errorf("shift %d out of bounds for length %d", s, n)
        }
        if seen[s] {
            return nil, fmt.Errorf("duplicate shift %d", s)
        }
        seen[s] = true
    }

    observed := Pearson(x, y)

    // create slice for correlations
    corr := make([]float64, len(shifts))
    for i, s := range shifts {
        // build shifted y
        shifted := make([]float64, n)
        for t := 0; t < n; t++ {
            shifted[t] = y[(t+s)%n]
        }
        corr[i] = Pearson(x, shifted)
    }

    // sort shifts and reorder corr accordingly
    type pair struct{ shift int; corr float64 }
    pairs := make([]pair, len(shifts))
    for i, s := range shifts {
        pairs[i] = pair{shift: s, corr: corr[i]}
    }
    sort.Slice(pairs, func(i, j int) bool { return pairs[i].shift < pairs[j].shift })
    sortedShifts := make([]int, len(pairs))
    sortedCorr := make([]float64, len(pairs))
    for i, p := range pairs {
        sortedShifts[i] = p.shift
        sortedCorr[i] = p.corr
    }

    // compute min/max over defined correlations
    var min, max float64
    defined := 0
    for _, c := range sortedCorr {
        if math.IsNaN(c) {
            continue
        }
        if defined == 0 || c < min {
            min = c
        }
        if defined == 0 || c > max {
            max = c
        }
        defined++
    }

    // fraction of |corr| >= |observed|
    obsAbs := math.Abs(observed)
    count := 0
    for _, c := range sortedCorr {
        if math.IsNaN(c) {
            continue
        }
        if math.Abs(c) >= obsAbs {
            count++
        }
    }
    fraction := 0.0
    if defined > 0 {
        fraction = float64(count) / float64(defined)
    }

    return &PlaceboResult{
        Shifts:   sortedShifts,
        Observed: observed,
        Placebo:  sortedCorr,
        Min:      min,
        Max:      max,
        Fraction: fraction,
    }, nil
}
