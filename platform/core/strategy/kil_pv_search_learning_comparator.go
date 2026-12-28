package strategy

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"math"
	"strings"
)

const (
	KILPV08Depth          = 3
	KILPV08MaxSeeds       = 32
	KILPV08MaxGenerations = 4
	KILPV08Scope          = "SYNTHETIC_REGISTER_GAME_ONLY"
	KILPV08Uniform        = "UNIFORM_CONSTANT"
	KILPV08Frozen         = "FROZEN_INITIAL"
	KILPV08Policy         = "LEARNED_POLICY_ONLY"
	KILPV08Value          = "LEARNED_VALUE_ONLY"
	KILPV08Learned        = "LEARNED_POLICY_VALUE"
)

// Register starts at Initial; each of three actions adds -1 or +1. An
// independent terminal evaluator returns 10-abs(register-goal), reward units
// scaled by 10 for value training. This is not a market or model-weight API.
type KILPV08Seed struct {
	ID            string
	Initial, Goal int
	RolloutSeed   uint64
}
type KILPV08State struct{ Register, Goal, Remaining int }
type KILPV08Params [6]float64
type KILPV08Prediction struct{ PlusPrior, Value float64 }
type KILPV08Model struct {
	Params     KILPV08Params
	Generation int
	Version    string
}
type KILPV08Plan struct {
	Scope, Protocol    string
	Train, Development []KILPV08Seed
	Initial            KILPV08Params
	// EvaluatorBudget covers search rollouts per seed; eight exhaustive reference
	// evaluations and training target verification are separately counted.
	Generations, NodeBudget, EvaluatorBudget, UpdateBudget int
	LearningRate                                           float64
}
type KILPV08Callbacks struct {
	// Trusted caller-supplied pure, bounded fixture interfaces. The harness
	// limits invocations and checks output, but cannot authenticate callbacks.
	Forward func(KILPV08Params, KILPV08State) (KILPV08Prediction, error)
	Loss    func(KILPV08Params, KILPV08Target) (float64, KILPV08Params, error)
	Update  func(KILPV08Params, KILPV08Params, float64) (KILPV08Params, error)
}
type KILPV08Expansion struct{ Node, TerminalNode, Reward int }
type KILPV08Target struct {
	Seed                                           KILPV08Seed
	Protocol, Version                              string
	Generation, MinusVisits, PlusVisits, RewardSum int
	Expansions                                     []KILPV08Expansion
}
type KILPV08SearchResult struct {
	Target                                                                            KILPV08Target
	Nodes, Evaluations, ReferenceEvaluations, ForwardCalls, BestReward, OptimalReward int
	Optimal                                                                           bool
}
type KILPV08Generation struct {
	Before, After                                                                                       KILPV08Model
	Train                                                                                               []KILPV08SearchResult
	LossBefore, LossAfter                                                                               float64
	Changed, Ascent                                                                                     bool
	Nodes, Evaluations, ReferenceEvaluations, VerificationEvaluations, ForwardCalls, LossCalls, Updates int
}
type KILPV08Variant struct {
	Name, Version                                                                                     string
	Results                                                                                           []KILPV08SearchResult
	TotalReward, OptimalHits, SuboptimalSeeds, Nodes, Evaluations, ReferenceEvaluations, ForwardCalls int
}
type KILPV08Report struct {
	Status, ProtocolHash, TrainingProtocolHash                       string
	Initial, Final                                                   KILPV08Model
	EffectiveNodes, EffectiveGenerations                             int
	NodeBudgetClipped, EvaluatorBudgetClipped, TrainingBudgetClipped bool
	Generations                                                      []KILPV08Generation
	Development                                                      []KILPV08Variant
	LearnedMinusUniform, LearnedMinusFrozen                          int
	MeasuredBetterThanUniform, MeasuredBetterThanFrozen              bool
	RealOOSVerified, RealTrainingVerified                            bool // always false
}

