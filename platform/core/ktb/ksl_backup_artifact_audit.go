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
// Parameters:
//   artifacts    – list of expected artifacts.
//   backups      – list of backup metadata entries.
//   restores     – list of restore test receipts.
//   maxBackupAge – maximum accepted age for a backup relative to the current time.
//   maxRestoreAge – maximum accepted age for a restore verification relative to the current time.
// The function returns an AuditResult and an error, the latter only for unexpected
// internal conditions.
func AuditArtifacts(artifacts []Artifact, backups []BackupMetadata, restores []RestoreTestReceipt, maxBackupAge, maxRestoreAge time.Duration) (AuditResult, error) {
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

    now := time.Now().UTC()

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
            // One backup: validate age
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
                } else {
                    // Validate digest and revision
                    if backs[0].Digest != restoresByID[0].Digest || backs[0].Revision != restoresByID[0].Revision {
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
