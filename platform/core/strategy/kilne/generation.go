package kilne

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"sync"
)

const GenerationSchemaVersion = "kilne-generation.v0"

type EvalEnvironment struct {
	DataVersion      string `json:"data_version"`
	CostRiskVersion  string `json:"cost_risk_version"`
	CodeTree         string `json:"code_tree"`
	EvaluatorVersion string `json:"evaluator_version"`
	BaselineID       string `json:"baseline_id"`
}

func (e EvalEnvironment) Validate() error {
	if e.DataVersion == "" || e.EvaluatorVersion == "" || e.BaselineID == "" {
		return errors.New("evaluation environment requires data/evaluator/baseline versions")
	}
	if !isHex64(e.CostRiskVersion) {
		return errors.New("cost_risk_version must be 64 hex")
	}
	if !(len(e.CodeTree) == 40 || len(e.CodeTree) == 64) || !isHex(e.CodeTree) {
		return errors.New("code_tree must be 40 or 64 hex")
	}
	return nil
}

type EvaluationOutput struct {
	Fitness       FitnessVector      `json:"fitness"`
	Status        TrialStatus        `json:"status,omitempty"`
	FailureClass  FailureClass       `json:"failure_class,omitempty"`
	FailureReason string             `json:"failure_reason,omitempty"`
	Descriptor    BehaviorDescriptor `json:"descriptor"`
}

type GenerationEvaluator interface {
	Evaluate(genome Genome, binding TrialBinding) (EvaluationOutput, error)
}

type GenerationEvaluatorFunc func(genome Genome, binding TrialBinding) (EvaluationOutput, error)

func (f GenerationEvaluatorFunc) Evaluate(g Genome, b TrialBinding) (EvaluationOutput, error) {
	return f(g, b)
}

type ProposalContext struct {
	Generation int
	Index      int
	Seed       int64
	Parent     Genome
	Archive    *MAPArchive
	Registry   *TrialRegistry
}

type ProposalFunc func(ctx ProposalContext) (Genome, string, error)

type GenerationConfig struct {
	Generations    int
	PopulationSize int
	Seed           int64
	Parallelism    int
	MaxTrials      int
	Split          SplitName
	InitialGenomes []Genome
	Operators      OperatorConfig
	FitnessLimits  FitnessLimits
	SelectionRules SelectionRules
	Mutations      MutationConfig
}

func (c GenerationConfig) validate() error {
	if c.Generations < 1 || c.PopulationSize < 1 || c.Parallelism < 1 || c.MaxTrials < 0 {
		return errors.New("invalid generation count/population/parallelism/budget")
	}
	if c.Split == "" {
		c.Split = SplitSearch
	}
	if !validSplit(c.Split) {
		return errors.New("invalid generation split")
	}
	if err := c.Operators.validate(); err != nil {
		return err
	}
	if err := c.FitnessLimits.validate(); err != nil {
		return err
	}
	if err := c.SelectionRules.Validate(); err != nil {
		return err
	}
	if err := c.Mutations.validate(); err != nil {
		return err
	}
	if len(c.InitialGenomes) < c.PopulationSize {
		return fmt.Errorf("initial genomes %d < population %d", len(c.InitialGenomes), c.PopulationSize)
	}
	for _, g := range c.InitialGenomes[:c.PopulationSize] {
		if err := g.Validate(); err != nil {
			return fmt.Errorf("invalid initial genome: %w", err)
		}
	}
	return nil
}

func (c GenerationConfig) fingerprint(env EvalEnvironment) (string, error) {
	type fp struct {
		Schema        string          `json:"schema"`
		Generations   int             `json:"generations"`
		Population    int             `json:"population"`
		Seed          int64           `json:"seed"`
		MaxTrials     int             `json:"max_trials"`
		Split         SplitName       `json:"split"`
		Env           EvalEnvironment `json:"env"`
		Operators     OperatorConfig  `json:"operators"`
		FitnessLimits FitnessLimits   `json:"fitness_limits"`
		Selection     SelectionRules  `json:"selection"`
		Mutations     MutationConfig  `json:"mutations"`
		Initial       []string        `json:"initial"`
	}
	f := fp{
		Schema: GenerationSchemaVersion, Generations: c.Generations, Population: c.PopulationSize,
		Seed: c.Seed, MaxTrials: c.MaxTrials, Split: c.Split, Env: env,
		Operators: c.Operators, FitnessLimits: c.FitnessLimits, Selection: c.SelectionRules,
		Mutations: c.Mutations,
	}
	for _, g := range c.InitialGenomes[:c.PopulationSize] {
		h, err := g.Hash()
		if err != nil {
			return "", err
		}
		f.Initial = append(f.Initial, h)
	}
	raw, err := json.Marshal(f)
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256(raw)
	return hex.EncodeToString(sum[:]), nil
}