func KILPV08Finite(x float64) bool { return !math.IsNaN(x) && !math.IsInf(x, 0) }
func KILPV08Token(x string) bool {
	if len(x) == 0 || len(x) > 96 {
		return false
	}
	for _, r := range x {
		if !(r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || strings.ContainsRune("._:-", r)) {
			return false
		}
	}
	return true
}
func KILPV08Bounded(v KILPV08Params, b float64) bool {
	for _, x := range v {
		if !KILPV08Finite(x) || math.Abs(x) > b {
			return false
		}
	}
	return true
}
func KILPV08Hash(v any) (string, error) {
	b, e := json.Marshal(v)
	if e != nil {
		return "", e
	}
	h := sha256.Sum256(b)
	return hex.EncodeToString(h[:]), nil
}
func KILPV08Version(protocol string, gen int, p KILPV08Params) (string, error) {
	if len(protocol) != 64 || protocol == strings.Repeat("0", 64) || gen < 0 || gen > KILPV08MaxGenerations || !KILPV08Bounded(p, 8) {
		return "", fmt.Errorf("invalid model identity")
	}
	for _, r := range protocol {
		if !(r >= '0' && r <= '9' || r >= 'a' && r <= 'f') {
			return "", fmt.Errorf("invalid protocol digest")
		}
	}
	return KILPV08Hash(struct {
		Schema, Protocol string
		Generation       int
		Params           KILPV08Params
	}{"KILPV08-model-v1", protocol, gen, p})
}
func KILPV08PlanCheck(p KILPV08Plan) (string, int, int, error) {
	bad := func() (string, int, int, error) { return "", 0, 0, fmt.Errorf("invalid PV08 frozen synthetic plan") }
	if p.Scope != KILPV08Scope || !KILPV08Token(p.Protocol) || !KILPV08Bounded(p.Initial, 8) ||
		!KILPV08Finite(p.LearningRate) || p.LearningRate <= 0 || p.LearningRate > 1 ||
		p.Generations < 1 || p.Generations > KILPV08MaxGenerations || p.UpdateBudget < 1 || p.UpdateBudget > KILPV08MaxGenerations ||
		p.NodeBudget < 1 || p.NodeBudget > 64 || p.EvaluatorBudget < 1 || p.EvaluatorBudget > 64 ||
		len(p.Train) == 0 || len(p.Train) > KILPV08MaxSeeds || len(p.Development) == 0 || len(p.Development) > KILPV08MaxSeeds {
		return bad()
	}
	seen := map[string]bool{}
	scenario := map[[2]int]bool{}
	for _, seeds := range [][]KILPV08Seed{p.Train, p.Development} {
		for _, s := range seeds {
			key := [2]int{s.Initial, s.Goal}
			if !KILPV08Token(s.ID) || s.Initial < -8 || s.Initial > 8 || s.Goal < -8 || s.Goal > 8 || seen[s.ID] || scenario[key] {
				return bad()
			}
			seen[s.ID] = true
			scenario[key] = true
		}
	}
	// Only training identity enters versions, training target hashes and callbacks.
	// Development is validated for disjointness but cannot alter this digest.
	h, e := KILPV08Hash(struct {
		Domain, Scope, Protocol                                string
		Train                                                  []KILPV08Seed
		Initial                                                KILPV08Params
		Generations, NodeBudget, EvaluatorBudget, UpdateBudget int
		LearningRate                                           float64
	}{"KILPV08/training/v2", p.Scope, p.Protocol, p.Train, p.Initial, p.Generations, p.NodeBudget, p.EvaluatorBudget, p.UpdateBudget, p.LearningRate})
	if e != nil {
		return bad()
	}
	return h, min(p.NodeBudget, p.EvaluatorBudget, 14), min(p.Generations, p.UpdateBudget), nil
}
func KILPV08Features(s KILPV08State) [3]float64 {
	return [3]float64{1, float64(s.Goal-s.Register) / 20, float64(s.Remaining) / 3}
}
func KILPV08DefaultForward(p KILPV08Params, s KILPV08State) (KILPV08Prediction, error) {
	if !KILPV08Bounded(p, 8) || s.Register < -11 || s.Register > 11 || s.Goal < -8 || s.Goal > 8 || s.Remaining < 0 || s.Remaining > 3 {
		return KILPV08Prediction{}, fmt.Errorf("invalid fixture state")
	}
	f := KILPV08Features(s)
	a, b := 0.0, 0.0
	for i := 0; i < 3; i++ {
		a += p[i] * f[i]
		b += p[i+3] * f[i]
	}
	return KILPV08Prediction{(1 + math.Tanh(a)) / 2, math.Tanh(b)}, nil
}
func KILPV08DefaultLoss(p KILPV08Params, t KILPV08Target) (float64, KILPV08Params, error) {
	n := t.MinusVisits + t.PlusVisits
	if n <= 0 || t.MinusVisits < 0 || t.PlusVisits < 0 || n > 14 || t.RewardSum < -10*n || t.RewardSum > 10*n {
		return 0, KILPV08Params{}, fmt.Errorf("invalid visit target")
	}
	s := KILPV08State{t.Seed.Initial, t.Seed.Goal, 3}
	pred, e := KILPV08DefaultForward(p, s)
	if e != nil {
		return 0, KILPV08Params{}, e
	}
	pErr := pred.PlusPrior - float64(t.PlusVisits)/float64(n)
	vErr := pred.Value - float64(t.RewardSum)/float64(10*n)
	a := 2*pred.PlusPrior - 1
	f := KILPV08Features(s)
	var grad KILPV08Params
	for i := 0; i < 3; i++ {
		grad[i] = pErr * (1 - a*a) * f[i]
		grad[i+3] = 2 * vErr * (1 - pred.Value*pred.Value) * f[i]
	}
	return pErr*pErr + vErr*vErr, grad, nil
}
func KILPV08DefaultUpdate(p, g KILPV08Params, lr float64) (KILPV08Params, error) {
	if !KILPV08Bounded(p, 8) || !KILPV08Bounded(g, 16) || !KILPV08Finite(lr) || lr <= 0 || lr > 1 {
		return KILPV08Params{}, fmt.Errorf("invalid update")
	}
	for i := range p {
		p[i] -= lr * g[i]
	}
	if !KILPV08Bounded(p, 8) {
		return KILPV08Params{}, fmt.Errorf("update out of bounds")
	}
	return p, nil
}
func KILPV08DefaultCallbacks() KILPV08Callbacks {
	return KILPV08Callbacks{KILPV08DefaultForward, KILPV08DefaultLoss, KILPV08DefaultUpdate}
}

