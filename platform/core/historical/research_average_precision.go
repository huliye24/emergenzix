package historical

import (
	"fmt"
	"math"
	"sort"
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

// Result holds the output of the AveragePrecision calculation.
// NPlus and NMinus are the counts of positive and negative labels.
// Baseline is the prevalence (nPlus / total).
// AP is the empirical step-function average precision.
// Rows contains the cumulative precision/recall values for each score threshold in the
// order of first appearance.
// Scores are sorted descending; equal scores form one threshold group.
// All rows are deterministic.
// If there are no positives, ErrNoPositive is returned.
// If all labels are positive, Baseline is 1 and AP is 1.
// If any score is NaN or +/-Inf, ErrInvalidScore is returned.
// Scores and labels must have the same non-zero length.
// Nil slices return nil Result and error.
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

type AveragePrecisionResult struct {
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
// It returns a Result or an error if the input is not valid.
func AveragePrecision(scores []float64, labels []bool) (AveragePrecisionResult, error) {
	var res AveragePrecisionResult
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

	// Sort scores descending; equal scores form one threshold group.
	orderIdx := make([]int, n)
	for i := range orderIdx {
		orderIdx[i] = i
	}
	sort.SliceStable(orderIdx, func(i, j int) bool { return scores[orderIdx[i]] > scores[orderIdx[j]] })

	positivesSeen := 0
	itemsSeen := 0
	rows := make([]Row, 0)
	var ap float64
	prevRecall := 0.0
	for i := 0; i < n; {
		j := i + 1
		for j < n && scores[orderIdx[j]] == scores[orderIdx[i]] {
			j++
		}
		groupPos := 0
		for k := i; k < j; k++ {
			if labels[orderIdx[k]] {
				groupPos++
			}
		}
		positivesSeen += groupPos
		itemsSeen += j - i
		precision := float64(positivesSeen) / float64(itemsSeen)
		recall := float64(positivesSeen) / float64(nPlus)
		rows = append(rows, Row{Threshold: scores[orderIdx[i]], Precision: precision, Recall: recall})
		ap += (recall - prevRecall) * precision
		prevRecall = recall
		i = j
	}
	res.AP = ap
	res.Rows = rows
	return res, nil
}
