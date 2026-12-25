package ktb

import (
	"encoding/json"
	"fmt"
	"strings"
)

// Fleet272C1Cursor is single-writer state for one producer. Sequence numbers
// start at one. Persist a checkpoint with its accepted output before ack.
type Fleet272C1Cursor struct {
	Source      string
	Generation  uint64
	Through     uint64
	LastSeen    uint64
	Observation KILFindingRecord
	Product     KILFindingRecord
	Pending     map[uint64]KILFindingRecord
	Late        []uint64
}

const Fleet272C1Window = 256

// Fleet272C1Idle describes transport observations, never advances a cursor.
func Fleet272C1Idle(heartbeat, quotaPaused bool) string {
	if quotaPaused {
		return "quota_paused"
	}
	if !heartbeat {
		return "no_heartbeat"
	}
	return "empty"
}

func Fleet272C1Validate(source string, rec KILFindingRecord) error {
	if source == "" || strings.TrimSpace(source) != source || source != rec.Source || rec.ReceiptTime.IsZero() || strings.TrimSpace(rec.ID) == "" {
		return fmt.Errorf("missing or mismatched finding identity")
	}
	_, err := NewKILFindingRecord(KILFindingInput(rec))
	return err
}

// Ingest returns only newly contiguous records. A new producer generation
// cannot discard buffered work. Old generations cannot change current state.
func (c *Fleet272C1Cursor) Ingest(gen, seq uint64, rec KILFindingRecord) ([]KILFindingRecord, string, error) {
	if gen == 0 || seq == 0 {
		return nil, "invalid", fmt.Errorf("sequence and generation must be positive")
	}
	if err := Fleet272C1Validate(c.Source, rec); err != nil {
		return nil, "invalid", err
	}
	rec.ReceiptTime = rec.ReceiptTime.UTC()
	if gen < c.Generation {
		return nil, "old_generation", nil
	}
	if gen > c.Generation {
		if len(c.Pending) > 0 {
			return nil, "gap", fmt.Errorf("generation %d still has a gap", c.Generation)
		}
		if seq > Fleet272C1Window {
			return nil, "overflow", fmt.Errorf("outside reorder window")
		}
		*c = Fleet272C1Cursor{Source: c.Source, Generation: gen}
	}
	if seq > c.Through && seq-c.Through > Fleet272C1Window {
		return nil, "overflow", fmt.Errorf("outside reorder window")
	}
	if old, ok := c.Pending[seq]; ok && old != rec {
		return nil, "conflict", fmt.Errorf("conflicting buffered sequence %d", seq)
	}
	c.Observation, c.LastSeen = rec, seq
	if _, ok := c.Pending[seq]; ok || seq <= c.Through {
		return nil, "redelivered", nil
	}
	if c.Pending == nil {
		c.Pending = make(map[uint64]KILFindingRecord)
	}
	for n := range c.Pending {
		if n > seq {
			if len(c.Late) == Fleet272C1Window {
				c.Late = c.Late[1:]
			}
			c.Late = append(c.Late, seq)
			break
		}
	}
	c.Pending[seq] = rec
	var ready []KILFindingRecord
	for {
		r, ok := c.Pending[c.Through+1]
		if !ok {
			break
		}
		c.Through++
		c.Product = r
		ready = append(ready, r)
		delete(c.Pending, c.Through)
	}
	if len(ready) == 0 {
		return nil, "gap", nil
	}
	return ready, "accepted", nil
}

// Fleet272C1Restore accepts canonical checkpoints generated with json.Marshal.
// Compare against a trusted source name, never infer ownership from a payload.
func Fleet272C1Restore(source string, data []byte) (Fleet272C1Cursor, error) {
	var c, zero Fleet272C1Cursor
	if err := json.Unmarshal(data, &c); err != nil {
		return zero, err
	}
	bad := fmt.Errorf("invalid checkpoint for %q", source)
	if c.Source != source || c.Generation == 0 || c.LastSeen == 0 || len(c.Late) > Fleet272C1Window ||
		Fleet272C1Validate(source, c.Observation) != nil {
		return zero, bad
	}
	if c.Through == 0 {
		if c.Product != (KILFindingRecord{}) || len(c.Pending) == 0 {
			return zero, bad
		}
	} else if Fleet272C1Validate(source, c.Product) != nil {
		return zero, bad
	}
	for n, r := range c.Pending {
		if n <= c.Through || n-c.Through < 2 || n-c.Through > Fleet272C1Window || Fleet272C1Validate(source, r) != nil {
			return zero, bad
		}
	}
	if c.LastSeen > c.Through && c.Pending[c.LastSeen] != c.Observation {
		return zero, bad
	}
	for _, n := range c.Late {
		if n == 0 || (n > c.Through && c.Pending[n].ID == "") {
			return zero, bad
		}
	}
	return c, nil
}