func KILPV08StateAt(s KILPV08Seed, node int) KILPV08State {
	// heap indices 1..15 encode the ordered binary path; left=-1, right=+1.
	reg, depth := s.Initial, 0
	for n := node; n > 1; n /= 2 {
		if n%2 == 0 {
			reg--
		} else {
			reg++
		}
		depth++
	}
	return KILPV08State{reg, s.Goal, 3 - depth}
}
func KILPV08Terminal(s KILPV08Seed, node int) (int, error) {
	if node < 8 || node > 15 {
		return 0, fmt.Errorf("not terminal")
	}
	d := KILPV08StateAt(s, node).Register - s.Goal
	if d < 0 {
		d = -d
	}
	return 10 - d, nil
}
func KILPV08Optimal(s KILPV08Seed) int {
	// Independently enumerate all eight terminal actions, not search scores.
	best := -100
	for i := 8; i <= 15; i++ {
		r, _ := KILPV08Terminal(s, i)
		if r > best {
			best = r
		}
	}
	return best
}
func KILPV08Rollout(seed KILPV08Seed, node, step int) int {
	// Frozen seeded rollout, independent of model values. Each expansion
	// calls the terminal evaluator exactly once.
	x := seed.RolloutSeed ^ (uint64(node) * 0x9e3779b97f4a7c15) ^ (uint64(step+1) * 0xbf58476d1ce4e5b9)
	for node < 8 {
		x ^= x >> 12
		x ^= x << 25
		x ^= x >> 27
		node = node*2 + int(x&1)
	}
	return node
}

type KILPV08Node struct {
	Expanded, Full    bool
	Visits, RewardSum int
}

