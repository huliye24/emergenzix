package kilne

import (
	"errors"
	"fmt"
	"sort"
)

const SelectionRulesVersion = "kilne-selection.v0"

type Candidate struct {
	Genome  Genome
	TrialID string
	Result  TrialResult
}

func (c Candidate) Valid() error {
	if err := c.Genome.Validate(); err != nil {
		return err
	}
	if err := c.Result.Validate(); err != nil {
		return err
	}
	h, err := c.Genome.Hash()
	if err != nil {
		return err
	}
	if c.Result.GenomeSHA256 != h {
		return errors.New("candidate result genome hash mismatch")
	}
	if c.Result.Status != TrialStatusEvaluated {
		return fmt.Errorf("candidate status %s is not evaluated", c.Result.Status)
	}
	if c.Result.TrialID != c.TrialID {
		return errors.New("candidate trial id mismatch")
	}
	if c.Result.FailureClass != FailureNone {
		return errors.New("evaluated candidate carries failure class")
	}
	if !c.Result.Fitness.finite() {
		return errors.New("candidate fitness non-finite")
	}
	return nil
}

// SelectionRules are frozen before ranking. There is no per-run best-PnL
// override; failures remain in the trial registry and are never selected.
type SelectionRules struct {
	Version string `json:"version"`
}

func DefaultSelectionRules() SelectionRules {
	return SelectionRules{Version: SelectionRulesVersion}
}

func (r SelectionRules) Validate() error {
	if r.Version != SelectionRulesVersion {
		return fmt.Errorf("unsupported selection rules %q", r.Version)
	}
	return nil
}

type BehaviorDescriptor struct {
	MarketState    string `json:"market_state"`
	HoldingBucket  int    `json:"holding_bucket"`
	TurnoverBucket int    `json:"turnover_bucket"`
}

func (b BehaviorDescriptor) Validate() error {
	switch b.MarketState {
	case "trend", "range", "regime_switch", "cost_shock", "mixed", "unknown":
	default:
		return fmt.Errorf("invalid market state %q", b.MarketState)
	}
	if b.HoldingBucket < 0 || b.HoldingBucket > 7 || b.TurnoverBucket < 0 || b.TurnoverBucket > 7 {
		// Allow larger caller buckets only within a bounded range.
		if b.HoldingBucket < 0 || b.HoldingBucket > 63 || b.TurnoverBucket < 0 || b.TurnoverBucket > 63 {
			return errors.New("behavior bucket out of range")
		}
	}
	return nil
}

func (b BehaviorDescriptor) Key() (string, error) {
	if err := b.Validate(); err != nil {
		return "", err
	}
	return fmt.Sprintf("%s|h%d|t%d", b.MarketState, b.HoldingBucket, b.TurnoverBucket), nil
}

// fitnessObjectives returns values in a fixed order with directions:
// +1 means higher is better, -1 means lower is better.
func fitnessObjectives(f FitnessVector) ([]float64, []int) {
	vals := []float64{f.NetReturnDelta, f.WindowStability, f.CostSensitivity, f.MaxDrawdown, f.LeftTailLoss, float64(f.SampleSupport), float64(f.Complexity)}
	dirs := []int{1, 1, -1, -1, -1, 1, -1}
	return vals, dirs
}

func Dominates(a, b Candidate) bool {
	if a.Valid() != nil || b.Valid() != nil {
		return false
	}
	av, dirs := fitnessObjectives(a.Result.Fitness)
	bv, _ := fitnessObjectives(b.Result.Fitness)
	strict := false
	for i := range av {
		if dirs[i] == 1 {
			if av[i] < bv[i] {
				return false
			}
			if av[i] > bv[i] {
				strict = true
			}
		} else {
			if av[i] > bv[i] {
				return false
			}
			if av[i] < bv[i] {
				strict = true
			}
		}
	}
	return strict
}

