package kilne

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"math/rand"
	"os"
	"path/filepath"
	"sort"
	"sync/atomic"
	"time"
)

const ExperimentSchemaVersion = "kilne-experiment.v0"

var syntheticMechanisms = []string{"trend", "range", "regime_switch", "cost_shock"}
var experimentArms = []string{"A_random_search", "B_typed_neuroevolution", "C_typed_neuroevolution_gpt_oss"}

type ExperimentConfig struct {
	Generations       int     `json:"generations"`
	PopulationSize    int     `json:"population_size"`
	Seeds             []int64 `json:"seeds"`
	StepsPerMechanism int     `json:"steps_per_mechanism"`
	Parallelism       int     `json:"parallelism"`
}

func DefaultExperimentConfig() ExperimentConfig {
	seeds := make([]int64, 8)
	for i := range seeds {
		seeds[i] = int64(101 + i)
	}
	return ExperimentConfig{Generations: 10, PopulationSize: 32, Seeds: seeds, StepsPerMechanism: 120, Parallelism: 4}
}

func (c ExperimentConfig) Validate() error {
	if c.Generations < 1 || c.PopulationSize < 2 || len(c.Seeds) == 0 || c.StepsPerMechanism < 8 || c.Parallelism < 1 {
		return errors.New("invalid experiment config")
	}
	seen := map[int64]bool{}
	for _, s := range c.Seeds {
		if s < 0 {
			return errors.New("experiment seed must be >= 0")
		}
		if seen[s] {
			return fmt.Errorf("duplicate experiment seed %d", s)
		}
		seen[s] = true
	}
	return nil
}

// SyntheticStep contains a frozen pre-decision snapshot and a post-decision
// label used only by the scorer. The genome never receives ForwardReturn in its
// snapshot.
type SyntheticStep struct {
	DecisionTime  int64
	Snapshot      FeatureSnapshot
	ForwardReturn float64
	CostRate      float64
	Mechanism     string
	Window        int
}

type SyntheticFixture struct {
	Seed  int64
	Split SplitName
	Steps []SyntheticStep
}

func clampPos(x float64) float64 { return math.Max(-1, math.Min(1, x)) }

func buildSyntheticFixture(seed int64, split SplitName, stepsPerMechanism int) SyntheticFixture {
	salt := int64(0)
	if split == SplitSealed {
		salt = 7919
	}
	fixture := SyntheticFixture{Seed: seed, Split: split}
	for mi, mechanism := range syntheticMechanisms {
		for t := 0; t < stepsPerMechanism; t++ {
			decision := int64(seed+1)*1_000_000 + int64(mi)*100_000 + int64(t) + 1
			dir := 1.0
			trend := 1.0
			vol := 0.20 + 0.05*math.Sin(float64(t+int(seed)+int(salt))*0.17)
			base := 0.0012
			cost := 0.0005
			switch mechanism {
			case "trend":
				trend = 1.0
				if (seed+salt)%2 == 1 {
					trend = -1.0
				}
				dir = trend
				base = 0.0012
			case "range":
				if ((t/20)+int(seed+salt))%2 == 0 {
					dir = 1.0
				} else {
					dir = -1.0
				}
				trend = dir * (0.7 + 0.2*math.Sin(float64(t)*0.11))
				base = 0.0008
			case "regime_switch":
				if (t/40+int(seed+salt))%2 == 0 {
					dir = 1.0
				} else {
					dir = -1.0
				}
				trend = dir
				base = 0.0012
			case "cost_shock":
				dir = 1.0
				trend = 1.0
				base = 0.0012
				if t%60 >= 40 {
					cost = 0.0025
				}
			}
			// Deterministic pseudo-noise, not a market forecast.
			noise := 0.00025 * math.Sin(float64(t*17+mi*31+int(seed+salt))*0.23)
			forward := dir*base + noise
			window := t * 4 / stepsPerMechanism
			if window > 3 {
				window = 3
			}
			snap := FeatureSnapshot{
				DecisionTime: decision,
				Values: map[string]FeatureValue{
					"trend": {Value: trend, KnownAt: decision},
					"vol":   {Value: vol, KnownAt: decision},
				},
			}
			fixture.Steps = append(fixture.Steps, SyntheticStep{
				DecisionTime: decision, Snapshot: snap, ForwardReturn: forward,
				CostRate: cost, Mechanism: mechanism, Window: window,
			})
		}
	}
	return fixture
}