func KILPV08Search(seed KILPV08Seed, protocol string, m KILPV08Model, mode string, budget int, cb KILPV08Callbacks) (KILPV08SearchResult, error) {
	fail := func(e string) (KILPV08SearchResult, error) {
		return KILPV08SearchResult{}, fmt.Errorf("PV08 search: %s", e)
	}
	expect, e := KILPV08Version(protocol, m.Generation, m.Params)
	if e != nil || m.Version != expect || budget < 1 || budget > 14 || cb.Forward == nil || !KILPV08Bounded(m.Params, 8) ||
		!KILPV08Token(seed.ID) || seed.Initial < -8 || seed.Initial > 8 || seed.Goal < -8 || seed.Goal > 8 || m.Generation < 0 || m.Generation > KILPV08MaxGenerations {
		return fail("invalid model or budget")
	}
	policy, value := false, false
	switch mode {
	case KILPV08Uniform:
	case KILPV08Frozen, KILPV08Learned:
		policy, value = true, true
	case KILPV08Policy:
		policy = true
	case KILPV08Value:
		value = true
	default:
		return fail("unknown variant")
	}
	out := KILPV08SearchResult{Target: KILPV08Target{Seed: seed, Protocol: protocol, Version: m.Version, Generation: m.Generation}, BestReward: -100, OptimalReward: KILPV08Optimal(seed), ReferenceEvaluations: 8}
	var tree [16]KILPV08Node
	tree[1].Expanded = true
	predict := func(node int) (KILPV08Prediction, error) {
		if !policy && !value {
			return KILPV08Prediction{PlusPrior: .5}, nil
		}
		out.ForwardCalls++
		p, e := cb.Forward(m.Params, KILPV08StateAt(seed, node))
		if e != nil || !KILPV08Finite(p.PlusPrior) || p.PlusPrior < 0 || p.PlusPrior > 1 || !KILPV08Finite(p.Value) || p.Value < -1 || p.Value > 1 {
			return KILPV08Prediction{}, fmt.Errorf("invalid forward")
		}
		if !policy {
			p.PlusPrior = .5
		}
		if !value {
			p.Value = 0
		}
		return p, nil
	}
	for step := 0; step < budget; step++ {
		node := 1
		for tree[node].Expanded {
			if node >= 8 || tree[node].Full {
				return fail("no frontier")
			}
			pr, e := predict(node)
			if e != nil {
				return fail(e.Error())
			}
			selected, best := 0, math.Inf(-1)
			for action := 0; action < 2; action++ {
				child := node*2 + action
				if tree[child].Full {
					continue
				}
				v, e := predict(child)
				if e != nil {
					return fail(e.Error())
				}
				prior := pr.PlusPrior
				if action == 0 {
					prior = 1 - prior
				}
				q := (float64(tree[child].RewardSum)/10 + v.Value) / float64(1+tree[child].Visits)
				score := q + 1.25*prior*math.Sqrt(float64(tree[node].Visits+1))/float64(tree[child].Visits+1)
				if selected == 0 || score > best {
					selected, best = child, score
				}
			}
			if selected == 0 {
				return fail("empty frontier")
			}
			node = selected
		}
		terminal := KILPV08Rollout(seed, node, step)
		reward, e := KILPV08Terminal(seed, terminal)
		if e != nil {
			return fail("terminal error")
		}
		out.Nodes++
		out.Evaluations++
		if reward > out.BestReward {
			out.BestReward = reward
		}
		tree[node].Expanded = true
		out.Target.Expansions = append(out.Target.Expansions, KILPV08Expansion{node, terminal, reward})
		branch := node
		for branch > 3 {
			branch /= 2
		}
		if branch == 2 {
			out.Target.MinusVisits++
		} else {
			out.Target.PlusVisits++
		}
		out.Target.RewardSum += reward
		for n := node; n >= 1; n /= 2 {
			tree[n].Visits++
			tree[n].RewardSum += reward
			tree[n].Full = n >= 8 || tree[n*2].Full && tree[n*2+1].Full
		}
	}
	out.Optimal = out.BestReward == out.OptimalReward
	return out, nil
}

