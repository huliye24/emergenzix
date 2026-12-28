package ktb

import (
	"fmt"
	"sort"
	"sync"
)

// FailureClass enumerates known failure classes.
// Unknown is used for any not matching the constants.
// These constants are exact string values used for reporting.
// Add new classes only when a new failure category is clearly defined.
// The enum is treated as a string for simplicity.
//
// The values are lower‑case and used verbatim in aggregated reports.
// The Unknown value is a placeholder for records which did not specify a class.
// The set of classes must be stable; tests rely on the exact values.

type KSLCodeFailureFailureClass string

// Known failure classes.
const (
	KSLCodeFailureCompile     KSLCodeFailureFailureClass = "compile"
	TestKSLCodeFailure        KSLCodeFailureFailureClass = "test"
	KSLCodeFailureVet         KSLCodeFailureFailureClass = "vet"
	KSLCodeFailureTimeout     KSLCodeFailureFailureClass = "timeout"
	KSLCodeFailureDependency  KSLCodeFailureFailureClass = "dependency"
	KSLCodeFailureProvenance  KSLCodeFailureFailureClass = "provenance"
	KSLCodeFailureScope       KSLCodeFailureFailureClass = "scope"
	KSLCodeFailureEnvironment KSLCodeFailureFailureClass = "environment"
	KSLCodeFailureUnknown     KSLCodeFailureFailureClass = "unknown"
)

// Record represents a single failure occurrence that is being aggregated.
// Only fields that are considered safe for aggregation are present.
// All other metadata (log, path, secret, etc) are intentionally omitted.
//
// The ReceiptValid flag indicates whether heading receipt metadata was validated by the caller.
// The Outcome string is stored only for possible downstream use but is not part of the
// grouping key. If required it can be referenced but is not evaluated in this helper.

type KSLCodeFailureRecord struct {
	TaskID       string
	Attempt      int
	Tree         string
	Module       string
	Class        KSLCodeFailureFailureClass
	CheckID      string
	ReceiptValid bool
	Outcome      string
}

// groupKey is used to aggregate records.
// Only Module, Class and CheckID participate in the grouping.
// This intentionally ignores Tree, Attempt and Outcome.
// The CheckID is optional; an empty string is treated as unspecified.

type KSLCodeFailuregroupKey struct {
	Module  string
	Class   KSLCodeFailureFailureClass
	CheckID string
}

// groupInfo stores aggregated information for a groupKey.
// It tracks distinct tasks, distinct attempts per task and the total number of attempts.
// Internally it keeps maps keyed by task ID to a set of attempt numbers.
// The key field is duplicated to avoid an extra map lookup when generating reports.

type KSLCodeFailuregroupInfo struct {
	key            KSLCodeFailuregroupKey
	tasks          map[string]struct{}         // set of taskIDs
	attemptsByTask map[string]map[int]struct{} // taskID -> set of attempts
	totalAttempts  int                         // sum of attempts across all tasks
}

var (
	KSLCodeFailuremu sync.Mutex
	// identityMap tracks seen records by a composite key; records that are duplicated exactly are ignored.
	// The key includes all identifying fields that must be identical for a duplicate.
	KSLCodeFailureidentityMap = make(map[string]struct{})
	// identityCheck tracks the module and class for a given (task,attempt,tree,checkID) to detect contradictory duplicates.
	KSLCodeFailureidentityCheck = make(map[string]KSLCodeFailuregroupKey)
	// groupMap stores group information keyed by the groupKey.
	KSLCodeFailuregroupMap = make(map[KSLCodeFailuregroupKey]*KSLCodeFailuregroupInfo)
)

// resetStateForTest clears all internal state.  It is used only by the test suite.
func KSLCodeFailureresetStateForTest() {
	KSLCodeFailuremu.Lock()
	defer KSLCodeFailuremu.Unlock()
	KSLCodeFailureidentityMap = make(map[string]struct{})
	KSLCodeFailureidentityCheck = make(map[string]KSLCodeFailuregroupKey)
	KSLCodeFailuregroupMap = make(map[KSLCodeFailuregroupKey]*KSLCodeFailuregroupInfo)
}

