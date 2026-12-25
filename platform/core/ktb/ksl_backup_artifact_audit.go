package ktb

import (
    "time"
)

// Known artifact kinds.
const (
    KindReceipt            = "receipt"
    KindTaskReport         = "task_report"
    KindBoardSnapshot      = "board_snapshot"
    KindExperimentManifest = "experiment_manifest"
)

// Audit statuses.
const (
    StatusMissing           = "missing"
    StatusBackupOnly        = "backup_only"
    StatusRestoreUnverified = "restore_unverified"
    StatusVerified          = "verified"
    StatusStaleBackup       = "stale_backup"
    StatusStaleRestore      = "stale_restore"
    StatusMismatch          = "mismatch"
    StatusFuture            = "future"
    StatusDuplicateBackup   = "duplicate_backup"
    StatusDuplicateRestore  = "duplicate_restore"
    StatusUnknown           = "unknown"
)

// Artifact represents expected metadata for an artifact to audit.
type Artifact struct {
    ID          string
    Kind        string
    Digest      string
    Revision    string
    CreatedAt   time.Time
}

// BackupMetadata represents stored metadata for a backup operation.
type BackupMetadata struct {
    ID        string
    Digest    string
    Revision  string
    CreatedAt time.Time
}

// RestoreTestReceipt represents verification evidence after a restore.
type RestoreTestReceipt struct {
    ID                     string
    Digest                 string
    Revision               string
    VerificationTimestamp  time.Time
    Validated              bool
}

// ArtifactResult holds the audit outcome for a single artifact.
type ArtifactResult struct {
    ID     string
    Status string
    Reason string
}

// AuditResult aggregates individual results and summary counts.
type AuditResult struct {
    Results []ArtifactResult
    Counts  map[string]int
}

// AuditArtifacts performs a pure metadata audit of the expected artifacts against
// backup metadata and restore receipt evidence.
// An explicit caller cutoff may be supplied as the final argument; the variadic
// form preserves existing callers while making the audit deterministic.
func AuditArtifacts(artifacts []Artifact, backups []BackupMetadata, restores []RestoreTestReceipt, maxBackupAge, maxRestoreAge time.Duration, cutoff ...time.Time) (AuditResult, error) {
    now := time.Now().UTC()
    if len(cutoff) > 0 {
        now = cutoff[0].UTC()
    }
    return auditArtifactsAt(artifacts, backups, restores, now, maxBackupAge, maxRestoreAge)
}

// AuditArtifactsAt is the deterministic entry point with a caller-supplied cutoff.
func AuditArtifactsAt(artifacts []Artifact, backups []BackupMetadata, restores []RestoreTestReceipt, cutoff time.Time, maxBackupAge, maxRestoreAge time.Duration) (AuditResult, error) {
    return auditArtifactsAt(artifacts, backups, restores, cutoff.UTC(), maxBackupAge, maxRestoreAge)
}

func auditArtifactsAt(artifacts []Artifact, backups []BackupMetadata, restores []RestoreTestReceipt, now time.Time, maxBackupAge, maxRestoreAge time.Duration) (AuditResult, error) {
    result := AuditResult{Results: []ArtifactResult{}, Counts: make(map[string]int)}
    // Build maps of backups and restores by ID for quick lookup.
    backupMap := make(map[string][]BackupMetadata)
    for _, b := range backups {
        backupMap[b.ID] = append(backupMap[b.ID], b)
    }
    restoreMap := make(map[string][]RestoreTestReceipt)
    for _, r := range restores {
        restoreMap[r.ID] = append(restoreMap[r.ID], r)
    }

    for _, art := range artifacts {
        res := ArtifactResult{ID: art.ID}
        // Unknown kind
        if art.Kind != KindReceipt && art.Kind != KindTaskReport && art.Kind != KindBoardSnapshot && art.Kind != KindExperimentManifest {
            res.Status = StatusUnknown
            result.Results = append(result.Results, res)
            result.Counts[StatusUnknown]++
            continue
        }
        // Future timestamp check
        if art.CreatedAt.After(now) {
            res.Status = StatusFuture
            result.Results = append(result.Results, res)
            result.Counts[StatusFuture]++
            continue
        }

        // Check stale backup using creation time vs now.
        // We'll defer further checks if backup data missing later.
        backs := backupMap[art.ID]
        switch len(backs) {
        case 0:
            // No backup – artifact missing
            res.Status = StatusMissing
            result.Results = append(result.Results, res)
            result.Counts[StatusMissing]++
            continue
        case 1:
            // The backup must be bound to the original expected digest and revision.
            if backs[0].Digest != art.Digest || backs[0].Revision != art.Revision {
                res.Status = StatusMismatch
                result.Results = append(result.Results, res)
                result.Counts[StatusMismatch]++
                continue
            }
            if backs[0].CreatedAt.After(now) {
                res.Status = StatusFuture
                result.Results = append(result.Results, res)
                result.Counts[StatusFuture]++
                continue
            }
            // One backup: validate age against the caller cutoff.
            if now.Sub(backs[0].CreatedAt) > maxBackupAge {
                res.Status = StatusStaleBackup
                result.Results = append(result.Results, res)
                result.Counts[StatusStaleBackup]++
                continue
            }
            // Proceed to validate restore and mismatch
            // Check restore existence
            restoresByID := restoreMap[art.ID]
            switch len(restoresByID) {
            case 0:
                res.Status = StatusBackupOnly
            case 1:
                if !restoresByID[0].Validated {
                    res.Status = StatusRestoreUnverified
                } else if restoresByID[0].VerificationTimestamp.After(now) {
                    res.Status = StatusFuture
                } else {
                    // Validate restore against the original expected digest and revision.
                    if backs[0].Digest != restoresByID[0].Digest || backs[0].Revision != restoresByID[0].Revision ||
                        art.Digest != restoresByID[0].Digest || art.Revision != restoresByID[0].Revision {
                        res.Status = StatusMismatch
                    } else if now.Sub(restoresByID[0].VerificationTimestamp) > maxRestoreAge {
                        res.Status = StatusStaleRestore
                    } else {
                        res.Status = StatusVerified
                    }
                }
            default:
                // Duplicate restore entries
                res.Status = StatusDuplicateRestore
            }

        case 2:
            // Duplicate backup entries
            // We don't check restore here but mark duplicate
            res.Status = StatusDuplicateBackup
        default:
            // More than two backups – treat as duplicate backup
            res.Status = StatusDuplicateBackup
        }

        // Record result counting
        result.Results = append(result.Results, res)
        result.Counts[res.Status]++
    }

    return result, nil
}

// End of module