func dedupeCandidates(in []Candidate) []Candidate {
	byHash := map[string]Candidate{}
	for _, c := range in {
		if c.Valid() != nil {
			continue
		}
		h, _ := c.Genome.Hash()
		old, ok := byHash[h]
		if !ok || c.TrialID < old.TrialID {
			byHash[h] = c
		}
	}
	out := make([]Candidate, 0, len(byHash))
	for _, c := range byHash {
		out = append(out, c)
	}
	return out
}

func compareTie(a, b Candidate) bool {
	// Stable, deterministic ordering for ties and Pareto ordering.
	av, dirs := fitnessObjectives(a.Result.Fitness)
	bv, _ := fitnessObjectives(b.Result.Fitness)
	for i := range av {
		if av[i] == bv[i] {
			continue
		}
		if dirs[i] == 1 {
			return av[i] > bv[i]
		}
		return av[i] < bv[i]
	}
	ah, _ := a.Genome.Hash()
	bh, _ := b.Genome.Hash()
	if ah != bh {
		return ah < bh
	}
	return a.TrialID < b.TrialID
}

// ParetoFront returns the deterministic non-dominated front of valid candidates.
func ParetoFront(candidates []Candidate) []Candidate {
	valid := dedupeCandidates(candidates)
	front := make([]Candidate, 0)
	for i, a := range valid {
		dominated := false
		for j, b := range valid {
			if i == j {
				continue
			}
			if Dominates(b, a) {
				dominated = true
				break
			}
		}
		if !dominated {
			front = append(front, a)
		}
	}
	sort.Slice(front, func(i, j int) bool { return compareTie(front[i], front[j]) })
	return front
}

// ParetoRanks returns non-dominated sorting ranks (1 is best) by genome hash.
func ParetoRanks(candidates []Candidate) map[string]int {
	valid := dedupeCandidates(candidates)
	remaining := append([]Candidate(nil), valid...)
	out := map[string]int{}
	rank := 1
	for len(remaining) > 0 {
		front := ParetoFront(remaining)
		if len(front) == 0 {
			break
		}
		frontHashes := map[string]bool{}
		for _, c := range front {
			h, _ := c.Genome.Hash()
			out[h] = rank
			frontHashes[h] = true
		}
		next := make([]Candidate, 0, len(remaining))
		for _, c := range remaining {
			h, _ := c.Genome.Hash()
			if !frontHashes[h] {
				next = append(next, c)
			}
		}
		remaining = next
		rank++
	}
	return out
}

type ArchiveUpdate struct {
	Key           string `json:"key"`
	GenomeSHA256  string `json:"genome_sha256"`
	Action        string `json:"action"` // insert|replace|keep
	EvictedSHA256 string `json:"evicted_sha256,omitempty"`
	Reason        string `json:"reason"`
}

type ArchiveCell struct {
	Key        string             `json:"key"`
	Descriptor BehaviorDescriptor `json:"descriptor"`
	Candidate  Candidate          `json:"candidate"`
}

type MAPArchive struct {
	Version string
	Cells   map[string]ArchiveCell
	Updates []ArchiveUpdate
}

func NewMAPArchive(rules SelectionRules) (*MAPArchive, error) {
	if err := rules.Validate(); err != nil {
		return nil, err
	}
	return &MAPArchive{Version: rules.Version, Cells: map[string]ArchiveCell{}}, nil
}