// evaluateFixture computes the multi-objective synthetic fitness. The genome
// sees only each step's frozen snapshot; ForwardReturn labels are used only
// after the decision to score the resulting position.
func evaluateFixture(g Genome, fixture SyntheticFixture, limits FitnessLimits) (EvaluationOutput, error) {
	out := EvaluationOutput{}
	if err := g.Validate(); err != nil {
		return out, err
	}
	prevPos := 0.0
	netBase := 0.0
	netHigh := 0.0
	equity := 1.0
	peak := 1.0
	maxDD := 0.0
	active := 0
	turnoverSum := 0.0
	stepReturns := make([]float64, 0, len(fixture.Steps))
	windowNet := [4]float64{}
	mechanismNet := map[string]float64{}
	for _, step := range fixture.Steps {
		ev, err := Evaluate(g, step.Snapshot)
		if err != nil {
			return out, err
		}
		pos := 0.0
		if !ev.Abstain {
			pos = clampPos(ev.Direction * ev.Confidence)
		}
		delta := math.Abs(pos - prevPos)
		baseStep := pos*step.ForwardReturn - delta*step.CostRate
		highStep := pos*step.ForwardReturn - delta*step.CostRate*2.0
		netBase += baseStep
		netHigh += highStep
		equity += baseStep
		if equity > peak {
			peak = equity
		}
		if peak > 0 {
			dd := (peak - equity) / peak
			if dd > maxDD {
				maxDD = dd
			}
		}
		if pos != 0 {
			active++
		}
		turnoverSum += delta
		stepReturns = append(stepReturns, baseStep)
		windowNet[step.Window] += baseStep
		mechanismNet[step.Mechanism] += baseStep
		prevPos = pos
	}
	if len(stepReturns) == 0 {
		return out, errors.New("empty synthetic fixture")
	}
	sort.Float64s(stepReturns)
	k := len(stepReturns) / 20
	if k < 1 {
		k = 1
	}
	leftTail := 0.0
	for i := 0; i < k; i++ {
		if stepReturns[i] < 0 {
			leftTail += -stepReturns[i]
		}
	}
	leftTail /= float64(k)
	positiveWindows := 0
	for _, w := range windowNet {
		if w > 0 {
			positiveWindows++
		}
	}
	stability := float64(positiveWindows) / 4.0
	costSensitivity := math.Abs(netHigh - netBase)
	bestMech := "unknown"
	bestNet := math.Inf(-1)
	for _, mech := range syntheticMechanisms {
		if mechanismNet[mech] > bestNet {
			bestNet = mechanismNet[mech]
			bestMech = mech
		}
	}
	holdingBucket := int(8.0 * float64(active) / float64(len(fixture.Steps)))
	if holdingBucket > 7 {
		holdingBucket = 7
	}
	turnoverBucket := int(8.0 * turnoverSum / float64(len(fixture.Steps)))
	if turnoverBucket > 7 {
		turnoverBucket = 7
	}
	f := FitnessVector{
		NetReturnDelta: netBase, MaxDrawdown: maxDD, LeftTailLoss: leftTail,
		WindowStability: stability, CostSensitivity: costSensitivity,
		SampleSupport: active, Complexity: len(g.Nodes) + len(g.Edges),
	}
	status, fc, reason := GateFitness(f, limits)
	out = EvaluationOutput{
		Fitness: f, Status: status, FailureClass: fc, FailureReason: reason,
		Descriptor: BehaviorDescriptor{MarketState: bestMech, HoldingBucket: holdingBucket, TurnoverBucket: turnoverBucket},
	}
	return out, nil
}

type SyntheticEvaluator struct {
	Fixture SyntheticFixture
	Limits  FitnessLimits
}

func (s SyntheticEvaluator) Evaluate(g Genome, _ TrialBinding) (EvaluationOutput, error) {
	return evaluateFixture(g, s.Fixture, s.Limits)
}

