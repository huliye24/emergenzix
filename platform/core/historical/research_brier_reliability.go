package historical

import (
    "errors"
    "math"
)

// Bin holds statistics for a single probability bin.
// Count: number of samples falling into the bin.
// MeanProb: average predicted probability in the bin.
// MeanOutcome: observed fraction of 1s in the bin.
// For empty bins, Count = 0 and MeanProb/MeanOutcome are NaN.
const nBins = 100

// Bin represents a single probability bin used in reliability analysis.
type Bin struct {
    Count       int
    MeanProb    float64
    MeanOutcome float64
}

// BrierReliability holds overall Brier score and bin-wise calibration data.
type BrierReliability struct {
    N    int
    Brier float64
    Bins  []Bin
    ECE   float64
}

// ComputeBrierReliability calculates Brier score, bin statistics and Expected Calibration Error.
func ComputeBrierReliability(probs []float64, outcomes []int, binCount ...int) (*BrierReliability, error) {
    if len(probs) == 0 || len(outcomes) == 0 {
        return nil, errors.New("empty input slices")
    }
    if len(probs) != len(outcomes) {
        return nil, errors.New("lengths of probs and outcomes differ")
    }
    binN := nBins
    if len(binCount) > 1 {
        return nil, errors.New("at most one fixed bin count may be supplied")
    }
    if len(binCount) == 1 {
        if binCount[0] < 1 || binCount[0] > 100 {
            return nil, errors.New("bin count must be in 1..100")
        }
        binN = binCount[0]
    }
    n := len(probs)

    bins := make([]Bin, binN)
    for i := 0; i < n; i++ {
        p := probs[i]
        y := outcomes[i]
        if math.IsNaN(p) || math.IsInf(p, 0) {
            return nil, errors.New("probability contains NaN or Inf")
        }
        if p < 0.0 || p > 1.0 {
            return nil, errors.New("probability out of [0,1] bounds")
        }
        if y != 0 && y != 1 {
            return nil, errors.New("outcome must be 0 or 1")
        }
        idx := int(p * float64(binN))
        if idx >= binN {
            idx = binN - 1
        }
        bin := &bins[idx]
        bin.Count++
        bin.MeanProb += p
        bin.MeanOutcome += float64(y)
    }

    eceWeight := 0.0
    for i := 0; i < binN; i++ {
        bin := &bins[i]
        if bin.Count == 0 {
            bin.MeanProb = math.NaN()
            bin.MeanOutcome = math.NaN()
            continue
        }
        bin.MeanProb /= float64(bin.Count)
        bin.MeanOutcome /= float64(bin.Count)
        eceWeight += float64(bin.Count) * math.Abs(bin.MeanProb-bin.MeanOutcome)
    }

    // Compute Brier score
    brierSum := 0.0
    for i := 0; i < n; i++ {
        p := probs[i]
        y := float64(outcomes[i])
        diff := p - y
        brierSum += diff * diff
    }
    brierScore := brierSum / float64(n)
    ece := eceWeight / float64(n)

    return &BrierReliability{N: n, Brier: brierScore, Bins: bins, ECE: ece}, nil
}

