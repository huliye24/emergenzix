package ktb

import (
    "testing"
    "time"
)

func TestAuditSnapshots(t *testing.T) {
    now := time.Date(2026, 12, 24, 12, 0, 0, 0, time.UTC)
    past := now.Add(-10 * time.Minute)
    future := now.Add(10 * time.Minute)

    receipt1 := "rcpt-1"

    snapshots := []Snapshot{
        // current active for worker w1 task t1
        {TaskID: "t1", WorkerID: "w1", ClaimID: "c1", Attempt: 1, LeaseExpiry: future, HeartbeatExpiry: future, ReceiptID: &receipt1},
        // heartbeat overdue for worker w1 task t2
        {TaskID: "t2", WorkerID: "w1", ClaimID: "c2", Attempt: 1, LeaseExpiry: future, HeartbeatExpiry: past, ReceiptID: nil},
        // lease expired for worker w2 task t3
        {TaskID: "t3", WorkerID: "w2", ClaimID: "c3", Attempt: 1, LeaseExpiry: past, HeartbeatExpiry: past, ReceiptID: nil},
        // duplicate active tasks t4 by w1 and w2
        {TaskID: "t4", WorkerID: "w1", ClaimID: "c4", Attempt: 1, LeaseExpiry: future, HeartbeatExpiry: future, ReceiptID: nil},
        {TaskID: "t4", WorkerID: "w2", ClaimID: "c5", Attempt: 1, LeaseExpiry: future, HeartbeatExpiry: future, ReceiptID: nil},
        // cap violation: w1 has 2 active tasks but capacity 1
        {TaskID: "t5", WorkerID: "w1", ClaimID: "c6", Attempt: 1, LeaseExpiry: future, HeartbeatExpiry: future, ReceiptID: nil},
    }

    capMap := map[string]int{"w1": 1, "w2": 2}
    report := AuditSnapshots(snapshots, now, capMap)

    // Verify counts
    expectedCurrent := []string{"t1", "t4", "t5"}
    if !equalSlices(report.Current, expectedCurrent) {
        t.Fatalf("current mismatch: got %v want %v", report.Current, expectedCurrent)
    }
    expectedHeartbeatOverdue := []string{"t2"}
    if !equalSlices(report.HeartbeatOverdue, expectedHeartbeatOverdue) {
        t.Fatalf("heartbeat overdue mismatch: got %v want %v", report.HeartbeatOverdue, expectedHeartbeatOverdue)
    }
    expectedLeaseExpired := []string{"t3"}
    if !equalSlices(report.LeaseExpired, expectedLeaseExpired) {
        t.Fatalf("lease expired mismatch: got %v want %v", report.LeaseExpired, expectedLeaseExpired)
    }
    expectedDuplicateActive := []string{"t4", "t5"}
    if !equalSlices(report.DuplicateActive, expectedDuplicateActive) {
        t.Fatalf("duplicate active mismatch: got %v want %v", report.DuplicateActive, expectedDuplicateActive)
    }
}

func TestAuditSnapshotsUnknownSourceAndClaimBinding(t *testing.T) {
    now := time.Date(2026, 12, 24, 12, 0, 0, 0, time.UTC)
    future := now.Add(time.Minute)
    receipt := "rcpt"
    snaps := []Snapshot{
        {TaskID: "", WorkerID: "w1", ClaimID: "c1", Attempt: 1, LeaseExpiry: future, HeartbeatExpiry: future},
        {TaskID: "t2", WorkerID: "w1", ClaimID: "", Attempt: 1, LeaseExpiry: future, HeartbeatExpiry: future},
        {TaskID: "t3", WorkerID: "w1", ClaimID: "c3", Attempt: 0, LeaseExpiry: future, HeartbeatExpiry: future},
        {TaskID: "t4", WorkerID: "w1", ClaimID: "c4", Attempt: 2, LeaseExpiry: future, HeartbeatExpiry: future, ReceiptID: &receipt, ReceiptAttempt: 1},
        {TaskID: "t5", WorkerID: "w1", ClaimID: "c5", Attempt: 1, Status: "stopped", LeaseExpiry: future, HeartbeatExpiry: future},
        {TaskID: "t6", WorkerID: "w1", ClaimID: "c6", Attempt: 1, ClaimedAt: now.Add(2 * time.Minute), LeaseExpiry: future, HeartbeatExpiry: future},
    }
    report := AuditSnapshots(snaps, now, map[string]int{"w1": 10})
    if len(report.Unknown) != len(snaps) {
        t.Fatalf("incomplete/unknown snapshots were not fail-closed: %+v", report)
    }
}

func TestAuditSnapshotsNegativeCapacityDoesNotPanic(t *testing.T) {
    now := time.Date(2026, 12, 24, 12, 0, 0, 0, time.UTC)
    future := now.Add(time.Minute)
    snapshots := []Snapshot{{TaskID: "t1", WorkerID: "w1", ClaimID: "c1", Attempt: 1, LeaseExpiry: future, HeartbeatExpiry: future}}
    report := AuditSnapshots(snapshots, now, map[string]int{"w1": -1})
    if !equalSlices(report.DuplicateActive, []string{"t1"}) {
        t.Fatalf("negative capacity must fail closed, got %v", report.DuplicateActive)
    }
}

func equalSlices(a, b []string) bool {
    if len(a) != len(b) {
        return false
    }
    for i := range a {
        if a[i] != b[i] {
            return false
        }
    }
    return true
}