// ProcessRecord ingests a Record. If an identical record was already processed, the
// duplicate is ignored. If the same combinational key has conflicting module or class values
// the record is considered contradictory and discarded.
func KSLCodeFailureProcessRecord(r KSLCodeFailureRecord) {
	KSLCodeFailuremu.Lock()
	defer KSLCodeFailuremu.Unlock()

	// Identify the deduplication key: all fields that must be identical for a duplicate.
	dedupeKey := fmt.Sprintf("%s|%d|%s|%s|%s|%s", r.TaskID, r.Attempt, r.Tree, r.Module, r.Class, r.CheckID)
	if _, exists := KSLCodeFailureidentityMap[dedupeKey]; exists {
		// Exact duplicate; ignore.
		return
	}

	// Identity key without module/class is used to detect contradictions.
	identityKey := fmt.Sprintf("%s|%d|%s|%s", r.TaskID, r.Attempt, r.Tree, r.CheckID)
	if existing, ok := KSLCodeFailureidentityCheck[identityKey]; ok {
		if existing != (KSLCodeFailuregroupKey{Module: r.Module, Class: r.Class, CheckID: r.CheckID}) {
			// Contradictory duplicate – discard.
			return
		}
	} else {
		// First record for this identity.
		KSLCodeFailureidentityCheck[identityKey] = KSLCodeFailuregroupKey{Module: r.Module, Class: r.Class, CheckID: r.CheckID}
	}

	// Record the dedupe key so subsequent identical records are skipped.
	KSLCodeFailureidentityMap[dedupeKey] = struct{}{}

	// Build the grouping key.
	gKey := KSLCodeFailuregroupKey{Module: r.Module, Class: r.Class, CheckID: r.CheckID}
	gi, ok := KSLCodeFailuregroupMap[gKey]
	if !ok {
		gi = &KSLCodeFailuregroupInfo{
			key:            gKey,
			tasks:          make(map[string]struct{}),
			attemptsByTask: make(map[string]map[int]struct{}),
		}
		KSLCodeFailuregroupMap[gKey] = gi
	}

	// Track the task.
	gi.tasks[r.TaskID] = struct{}{}

	// Track attempt for the task.
	if _, ok := gi.attemptsByTask[r.TaskID]; !ok {
		gi.attemptsByTask[r.TaskID] = make(map[int]struct{})
	}
	if _, ok := gi.attemptsByTask[r.TaskID][r.Attempt]; !ok {
		gi.attemptsByTask[r.TaskID][r.Attempt] = struct{}{}
		gi.totalAttempts++
	}
}

// Report contains summarized information for a group.

type KSLCodeFailureReport struct {
	Module               string
	Class                KSLCodeFailureFailureClass
	CheckID              string
	DistinctTaskCount    int
	DistinctAttemptCount int
	RepeatedFailureCount int
}

// GenerateReports returns a sorted slice of Report, one per unique grouping key.
func KSLCodeFailureGenerateReports() []KSLCodeFailureReport {
	KSLCodeFailuremu.Lock()
	defer KSLCodeFailuremu.Unlock()

	var reports []KSLCodeFailureReport
	for _, gi := range KSLCodeFailuregroupMap {
		// Count repetitions: sum over tasks of (number of attempts – 1) for attempts > 1.
		repeated := 0
		for _, attSet := range gi.attemptsByTask {
			if len(attSet) > 1 {
				repeated += len(attSet) - 1
			}
		}
		reports = append(reports, KSLCodeFailureReport{
			Module:               gi.key.Module,
			Class:                gi.key.Class,
			CheckID:              gi.key.CheckID,
			DistinctTaskCount:    len(gi.tasks),
			DistinctAttemptCount: gi.totalAttempts,
			RepeatedFailureCount: repeated,
		})
	}

	// Sort by Module, Class, CheckID (lexicographic).
	sort.Slice(reports, func(i, j int) bool {
		if reports[i].Module != reports[j].Module {
			return reports[i].Module < reports[j].Module
		}
		if reports[i].Class != reports[j].Class {
			return reports[i].Class < reports[j].Class
		}
		return reports[i].CheckID < reports[j].CheckID
	})

	return reports
}
