package historical

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
)

// KILKDRKD01Stage represents a processing stage in the KIL data refinery.
type KILKDRKD01Stage int

const (
	KILKDRKD01StageRaw KILKDRKD01Stage = iota
	KILKDRKD01StageValidated
	KILKDRKD01StageCleaned
	KILKDRKD01StageLabeled
	KILKDRKD01StageQuality
	KILKDRKD01StageSealed
)

func (s KILKDRKD01Stage) String() string {
	switch s {
	case KILKDRKD01StageRaw:
		return "Raw"
	case KILKDRKD01StageValidated:
		return "Validated"
	case KILKDRKD01StageCleaned:
		return "Cleaned"
	case KILKDRKD01StageLabeled:
		return "Labeled"
	case KILKDRKD01StageQuality:
		return "QualityReviewed"
	case KILKDRKD01StageSealed:
		return "Sealed"
	default:
		return fmt.Sprintf("UnknownStage(%d)", int(s))
	}
}

// KILKDRKD01Contract defines a deterministic, immutable contract for a
// single refinement stage.  The ID is derived from the stage and the
// parent contract so that identical chains produce identical identifiers.
type KILKDRKD01Contract struct {
	ID              string
	KILKDRKD01Stage KILKDRKD01Stage
	ParentID        string
	Quarantined     bool
}

// NewKILKDRKD01Contract creates a new contract given a parent and the desired stage.
// The function validates the transition logic and returns an error if the
// transition is illegal.
//
// Rules:
//
//   - Raw stage must have a nil parent.
//   - Subsequent stages must be exactly one step ahead of the parent stage.
//   - The contract ID is the SHA256 of the parent ID (or stage for Raw) and
//     the stage string, encoded as hexadecimal to keep it stable across
//     builds.
//
// The function is deterministic: the same parent and stage always
// produce the same ID.
func NewKILKDRKD01Contract(parent *KILKDRKD01Contract, stage KILKDRKD01Stage) (*KILKDRKD01Contract, error) {
	if parent == nil {
		if stage != KILKDRKD01StageRaw {
			return nil, fmt.Errorf("missing parent for stage %s", stage)
		}
		// Root stage.
		h := sha256.Sum256([]byte(stage.String()))
		return &KILKDRKD01Contract{
			ID:              hex.EncodeToString(h[:]),
			KILKDRKD01Stage: stage,
			ParentID:        "",
			Quarantined:     false,
		}, nil
	}

	// Validate sequential stage transition.
	if stage != parent.KILKDRKD01Stage+1 {
		return nil, fmt.Errorf("invalid stage transition from %s to %s", parent.KILKDRKD01Stage, stage)
	}

	// Compute ID deterministically.
	h := sha256.Sum256([]byte(parent.ID + "->" + stage.String()))
	return &KILKDRKD01Contract{
		ID:              hex.EncodeToString(h[:]),
		KILKDRKD01Stage: stage,
		ParentID:        parent.ID,
		Quarantined:     false,
	}, nil
}

// KILKDRKD01Quarantine marks the contract as quarantined.  The ID remains unchanged,
// but users of the contract can detect the quarantine status.
func KILKDRKD01Quarantine(c *KILKDRKD01Contract) *KILKDRKD01Contract {
	if c == nil {
		return nil
	}
	q := *c
	q.Quarantined = true
	return &q
}