func (a *MAPArchive) Update(c Candidate, descriptor BehaviorDescriptor) (ArchiveUpdate, error) {
	if a == nil || a.Version != SelectionRulesVersion {
		return ArchiveUpdate{}, errors.New("invalid archive")
	}
	if err := c.Valid(); err != nil {
		return ArchiveUpdate{}, err
	}
	key, err := descriptor.Key()
	if err != nil {
		return ArchiveUpdate{}, err
	}
	h, _ := c.Genome.Hash()
	update := ArchiveUpdate{Key: key, GenomeSHA256: h, Reason: "insert into empty niche", Action: "insert"}
	old, exists := a.Cells[key]
	if exists {
		if Dominates(c, old.Candidate) {
			update.Action = "replace"
			update.EvictedSHA256 = old.Candidate.Result.GenomeSHA256
			update.Reason = "new candidate dominates niche elite"
			a.Cells[key] = ArchiveCell{Key: key, Descriptor: descriptor, Candidate: c}
		} else if Dominates(old.Candidate, c) {
			update.Action = "keep"
			update.GenomeSHA256 = old.Candidate.Result.GenomeSHA256
			update.Reason = "existing niche elite dominates candidate"
		} else {
			// Incomparable elites: retain the deterministic tie winner.
			if compareTie(c, old.Candidate) {
				update.Action = "replace"
				update.EvictedSHA256 = old.Candidate.Result.GenomeSHA256
				update.Reason = "tie-break kept incomparable new elite"
				a.Cells[key] = ArchiveCell{Key: key, Descriptor: descriptor, Candidate: c}
			} else {
				update.Action = "keep"
				update.GenomeSHA256 = old.Candidate.Result.GenomeSHA256
				update.Reason = "tie-break kept existing incomparable elite"
			}
		}
	} else {
		a.Cells[key] = ArchiveCell{Key: key, Descriptor: descriptor, Candidate: c}
	}
	a.Updates = append(a.Updates, update)
	return update, nil
}

func (a *MAPArchive) Coverage() int {
	if a == nil {
		return 0
	}
	return len(a.Cells)
}

func (a *MAPArchive) FillRate(totalCells int) float64 {
	if a == nil || totalCells <= 0 {
		return 0
	}
	return float64(len(a.Cells)) / float64(totalCells)
}

func (a *MAPArchive) Snapshot() []ArchiveCell {
	if a == nil {
		return nil
	}
	keys := make([]string, 0, len(a.Cells))
	for k := range a.Cells {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	out := make([]ArchiveCell, 0, len(keys))
	for _, k := range keys {
		out = append(out, a.Cells[k])
	}
	return out
}

type SelectionResult struct {
	Rules        SelectionRules
	Pareto       []Candidate
	Ranks        map[string]int
	Archive      *MAPArchive
	Updates      []ArchiveUpdate
	InvalidCount int
}

// Select ignores failed/non-evaluated candidates (they stay in the registry),
// computes Pareto ranks and updates MAP-Elites with caller-declared descriptors.
func Select(candidates []Candidate, descriptors map[string]BehaviorDescriptor, rules SelectionRules, archive *MAPArchive) (SelectionResult, error) {
	if err := rules.Validate(); err != nil {
		return SelectionResult{}, err
	}
	if archive == nil {
		var err error
		archive, err = NewMAPArchive(rules)
		if err != nil {
			return SelectionResult{}, err
		}
	}
	if archive.Version != rules.Version {
		return SelectionResult{}, errors.New("archive/rules version mismatch")
	}
	valid := make([]Candidate, 0, len(candidates))
	invalid := 0
	for _, c := range candidates {
		if c.Valid() != nil {
			invalid++
			continue
		}
		valid = append(valid, c)
	}
	front := ParetoFront(valid)
	ranks := ParetoRanks(valid)
	updates := []ArchiveUpdate{}
	for _, c := range valid {
		h, _ := c.Genome.Hash()
		desc, ok := descriptors[h]
		if !ok {
			desc = BehaviorDescriptor{MarketState: "unknown"}
		}
		up, err := archive.Update(c, desc)
		if err != nil {
			return SelectionResult{}, err
		}
		updates = append(updates, up)
	}
	return SelectionResult{
		Rules: rules, Pareto: front, Ranks: ranks, Archive: archive,
		Updates: updates, InvalidCount: invalid,
	}, nil
}

func DescriptorMapKey(c Candidate) (string, error) {
	if c.Valid() != nil {
		return "", errors.New("candidate invalid")
	}
	return c.Genome.Hash()
}
