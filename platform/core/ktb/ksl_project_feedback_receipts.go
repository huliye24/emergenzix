package ktb

import (
	"encoding/hex"
	"fmt"
	"strings"
	"time"
)

// Task represents a frozen task description for the census.
// ID must be a canonical non-empty identifier, Attempt must be positive and
// Tree must be a valid 40/64-hex SHA or explicitly empty (unknown tree).
type Task struct {
	ID      string
	Attempt int
	Tree    string
}

// ReceiptMetadata holds receipt metadata supplied by a trusted caller.
// The aggregation is a deterministic structural census; it does not
// authenticate a log or turn metadata into an independent verification.
type ReceiptMetadata struct {
	TaskID                 string
	Attempt                int
	Tree                   string
	CompletionTime         time.Time
	IndependentlyValidated bool
	Outcome                string
}

// CensusResult contains classification counts and the eligible denominator.
// Precedence is deterministic and independent of receipt input order:
// missing/no receipt, stale/mismatched tree or attempt, stale time,
// unknown/unverified, then verified pass/fail.
type CensusResult struct {
	Total        int
	VerifiedPass int
	VerifiedFail int
	Unknown      int
	Missing      int
	Stale        int
	Mismatched   int
}

func canonicalTaskID(id string) bool {
	if id == "" || strings.TrimSpace(id) != id {
		return false
	}
	return !strings.ContainsAny(id, " \t\r\n\x00")
}

func validTreeSHA(tree string) bool {
	if len(tree) != 40 && len(tree) != 64 {
		return false
	}
	_, err := hex.DecodeString(tree)
	return err == nil
}

type taskAttemptKey struct {
	taskID  string
	attempt int
}

type receiptLookupKey struct {
	taskID  string
	attempt int
	tree    string
}

// Aggregate receives a slice of frozen tasks and receipt metadata. A receipt
// must match the exact task, current attempt and expected tree to count.
// Duplicate/conflicting receipt identities are rejected with an error rather
// than arbitrarily selecting one; otherwise classification is deterministic.
func Aggregate(tasks []Task, receipts []ReceiptMetadata, cutoff time.Time) (CensusResult, error) {
	var res CensusResult

	seenTasks := make(map[string]struct{}, len(tasks))
	for _, t := range tasks {
		if !canonicalTaskID(t.ID) {
			return res, fmt.Errorf("non-canonical task ID")
		}
		if t.Attempt <= 0 {
			return res, fmt.Errorf("task %s attempt must be positive", t.ID)
		}
		if t.Tree != "" && !validTreeSHA(t.Tree) {
			return res, fmt.Errorf("task %s tree is not a valid SHA", t.ID)
		}
		if _, exists := seenTasks[t.ID]; exists {
			return res, fmt.Errorf("duplicate task ID %s", t.ID)
		}
		seenTasks[t.ID] = struct{}{}
		res.Total++
	}

	receiptByKey := make(map[receiptLookupKey]ReceiptMetadata, len(receipts))
	receiptsByTaskAttempt := make(map[taskAttemptKey]struct{}, len(receipts))
	receiptsByTask := make(map[string]struct{}, len(receipts))
	for _, r := range receipts {
		if !canonicalTaskID(r.TaskID) {
			return res, fmt.Errorf("receipt has non-canonical task ID")
		}
		if r.Attempt <= 0 {
			return res, fmt.Errorf("receipt %s attempt must be positive", r.TaskID)
		}
		if !validTreeSHA(r.Tree) {
			return res, fmt.Errorf("receipt %s tree is not a valid SHA", r.TaskID)
		}
		if r.CompletionTime.IsZero() {
			return res, fmt.Errorf("receipt %s completion time is missing", r.TaskID)
		}
		switch r.Outcome {
		case "pass", "fail", "unknown":
		default:
			return res, fmt.Errorf("receipt %s has unknown outcome %q", r.TaskID, r.Outcome)
		}
		key := receiptLookupKey{r.TaskID, r.Attempt, r.Tree}
		if _, exists := receiptByKey[key]; exists {
			return res, fmt.Errorf("duplicate receipt for task %s attempt %d tree %s", r.TaskID, r.Attempt, r.Tree)
		}
		receiptByKey[key] = r
		receiptsByTaskAttempt[taskAttemptKey{r.TaskID, r.Attempt}] = struct{}{}
		receiptsByTask[r.TaskID] = struct{}{}
	}

	for _, t := range tasks {
		attemptKey := taskAttemptKey{t.ID, t.Attempt}
		if _, ok := receiptsByTaskAttempt[attemptKey]; !ok {
			if _, sameTask := receiptsByTask[t.ID]; sameTask {
				res.Mismatched++
			} else {
				res.Missing++
			}
			continue
		}
		if t.Tree == "" {
			res.Mismatched++
			continue
		}
		r, ok := receiptByKey[receiptLookupKey{t.ID, t.Attempt, t.Tree}]
		if !ok {
			res.Mismatched++
			continue
		}
		if r.CompletionTime.After(cutoff) {
			res.Stale++
			continue
		}
		if !r.IndependentlyValidated {
			res.Unknown++
			continue
		}
		switch r.Outcome {
		case "pass":
			res.VerifiedPass++
		case "fail":
			res.VerifiedFail++
		default:
			res.Unknown++
		}
	}
	return res, nil
}