func baseGenome() Genome {
	return Genome{
		SchemaVersion: GenomeSchemaVersion,
		GenomeID:      "kilne-base",
		ParentIDs:     nil,
		Generation:    0,
		Features:      []FeatureRef{{ID: "trend"}, {ID: "vol"}},
		Nodes: []Node{
			{ID: "input_trend", Kind: NodeInput, FeatureID: "trend"},
			{ID: "input_vol", Kind: NodeInput, FeatureID: "vol"},
			{ID: "lin", Kind: NodeLinear, Bias: 0.2},
			{ID: "lin2", Kind: NodeLinear, Bias: 0.0},
			{ID: "act", Kind: NodeActivation, Activation: ActivationTanh},
			{ID: OutputDirectionID, Kind: NodeOutput, OutputType: TypeDirection},
			{ID: OutputConfidenceID, Kind: NodeOutput, OutputType: TypeConfidence},
			{ID: OutputAbstainID, Kind: NodeOutput, OutputType: TypeAbstain},
		},
		Edges: []Edge{
			{ID: "e1", From: "input_trend", To: "lin", Weight: 1.0},
			{ID: "e2", From: "input_vol", To: "lin", Weight: -0.5},
			{ID: "e3", From: "lin", To: "act", Weight: 1.0},
			{ID: "e4", From: "act", To: OutputDirectionID, Weight: 1.0},
			{ID: "e5", From: "act", To: OutputConfidenceID, Weight: 1.0},
			{ID: "e6", From: "input_vol", To: OutputAbstainID, Weight: 1.0},
			{ID: "e7", From: "input_trend", To: "lin2", Weight: 0.5},
		},
	}
}

func experimentInitialGenomes(seed int64, n int) []Genome {
	out := make([]Genome, 0, n)
	for i := 0; i < n; i++ {
		g := baseGenome()
		g.GenomeID = fmt.Sprintf("exp-%d-%02d", seed, i)
		g.ParentIDs = nil
		g.Generation = 0
		g.Edges[0].Weight = 0.3 + float64(i%10)*0.05
		g.Edges[1].Weight = -0.2 + float64(i%5)*0.03
		g.Nodes[2].Bias = 0.1 * float64(i%3)
		out = append(out, g)
	}
	return out
}

func randomSearchProposer(base Genome, cfg OperatorConfig) ProposalFunc {
	return func(ctx ProposalContext) (Genome, string, error) {
		for attempt := 0; attempt < 8; attempt++ {
			child, kind, err := Mutate(base, ctx.Seed+int64(attempt)*101, cfg)
			if err == nil {
				child.Generation = ctx.Generation
				return child, string(kind), nil
			}
		}
		return Genome{}, "", errors.New("random search proposal failed")
	}
}

type structuredStats struct {
	calls    atomic.Int64
	accepted atomic.Int64
	rejected atomic.Int64
}

func structuredProposer(cfg OperatorConfig, mutCfg MutationConfig, stats *structuredStats) ProposalFunc {
	return func(ctx ProposalContext) (Genome, string, error) {
		parent := ctx.Parent
		ph, err := parent.Hash()
		if err != nil {
			return Genome{}, "", err
		}
		edges := append([]Edge(nil), parent.Edges...)
		sort.Slice(edges, func(i, j int) bool { return edges[i].ID < edges[j].ID })
		linear := []Node{}
		for _, n := range parent.Nodes {
			if n.Kind == NodeLinear {
				linear = append(linear, n)
			}
		}
		sort.Slice(linear, func(i, j int) bool { return linear[i].ID < linear[j].ID })
		for attempt := 0; attempt < 12; attempt++ {
			stats.calls.Add(1)
			rng := rand.New(rand.NewSource(ctx.Seed + int64(attempt)*7919))
			op := MutationOperation{}
			if len(edges) > 0 && (len(linear) == 0 || rng.Intn(3) != 0) {
				e := edges[rng.Intn(len(edges))]
				delta := 0.05 + 0.20*rng.Float64()
				if e.Weight > 0 {
					delta = -delta
				}
				if math.Abs(e.Weight) >= MaxAbsWeight-0.01 {
					delta = -math.Copysign(delta, e.Weight)
				}
				op = MutationOperation{Kind: "adjust_weight", TargetID: e.ID, Delta: delta}
			} else if len(linear) > 0 {
				n := linear[rng.Intn(len(linear))]
				delta := 0.05 + 0.20*rng.Float64()
				if n.Bias > 0 {
					delta = -delta
				}
				if math.Abs(n.Bias) >= MaxAbsBias-0.01 {
					delta = -math.Copysign(delta, n.Bias)
				}
				op = MutationOperation{Kind: "adjust_bias", TargetID: n.ID, Delta: delta}
			} else {
				stats.rejected.Add(1)
				return Genome{}, "", errors.New("no structured target")
			}
			promptHash := sha256.Sum256([]byte(fmt.Sprintf("kilne-test-double:%d:%d:%d", ctx.Generation, ctx.Index, attempt)))
			proposal := MutationProposal{
				SchemaVersion: MutationSchemaVersion, ParentGenomeSHA256: ph,
				Hypothesis:          "structured test-double mutation for synthetic experiment",
				FeedbackEvidenceIDs: []string{fmt.Sprintf("synthetic://feedback/%s", parent.GenomeID)},
				Operations:          []MutationOperation{op},
			}
			raw, err := json.Marshal(proposal)
			if err != nil {
				stats.rejected.Add(1)
				continue
			}
			child, audit, err := ApplyProposal(parent, raw, MutationContext{
				ModelVersion: "gpt-oss-20b-test-double", PromptSHA256: hex.EncodeToString(promptHash[:]),
				Sampling: map[string]string{"mode": "deterministic_test_double", "network_calls": "0"},
			}, mutCfg)
			if err != nil || !audit.Accepted {
				stats.rejected.Add(1)
				continue
			}
			stats.accepted.Add(1)
			child.Generation = ctx.Generation
			return child, "gpt-oss-test-double:" + audit.CanonicalProposalSHA[:12], nil
		}
		return Genome{}, "", errors.New("structured proposal failed")
	}
}

