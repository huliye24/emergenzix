package ktb

import (
	"errors"
	"strconv"
	"time"
)

// Task represents a frozen task description for the census.
// It contains the canonical TaskID, the current attempt number, and the expected tree (SHA-1 or SHA-256).
// An empty Tree value signifies a missing expectation.
//
// The Task is immutable after creation.
//
// The repository deliberately exposes only what the aggregation function needs.
//
// Example:
//   {ID:"T-001", Attempt:1, Tree:"abcd1234"}
//
// See ksl_project_feedback_receipts_test.go for usage.
type Task struct {
	ID      string
	Attempt int
	Tree    string
}

// ReceiptMetadata holds the data supplied by a trusted caller.
// In practice this would be read from a persistent store or a caller.
// All fields are exported for convenience.
//
//     TaskID                -- the ID of the task the receipt refers to.
//     Attempt               -- the attempt number.
//     Tree                  -- the snapshot tree SHA.
//     CompletionTime        -- when the evidence was produced.
//     IndependentlyValidated -- true if the evidence is considered valid.
//     Outcome               -- one of "pass", "fail", or "unknown".
//
// The struct does not perform validation; the aggregation logic enforces rules.
//
// Example:
//   {TaskID:"T-001", Attempt:1, Tree:"abcd1234", CompletionTime:time.Now(), IndependentlyValidated:true, Outcome:"pass"}
//
type ReceiptMetadata struct {
	TaskID                string
	Attempt               int
	Tree                  string
	CompletionTime        time.Time
	IndependentlyValidated bool
	Outcome               string
}

// CensusResult contains aggregated counts.
// The fields are named to make understanding easy; tests rely on them.
//
// VerifiedPass   – Tasks with a valid receipt and pass outcome.
// VerifiedFail   – Tasks with a valid receipt and fail outcome.
// Unknown        – Receipts that are missing verification flag or outcome.
// Missing        – No receipt matched the task.
// Stale          – Receipt time after the cutoff.
// Mismatched     – Receipt tree or attempt mismatches the task.
// DuplicateError – error returned when duplicate receipts detected.
//
// The ambiguous categories are separated per the precedence order:
//   verified pass > verified fail > unknown > missing > stale/mismatched.
//
// During aggregation only the first matching receipt for a task is considered.
// Duplicate key => DuplicateError.
//
// When a duplicate is found the function returns a non-nil error and a nil result; the
// caller may capture the error and decide.

type CensusResult struct {
	VerifiedPass int
	VerifiedFail int
	Unknown      int
	Missing      int
	Stale        int
	Mismatched   int
}

// Aggregate receives a slice of frozen tasks and a slice of receipt metadata.
// cutoff is the snapshot cutoff datetime. Receipts produced after that are considered stale.
// The function returns an aggregated CensusResult or an error when duplicate receipts are detected.
func Aggregate(tasks []Task, receipts []ReceiptMetadata, cutoff time.Time) (CensusResult, error) {
	var res CensusResult

	// Build maps for duplicate detection and lookup.
	// keyWithoutTree is taskID|attempt
	// keyWithTree is taskID|attempt|tree
	receiptMap := make(map[string]ReceiptMetadata)              // by keyWithTree
	taskAttemptMap := make(map[string][]ReceiptMetadata)         // by keyWithoutTree
	for _, r := range receipts {
		kWith := receiptKey(r.TaskID, r.Attempt, r.Tree)
		kNoTree := receiptKey(r.TaskID, r.Attempt, "")
		if _, exists := receiptMap[kWith]; exists {
			return res, errors.New("duplicate receipt for task " + r.TaskID + " attempt " + strconv.Itoa(r.Attempt))
		}
		receiptMap[kWith] = r
		taskAttemptMap[kNoTree] = append(taskAttemptMap[kNoTree], r)
	}

	for _, t := range tasks {
		kNoTree := receiptKey(t.ID, t.Attempt, "")
		recList, ok := taskAttemptMap[kNoTree]
		if !ok || len(recList) == 0 {
			res.Missing++
			continue
		}

		// Check for mismatched tree: if any receipt has tree that differs from expected.
		// If all receipts have matching tree, pick the first one.
		var chosen *ReceiptMetadata
		for _, r := range recList {
			if t.Tree != r.Tree || t.Tree == "" || r.Tree == "" {
				res.Mismatched++
				// We continue searching for a matching tree, but counting only once.
				break
			}
			chosen = &r
			break
		}

		if chosen == nil {
			// No matching tree candidate; already counted mismatched.
			continue
		}

		// Now evaluate the chosen receipt.
		if !chosen.IndependentlyValidated {
			res.Unknown++
			continue
		}

		if chosen.CompletionTime.After(cutoff) {
			res.Stale++
			continue
		}

		switch chosen.Outcome {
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

// receiptKey creates a unique string key for a receipt based on task ID, attempt and tree.
func receiptKey(taskID string, attempt int, tree string) string {
	return taskID + "|" + strconv.Itoa(attempt) + "|" + tree
}
