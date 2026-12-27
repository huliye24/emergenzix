package strategy

import (
	"errors"
	"fmt"
)

// KILRL15Episode represents a single trajectory rollout in an on‑policy PPO batch.
// The struct is immutable once constructed.
//
// All text fields must be non‑empty.  The fields that return the frozen
// context of the batch (PolicyHash, Grammar, RewardProtocol, PoolSnapshot,
// DevelopmentSplit, CertaintyScore) are validated together by
// KILRL15PolicyBatch.Validate.  Zero values or empty strings are considered
// invalid and will cause validation to fail.
//
// Exported for testing and future use.
type KILRL15Episode struct {
	ID               string
	PolicyHash       string
	Grammar          string
	RewardProtocol   string
	DevelopmentSplit string
	PoolSnapshot     string
	IsFailure        bool
}

// KILRL15PolicyBatch holds a collection of KILRL15Episode instances that should be
// treated as an immutable snapshot for training-restricted use.  The batch
// is immutable – callers should create a new batch rather than modify
// existing elements.
//
// Exported for testing and future use.
type KILRL15PolicyBatch struct {
	Episodes []KILRL15Episode
}

// Validate verifies that a KILRL15PolicyBatch conforms to the following
// constraints:
//   - at least one episode
//   - all episodes share the same PolicyHash, Grammar, RewardProtocol,
//     DevelopmentSplit, and PoolSnapshot
//   - no duplicate KILRL15Episode.ID
//   - all required string fields are non‑empty
//   - KILRL15Episode.IsFailure values are accepted; they just indicate a
//     failure episode, but they still participate in the constraints on
//     the frozen fields.
//
// The validation is deterministic and safe for concurrent use.
func (b *KILRL15PolicyBatch) Validate() error {
	if b == nil {
		return errors.New("batch is nil")
	}
	if len(b.Episodes) == 0 {
		return errors.New("batch contains no episodes")
	}

	// capture reference values from first episode
	ref := b.Episodes[0]
	if ref.PolicyHash == "" || ref.Grammar == "" || ref.RewardProtocol == "" || ref.DevelopmentSplit == "" || ref.PoolSnapshot == "" {
		return errors.New("episode contains empty frozen field")
	}

	ids := map[string]struct{}{}
	for idx, ep := range b.Episodes {
		// check required fields
		if ep.ID == "" {
			return fmt.Errorf("episode %d has empty ID", idx)
		}
		if ep.PolicyHash == "" || ep.Grammar == "" || ep.RewardProtocol == "" || ep.DevelopmentSplit == "" || ep.PoolSnapshot == "" {
			return fmt.Errorf("episode %s contains empty frozen field", ep.ID)
		}
		// check frozen consistency
		if ep.PolicyHash != ref.PolicyHash {
			return fmt.Errorf("episode %s has differing PolicyHash", ep.ID)
		}
		if ep.Grammar != ref.Grammar {
			return fmt.Errorf("episode %s has differing Grammar", ep.ID)
		}
		if ep.RewardProtocol != ref.RewardProtocol {
			return fmt.Errorf("episode %s has differing RewardProtocol", ep.ID)
		}
		if ep.DevelopmentSplit != ref.DevelopmentSplit {
			return fmt.Errorf("episode %s has differing DevelopmentSplit", ep.ID)
		}
		if ep.PoolSnapshot != ref.PoolSnapshot {
			return fmt.Errorf("episode %s has differing PoolSnapshot", ep.ID)
		}

		// check duplicate IDs
		if _, ok := ids[ep.ID]; ok {
			return fmt.Errorf("duplicate episode ID %s", ep.ID)
		}
		ids[ep.ID] = struct{}{}
	}

	return nil
}