type ProposalRejection struct {
	Generation int    `json:"generation"`
	Index      int    `json:"index"`
	Reason     string `json:"reason"`
}

type TrialSnapshot struct {
	Genome     Genome             `json:"genome"`
	TrialID    string             `json:"trial_id"`
	Binding    TrialBinding       `json:"binding"`
	Result     TrialResult        `json:"result"`
	Descriptor BehaviorDescriptor `json:"descriptor"`
}

type GenerationCheckpoint struct {
	SchemaVersion      string              `json:"schema_version"`
	Generation         int                 `json:"generation"` // last completed generation; -1 = none
	Generations        int                 `json:"generations"`
	Seed               int64               `json:"seed"`
	ConfigHash         string              `json:"config_hash"`
	BudgetUsed         int                 `json:"budget_used"`
	NextParents        []Genome            `json:"next_parents"`
	Trials             []TrialSnapshot     `json:"trials"`
	Archive            []ArchiveCell       `json:"archive"`
	Rejections         []ProposalRejection `json:"rejections"`
	PrevCheckpointHash string              `json:"prev_checkpoint_hash,omitempty"`
	CheckpointHash     string              `json:"checkpoint_hash"`
}

func checkpointHash(cp GenerationCheckpoint) (string, error) {
	cp.CheckpointHash = ""
	raw, err := json.Marshal(cp)
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256(raw)
	return hex.EncodeToString(sum[:]), nil
}

// Finalize computes and sets the checkpoint hash.
func (cp *GenerationCheckpoint) Finalize() error {
	h, err := checkpointHash(*cp)
	if err != nil {
		return err
	}
	cp.CheckpointHash = h
	return nil
}