type GenerationMetric struct {
	Generation       int     `json:"generation"`
	TrialCount       int     `json:"trial_count"`
	Evaluated        int     `json:"evaluated"`
	Rejected         int     `json:"rejected"`
	Failed           int     `json:"failed"`
	Invalid          int     `json:"invalid"`
	FeasibleRatio    float64 `json:"feasible_ratio"`
	ArchiveCoverage  int     `json:"archive_coverage"`
	ParetoCount      int     `json:"pareto_count"`
	ProposalRejected int     `json:"proposal_rejected"`
}

type SealedResult struct {
	TrialID       string        `json:"trial_id,omitempty"`
	GenomeSHA256  string        `json:"genome_sha256"`
	Status        TrialStatus   `json:"status"`
	Fitness       FitnessVector `json:"fitness"`
	FailureClass  FailureClass  `json:"failure_class,omitempty"`
	FailureReason string        `json:"failure_reason,omitempty"`
}

type SeedReport struct {
	Seed               int64              `json:"seed"`
	Generations        []GenerationMetric `json:"generations"`
	TrialCount         int                `json:"trial_count"`
	Evaluated          int                `json:"evaluated"`
	Rejected           int                `json:"rejected"`
	Failed             int                `json:"failed"`
	Invalid            int                `json:"invalid"`
	ArchiveCoverage    int                `json:"archive_coverage"`
	ProposalRejections int                `json:"proposal_rejections"`
	CheckpointFile     string             `json:"checkpoint_file"`
	CheckpointHash     string             `json:"checkpoint_hash"`
	Sealed             []SealedResult     `json:"sealed_results"`
}

type ArmReport struct {
	Arm                      string         `json:"arm"`
	Seeds                    []SeedReport   `json:"seeds"`
	TotalTrials              int            `json:"total_trials"`
	Evaluated                int            `json:"evaluated"`
	Rejected                 int            `json:"rejected"`
	Failed                   int            `json:"failed"`
	Invalid                  int            `json:"invalid"`
	FeasibleRatio            float64        `json:"feasible_ratio"`
	FailureCounts            map[string]int `json:"failure_counts"`
	MeanNetReturnDelta       float64        `json:"mean_net_return_delta"`
	MeanMaxDrawdown          float64        `json:"mean_max_drawdown"`
	MeanLeftTailLoss         float64        `json:"mean_left_tail_loss"`
	MeanWindowStability      float64        `json:"mean_window_stability"`
	MeanCostSensitivity      float64        `json:"mean_cost_sensitivity"`
	MeanSampleSupport        float64        `json:"mean_sample_support"`
	MeanComplexity           float64        `json:"mean_complexity"`
	MeanArchiveCoverage      float64        `json:"mean_archive_coverage"`
	SealedEvaluated          int            `json:"sealed_evaluated"`
	SealedMeanNetReturnDelta float64        `json:"sealed_mean_net_return_delta"`
	ProposalRejections       int            `json:"proposal_rejections"`
	GPTCalls                 int64          `json:"gpt_calls"`
	GPTAccepted              int64          `json:"gpt_accepted"`
	GPTRejected              int64          `json:"gpt_rejected"`
	GPTMode                  string         `json:"gpt_mode"`
	GPTNetworkCalls          int64          `json:"gpt_network_calls"`
	GPTTokens                int64          `json:"gpt_tokens"`
}

