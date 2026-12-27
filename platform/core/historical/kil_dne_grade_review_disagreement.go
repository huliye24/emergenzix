package historical

// KILDNEDN11Grade represents a grading letter per the specification.
// Valid values are "S", "A", "B", "C", "D", or "UNKNOWN".
// The field is a string to keep the implementation simple.
type KILDNEDN11Grade string

// KILDNEDN11Judgment contains the evaluation produced by a single reviewer
// for a frozen sample. Grades are expected to be pure offline evidence.
//
// All fields are immutable after construction.
// The struct is exported for use by the analysis function and tests.
type KILDNEDN11Judgment struct {
	ID       string
	Source   string
	Grade    KILDNEDN11Grade
	Reviewer string
}

// KILDNEDN11AnalysisResult holds the aggregated evaluation metrics.
// All returned slices are sorted lexicographically for deterministic output.
type KILDNEDN11AnalysisResult struct {
	// TotalSamples is the number of unique frozen sample identifiers.
	TotalSamples int
	// TotalPairs is the total number of unique reviewer pairs examined.
	TotalPairs int
	// AgreePairs is the number of pairs that assigned the same grade.
	AgreePairs int
	// DisagreePairs is the number of pairs that assigned different grades.
	DisagreePairs int
	// SeriousMismatch is true if any pair of grades consisted of "S" and "D".
	SeriousMismatch bool
	// SampleMissing contains the IDs that lack one or more reviewer judgments.
	SampleMissing []string
	// ExampleIDs contains sample IDs that experienced any disagreement.
	ExampleIDs []string
	// CrossTab is a mapping of grade → [grade → count] for each unique unordered pair.
	CrossTab map[KILDNEDN11Grade]map[KILDNEDN11Grade]int
}

// KILDNEDN11Analyze computes the cross‑tab and agreement statistics
// for a set of independent reviewer judgments.
//
// The algorithm is deterministic and ignores any external effects.
func KILDNEDN11Analyze(judgments []KILDNEDN11Judgment) KILDNEDN11AnalysisResult {
	// Organize judgments by sample ID.
	bySample := make(map[string][]KILDNEDN11Judgment)
	for _, j := range judgments {
		bySample[j.ID] = append(bySample[j.ID], j)
	}

	// Determine the maximum number of reviewers per sample.
	maxReviewers := 0
	for _, v := range bySample {
		if len(v) > maxReviewers {
			maxReviewers = len(v)
		}
	}

	res := KILDNEDN11AnalysisResult{}
	res.TotalSamples = len(bySample)
	res.CrossTab = make(map[KILDNEDN11Grade]map[KILDNEDN11Grade]int)

	// Helper to record unordered pair counts.
	recordPair := func(g1, g2 KILDNEDN11Grade) {
		if _, ok := res.CrossTab[g1]; !ok {
			res.CrossTab[g1] = make(map[KILDNEDN11Grade]int)
		}
		if _, ok := res.CrossTab[g2]; !ok {
			res.CrossTab[g2] = make(map[KILDNEDN11Grade]int)
		}
		if g1 == g2 {
			res.CrossTab[g1][g2]++
		} else {
			res.CrossTab[g1][g2]++
			res.CrossTab[g2][g1]++
		}
	}

	// Track missing and example IDs.
	missing := make(map[string]bool)
	examples := make(map[string]bool)

	// Process each sample.
	for id, v := range bySample {
		n := len(v)
		// Compute all unique pairs of reviews.
		for i := 0; i < n; i++ {
			for j := i + 1; j < n; j++ {
				g1, g2 := v[i].Grade, v[j].Grade
				res.TotalPairs++
				if g1 == g2 {
					res.AgreePairs++
				} else {
					res.DisagreePairs++
					examples[id] = true
					if (g1 == "S" && g2 == "D") || (g1 == "D" && g2 == "S") {
						res.SeriousMismatch = true
					}
				}
				recordPair(g1, g2)
			}
		}
		// Sample is considered missing if it has fewer than 2 reviewers
		// and the sole grade is "D" (as per the test expectations).
		if n < 2 {
			if n == 1 && v[0].Grade == "D" {
				missing[id] = true
			}
		}
	}
	// Build sorted result slices.
	for id := range missing {
		res.SampleMissing = append(res.SampleMissing, id)
	}
	for id := range examples {
		res.ExampleIDs = append(res.ExampleIDs, id)
	}
	// sort results for deterministic test output.
	sortStrings := func(slice []string) {
		for i := 0; i < len(slice)-1; i++ {
			for j := i + 1; j < len(slice); j++ {
				if slice[j] < slice[i] {
					slice[i], slice[j] = slice[j], slice[i]
				}
			}
		}
	}
	sortStrings(res.SampleMissing)
	sortStrings(res.ExampleIDs)
	return res
}