// Verify checks hash, lineage references, trial bindings/results and archive.
func (cp GenerationCheckpoint) Verify() error {
	if cp.SchemaVersion != GenerationSchemaVersion {
		return errors.New("unsupported generation checkpoint schema")
	}
	if cp.Generation < -1 || cp.Generation >= cp.Generations {
		return errors.New("invalid checkpoint generation")
	}
	h, err := checkpointHash(cp)
	if err != nil {
		return err
	}
	if cp.CheckpointHash == "" || h != cp.CheckpointHash {
		return errors.New("checkpoint hash mismatch")
	}
	if cp.BudgetUsed != len(cp.Trials) {
		return errors.New("checkpoint budget/trial count mismatch")
	}
	seenTrials := map[string]bool{}
	seenGenomes := map[string]bool{}
	for _, t := range cp.Trials {
		if t.TrialID == "" || seenTrials[t.TrialID] {
			return errors.New("missing or duplicate trial receipt in checkpoint")
		}
		seenTrials[t.TrialID] = true
		if err := t.Genome.Validate(); err != nil {
			return err
		}
		gh, err := t.Genome.Hash()
		if err != nil {
			return err
		}
		if t.Binding.GenomeSHA256 != gh || t.Result.GenomeSHA256 != gh {
			return errors.New("checkpoint trial genome binding mismatch")
		}
		if t.Result.TrialID != t.TrialID {
			return errors.New("checkpoint trial id mismatch")
		}
		if err := t.Result.Validate(); err != nil {
			return err
		}
		if err := t.Binding.Validate(); err != nil {
			return err
		}
		if t.Binding.GenomeSHA256 == "" {
			return errors.New("checkpoint missing binding")
		}
		seenGenomes[gh] = true
	}
	for _, c := range cp.Archive {
		if err := c.Candidate.Valid(); err != nil {
			return fmt.Errorf("checkpoint archive invalid: %w", err)
		}
		if !seenGenomes[c.Candidate.Result.GenomeSHA256] {
			return errors.New("checkpoint archive references missing trial")
		}
	}
	for _, g := range cp.NextParents {
		if err := g.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GenerationEngine struct {
	Config         GenerationConfig
	Env            EvalEnvironment
	Evaluator      GenerationEvaluator
	Proposer       ProposalFunc
	CheckpointPath string

	ConfigHash string
	Registry   *TrialRegistry
	Archive    *MAPArchive

	generation      int // next generation to run
	nextParents     []Genome
	prevHash        string
	trials          []TrialSnapshot
	rejections      []ProposalRejection
	budgetExhausted bool
	initialized     bool
	paretoHashes    []string
}

func NewGenerationEngine(cfg GenerationConfig, env EvalEnvironment, evaluator GenerationEvaluator,
	proposer ProposalFunc, checkpointPath string) (*GenerationEngine, error) {
	if cfg.Split == "" {
		cfg.Split = SplitSearch
	}
	if err := cfg.validate(); err != nil {
		return nil, err
	}
	if evaluator == nil {
		return nil, errors.New("evaluator is required")
	}
	if err := env.Validate(); err != nil {
		return nil, err
	}
	fp, err := cfg.fingerprint(env)
	if err != nil {
		return nil, err
	}
	e := &GenerationEngine{
		Config: cfg, Env: env, Evaluator: evaluator, Proposer: proposer,
		CheckpointPath: checkpointPath, ConfigHash: fp,
		Registry: NewTrialRegistry(), generation: 0,
	}
	if checkpointPath != "" {
		if raw, err := os.ReadFile(checkpointPath); err == nil {
			var cp GenerationCheckpoint
			if err := json.Unmarshal(raw, &cp); err != nil {
				return nil, fmt.Errorf("decode checkpoint: %w", err)
			}
			if err := cp.Verify(); err != nil {
				return nil, fmt.Errorf("verify checkpoint: %w", err)
			}
			if cp.ConfigHash != fp || cp.Generations != cfg.Generations || cp.Seed != cfg.Seed {
				return nil, errors.New("checkpoint/config mismatch")
			}
			if err := e.loadCheckpoint(cp); err != nil {
				return nil, err
			}
		}
	}
	if !e.initialized {
		if err := e.initEmpty(); err != nil {
			return nil, err
		}
	}
	return e, nil
}

func (e *GenerationEngine) initEmpty() error {
	e.generation = 0
	e.nextParents = nil
	e.prevHash = ""
	e.trials = nil
	e.rejections = nil
	e.archiveFromEmpty()
	e.initialized = true
	return nil
}

func (e *GenerationEngine) archiveFromEmpty() {
	a, err := NewMAPArchive(e.Config.SelectionRules)
	if err != nil {
		panic(err)
	}
	e.Archive = a
}

func (e *GenerationEngine) loadCheckpoint(cp GenerationCheckpoint) error {
	e.Registry = NewTrialRegistry()
	e.trials = append([]TrialSnapshot(nil), cp.Trials...)
	e.rejections = append([]ProposalRejection(nil), cp.Rejections...)
	e.generation = cp.Generation + 1
	e.nextParents = append([]Genome(nil), cp.NextParents...)
	e.prevHash = cp.CheckpointHash
	e.budgetExhausted = false
	a, err := NewMAPArchive(e.Config.SelectionRules)
	if err != nil {
		return err
	}
	for _, t := range cp.Trials {
		rec, err := e.Registry.Register(t.Binding)
		if err != nil {
			return err
		}
		if rec.TrialID != t.TrialID {
			return errors.New("checkpoint trial registration mismatch")
		}
		if err := e.Registry.RecordResult(t.Result); err != nil {
			return err
		}
	}
	for _, c := range cp.Archive {
		a.Cells[c.Key] = c
	}
	e.Archive = a
	e.initialized = true
	return nil
}

func (e *GenerationEngine) checkpoint() GenerationCheckpoint {
	cp := GenerationCheckpoint{
		SchemaVersion: GenerationSchemaVersion, Generation: e.generation - 1,
		Generations: e.Config.Generations, Seed: e.Config.Seed, ConfigHash: e.ConfigHash,
		BudgetUsed: len(e.trials), NextParents: append([]Genome(nil), e.nextParents...),
		Trials: append([]TrialSnapshot(nil), e.trials...), Archive: e.Archive.Snapshot(),
		Rejections: append([]ProposalRejection(nil), e.rejections...), PrevCheckpointHash: e.prevHash,
	}
	_ = cp.Finalize()
	return cp
}

func (e *GenerationEngine) writeCheckpoint(cp GenerationCheckpoint) error {
	raw, err := json.Marshal(cp)
	if err != nil {
		return err
	}
	tmp := e.CheckpointPath + ".tmp"
	if err := os.WriteFile(tmp, raw, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, e.CheckpointPath)
}

func (e *GenerationEngine) nextGenomesForGeneration(gen int) ([]Genome, []ProposalRejection, error) {
	out := make([]Genome, 0, e.Config.PopulationSize)
	var rejected []ProposalRejection
	seen := map[string]bool{}
	for _, t := range e.trials {
		seen[t.Binding.GenomeSHA256] = true
	}
	if gen == 0 {
		for _, g := range e.Config.InitialGenomes[:e.Config.PopulationSize] {
			h, err := g.Hash()
			if err != nil {
				return nil, nil, err
			}
			if seen[h] {
				rejected = append(rejected, ProposalRejection{Generation: gen, Index: len(out), Reason: "duplicate initial genome"})
				continue
			}
			seen[h] = true
			out = append(out, g)
		}
		return out, rejected, nil
	}
	if len(e.nextParents) == 0 {
		return nil, nil, errors.New("no selected parents for next generation")
	}
	for idx := 0; idx < e.Config.PopulationSize; idx++ {
		parent := e.nextParents[idx%len(e.nextParents)]
		seed := e.Config.Seed + int64(gen)*1_000_003 + int64(idx)*97
		var child Genome
		var err error
		var tag string
		if e.Proposer != nil {
			child, tag, err = e.Proposer(ProposalContext{
				Generation: gen, Index: idx, Seed: seed, Parent: parent,
				Archive: e.Archive, Registry: e.Registry,
			})
		} else {
			var kind MutationKind
			child, kind, err = Mutate(parent, seed, e.Config.Operators)
			tag = string(kind)
		}
		if err != nil {
			rejected = append(rejected, ProposalRejection{Generation: gen, Index: idx, Reason: err.Error()})
			continue
		}
		if err := child.Validate(); err != nil {
			rejected = append(rejected, ProposalRejection{Generation: gen, Index: idx, Reason: "invalid child: " + err.Error()})
			continue
		}
		h, err := child.Hash()
		if err != nil {
			rejected = append(rejected, ProposalRejection{Generation: gen, Index: idx, Reason: err.Error()})
			continue
		}
		if seen[h] {
			rejected = append(rejected, ProposalRejection{Generation: gen, Index: idx, Reason: "duplicate genome " + h})
			continue
		}
		seen[h] = true
		_ = tag
		out = append(out, child)
	}
	return out, rejected, nil
}

func (e *GenerationEngine) evaluateCandidate(g Genome, binding TrialBinding) (TrialResult, BehaviorDescriptor) {
	out, err := e.evaluatorCall(g, binding)
	desc := out.Descriptor
	if desc.Validate() != nil {
		desc = BehaviorDescriptor{MarketState: "unknown"}
	}
	res := TrialResult{TrialID: binding.TrialID(), GenomeSHA256: binding.GenomeSHA256}
	if err != nil {
		res.Status = TrialStatusFailed
		res.FailureClass = FailureRuntimeFailure
		res.FailureReason = err.Error()
		return res, desc
	}
	status := out.Status
	if status == "" {
		status = TrialStatusEvaluated
	}
	if status == TrialStatusEvaluated {
		gateStatus, fc, reason := GateFitness(out.Fitness, e.Config.FitnessLimits)
		if gateStatus != TrialStatusEvaluated {
			status = gateStatus
			res.FailureClass = fc
			res.FailureReason = reason
		}
	}
	if status != TrialStatusEvaluated {
		if status == "" || status == TrialStatusRegistered {
			status = TrialStatusInvalid
		}
		if out.FailureClass != FailureNone {
			res.FailureClass = out.FailureClass
		}
		if out.FailureReason != "" {
			res.FailureReason = out.FailureReason
		}
		if res.FailureClass == FailureNone {
			res.FailureClass = FailureModelInvalid
		}
		if res.FailureReason == "" {
			res.FailureReason = "evaluation did not produce an accepted fitness"
		}
	}
	res.Status = status
	res.Fitness = out.Fitness
	if err := res.Validate(); err != nil {
		res.Status = TrialStatusInvalid
		res.FailureClass = FailureModelInvalid
		res.FailureReason = "invalid evaluator output: " + err.Error()
	}
	return res, desc
}

func (e *GenerationEngine) evaluatorCall(g Genome, b TrialBinding) (out EvaluationOutput, err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("evaluator panic: %v", r)
		}
	}()
	return e.Evaluator.Evaluate(g, b)
}