type ResourceUsage struct {
	ElapsedMS              int64 `json:"elapsed_ms"`
	Evaluations            int   `json:"evaluations"`
	GPTNetworkCalls        int64 `json:"gpt_network_calls"`
	GPTTokens              int64 `json:"gpt_tokens"`
	GPTSyntheticTestDouble bool  `json:"gpt_synthetic_test_double"`
}

type ExperimentReport struct {
	SchemaVersion string               `json:"schema_version"`
	Config        ExperimentConfig     `json:"config"`
	ConfigHash    string               `json:"config_hash"`
	ArmOrder      []string             `json:"arm_order"`
	Arms          map[string]ArmReport `json:"arms"`
	Comparison    map[string]string    `json:"comparison"`
	EvidenceHash  string               `json:"evidence_hash"`
	ResourceUsage ResourceUsage        `json:"resource_usage"`
}

func experimentConfigHash(cfg ExperimentConfig) string {
	raw, _ := json.Marshal(cfg)
	sum := sha256.Sum256(raw)
	return hex.EncodeToString(sum[:])
}

func armEnv() EvalEnvironment {
	return EvalEnvironment{
		DataVersion: "synthetic-kilne-fixture-v0", CostRiskVersion: hex.EncodeToString(bytes64('c')[:32]),
		CodeTree: hex.EncodeToString(bytes64('d')[:20]), EvaluatorVersion: "kilne-synthetic-eval-v0",
		BaselineID: "zero-position",
	}
}

func bytes64(b byte) []byte {
	out := make([]byte, 64)
	for i := range out {
		out[i] = b
	}
	return out
}

