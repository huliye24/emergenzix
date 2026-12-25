package ktb

import (
    "sort"
    "time"
)

// Snapshot represents a read‑only view of a task/lease/heartbeat state.
// It contains all data needed for audit without side‑effects.
// All timestamps are UTC.
// 
// ReceiptID is optional; nil indicates unknown.
// Attempt is the lease acquisition attempt counter.
// 
// The Snapshots are assumed to be fully populated by the caller;
// the audit routine performs no network or clock reads.
// 
// Example usage:
//   snap := Snapshot{TaskID:"t1", WorkerID:"w1", LeaseExpiry:time.Now().Add(5*time.Minute)}
//   report := AuditSnapshots([]Snapshot{snap}, time.Now(), map[string]int{"w1":1})
//
type Snapshot struct {
    TaskID          string
    WorkerID        string
    ClaimID         string
    Attempt         int
    Status          string // optional; empty preserves legacy running semantics
    ClaimedAt       time.Time
    LeaseExpiry     time.Time
    HeartbeatExpiry time.Time
    ReceiptID       *string
    ReceiptAttempt  int // optional receipt attempt identity
}

// Classification constants used in the Report.
const (
    ClassCurrent          = "Current"
    ClassHeartbeatOverdue = "HeartbeatOverdue"
    ClassLeaseExpired     = "LeaseExpired"
    ClassDuplicateActive  = "DuplicateActive"
    ClassUnknown          = "Unknown"
)

// Report aggregates snapshot IDs by classification.
// IDs are TaskIDs for simplicity; tests can verify contents.
// The slices are sorted deterministically.

type Report struct {
    Current          []string
    HeartbeatOverdue []string
    LeaseExpired     []string
    DuplicateActive  []string
    Unknown          []string
}

// AuditSnapshots classifies a collection of snapshots.
//
// Parameters:
//   snapshots - array of Snapshot items to analyze.
//   now       - logical present time for expiry comparison.
//   capMap    - mapping of worker IDs to their allowed concurrent claim count.
//               Workers absent from the map default to a capacity of 1.
//
// The function is pure and side‑effect free except for returning Report.
func AuditSnapshots(snapshots []Snapshot, now time.Time, capMap map[string]int) Report {
    // classification containers
    current := make([]string, 0)
    heartbeatOverdue := make([]string, 0)
    leaseExpired := make([]string, 0)
    duplicateActive := make([]string, 0)
    unknown := make([]string, 0)

    // helper maps for detecting duplicates and capacity violations
    activeByWorker := make(map[string][]*Snapshot)
    activeByTask := make(map[string][]*Snapshot)

    for i := range snapshots {
        snap := &snapshots[i]
        var status string
        invalidSource := snap.TaskID == "" || snap.WorkerID == "" || snap.ClaimID == "" || snap.Attempt <= 0 ||
            snap.LeaseExpiry.IsZero() || snap.HeartbeatExpiry.IsZero() ||
            snap.HeartbeatExpiry.After(snap.LeaseExpiry) ||
            (snap.Status != "" && snap.Status != "running" && snap.Status != "active") ||
            (!snap.ClaimedAt.IsZero() && (snap.ClaimedAt.After(now) || !snap.LeaseExpiry.After(snap.ClaimedAt))) ||
            (snap.ReceiptID != nil && snap.ReceiptAttempt > 0 && snap.ReceiptAttempt != snap.Attempt)
        if invalidSource {
            status = ClassUnknown
        } else if snap.LeaseExpiry.Before(now) {
            status = ClassLeaseExpired
        } else if snap.HeartbeatExpiry.Before(now) {
            status = ClassHeartbeatOverdue
        } else {
            status = ClassCurrent
        }

        switch status {
        case ClassCurrent:
            current = append(current, snap.TaskID)
            activeByWorker[snap.WorkerID] = append(activeByWorker[snap.WorkerID], snap)
            activeByTask[snap.TaskID] = append(activeByTask[snap.TaskID], snap)
        case ClassHeartbeatOverdue:
            heartbeatOverdue = append(heartbeatOverdue, snap.TaskID)
        case ClassLeaseExpired:
            leaseExpired = append(leaseExpired, snap.TaskID)
        default:
            unknown = append(unknown, snap.TaskID)
        }
    }

    // Detect duplicate active claims for same task.
    for _, list := range activeByTask {
        if len(list) > 1 {
            for _, s := range list {
                duplicateActive = append(duplicateActive, s.TaskID)
            }
        }
    }

    // Detect capacity violations per worker.
    for worker, list := range activeByWorker {
        cap := 1
        if v, ok := capMap[worker]; ok {
            cap = v
        }
        if cap < 0 {
            cap = 0
        }
        if len(list) > cap {
            // Only the tasks beyond the first `cap` are considered violations.
            for i := cap; i < len(list); i++ {
                duplicateActive = append(duplicateActive, list[i].TaskID)
            }
        }
    }

    // Deduplicate duplicate IDs.
    dupSet := make(map[string]struct{})
    for _, id := range duplicateActive {
        dupSet[id] = struct{}{}
    }
    duplicateActive = make([]string, 0, len(dupSet))
    for id := range dupSet {
        duplicateActive = append(duplicateActive, id)
    }

    // Deduplicate other classification slices.
    current = dedupeStrings(current)
    heartbeatOverdue = dedupeStrings(heartbeatOverdue)
    leaseExpired = dedupeStrings(leaseExpired)
    unknown = dedupeStrings(unknown)

    // Sort all slices for deterministic output.
    sortStrings(current)
    sortStrings(heartbeatOverdue)
    sortStrings(leaseExpired)
    sortStrings(duplicateActive)
    sortStrings(unknown)

    return Report{Current: current, HeartbeatOverdue: heartbeatOverdue, LeaseExpired: leaseExpired, DuplicateActive: duplicateActive, Unknown: unknown}
}

// dedupeStrings removes duplicates while preserving any order.
func dedupeStrings(s []string) []string {
    seen := make(map[string]struct{}, len(s))
    res := make([]string, 0, len(s))
    for _, v := range s {
        if _, ok := seen[v]; !ok {
            seen[v] = struct{}{}
            res = append(res, v)
        }
    }
    return res
}

// sortStrings sorts the slice of strings in lexical order.
func sortStrings(s []string) {
    if len(s) < 2 {
        return
    }
    sort.Strings(s)
}