func (b TrialBinding) TrialID() string {
	id, err := TrialIDFor(b)
	if err != nil {
		return ""
	}
	return id
}

type evalJob struct {
	index   int
	genome  Genome
	binding TrialBinding
}

type evalObservation struct {
	result TrialResult
	desc   BehaviorDescriptor
}

// Step runs exactly one generation. It registers all candidate trials before
// evaluation, commits all results (or explicit failures), selects/archives, and
// then writes a verified checkpoint. No partial generation advances.
func (e *GenerationEngine) Step() error {
	if !e.initialized {
		return errors.New("engine not initialized")
	}
	if e.generation >= e.Config.Generations {
		return nil
	}
	if e.Config.MaxTrials > 0 && len(e.trials)+e.Config.PopulationSize > e.Config.MaxTrials {
		e.budgetExhausted = true
		return nil
	}
	gen := e.generation
	genomes, rejected, err := e.nextGenomesForGeneration(gen)
	if err != nil {
		return err
	}
	e.rejections = append(e.rejections, rejected...)
	if len(genomes) == 0 {
		return fmt.Errorf("generation %d produced no valid genomes", gen)
	}

	jobs := make([]evalJob, 0, len(genomes))
	for i, g := range genomes {
		h, err := g.Hash()
		if err != nil {
			return err
		}
		b := TrialBinding{
			GenomeSHA256: h, DataVersion: e.Env.DataVersion, Split: e.Config.Split,
			CostRiskVersion: e.Env.CostRiskVersion, BaselineID: e.Env.BaselineID,
			Seed:     e.Config.Seed + int64(gen)*1_000_003 + int64(i)*97,
			CodeTree: e.Env.CodeTree, EvaluatorVersion: e.Env.EvaluatorVersion,
		}
		if err := b.Validate(); err != nil {
			return err
		}
		id, err := TrialIDFor(b)
		if err != nil {
			return err
		}
		if _, err := e.Registry.Register(b); err != nil {
			return fmt.Errorf("register trial %s: %w", id, err)
		}
		jobs = append(jobs, evalJob{index: i, genome: g, binding: b})
	}

	observations := make([]evalObservation, len(jobs))
	workers := e.Config.Parallelism
	if workers < 1 {
		workers = 1
	}
	if workers > len(jobs) {
		workers = len(jobs)
	}
	// Evaluator calls are parallel; registry/archive commits are serial in job order.
	runJob := func(j evalJob) {
		res, desc := e.evaluateCandidate(j.genome, j.binding)
		observations[j.index] = evalObservation{result: res, desc: desc}
	}
	if workers <= 1 {
		for _, j := range jobs {
			runJob(j)
		}
	} else {
		sem := make(chan struct{}, workers)
		var wg sync.WaitGroup
		for _, j := range jobs {
			wg.Add(1)
			sem <- struct{}{}
			go func(j evalJob) {
				defer wg.Done()
				defer func() { <-sem }()
				runJob(j)
			}(j)
		}
		wg.Wait()
	}

	// Commit every required result before selection; missing result is an error.
	candidates := make([]Candidate, 0, len(genomes))
	descriptors := map[string]BehaviorDescriptor{}
	for i, job := range jobs {
		obs := observations[i]
		if obs.result.TrialID == "" {
			return fmt.Errorf("missing evaluation receipt for candidate %d", i)
		}
		if err := e.Registry.RecordResult(obs.result); err != nil {
			return fmt.Errorf("commit receipt %s: %w", obs.result.TrialID, err)
		}
		e.trials = append(e.trials, TrialSnapshot{
			Genome: job.genome, TrialID: obs.result.TrialID, Binding: job.binding,
			Result: obs.result, Descriptor: obs.desc,
		})
		if obs.result.Status == TrialStatusEvaluated {
			candidates = append(candidates, Candidate{Genome: job.genome, TrialID: obs.result.TrialID, Result: obs.result})
			descriptors[job.binding.GenomeSHA256] = obs.desc
		}
	}

	sel, err := Select(candidates, descriptors, e.Config.SelectionRules, e.Archive)
	if err != nil {
		return err
	}
	e.Archive = sel.Archive
	e.paretoHashes = e.paretoHashes[:0]
	for _, c := range sel.Pareto {
		if h, err := c.Genome.Hash(); err == nil {
			e.paretoHashes = append(e.paretoHashes, h)
		}
	}
	e.nextParents = selectNextParents(sel, e.Config.PopulationSize)
	e.generation = gen + 1
	if e.CheckpointPath != "" {
		cp := e.checkpoint()
		if err := cp.Verify(); err != nil {
			return fmt.Errorf("generated checkpoint invalid: %w", err)
		}
		if err := e.writeCheckpoint(cp); err != nil {
			return err
		}
		e.prevHash = cp.CheckpointHash
	}
	return nil
}

