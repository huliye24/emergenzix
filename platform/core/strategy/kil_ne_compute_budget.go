package strategy

import "fmt"

// ResourceCost holds various resource quantities for an event.
type KILNE21ResourceCost struct {
	CPU    int64
	GPU    int64
	Wall   int64
	Trials int
}

// KILNEComputeBudget holds deterministic resource budgeting state.
// Exported names start with KILNEComputeBudget.
type KILNEComputeBudget struct {
	prefix   string
	cpuCap   int64
	gpuCap   int64
	wallCap  int64
	trialCap int

	proposals map[string]KILNE21proposalEvent
	attempts  map[string]map[UID]KILNE21attemptEvent

	totalCPU    int64
	totalGPU    int64
	totalWall   int64
	totalTrials int
}

type KILNE21proposalEvent struct {
	hash string
	cost KILNE21ResourceCost
	seq  UID
}

type KILNE21attemptEvent struct {
	cost KILNE21ResourceCost
	seq  UID
}

// NewKILNEComputeBudget creates a new ledger.
func KILNE21NewKILNEComputeBudget(prefix string, cpuCap, gpuCap, wallCap int64, trialCap int) *KILNEComputeBudget {
	return &KILNEComputeBudget{
		prefix:    prefix,
		cpuCap:    cpuCap,
		gpuCap:    gpuCap,
		wallCap:   wallCap,
		trialCap:  trialCap,
		proposals: make(map[string]KILNE21proposalEvent),
		attempts:  make(map[string]map[UID]KILNE21attemptEvent),
	}
}

const KILNE21maxInt64 = 1<<63 - 1

func (b *KILNEComputeBudget) checkOverflow(c KILNE21ResourceCost) error {
	if c.CPU < 0 || c.GPU < 0 || c.Wall < 0 || c.Trials < 0 {
		return fmt.Errorf("negative cost: %+v", c)
	}
	if b.totalCPU+c.CPU > KILNE21maxInt64 || b.totalCPU+c.CPU > b.cpuCap {
		return fmt.Errorf("CPU budget exhausted: %d+%d>cap %d", b.totalCPU, c.CPU, b.cpuCap)
	}
	if b.totalGPU+c.GPU > KILNE21maxInt64 || b.totalGPU+c.GPU > b.gpuCap {
		return fmt.Errorf("GPU budget exhausted: %d+%d>cap %d", b.totalGPU, c.GPU, b.gpuCap)
	}
	if b.totalWall+c.Wall > KILNE21maxInt64 || b.totalWall+c.Wall > b.wallCap {
		return fmt.Errorf("Wall budget exhausted: %d+%d>cap %d", b.totalWall, c.Wall, b.wallCap)
	}
	if int64(b.totalTrials)+int64(c.Trials) > KILNE21maxInt64 || b.totalTrials+c.Trials > b.trialCap {
		return fmt.Errorf("Trial budget exhausted: %d+%d>cap %d", b.totalTrials, c.Trials, b.trialCap)
	}
	return nil
}

func (b *KILNEComputeBudget) AddProposal(uid UID, trial string, hash string, cost KILNE21ResourceCost) error {
	if existing, ok := b.proposals[trial]; ok {
		if uid == existing.seq {
			if existing.hash != hash || existing.cost != cost {
				return fmt.Errorf("duplicate proposal with different payload: %s", trial)
			}
			return nil
		}
		return fmt.Errorf("duplicate proposal with different uid: %s", trial)
	}
	if err := b.checkOverflow(cost); err != nil {
		return err
	}
	b.proposals[trial] = KILNE21proposalEvent{hash: hash, cost: cost, seq: uid}
	b.totalCPU += cost.CPU
	b.totalGPU += cost.GPU
	b.totalWall += cost.Wall
	b.totalTrials += cost.Trials
	return nil
}

func (b *KILNEComputeBudget) AddAttempt(uid UID, trial string, cost KILNE21ResourceCost) error {
	if existing, ok := b.attempts[trial]; ok {
		if att, ok2 := existing[uid]; ok2 {
			if att.cost != cost {
				return fmt.Errorf("duplicate attempt with different payload: %s uid %d", trial, uid)
			}
			return nil
		}
	}
	if len(b.attempts[trial]) >= b.trialCap {
		return fmt.Errorf("attempt cap exceeded for trial %s", trial)
	}
	if err := b.checkOverflow(cost); err != nil {
		return err
	}
	// enforce monotonicity and gaps
	last := UID(0)
	for seq := range b.attempts[trial] {
		if seq > last {
			last = seq
		}
	}
	if uid < last {
		return fmt.Errorf("attempt uid %d out of order after %d", uid, last)
	}
	if last != 0 && uid != last+1 {
		return fmt.Errorf("gap detected in attempts for %s: %d after %d", trial, uid, last)
	}
	if b.attempts[trial] == nil {
		b.attempts[trial] = make(map[UID]KILNE21attemptEvent)
	}
	b.attempts[trial][uid] = KILNE21attemptEvent{cost: cost, seq: uid}
	b.totalCPU += cost.CPU
	b.totalGPU += cost.GPU
	b.totalWall += cost.Wall
	b.totalTrials += cost.Trials
	return nil
}

func KILNE21Replay(prefix string, cpuCap, gpuCap, wallCap int64, trialCap int, events []Event) (*KILNEComputeBudget, error) {
	b := KILNE21NewKILNEComputeBudget(prefix, cpuCap, gpuCap, wallCap, trialCap)
	for _, e := range events {
		switch e.Kind {
		case proposalKind:
			if err := b.AddProposal(e.UID, e.Trial, e.Hash, KILNE21ResourceCost{CPU: e.Cost, GPU: 0, Wall: 0, Trials: 0}); err != nil {
				return nil, fmt.Errorf("proposal event %v: %w", e, err)
			}
		case attemptKind:
			if err := b.AddAttempt(e.UID, e.Trial, KILNE21ResourceCost{CPU: e.Cost, GPU: 0, Wall: 0, Trials: 0}); err != nil {
				return nil, fmt.Errorf("attempt event %v: %w", e, err)
			}
		default:
			return nil, fmt.Errorf("unknown event kind %d", e.Kind)
		}
	}
	return b, nil
}

func (b *KILNEComputeBudget) TotalCPU() int64     { return b.totalCPU }
func (b *KILNEComputeBudget) TotalGPU() int64     { return b.totalGPU }
func (b *KILNEComputeBudget) TotalWall() int64    { return b.totalWall }
func (b *KILNEComputeBudget) TotalTrials() int    { return b.totalTrials }
func (b *KILNEComputeBudget) TotalProposals() int { return len(b.proposals) }
func (b *KILNEComputeBudget) TotalAttempts() int  { return len(b.attempts) }
