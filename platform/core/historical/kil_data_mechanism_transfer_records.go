package historical

import "fmt"

// KILDA20RecordID is a deterministic identifier for a transfer record.
// It is composed of source, target, horizon, and state.
// The format is: source:target:horizon:state.
// Example: BTC:ETH:1d:open

// KILDA20RecordID is an alias for string to provide clear semantics.
// Keeping it a distinct type aids in type safety.
type KILDA20RecordID string

// KILDA20TransferRecord represents a frozen evidence of a speculative mechanism‑transfer observation.
// All numeric values are expressed in the units specified by CostModel. The record is immutable –
// fields are exported for data‑driven tests but no mutator methods are provided.
// The Valid flag indicates that required data was supplied.
// costErosion is considered when PostCost > PreCost.
// The Evaluate method produces transfer outcomes.
//
// The design purposefully restricts logic to the requirements of the task: positive if PostCost is higher
// than PreCost, negative if lower. Inconclusive conditions cover zero change, insufficient support, or
// invalid records.
type KILDA20TransferRecord struct {
	ID                KILDA20RecordID
	Source            string
	Target            string
	Horizon           string
	HorizonState      string
	CostModel         string
	PreCost           float64
	PostCost          float64
	Support           int
	DistributionShift bool
	Valid             bool
}

// NewKILDA20TransferRecord creates a deterministic KILDA20TransferRecord from supplied parameters.
// If target is empty, the record is marked invalid.
func NewKILDA20TransferRecord(source, target, horizon, horizonState, costModel string, pre, post float64, support int, distShift bool) *KILDA20TransferRecord {
	id := KILDA20RecordID(fmt.Sprintf("%s:%s:%s:%s", source, target, horizon, horizonState))
	rec := &KILDA20TransferRecord{
		ID:                id,
		Source:            source,
		Target:            target,
		Horizon:           horizon,
		HorizonState:      horizonState,
		CostModel:         costModel,
		PreCost:           pre,
		PostCost:          post,
		Support:           support,
		DistributionShift: distShift,
		Valid:             target != "",
	}
	return rec
}

// Evaluate returns three booleans indicating whether the event is
// positive, negative, or inconclusive. An event is inconclusive if the
// record is invalid, if support is less than 3, or if PreCost == PostCost.
// Positive is true when PostCost > PreCost, negative when PostCost < PreCost.
func (r *KILDA20TransferRecord) Evaluate() (positive, negative, inconclusive bool) {
	if !r.Valid || r.Support < 3 || r.PreCost == r.PostCost {
		inconclusive = true
		return
	}
	if r.PostCost > r.PreCost {
		positive = true
		return
	}
	if r.PostCost < r.PreCost {
		negative = true
		return
	}
	// Fallback, technically unreachable.
	inconclusive = true
	return
}