func RunExperiment(cfg ExperimentConfig, checkpointDir string) (ExperimentReport, error) {
	started := time.Now()
	if err := cfg.Validate(); err != nil {
		return ExperimentReport{}, err
	}
	if checkpointDir == "" {
		var err error
		checkpointDir, err = os.MkdirTemp("", "kilne-experiment-*")
		if err != nil {
			return ExperimentReport{}, err
		}
	}
	if err := os.MkdirAll(checkpointDir, 0o755); err != nil {
		return ExperimentReport{}, err
	}
	env := armEnv()
	report := ExperimentReport{
		SchemaVersion: ExperimentSchemaVersion, Config: cfg, ConfigHash: experimentConfigHash(cfg),
		ArmOrder: append([]string(nil), experimentArms...), Arms: map[string]ArmReport{},
		Comparison: map[string]string{},
	}
	totalEvaluations := 0
	for _, arm := range experimentArms {
		armRep := ArmReport{Arm: arm, FailureCounts: map[string]int{}, GPTMode: "none"}
		if arm == "C_typed_neuroevolution_gpt_oss" {
			armRep.GPTMode = "deterministic_test_double"
		}
		allFitness := []FitnessVector{}
		stats := &structuredStats{}
		archiveCoverageSum := 0
		for _, seed := range cfg.Seeds {
			initial := experimentInitialGenomes(seed, cfg.PopulationSize)
			searchFixture := buildSyntheticFixture(seed, SplitSearch, cfg.StepsPerMechanism)
			sealedFixture := buildSyntheticFixture(seed, SplitSealed, cfg.StepsPerMechanism)
			genCfg := GenerationConfig{
				Generations: cfg.Generations, PopulationSize: cfg.PopulationSize, Seed: seed,
				Parallelism: cfg.Parallelism, Split: SplitSearch, InitialGenomes: initial,
				Operators: DefaultOperatorConfig(), FitnessLimits: DefaultFitnessLimits(),
				SelectionRules: DefaultSelectionRules(), Mutations: DefaultMutationConfig(),
			}
			var proposer ProposalFunc
			switch arm {
			case "A_random_search":
				base := baseGenome()
				base.GenomeID = "random-search-base"
				base.ParentIDs = nil
				base.Generation = 0
				proposer = randomSearchProposer(base, genCfg.Operators)
			case "B_typed_neuroevolution":
				proposer = nil
			case "C_typed_neuroevolution_gpt_oss":
				proposer = structuredProposer(genCfg.Operators, genCfg.Mutations, stats)
			}
			checkpointFile := fmt.Sprintf("%s-%d.json", arm, seed)
			engine, err := NewGenerationEngine(genCfg, env, SyntheticEvaluator{Fixture: searchFixture, Limits: genCfg.FitnessLimits}, proposer, filepath.Join(checkpointDir, checkpointFile))
			if err != nil {
				return report, err
			}
			seedRep := SeedReport{Seed: seed, CheckpointFile: checkpointFile}
			prev := GenerationReport{}
			for g := 0; g < cfg.Generations; g++ {
				if err := engine.Step(); err != nil {
					return report, fmt.Errorf("%s seed %d generation %d: %w", arm, seed, g, err)
				}
				rep := engine.Report()
				seedRep.Generations = append(seedRep.Generations, GenerationMetric{
					Generation: g, TrialCount: rep.TrialCount - prev.TrialCount,
					Evaluated: rep.Evaluated - prev.Evaluated, Rejected: rep.Rejected - prev.Rejected,
					Failed: rep.Failed - prev.Failed, Invalid: rep.Invalid - prev.Invalid,
					FeasibleRatio:   ratio(rep.Evaluated-prev.Evaluated, rep.TrialCount-prev.TrialCount),
					ArchiveCoverage: rep.ArchiveCoverage, ParetoCount: len(rep.ParetoHashes),
					ProposalRejected: len(rep.Rejections) - len(prev.Rejections),
				})
				prev = rep
			}
			final := engine.Report()
			seedRep.TrialCount = final.TrialCount
			seedRep.Evaluated = final.Evaluated
			seedRep.Rejected = final.Rejected
			seedRep.Failed = final.Failed
			seedRep.Invalid = final.Invalid
			seedRep.ArchiveCoverage = final.ArchiveCoverage
			seedRep.ProposalRejections = len(final.Rejections)
			seedRep.CheckpointHash = final.CheckpointHash
			archiveCoverageSum += final.ArchiveCoverage
			for _, t := range final.Checkpoint.Trials {
				if t.Result.Status == TrialStatusEvaluated {
					allFitness = append(allFitness, t.Result.Fitness)
				} else if t.Result.FailureClass != FailureNone {
					armRep.FailureCounts[string(t.Result.FailureClass)]++
				}
			}
			// Sealed evaluation happens only after all selection is complete.
			for _, cell := range final.ArchiveCells {
				g := cell.Candidate.Genome
				gh, _ := g.Hash()
				b := TrialBinding{
					GenomeSHA256: gh, DataVersion: env.DataVersion, Split: SplitSealed,
					CostRiskVersion: env.CostRiskVersion, BaselineID: env.BaselineID, Seed: seed,
					CodeTree: env.CodeTree, EvaluatorVersion: env.EvaluatorVersion,
				}
				tid, _ := TrialIDFor(b)
				out, err := evaluateFixture(g, sealedFixture, genCfg.FitnessLimits)
				sr := SealedResult{GenomeSHA256: gh, TrialID: tid}
				if err != nil {
					sr.Status = TrialStatusFailed
					sr.FailureClass = FailureRuntimeFailure
					sr.FailureReason = err.Error()
				} else {
					sr.Status = out.Status
					sr.Fitness = out.Fitness
					sr.FailureClass = out.FailureClass
					sr.FailureReason = out.FailureReason
				}
				seedRep.Sealed = append(seedRep.Sealed, sr)
				if sr.Status == TrialStatusEvaluated {
					armRep.SealedEvaluated++
					armRep.SealedMeanNetReturnDelta += sr.Fitness.NetReturnDelta
				}
			}
			armRep.TotalTrials += seedRep.TrialCount
			armRep.Evaluated += seedRep.Evaluated
			armRep.Rejected += seedRep.Rejected
			armRep.Failed += seedRep.Failed
			armRep.Invalid += seedRep.Invalid
			armRep.ProposalRejections += seedRep.ProposalRejections
			armRep.Seeds = append(armRep.Seeds, seedRep)
			totalEvaluations += final.TrialCount
		}
		armRep.FeasibleRatio = ratio(armRep.Evaluated, armRep.TotalTrials)
		if armRep.Evaluated > 0 {
			armRep.MeanNetReturnDelta = meanFitness(allFitness, func(f FitnessVector) float64 { return f.NetReturnDelta })
			armRep.MeanMaxDrawdown = meanFitness(allFitness, func(f FitnessVector) float64 { return f.MaxDrawdown })
			armRep.MeanLeftTailLoss = meanFitness(allFitness, func(f FitnessVector) float64 { return f.LeftTailLoss })
			armRep.MeanWindowStability = meanFitness(allFitness, func(f FitnessVector) float64 { return f.WindowStability })
			armRep.MeanCostSensitivity = meanFitness(allFitness, func(f FitnessVector) float64 { return f.CostSensitivity })
			armRep.MeanSampleSupport = meanFitness(allFitness, func(f FitnessVector) float64 { return float64(f.SampleSupport) })
			armRep.MeanComplexity = meanFitness(allFitness, func(f FitnessVector) float64 { return float64(f.Complexity) })
		}
		if len(cfg.Seeds) > 0 {
			armRep.MeanArchiveCoverage = float64(archiveCoverageSum) / float64(len(cfg.Seeds))
		}
		if armRep.SealedEvaluated > 0 {
			armRep.SealedMeanNetReturnDelta /= float64(armRep.SealedEvaluated)
		}
		if arm == "C_typed_neuroevolution_gpt_oss" {
			armRep.GPTCalls = stats.calls.Load()
			armRep.GPTAccepted = stats.accepted.Load()
			armRep.GPTRejected = stats.rejected.Load()
			armRep.GPTMode = "deterministic_test_double"
			armRep.GPTNetworkCalls = 0
			armRep.GPTTokens = 0
		}
		report.Arms[arm] = armRep
	}
	report.Comparison["C_vs_A"] = compareArms(report.Arms["C_typed_neuroevolution_gpt_oss"], report.Arms["A_random_search"])
	report.Comparison["C_vs_B"] = compareArms(report.Arms["C_typed_neuroevolution_gpt_oss"], report.Arms["B_typed_neuroevolution"])
	report.Comparison["conclusion_policy"] = "Synthetic research only; no real alpha claim; C advantage is NOT assumed."
	report.ResourceUsage = ResourceUsage{
		ElapsedMS: time.Since(started).Milliseconds(), Evaluations: totalEvaluations,
		GPTNetworkCalls: 0, GPTTokens: 0, GPTSyntheticTestDouble: true,
	}
	report.EvidenceHash = evidenceHash(report)
	return report, nil
}

