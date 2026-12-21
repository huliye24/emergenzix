package strategy

import "fmt"

// UID is a unique identifier for an event. It must be monotone increasing per trial.
// The ledger uses this to ensure deterministic ordering and gap detection.
type UID int64

// eventKind represents the type of event.
type eventKind int

const (
	proposalKind eventKind = iota
	attemptKind
)

// Event represents a ledger event.
type Event struct {
	UID   UID
	Trial string
	Kind  eventKind
	Hash  string
	Cost  int64
}

// TrialLedger holds the ledger state.
// All exported names start with the prefix TrialLedger to avoid conflicts.
// The struct is intentionally exported.
type TrialLedger struct {
	prefix      string
	costCap     int64
	attemptsCap int
	ticksCap    int
	proposals   map[string]proposal
	attempts    map[string]map[UID]attempt
	totalCost   int64
	totalUtil   int
}

type proposal struct {
	hash string
	cost int64
	seq  UID
}

type attempt struct {
	cost int64
	seq  UID
}

func NewTrialLedger(prefix string, costCap int64, attemptsCap int, ticksCap int) *TrialLedger {
	return &TrialLedger{
		prefix:      prefix,
		costCap:     costCap,
		attemptsCap: attemptsCap,
		ticksCap:    ticksCap,
		proposals:   make(map[string]proposal),
		attempts:    make(map[string]map[UID]attempt),
	}
}

const maxTrialInt64 int64 = 1<<63 - 1

func (tl *TrialLedger) AddProposal(uid UID, trial string, hash string, cost int64) error {
	if cost < 0 {
		return fmt.Errorf("negative cost %d", cost)
	}
	if p, ok := tl.proposals[trial]; ok {
		// Replaying the same event ID is idempotent, including at cap.
		if uid == p.seq {
			if p.hash != hash || p.cost != cost {
				return fmt.Errorf("duplicate proposal with different payload: %s", trial)
			}
			return nil
		}
		return fmt.Errorf("duplicate proposal with different uid: %s", trial)
	}
	if cost > maxTrialInt64-tl.totalCost || tl.totalCost+cost > tl.costCap {
		return fmt.Errorf("budget exhausted: %d+%d>cap %d", tl.totalCost, cost, tl.costCap)
	}
	tl.proposals[trial] = proposal{hash: hash, cost: cost, seq: uid}
	tl.totalCost += cost
	return nil
}

func (tl *TrialLedger) AddAttempt(uid UID, trial string, cost int64) error {
	if cost < 0 {
		return fmt.Errorf("negative cost %d", cost)
	}
	if attempts, ok := tl.attempts[trial]; ok {
		if existing, ok2 := attempts[uid]; ok2 {
			if existing.cost != cost {
				return fmt.Errorf("duplicate attempt with different payload: %s uid %d", trial, uid)
			}
			// Replaying the same attempt ID is idempotent, even at cap.
			return nil
		}
	}
	if tl.totalUtil+1 > tl.attemptsCap {
		return fmt.Errorf("attempt cap exceeded")
	}
	if cost > maxTrialInt64-tl.totalCost || tl.totalCost+cost > tl.costCap {
		return fmt.Errorf("budget exhausted: %d+%d>cap %d", tl.totalCost, cost, tl.costCap)
	}
	attempts, ok := tl.attempts[trial]
	if !ok {
		attempts = make(map[UID]attempt)
		tl.attempts[trial] = attempts
	}
	// Determine last sequence to enforce monotonicity and gaps.
	var last UID
	for seq := range attempts {
		if seq > last {
			last = seq
		}
	}
	if uid == last {
		// This case should have been caught by the existing check above,
		// but keep for safety.
		return fmt.Errorf("attempt uid %d seen again with no payload change", uid)
	}
	if uid < last {
		return fmt.Errorf("attempt uid %d out of order after %d", uid, last)
	}
	// Gap detection: uid must be last+1 unless last is 0.
	if last != 0 && uid != last+1 {
		return fmt.Errorf("gap detected in attempts for %s: %d after %d", trial, uid, last)
	}
	attempts[uid] = attempt{cost: cost, seq: uid}
	tl.totalUtil++
	tl.totalCost += cost
	return nil
}

func Replay(prefix string, costCap int64, attemptsCap int, ticksCap int, events []Event) (*TrialLedger, error) {
	tl := NewTrialLedger(prefix, costCap, attemptsCap, ticksCap)
	for _, e := range events {
		switch e.Kind {
		case proposalKind:
			if err := tl.AddProposal(e.UID, e.Trial, e.Hash, e.Cost); err != nil {
				return nil, fmt.Errorf("proposal event %v: %w", e, err)
			}
		case attemptKind:
			if err := tl.AddAttempt(e.UID, e.Trial, e.Cost); err != nil {
				return nil, fmt.Errorf("attempt event %v: %w", e, err)
			}
		default:
			return nil, fmt.Errorf("unknown event kind %d", e.Kind)
		}
	}
	return tl, nil
}

func (tl *TrialLedger) TotalProposals() int { return len(tl.proposals) }
func (tl *TrialLedger) TotalAttempts() int  { return tl.totalUtil }
func (tl *TrialLedger) TotalCost() int64    { return tl.totalCost }
