package historical

import (
	"math"
	"sort"
	"strings"
)

const T900x155MaxSamples = 100000

type T900x155Violation struct {
	Code int
	ID   string
}
type T900x155Sample struct {
	ID                            string
	Availability, Decision, Label int64
}

// Timestamps are positive UTC epoch milliseconds. Zero represents missing;
// the conservative contract does not admit the exact Unix epoch. All samples,
// including test outcomes, need metadata; test labels may follow fit cutoff.
// Violation codes: 1 missing/unknown metadata, 2 invalid/time ordering,
// 3 duplicate sample, 4 overlapping partition IDs, 5 embargo, 6 arithmetic
// overflow, 7 test interval, 8 train information after fit cutoff,
// 9 invalid fold or ID, 10 size budget.
type T900x155Report struct {
	ExpectedTrain, ExpectedTest, InputRows, UniqueRows, ObservedTrain, ObservedTest int
	Violations                                                                      []T900x155Violation
}

func T900x155ID(s string) bool { return len(s) > 0 && len(s) <= 128 && strings.TrimSpace(s) == s }
func T900x155Audit(samples []T900x155Sample, fitCutoff, testStart, testEnd, embargo int64, trainIDs, testIDs map[string]struct{}) []T900x155Violation {
	return T900x155AuditReport(samples, fitCutoff, testStart, testEnd, embargo, trainIDs, testIDs).Violations
}
func T900x155AuditReport(samples []T900x155Sample, fitCutoff, testStart, testEnd, embargo int64, trainIDs, testIDs map[string]struct{}) T900x155Report {
	r := T900x155Report{ExpectedTrain: len(trainIDs), ExpectedTest: len(testIDs), InputRows: len(samples)}
	if len(samples) > T900x155MaxSamples || len(trainIDs) > T900x155MaxSamples || len(testIDs) > T900x155MaxSamples-len(trainIDs) {
		r.Violations = []T900x155Violation{{10, ""}}
		return r
	}
	found := map[T900x155Violation]struct{}{}
	add := func(c int, id string) { found[T900x155Violation{c, id}] = struct{}{} }
	if fitCutoff <= 0 || testStart <= 0 || testEnd <= testStart || embargo < 0 || len(trainIDs) == 0 || len(testIDs) == 0 {
		add(9, "")
	}
	overflow := embargo >= 0 && fitCutoff > math.MaxInt64-embargo
	if overflow {
		add(6, "")
	}
	seen := map[string]struct{}{}
	for id := range trainIDs {
		if !T900x155ID(id) {
			add(9, id)
		}
		if _, ok := testIDs[id]; ok {
			add(4, id)
		}
	}
	for id := range testIDs {
		if !T900x155ID(id) {
			add(9, id)
		}
	}
	first := int64(math.MaxInt64)
	hasTest := false
	for _, s := range samples {
		if !T900x155ID(s.ID) {
			add(9, s.ID)
		}
		if _, ok := seen[s.ID]; ok {
			add(3, s.ID)
		}
		seen[s.ID] = struct{}{}
		_, train := trainIDs[s.ID]
		_, test := testIDs[s.ID]
		if !train && !test {
			add(1, s.ID)
		}
		if s.Availability <= 0 || s.Decision <= 0 || s.Label <= 0 {
			add(1, s.ID)
		}
		if s.Availability > s.Decision || s.Decision > s.Label {
			add(2, s.ID)
		}
		if train && (s.Availability > fitCutoff || s.Decision > fitCutoff || s.Label > fitCutoff) {
			add(8, s.ID)
		}
		if test {
			if s.Decision < testStart || s.Decision >= testEnd {
				add(7, s.ID)
			}
			if !hasTest || s.Decision < first {
				first = s.Decision
			}
			hasTest = true
		}
	}
	r.UniqueRows = len(seen)
	for id := range trainIDs {
		if _, ok := seen[id]; ok {
			r.ObservedTrain++
		} else {
			add(1, id)
		}
	}
	for id := range testIDs {
		if _, ok := seen[id]; ok {
			r.ObservedTest++
		} else {
			add(1, id)
		}
	}
	if hasTest && !overflow && fitCutoff > 0 && embargo >= 0 && fitCutoff+embargo >= first {
		add(5, "")
	}
	for v := range found {
		r.Violations = append(r.Violations, v)
	}
	sort.Slice(r.Violations, func(i, j int) bool {
		if r.Violations[i].Code == r.Violations[j].Code {
			return r.Violations[i].ID < r.Violations[j].ID
		}
		return r.Violations[i].Code < r.Violations[j].Code
	})
	return r
}
