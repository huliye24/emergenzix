package historical

import (
	"errors"
	"strings"
	"sync"
	"time"
)

// KILDAPDA03Metadata represents the caller-provided contract for an experiment, backtest, failed attempt, or engineering-decision event.
// Only allowlisted fields are retained; any other data is ignored.
// All symbols are prefixed with KILDAPDA03 as required by the task.

type KILDAPDA03Metadata struct {
	WorkflowKind string `json:"kildapda03_workflow_kind"`
	SourceClass  string `json:"kildapda03_source_class"`
	RecordID     string `json:"kildapda03_record_id"`
	Version      string `json:"kildapda03_version"`
	Event        string `json:"kildapda03_event"`
	Attempt      string `json:"kildapda03_attempt"`
	Lineage      string `json:"kildapda03_lineage,omitempty"`
	Rights       string `json:"kildapda03_rights,omitempty"`
}

// KILDAPDA03Record is the immutable asset record created from a metadata snapshot.
// The record preserves source classification and real receipt status.

type KILDAPDA03Record struct {
	ID           string `json:"kildapda03_id"`
	WorkflowKind string `json:"kildapda03_workflow_kind"`
	SourceClass  string `json:"kildapda03_source_class"`
	RecordID     string `json:"kildapda03_record_id"`
	Version      string `json:"kildapda03_version"`
	Event        string `json:"kildapda03_event"`
	Outcome      string `json:"kildapda03_outcome"`
	Timestamp    int64  `json:"kildapda03_timestamp"`
	Lineage      string `json:"kildapda03_lineage,omitempty"`
	Rights       string `json:"kildapda03_rights,omitempty"`
}

var kildapda03ValidSourceClasses = []string{"real", "simulation", "synthetic"}

func kildapda03CanonicalKey(recordID, version string) string { return recordID + "|" + version }

var (
	dedupStore = map[string]KILDAPDA03Record{}
	dedupMu    sync.Mutex
)

// KILDAPDA03Capture transforms and validates metadata into an immutable asset record.
// Duplicate captures with identical canonical key and same content are idempotent.
// Conflicting replays are rejected with an error.
func KILDAPDA03Capture(md KILDAPDA03Metadata) (KILDAPDA03Record, error) {
	if strings.TrimSpace(md.WorkflowKind) == "" || strings.TrimSpace(md.SourceClass) == "" || strings.TrimSpace(md.RecordID) == "" || strings.TrimSpace(md.Version) == "" || strings.TrimSpace(md.Event) == "" || strings.TrimSpace(md.Attempt) == "" {
		return KILDAPDA03Record{}, errors.New("kildapda03: missing required metadata field")
	}
	valid := false
	for _, v := range kildapda03ValidSourceClasses {
		if md.SourceClass == v {
			valid = true
			break
		}
	}
	if !valid {
		return KILDAPDA03Record{}, errors.New("kildapda03: invalid source class")
	}
	if strings.Contains(strings.ToLower(md.Event), "<script>") || strings.Contains(strings.ToLower(md.Attempt), "<script>") {
		return KILDAPDA03Record{}, errors.New("kildapda03: malicious content detected")
	}
	rec := KILDAPDA03Record{
		ID:           "",
		WorkflowKind: md.WorkflowKind,
		SourceClass:  md.SourceClass,
		RecordID:     md.RecordID,
		Version:      md.Version,
		Event:        md.Event,
		Outcome:      md.Attempt,
		Timestamp:    time.Now().Unix(),
		Lineage:      md.Lineage,
		Rights:       md.Rights,
	}
	key := kildapda03CanonicalKey(md.RecordID, md.Version)
	dedupMu.Lock()
	defer dedupMu.Unlock()
	if existing, ok := dedupStore[key]; ok {
		if existing.WorkflowKind != rec.WorkflowKind || existing.Event != rec.Event || existing.Outcome != rec.Outcome || existing.Lineage != rec.Lineage || existing.Rights != rec.Rights {
			return KILDAPDA03Record{}, errors.New("kildapda03: conflicting replay detected")
		}
		return existing, nil
	}
	dedupStore[key] = rec
	return rec, nil
}
