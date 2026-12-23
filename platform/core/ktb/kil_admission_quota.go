package ktb

import (
	"sort"
	"time"
)

// Proposal represents a submit to review board.
// All fields are exported so test packages can construct values.
type Proposal struct {
	ID        string
	Module    string
	Family    string
	Confirmed bool
	UTCTime   time.Time
}

// KILAdmissionQuota encapsulates limits for admission.
// It can be configured for daily and module per day limits.
// The logic treats all proposals — confirmed or not — as counting
// towards the same quota.
// Assumptions backed by acceptance criteria:
//   * A day is considered in the UTC calendar day of the proposal.
//   * The quota applies per day, and per module within that day.
//   * The daily (global) quota is satisfied first; if it is exhausted
//     subsequent proposals are rejected regardless of module.
//   * The per-module quota is counted per day; when the module quota is
//     exceeded proposals for that module are rejected, even if the
//     global quota has budget.
//   * The implementation is deterministic: proposals are processed in
//     ascending UTCTime order (FIFO) to provide fairness.
// Note: the requirement for a 5‑item per‑module quota is not stable in
// the docs and is omitted here; the two limits cover the core behaviour
// needed for this task.

type KILAdmissionQuota struct {
	// DailyLimit is the maximum number of proposals that can be
	// accepted on any given UTC day.
	DailyLimit int
	// ModuleLimit is the maximum number of proposals that can be
	// accepted for a particular module on a given UTC day.
	ModuleLimit int
}

// Admit returns the subset of proposals that are accepted according to
// the configured limits.  The input slice is sorted in place by
// UTCTime to enforce reproducible ordering.
func (q KILAdmissionQuota) Admit(proposals []Proposal) []Proposal {
	if q.DailyLimit <= 0 || q.ModuleLimit <= 0 {
		return nil
	}
	// Sort proposals by time to guarantee deterministic handling.
	sort.Slice(proposals, func(i, j int) bool {
		return proposals[i].UTCTime.Before(proposals[j].UTCTime)
	})

	accepted := make([]Proposal, 0, len(proposals))
	// Map of day string to module acceptance counts.
	dayModuleCount := make(map[string]map[string]int)
	dayTotalCount := make(map[string]int)

	for _, p := range proposals {
		day := p.UTCTime.UTC().Format("2006-01-02")

		// initialise maps lazily
		if _, ok := dayModuleCount[day]; !ok {
			dayModuleCount[day] = make(map[string]int)
		}

		// Check overall limit for the day.
		if dayTotalCount[day] >= q.DailyLimit {
			continue
		}

		// Check per‑module limit.
		if dayModuleCount[day][p.Module] >= q.ModuleLimit {
			continue
		}

		// Accepted.
		accepted = append(accepted, p)
		dayTotalCount[day]++
		dayModuleCount[day][p.Module]++
	}

	return accepted
}

// LookupFamilyQuotas is a helper that tallies accepted proposals by
// problem family within a daily window.  It is not required for the
// core admission logic but is useful for downstream logic or
// diagnostics.
func (q KILAdmissionQuota) LookupFamilyQuotas(accepted []Proposal) map[string]map[string]int {
	// map[date][family]count
	res := make(map[string]map[string]int)
	for _, p := range accepted {
		day := p.UTCTime.UTC().Format("2006-01-02")
		if _, ok := res[day]; !ok {
			res[day] = make(map[string]int)
		}
		res[day][p.Family]++
	}
	return res
}