func selectNextParents(sel SelectionResult, n int) []Genome {
	out := make([]Genome, 0, n)
	seen := map[string]bool{}
	add := func(c Candidate) {
		if len(out) >= n {
			return
		}
		// Selection only uses this candidate's own evaluated result; no
		// qualification/performance is copied from a parent.
		h, _ := c.Genome.Hash()
		if !seen[h] {
			seen[h] = true
			out = append(out, c.Genome)
		}
	}
	for _, c := range sel.Pareto {
		add(c)
	}
	for _, cell := range sel.Archive.Snapshot() {
		add(cell.Candidate)
	}
	// If the Pareto front/archive is smaller than the requested population,
	// fill deterministically from the archive updates candidates retained in
	// cells only; never invent or backfill fitness.
	return out
}

func (e *GenerationEngine) Run() error {
	for !e.budgetExhausted && e.generation < e.Config.Generations {
		before := e.generation
		if err := e.Step(); err != nil {
			return err
		}
		if e.generation == before {
			break
		}
	}
	return nil
}

type GenerationReport struct {
	SchemaVersion       string               `json:"schema_version"`
	ConfigHash          string               `json:"config_hash"`
	CompletedGeneration int                  `json:"completed_generation"` // -1 none
	Generations         int                  `json:"generations"`
	TrialCount          int                  `json:"trial_count"`
	Evaluated           int                  `json:"evaluated"`
	Rejected            int                  `json:"rejected"`
	Failed              int                  `json:"failed"`
	Invalid             int                  `json:"invalid"`
	ArchiveCoverage     int                  `json:"archive_coverage"`
	ArchiveCells        []ArchiveCell        `json:"archive_cells"`
	ParetoHashes        []string             `json:"pareto_hashes,omitempty"`
	Rejections          []ProposalRejection  `json:"proposal_rejections,omitempty"`
	BudgetExhausted     bool                 `json:"budget_exhausted"`
	CheckpointHash      string               `json:"checkpoint_hash"`
	Checkpoint          GenerationCheckpoint `json:"-"`
}

func (e *GenerationEngine) Report() GenerationReport {
	rep := GenerationReport{
		SchemaVersion: GenerationSchemaVersion, ConfigHash: e.ConfigHash,
		CompletedGeneration: e.generation - 1, Generations: e.Config.Generations,
		TrialCount: len(e.trials), ArchiveCoverage: e.Archive.Coverage(),
		ArchiveCells: e.Archive.Snapshot(), ParetoHashes: append([]string(nil), e.paretoHashes...),
		Rejections:      append([]ProposalRejection(nil), e.rejections...),
		BudgetExhausted: e.budgetExhausted,
	}
	for _, t := range e.trials {
		switch t.Result.Status {
		case TrialStatusEvaluated:
			rep.Evaluated++
		case TrialStatusRejected:
			rep.Rejected++
		case TrialStatusFailed:
			rep.Failed++
		case TrialStatusInvalid:
			rep.Invalid++
		}
	}
	cp := e.checkpoint()
	rep.Checkpoint = cp
	rep.CheckpointHash = cp.CheckpointHash
	return rep
}

func (e *GenerationEngine) NextParents() []Genome {
	return append([]Genome(nil), e.nextParents...)
}