// ValidateTarget independently reconstructs ordered expansion paths, actual
// terminal rewards and visits; no value predictions stand in for targets.
func KILPV08ValidateTarget(t KILPV08Target, seed KILPV08Seed, protocol string, m KILPV08Model, budget int) error {
	fail := func() error { return fmt.Errorf("PV08 stale or malformed training target") }
	if t.Seed != seed || t.Protocol != protocol || t.Version != m.Version || t.Generation != m.Generation || budget < 1 || budget > 14 || len(t.Expansions) != budget {
		return fail()
	}
	var seen [16]bool
	seen[1] = true
	minus, plus, sum := 0, 0, 0
	for i, x := range t.Expansions {
		if x.Node < 2 || x.Node > 15 || seen[x.Node] || !seen[x.Node/2] || x.TerminalNode != KILPV08Rollout(seed, x.Node, i) {
			return fail()
		}
		r, e := KILPV08Terminal(seed, x.TerminalNode)
		if e != nil || r != x.Reward {
			return fail()
		}
		seen[x.Node] = true
		b := x.Node
		for b > 3 {
			b /= 2
		}
		if b == 2 {
			minus++
		} else {
			plus++
		}
		sum += r
	}
	if minus != t.MinusVisits || plus != t.PlusVisits || sum != t.RewardSum {
		return fail()
	}
	return nil
}

func KILPV08CloneTarget(t KILPV08Target) KILPV08Target {
	t.Expansions = append([]KILPV08Expansion(nil), t.Expansions...)
	return t
}

// ApplyTargets validates all training targets before any callback updates.
// The public helper validates structure; Compare itself only admits targets
// generated by its own current frozen search, never caller-supplied dev labels.
func KILPV08ApplyTargets(p KILPV08Plan, m KILPV08Model, targets []KILPV08Target, cb KILPV08Callbacks) (KILPV08Generation, error) {
	fail := func() (KILPV08Generation, error) {
		return KILPV08Generation{}, fmt.Errorf("PV08 invalid training evidence or callback")
	}
	protocol, budget, gens, e := KILPV08PlanCheck(p)
	expected, e2 := KILPV08Version(protocol, m.Generation, m.Params)
	if e != nil || e2 != nil || m.Generation < 0 || m.Generation >= gens || m.Version != expected || !KILPV08Bounded(m.Params, 8) || len(targets) != len(p.Train) || cb.Loss == nil || cb.Update == nil {
		return fail()
	}
	for i, t := range targets {
		if KILPV08ValidateTarget(t, p.Train[i], protocol, m, budget) != nil {
			return fail()
		}
	}
	out := KILPV08Generation{Before: m, VerificationEvaluations: len(targets) * budget}
	var grad KILPV08Params
	for _, t := range targets {
		loss, g, e := cb.Loss(m.Params, KILPV08CloneTarget(t))
		if e != nil || !KILPV08Finite(loss) || loss < 0 || loss > 16 || !KILPV08Bounded(g, 16) {
			return fail()
		}
		out.LossCalls++
		out.LossBefore += loss / float64(len(targets))
		for i := range grad {
			grad[i] += g[i] / float64(len(targets))
		}
	}
	next, e := cb.Update(m.Params, grad, p.LearningRate)
	if e != nil || !KILPV08Bounded(next, 8) {
		return fail()
	}
	out.Updates = 1
	dot := 0.0
	for i := range grad {
		dot += (next[i] - m.Params[i]) * grad[i]
	}
	out.Ascent = dot > 0
	out.Changed = next != m.Params
	version, e := KILPV08Version(protocol, m.Generation+1, next)
	if e != nil {
		return fail()
	}
	out.After = KILPV08Model{next, m.Generation + 1, version}
	for _, t := range targets {
		loss, g, e := cb.Loss(next, KILPV08CloneTarget(t))
		if e != nil || !KILPV08Finite(loss) || loss < 0 || loss > 16 || !KILPV08Bounded(g, 16) {
			return fail()
		}
		out.LossCalls++
		out.LossAfter += loss / float64(len(targets))
	}
	return out, nil
}

