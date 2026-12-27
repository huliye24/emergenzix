package historical

import (
	"fmt"
	"strings"
)

// Grade constants.
const (
	KILDNEDN12GradeS       = "S"
	KILDNEDN12GradeA       = "A"
	KILDNEDN12GradeB       = "B"
	KILDNEDN12GradeC       = "C"
	KILDNEDN12GradeD       = "D"
	KILDNEDN12GradeUnknown = "UNKNOWN"
)

// KILDNEDN12Row represents a single data sample with grading metadata.
type KILDNEDN12Row struct {
	Quality      string
	Scope        string
	Task         string
	SourceFamily string
	Regime       string
	Split        string
	Date         string
}

// KILDNEDN12CensusResult holds aggregated counts per grade, total unique rows, and duplicate count.
type KILDNEDN12CensusResult struct {
	Total      int
	Counts     map[string]int
	Duplicates int
}

// KILDNEDN12Census aggregates the provided rows by quality grade while counting duplicates.
// It is deterministic, immutable input, and performs bounded allocation.
func KILDNEDN12Census(rows []KILDNEDN12Row) KILDNEDN12CensusResult {
	seen := make(map[string]struct{})
	counts := map[string]int{KILDNEDN12GradeS: 0, KILDNEDN12GradeA: 0, KILDNEDN12GradeB: 0, KILDNEDN12GradeC: 0, KILDNEDN12GradeD: 0, KILDNEDN12GradeUnknown: 0}
	duplicates := 0
	for _, r := range rows {
		key := fmt.Sprintf("%s|%s|%s|%s|%s|%s|%s", strings.ToUpper(r.Quality), r.Scope, r.Task, r.SourceFamily, r.Regime, r.Split, r.Date)
		if _, dup := seen[key]; dup {
			duplicates++
			continue
		}
		seen[key] = struct{}{}
		q := strings.ToUpper(r.Quality)
		switch q {
		case KILDNEDN12GradeS, KILDNEDN12GradeA, KILDNEDN12GradeB, KILDNEDN12GradeC, KILDNEDN12GradeD:
			counts[q]++
		default:
			counts[KILDNEDN12GradeUnknown]++
		}
	}
	return KILDNEDN12CensusResult{Total: len(seen), Counts: counts, Duplicates: duplicates}
}