func ratio(a, b int) float64 {
	if b == 0 {
		return 0
	}
	return float64(a) / float64(b)
}

func meanFitness(xs []FitnessVector, f func(FitnessVector) float64) float64 {
	if len(xs) == 0 {
		return 0
	}
	s := 0.0
	for _, x := range xs {
		s += f(x)
	}
	return s / float64(len(xs))
}

func compareArms(c, a ArmReport) string {
	return fmt.Sprintf("mean_net_delta=%.6f feasible_delta=%.6f archive_coverage_delta=%.6f sealed_net_delta=%.6f",
		c.MeanNetReturnDelta-a.MeanNetReturnDelta, c.FeasibleRatio-a.FeasibleRatio,
		c.MeanArchiveCoverage-a.MeanArchiveCoverage, c.SealedMeanNetReturnDelta-a.SealedMeanNetReturnDelta)
}

func evidenceHash(report ExperimentReport) string {
	cp := report
	cp.EvidenceHash = ""
	cp.ResourceUsage.ElapsedMS = 0
	raw, _ := json.Marshal(cp)
	sum := sha256.Sum256(raw)
	return hex.EncodeToString(sum[:])
}

func WriteExperimentReport(path string, report ExperimentReport) error {
	raw, err := json.MarshalIndent(report, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, append(raw, '\n'), 0o644)
}