// Compare runs all training first, freezes final weights, then compares five
// variants on disjoint untouched development seeds. Improvement is only the
// measured terminal-score difference, never a forced assertion of advantage.
func KILPV08Compare(p KILPV08Plan, cb KILPV08Callbacks) (KILPV08Report, error) {
	fail := func(e error) (KILPV08Report, error) { return KILPV08Report{Status: "INVALID"}, e }
	protocol, budget, gens, e := KILPV08PlanCheck(p)
	if e != nil {
		return fail(e)
	}
	if cb.Forward == nil || cb.Loss == nil || cb.Update == nil {
		return fail(fmt.Errorf("missing fixture callbacks"))
	}
	// Copy caller slices before any callback invocation.
	p.Train = append([]KILPV08Seed(nil), p.Train...)
	p.Development = append([]KILPV08Seed(nil), p.Development...)
	// Full experiment identity is for the audit report only; it is never
	// included in training versions or supplied to a training callback.
	experiment, e := KILPV08Hash(struct {
		Domain string
		Plan   KILPV08Plan
	}{"KILPV08/experiment/v2", p})
	if e != nil {
		return fail(e)
	}
	version, e := KILPV08Version(protocol, 0, p.Initial)
	if e != nil {
		return fail(e)
	}
	current := KILPV08Model{p.Initial, 0, version}
	out := KILPV08Report{Status: KILPV08Scope, ProtocolHash: experiment, TrainingProtocolHash: protocol, Initial: current, EffectiveNodes: budget, EffectiveGenerations: gens,
		NodeBudgetClipped: budget < p.NodeBudget, EvaluatorBudgetClipped: budget < p.EvaluatorBudget, TrainingBudgetClipped: gens < p.Generations}
	for gen := 0; gen < gens; gen++ {
		searches := make([]KILPV08SearchResult, 0, len(p.Train))
		targets := make([]KILPV08Target, 0, len(p.Train))
		for _, seed := range p.Train {
			r, e := KILPV08Search(seed, protocol, current, KILPV08Learned, budget, cb)
			if e != nil {
				return fail(e)
			}
			searches = append(searches, r)
			targets = append(targets, r.Target)
		}
		g, e := KILPV08ApplyTargets(p, current, targets, cb)
		if e != nil {
			return fail(e)
		}
		g.Train = searches
		for _, r := range searches {
			g.Nodes += r.Nodes
			g.Evaluations += r.Evaluations
			g.ReferenceEvaluations += r.ReferenceEvaluations
			g.ForwardCalls += r.ForwardCalls
		}
		out.Generations = append(out.Generations, g)
		current = g.After
	}
	out.Final = current
	for _, mode := range []string{KILPV08Uniform, KILPV08Frozen, KILPV08Policy, KILPV08Value, KILPV08Learned} {
		m := current
		if mode == KILPV08Uniform || mode == KILPV08Frozen {
			m = out.Initial
		}
		v := KILPV08Variant{Name: mode, Version: m.Version}
		for _, seed := range p.Development {
			r, e := KILPV08Search(seed, protocol, m, mode, budget, cb)
			if e != nil {
				return fail(e)
			}
			v.Results = append(v.Results, r)
			v.Nodes += r.Nodes
			v.Evaluations += r.Evaluations
			v.ReferenceEvaluations += r.ReferenceEvaluations
			v.ForwardCalls += r.ForwardCalls
			v.TotalReward += r.BestReward
			if r.Optimal {
				v.OptimalHits++
			} else {
				v.SuboptimalSeeds++
			}
		}
		out.Development = append(out.Development, v)
	}
	out.LearnedMinusUniform = out.Development[4].TotalReward - out.Development[0].TotalReward
	out.LearnedMinusFrozen = out.Development[4].TotalReward - out.Development[1].TotalReward
	out.MeasuredBetterThanUniform = out.LearnedMinusUniform > 0
	out.MeasuredBetterThanFrozen = out.LearnedMinusFrozen > 0
	return out, nil
}
