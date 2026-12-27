package strategy

// TerminalRewardBinder binds completed episode evaluation receipts
// to their corresponding factor-pool identifiers, ensuring idempotent
// attachment and rejecting conflicting or stale rewards.
//
// The implementation is deliberately lightweight and deterministic,
// suitable for unit testing without external dependencies.
//
// The data is stored in memory; in production this would be persisted
// or integrated with a ledger.

import "errors"

// Receipt represents the identifier of an independent reward receipt.
// It is intentionally a string to allow opaque IDs.
type KILRL09Receipt string

// Binder maps a factor-pool ID to its receipt.
// The map is guarded internally; concurrent access is not required for
// the tests but can be added if needed.
//
// Example usage:
//   b := NewTerminalRewardBinder()
//   err := b.Bind("pool1", Receipt("id123"))
//
//   // Bind again with same ID – idempotent.
//   err = b.Bind("pool1", Receipt("id123"))
//   // err should be nil.
//
//   // Bind again with a different ID – conflict error.
//   err = b.Bind("pool1", Receipt("id456"))
//   // err should be non-nil.
//
// The API does not expose any mutable state beyond this binder.
//
// Note: The binder content is intentionally simple; it does not
// handle expiration or persistence. Those concerns are outside the
// scope of this task.

type KILRL09TerminalRewardBinder struct {
	receipts map[string]KILRL09Receipt
}

// NewTerminalRewardBinder constructs an empty binder.
func KILRL09NewTerminalRewardBinder() *KILRL09TerminalRewardBinder {
	return &KILRL09TerminalRewardBinder{receipts: make(map[string]KILRL09Receipt)}
}

// Bind associates the given receipt with the supplied pool identifier.
//
// Behaviour:
//   - If receipt is empty, returns ErrUnknownReward.
//   - If the pool already has a receipt:
//   - If the same receipt, returns nil (idempotent).
//   - If a different receipt, returns ErrConflictingReceipt.
//   - If no existing receipt, stores the new mapping and returns nil.
func (b *KILRL09TerminalRewardBinder) Bind(poolID string, receipt KILRL09Receipt) error {
	if receipt == "" {
		return KILRL09ErrUnknownReward
	}
	if existing, ok := b.receipts[poolID]; ok {
		if existing == receipt {
			// Idempotent
			return nil
		}
		return KILRL09ErrConflictingReceipt
	}
	b.receipts[poolID] = receipt
	return nil
}

// Get retrieves the receipt bound to a pool ID, or an error if none.
func (b *KILRL09TerminalRewardBinder) Get(poolID string) (KILRL09Receipt, error) {
	if r, ok := b.receipts[poolID]; ok {
		return r, nil
	}
	return "", KILRL09ErrMissingReceipt
}

// Error values
var (
	KILRL09ErrUnknownReward      = errors.New("unknown reward receipt")
	KILRL09ErrConflictingReceipt = errors.New("conflicting receipt received for pool")
	KILRL09ErrMissingReceipt     = errors.New("no receipt bound to pool")
)

// IsUnknownReward checks if the error is ErrUnknownReward.
func KILRL09IsUnknownReward(err error) bool      { return errors.Is(err, KILRL09ErrUnknownReward) }
func KILRL09IsConflictingReceipt(err error) bool { return errors.Is(err, KILRL09ErrConflictingReceipt) }
func KILRL09IsMissingReceipt(err error) bool     { return errors.Is(err, KILRL09ErrMissingReceipt) }

//--- end of file
