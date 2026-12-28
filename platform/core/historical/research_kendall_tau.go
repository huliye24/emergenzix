package historical

import (
	"errors"
	"math"
)

const H65MaxRankRows = 4096

// H65RankPair holds the two scores for one fixed observation. Missingness
// is explicit; even absent placeholders must be finite. Scores are ordinal,
// so their raw magnitude and physical units do not enter tau-b.
type H65RankPair struct {
	X, Y       float64
	HasX, HasY bool
}

// H65KendallResult reports mutually exclusive unordered-pair categories.
// PossiblePairs includes missing rows; ValidPairs uses complete rows only.
// Defined=false means tau-b has no denominator, not a zero coefficient.
type H65KendallResult struct {
	ExpectedRows, CompleteRows, MissingRows                int
	PossiblePairs, ValidPairs, MissingPairs                int64
	Concordant, Discordant, XTiesOnly, YTiesOnly, BothTies int64
	Denominator                                            float64
	Tau                                                    float64
	Defined                                                bool
}

// H65KendallTauB is descriptive, not an inferential test. It uses exact
// integer pair counts, exact equality for ties, and a bounded O(n²) loop.
// The final dimensionless coefficient is rounded to float64.
func H65KendallTauB(rows []H65RankPair) (H65KendallResult, error) {
	if len(rows) > H65MaxRankRows {
		return H65KendallResult{}, errors.New("rank row budget exceeded")
	}
	out := H65KendallResult{ExpectedRows: len(rows)}
	choose2 := func(n int) int64 { return int64(n) * int64(n-1) / 2 }
	complete := make([]H65RankPair, 0, len(rows))
	for _, r := range rows {
		if math.IsNaN(r.X) || math.IsInf(r.X, 0) || math.IsNaN(r.Y) || math.IsInf(r.Y, 0) {
			return H65KendallResult{}, errors.New("non-finite rank score")
		}
		if r.HasX && r.HasY {
			complete = append(complete, r)
		}
	}
	out.CompleteRows = len(complete)
	out.MissingRows = len(rows) - len(complete)
	out.PossiblePairs, out.ValidPairs = choose2(len(rows)), choose2(len(complete))
	out.MissingPairs = out.PossiblePairs - out.ValidPairs
	for i, a := range complete {
		for _, b := range complete[i+1:] {
			switch {
			case a.X == b.X && a.Y == b.Y:
				out.BothTies++
			case a.X == b.X:
				out.XTiesOnly++
			case a.Y == b.Y:
				out.YTiesOnly++
			case (a.X < b.X) == (a.Y < b.Y):
				out.Concordant++
			default:
				out.Discordant++
			}
		}
	}
	// Pooled tie factors: exact product fits int64 for the fixed bound.
	c := out.Concordant + out.Discordant
	prod := (c + out.XTiesOnly) * (c + out.YTiesOnly)
	if prod == 0 {
		return out, nil
	}
	out.Denominator = math.Sqrt(float64(prod))
	num := out.Concordant - out.Discordant
	if num*num == prod {
		if num < 0 {
			out.Tau = -1
		} else {
			out.Tau = 1
		}
	} else {
		out.Tau = float64(num) / out.Denominator
	}
	out.Defined = true
	return out, nil
}
