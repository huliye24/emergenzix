package historical

import (
	"errors"
	"math"
	"sort"
)

// ConcentrationResult holds summary of concentration diagnostics for a cohort of
// signed contributions, separated by positive gains and absolute negative losses.
//
// Totals preserve input units. Shares and HHI are dimensionless.
// If a total quantity is zero, the corresponding share is math.NaN() so that the
// denominator is explicitly undefined.
//
// TopK counts indicate how many actual entries were used (<= topK) when
// reporting TopK sums and shares.
//
// The HHI is computed as the sum of squared contribution shares for
// non‑negative contributions. The loss HHI is computed over the absolute
// negative losses.
//
// The function does not mutate its input map and works on float64 values.
// PayoffConcentration rejects nonfinite values and duplicate IDs.
//
// Any entry equal to zero is counted in the denominator when computing shares
// but does not contribute to totals or counts.
//
// The topK parameter must be >= 1.
type ConcentrationResult struct {
	TotalPos     float64
	TotalNegAbs  float64
	PosCount     int
	NegCount     int
	TopKPosSum   float64
	TopKNegSum   float64
	TopKPosShare float64
	TopKNegShare float64
	TopKPosCount int
	TopKNegCount int
	PosHHI       float64
	NegHHI       float64
}

// ComputeConcentration analyzes the cohort of unique IDs mapped to their
// signed contributions, returning a ConcentrationResult. topK must be >= 1.
func concentrationParts(contribs map[string]float64, topK int) ConcentrationResult {
	// Defensive copy of topK
	if topK < 1 {
		topK = 1
	}

	positives := make([]float64, 0, len(contribs))
	negatives := make([]float64, 0, len(contribs))
	for _, v := range contribs {
		if math.IsNaN(v) || math.IsInf(v, 0) {
			continue
		}
		if v > 0 {
			positives = append(positives, v)
		} else if v < 0 {
			negatives = append(negatives, math.Abs(v))
		}
	}

	sort.Float64s(positives)
	sort.Float64s(negatives)
	// Totals and counts
	totalPos := 0.0
	for _, v := range positives {
		totalPos += v
	}
	totalNeg := 0.0
	for _, v := range negatives {
		totalNeg += v
	}

	posCount := len(positives)
	negCount := len(negatives)

	// TopK sums and shares
	sort.Slice(positives, func(i, j int) bool { return positives[i] > positives[j] })
	topKPosSum := 0.0
	topKKPosCount := 0
	for i, v := range positives {
		if i >= topK {
			break
		}
		topKPosSum += v
		topKKPosCount++
	}
	topKPosShare := math.NaN()
	if totalPos != 0 {
		topKPosShare = topKPosSum / totalPos
	}

	sort.Slice(negatives, func(i, j int) bool { return negatives[i] > negatives[j] })
	topKNegSum := 0.0
	topKKNegCount := 0
	for i, v := range negatives {
		if i >= topK {
			break
		}
		topKNegSum += v
		topKKNegCount++
	}
	topKNegShare := math.NaN()
	if totalNeg != 0 {
		topKNegShare = topKNegSum / totalNeg
	}

	// HHI calculation: sum of squared shares of each contribution over total
	posHHI := math.NaN()
	if totalPos != 0 {
		sumSquares := 0.0
		for _, v := range positives {
			share := v / totalPos
			sumSquares += share * share
		}
		posHHI = sumSquares
	}

	negHHI := math.NaN()
	if totalNeg != 0 {
		sumSquares := 0.0
		for _, v := range negatives {
			share := v / totalNeg
			sumSquares += share * share
		}
		negHHI = sumSquares
	}

	return ConcentrationResult{
		TotalPos:     totalPos,
		TotalNegAbs:  totalNeg,
		PosCount:     posCount,
		NegCount:     negCount,
		TopKPosSum:   topKPosSum,
		TopKNegSum:   topKNegSum,
		TopKPosShare: topKPosShare,
		TopKNegShare: topKNegShare,
		TopKPosCount: topKKPosCount,
		TopKNegCount: topKKNegCount,
		PosHHI:       posHHI,
		NegHHI:       negHHI,
	}
}

type PayoffContribution struct {
	ID    string
	Value float64
}
type PayoffReport struct {
	Unit    string
	Rows, K int
	ConcentrationResult
}

// PayoffConcentration preserves both signs and counts zero rows in the population.
func PayoffConcentration(unit string, rows []PayoffContribution, k int) (PayoffReport, error) {
	bad := errors.New("invalid contribution or k")
	if unit == "" || k < 1 || k > len(rows) || len(rows) > 1000000 {
		return PayoffReport{}, bad
	}
	byID := map[string]float64{}
	for _, r := range rows {
		if _, ok := byID[r.ID]; ok || r.ID == "" || math.IsNaN(r.Value) || math.IsInf(r.Value, 0) {
			return PayoffReport{}, bad
		}
		byID[r.ID] = r.Value
	}
	v := concentrationParts(byID, k)
	if math.IsInf(v.TotalPos, 0) || math.IsInf(v.TotalNegAbs, 0) {
		return PayoffReport{}, bad
	}
	return PayoffReport{unit, len(rows), k, v}, nil
}
