package historical

import (
	"fmt"
	"math"
	"sort"
)

// rivalIsFinite reports whether f is a finite number.
func rivalIsFinite(f float64) bool {
	return !math.IsNaN(f) && !math.IsInf(f, 0)
}

// RivalObservation represents a duplicated paired observation with a signed difference.
// ID is a unique identifier for the observation, Group is the rival group it belongs to, and Diff is a signed finite float64.
// RivalSensitivity rejects nonfinite values and unknown groups.
//
// Observations are passed to AnalyzeRivalSensitivity for statistical analysis.
// The function does not modify the input slice.

type RivalObservation struct {
	ID    string
	Group string
	Diff  float64
}

// GroupStat holds aggregate data for a single rival group.
// Count is the number of valid observations for the group.
// Mean is the arithmetic mean of Diff for that group; a zero Count results in math.NaN().

type GroupStat struct {
	Count int
	Mean  float64
}

// LeaveOneStat holds the leave‑one‑group‑out statistics for a particular group.
// Mean is the mean of all observations belonging to groups other than the group in question.
// Count is the number of such observations; a zero Count produces a math.NaN() mean.

type LeaveOneStat struct {
	Mean  float64
	Count int
}

// RivalAnalysisResult aggregates the results for the entire dataset.
// PerGroup contains the per‑group statistics keyed by group name.
// OverallMean is the mean over all valid observations.
// LeaveOneOut contains statistical values for each non‑empty group.
// MinMean and MaxMean are the minimum and maximum per‑group means (ignoring groups with zero Count).
// MaxChange is the maximum absolute difference between the overall mean and the leave‑one‑out mean
// for any non‑empty group.
// All floating point values are NaN when undefined.

type RivalAnalysisResult struct {
	PerGroup    map[string]GroupStat
	OverallMean float64
	LeaveOneOut map[string]LeaveOneStat
	MinMean     float64
	MaxMean     float64
	MaxChange   float64
}

// AnalyzeRivalSensitivity performs the analysis described in T900.197.
// observations: slice of RivalObservation values. The function does not modify this slice.
// vocab: list of all expected group names; groups not present in observations are treated as empty.
// Use RivalReport.Groups for traversal. The lookup maps have no iteration order.
func rivalMoments(observations []RivalObservation, vocab []string) RivalAnalysisResult {
	// copy observations slice to protect immutability.
	data := make([]RivalObservation, len(observations))
	copy(data, observations)

	// Maps for aggregation.
	sums := make(map[string]float64, len(vocab))
	counts := make(map[string]int, len(vocab))
	totalSum := 0.0
	totalCount := 0

	for _, obs := range data {
		if !rivalIsFinite(obs.Diff) {
			// skip non‑finite diffs
			continue
		}
		sums[obs.Group] += obs.Diff
		counts[obs.Group]++
		totalSum += obs.Diff
		totalCount++
	}

	// Prepare per group stats.
	perGroup := make(map[string]GroupStat, len(vocab))
	for _, g := range vocab {
		c := counts[g]
		if c == 0 {
			perGroup[g] = GroupStat{Count: 0, Mean: math.NaN()}
		} else {
			perGroup[g] = GroupStat{Count: c, Mean: sums[g] / float64(c)}
		}
	}

	// Overall mean
	overall := math.NaN()
	if totalCount > 0 {
		overall = totalSum / float64(totalCount)
	}

	// Leave‑one‑out computations.
	leaveOne := make(map[string]LeaveOneStat)
	for _, g := range vocab {
		if counts[g] == 0 {
			// skip groups with no observations – no meaningful leave‑one‑out.
			continue
		}
		remCount := totalCount - counts[g]
		if remCount == 0 {
			leaveOne[g] = LeaveOneStat{Count: 0, Mean: math.NaN()}
			continue
		}
		remSum := totalSum - sums[g]
		leaveOne[g] = LeaveOneStat{Count: remCount, Mean: remSum / float64(remCount)}
	}

	// Min and max per‑group means (ignore NaN groups)
	minMean := math.NaN()
	maxMean := math.NaN()
	for _, stat := range perGroup {
		if stat.Count == 0 {
			continue
		}
		if math.IsNaN(minMean) || stat.Mean < minMean {
			minMean = stat.Mean
		}
		if math.IsNaN(maxMean) || stat.Mean > maxMean {
			maxMean = stat.Mean
		}
	}

	// Max change relative to overall mean.
	maxChange := math.NaN()
	for _, los := range leaveOne {
		if los.Count == 0 {
			continue
		}
		diff := math.Abs(los.Mean - overall)
		if math.IsNaN(maxChange) || diff > maxChange {
			maxChange = diff
		}
	}

	return RivalAnalysisResult{
		PerGroup:    perGroup,
		OverallMean: overall,
		LeaveOneOut: leaveOne,
		MinMean:     minMean,
		MaxMean:     maxMean,
		MaxChange:   maxChange,
	}
}

type RivalRow struct {
	Contract string
	RivalObservation
}
type RivalReport struct {
	Groups                     []string
	MinExcluding, MaxExcluding float64
	RivalAnalysisResult
}

// RivalSensitivity keeps every named group, including groups with no evidence.
func RivalSensitivity(contract string, groups []string, rows []RivalRow) (RivalReport, error) {
	bad := fmt.Errorf("invalid rival design or arithmetic")
	if contract == "" || len(rows) == 0 || len(rows) > 1000000 || len(groups) > 10000 {
		return RivalReport{}, bad
	}
	ids := map[string]bool{}
	allowed := map[string]bool{}
	order := append([]string(nil), groups...)
	sort.Strings(order)
	for _, g := range order {
		if g == "" || allowed[g] {
			return RivalReport{}, bad
		}
		allowed[g] = true
	}
	a := make([]RivalObservation, len(rows))
	for i, r := range rows {
		if r.ID == "" || ids[r.ID] || !allowed[r.Group] || !rivalIsFinite(r.Diff) || contract != r.Contract {
			return RivalReport{}, bad
		}
		ids[r.ID] = true
		a[i] = r.RivalObservation
	}
	sort.Slice(a, func(i, j int) bool { return a[i].ID < a[j].ID })
	v := rivalMoments(a, order)
	if !rivalIsFinite(v.OverallMean) || math.IsInf(v.MaxChange, 0) {
		return RivalReport{}, bad
	}
	lo, hi := math.NaN(), math.NaN()
	for _, g := range order {
		if v.PerGroup[g].Count == 0 {
			delete(v.LeaveOneOut, g)
			continue
		}
		if !rivalIsFinite(v.PerGroup[g].Mean) {
			return RivalReport{}, bad
		}
		x := v.LeaveOneOut[g]
		if x.Count == 0 {
			continue
		}
		if !rivalIsFinite(x.Mean) {
			return RivalReport{}, bad
		}
		if math.IsNaN(lo) || x.Mean < lo {
			lo = x.Mean
		}
		if math.IsNaN(hi) || x.Mean > hi {
			hi = x.Mean
		}
	}
	if math.IsNaN(lo) {
		v.MaxChange = math.NaN()
	}
	return RivalReport{order, lo, hi, v}, nil
}
