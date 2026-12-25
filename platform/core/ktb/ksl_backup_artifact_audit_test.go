package ktb

import (
    "testing"
    "time"
)

func TestAuditArtifacts(t *testing.T) {
    now := time.Now().UTC()

    // Prepare artifacts
    artifacts := []Artifact{
        {ID: "a1", Kind: KindReceipt, Digest: "d1", Revision: "r1", CreatedAt: now.Add(-1 * time.Hour)},
        {ID: "a2", Kind: KindTaskReport, Digest: "d2", Revision: "r2", CreatedAt: now.Add(-3 * time.Hour)},
        {ID: "a3", Kind: KindBoardSnapshot, Digest: "d3", Revision: "r3", CreatedAt: now.Add(2 * time.Hour)}, // future
        {ID: "a4", Kind: KindExperimentManifest, Digest: "d4", Revision: "r4", CreatedAt: now.Add(-30 * time.Minute)},
        {ID: "a5", Kind: "unknown_kind", Digest: "d5", Revision: "r5", CreatedAt: now.Add(-10 * time.Minute)},
    }

    // Backups
    backups := []BackupMetadata{
        {ID: "a1", Digest: "d1", Revision: "r1", CreatedAt: now.Add(-1 * time.Hour)},
        {ID: "a2", Digest: "d2", Revision: "r2", CreatedAt: now.Add(-3 * time.Hour)},
        {ID: "a3", Digest: "d3", Revision: "r3", CreatedAt: now.Add(2 * time.Hour)},
        {ID: "a4", Digest: "d4_copy", Revision: "r4", CreatedAt: now.Add(-30 * time.Minute)},
        {ID: "a4", Digest: "d4", Revision: "r4", CreatedAt: now.Add(-30 * time.Minute)}, // duplicate backup
    }

    // Restores
    restores := []RestoreTestReceipt{
        {ID: "a1", Digest: "d1", Revision: "r1", VerificationTimestamp: now.Add(-5 * time.Minute), Validated: true},
        {ID: "a4", Digest: "d4", Revision: "r4", VerificationTimestamp: now.Add(-5 * time.Minute), Validated: true},
        {ID: "a4", Digest: "d4", Revision: "r4", VerificationTimestamp: now.Add(-5 * time.Minute), Validated: true}, // duplicate restore
    }

    maxBackupAge := 2 * time.Hour
    maxRestoreAge := 2 * time.Hour

    res, err := AuditArtifacts(artifacts, backups, restores, maxBackupAge, maxRestoreAge)
    if err != nil {
        t.Fatalf("unexpected error: %v", err)
    }

    // Expected counts
    expectedCounts := map[string]int{
        StatusVerified:          1,
        StatusStaleBackup:       1,
        StatusFuture:            1,
        StatusDuplicateBackup:  1,
        StatusUnknown:           1,
    }

    if len(res.Counts) != len(expectedCounts) {
        t.Fatalf("count map size mismatch: got %d expected %d", len(res.Counts), len(expectedCounts))
    }
    for k, v := range expectedCounts {
        if res.Counts[k] != v {
            t.Errorf("status %s: got %d expected %d", k, res.Counts[k], v)
        }
    }

    // Verify each artifact's status aligns with expectations
    for _, r := range res.Results {
        switch r.ID {
        case "a1":
            if r.Status != StatusVerified {
                t.Errorf("a1 status expected %s got %s", StatusVerified, r.Status)
            }
        case "a2":
            if r.Status != StatusStaleBackup {
                t.Errorf("a2 status expected %s got %s", StatusStaleBackup, r.Status)
            }
        case "a3":
            if r.Status != StatusFuture {
                t.Errorf("a3 status expected %s got %s", StatusFuture, r.Status)
            }
        case "a4":
            if r.Status != StatusDuplicateBackup {
                t.Errorf("a4 status expected %s got %s", StatusDuplicateBackup, r.Status)
            }
        case "a5":
            if r.Status != StatusUnknown {
                t.Errorf("a5 status expected %s got %s", StatusUnknown, r.Status)
            }
        }
    }
}

func TestAuditArtifactsBindsExpectedDigestAndCutoff(t *testing.T) {
    cutoff := time.Date(2030, 1, 1, 12, 0, 0, 0, time.UTC)
    created := cutoff.Add(-1 * time.Hour)
    artifacts := []Artifact{{ID: "a1", Kind: KindReceipt, Digest: "expected-digest", Revision: "r1", CreatedAt: created}}
    backups := []BackupMetadata{{ID: "a1", Digest: "wrong-digest", Revision: "r1", CreatedAt: created}}
    restores := []RestoreTestReceipt{{ID: "a1", Digest: "wrong-digest", Revision: "r1", VerificationTimestamp: created, Validated: true}}
    res, err := AuditArtifacts(artifacts, backups, restores, 2*time.Hour, 2*time.Hour, cutoff)
    if err != nil {
        t.Fatal(err)
    }
    if len(res.Results) != 1 || res.Results[0].Status != StatusMismatch {
        t.Fatalf("expected artifact digest mismatch, got %+v", res.Results)
    }

    // Same metadata but timestamps are future relative to the caller cutoff;
    // the old implementation's time.Now() would not apply this cutoff.
    future := cutoff.Add(1 * time.Hour)
    artifacts[0].CreatedAt = future
    backups[0].CreatedAt = future
    restores[0].VerificationTimestamp = future
    res, err = AuditArtifacts(artifacts, backups, restores, 2*time.Hour, 2*time.Hour, cutoff)
    if err != nil {
        t.Fatal(err)
    }
    if len(res.Results) != 1 || res.Results[0].Status != StatusFuture {
        t.Fatalf("expected caller cutoff to classify future timestamp, got %+v", res.Results)
    }
}

// End of test file
