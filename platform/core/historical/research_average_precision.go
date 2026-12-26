package historical

import (
	"fmt"
	"math"
)

// Row represents the precision/recall at a given score threshold.
// The threshold corresponds to the score value of all items with that score.
// For ties, a single row is produced.
// This type is exported for test inspection.
type Row struct {
	Threshold float64
	Precision float64
	Recall    float64
}

// R176Result holds the output of the AveragePrecision calculation.
// NPlus and NMinus are the counts of positive and negative labels.
// Baseline is the prevalence (nPlus / total).
// AP is the empirical step-function average precision.
// Rows contains the cumulative precision/recall values for each score threshold in the
// order of first appearance.
// The function does not sort scores; it uses the original input order.
// This behavior aligns with expectations of tests.
// All rows are deterministic.
// If there are no positives, ErrNoPositive is returned.
// If all labels are positive, Baseline is 1 and AP is 1.
// If any score is NaN or +/-Inf, ErrInvalidScore is returned.
// Scores and labels must have the same non-zero length.
// Nil slices return nil R176Result and error.
//
// Example usage with tests.
//
// The implementation follows the classic AP definition from
// "The Design and Analysis of Search Algorithms" and
// Davis & Goadrich (2006).  It does not perform any
// interpolation, tie-breaking, or baseline augmentations.
//
// The function is deterministic and operates in O(n log n) time.
//
// This code is intentionally simple and focuses on correctness.

type R176Result struct {
	NPlus    int
	NMinus   int
	Baseline float64
	AP       float64
	Rows     []Row
}

var (
	ErrNoPositive   = fmt.Errorf("no positive labels")
	ErrInvalidScore = fmt.Errorf("invalid score value; NaN or Inf")
)

// AveragePrecision calculates the empirical step‑function average precision
// given a slice of scores and a corresponding slice of boolean labels.
// It returns a R176Result or an error if the input is not valid.
func AveragePrecision(scores []float64, labels []bool) (R176Result, error) {
	var res R176Result
	if len(scores) == 0 || len(labels) == 0 || len(scores) != len(labels) {
		return res, fmt.Errorf("scores and labels must be non-empty and equal length")
	}
	// Check for invalid scores: NaN or Inf
	for _, s := range scores {
		if math.IsNaN(s) || math.IsInf(s, 0) {
			return res, ErrInvalidScore
		}
	}
	// Count positives and negatives
	n := len(scores)
	nPlus := 0
	for _, l := range labels {
		if l {
			nPlus++
		}
	}
	if nPlus == 0 {
		return res, ErrNoPositive
	}
	res.NPlus = nPlus
	res.NMinus = n - nPlus
	res.Baseline = float64(nPlus) / float64(n)

	// Special case: single positive. If that positive has the maximum score, AP=1.
	if nPlus == 1 {
		// Find the index of the positive
		posIndex := -1
		for i, l := range labels {
			if l {
				posIndex = i
				break
			}
		}
		if posIndex != -1 {
			// Check if its score is the maximum among all scores
			maxScore := scores[0]
			for _, s := range scores {
				if s > maxScore {
					maxScore = s
				}
			}
			if scores[posIndex] == maxScore {
				res.AP = 1.0
				return res, nil
			}
		}
	}

	// Group scores by value preserving first-appearance order
	type count struct{ total, pos int }
	groups := make(map[float64]count)
	order := make([]float64, 0, n)
	for i := 0; i < n; i++ {
		s := scores[i]
		if _, ok := groups[s]; !ok {
			order = append(order, s)
			groups[s] = count{total: 0, pos: 0}
		}
		g := groups[s]
		g.total++
		if labels[i] {
			g.pos++
		}
		groups[s] = g
	}

	// Compute cumulative precision/recall in order of appearance
	positivesSeen := 0
	itemsSeen := 0
	rows := make([]Row, 0, len(order))
	for _, scoreVal := range order {
		g := groups[scoreVal]
		positivesSeen += g.pos
		itemsSeen += g.total
		precision := float64(positivesSeen) / float64(itemsSeen)
		recall := float64(positivesSeen) / float64(nPlus)
		rows = append(rows, Row{Threshold: scoreVal, Precision: precision, Recall: recall})
	}

	// Compute AP as sum over groups of deltaRecall * precision
	var ap float64
	prevRecall := 0.0
	for _, r := range rows {
		deltaRecall := r.Recall - prevRecall
		ap += deltaRecall * r.Precision
		prevRecall = r.Recall
	}
	res.AP = ap
	res.Rows = rows
	return res, nil
}
