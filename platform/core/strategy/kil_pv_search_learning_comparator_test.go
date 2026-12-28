package strategy

import (
	"math"
	"reflect"
	"testing"
)

func KILPV08Fixture() KILPV08Plan {
	return KILPV08Plan{Scope: KILPV08Scope, Protocol: "fixture-v1",
		Train:       []KILPV08Seed{{"train-a", 0, 3, 11}, {"train-b", 1, 4, 23}, {"train-c", -2, -5, 37}},
		Development: []KILPV08Seed{{"dev-a", 0, 2, 43}, {"dev-b", 1, 3, 59}, {"dev-c", -3, -5, 71}},
		Generations: 2, NodeBudget: 3, EvaluatorBudget: 3, UpdateBudget: 2, LearningRate: .5}
}
func KILPV08IndependentReward(s KILPV08Seed, terminal int) int {
	x := s.Initial
	bits := terminal - 8
	for i := 2; i >= 0; i-- {
		if bits&(1<<i) == 0 {
			x--
		} else {
			x++
		}
	}
	d := x - s.Goal
	if d < 0 {
		d = -d
	}
	return 10 - d
}
func TestKILPV08TwoGenerationMeasuredComparison(t *testing.T) {
	p := KILPV08Fixture()
	before := p
	before.Train = append([]KILPV08Seed(nil), p.Train...)
	before.Development = append([]KILPV08Seed(nil), p.Development...)
	cb := KILPV08DefaultCallbacks()
	actual := cb.Loss
	var trained []string
	var updates int
	cb.Loss = func(w KILPV08Params, target KILPV08Target) (float64, KILPV08Params, error) {
		trained = append(trained, target.Seed.ID)
		return actual(w, target)
	}
	cb.Update = func(w, g KILPV08Params, lr float64) (KILPV08Params, error) {
		updates++
		return KILPV08DefaultUpdate(w, g, lr)
	}
	r, e := KILPV08Compare(p, cb)
	if e != nil {
		t.Fatal(e)
	}
	r2, e := KILPV08Compare(p, KILPV08DefaultCallbacks())
	if e != nil || !reflect.DeepEqual(r, r2) || !reflect.DeepEqual(p, before) {
		t.Fatal("non-reproducible or mutated input", e)
	}
	if r.Status != KILPV08Scope || r.RealOOSVerified || r.RealTrainingVerified || r.Final.Generation != 2 || r.Initial.Version == r.Final.Version || updates != 2 || len(trained) != 2*2*len(p.Train) {
		t.Fatal("training census", r, trained, updates)
	}
	for i, id := range trained {
		if id != p.Train[i%len(p.Train)].ID {
			t.Fatal("development or reordered training", trained)
		}
	}
	for i, g := range r.Generations {
		if g.Before.Generation != i || g.After.Generation != i+1 || !g.Changed || g.Ascent || g.LossAfter >= g.LossBefore || g.Nodes != len(p.Train)*3 || g.Evaluations != g.Nodes || g.ReferenceEvaluations != 8*len(p.Train) || g.VerificationEvaluations != g.Nodes || g.LossCalls != 2*len(p.Train) || g.Updates != 1 {
			t.Fatalf("bad actual numerical update %+v", g)
		}
		for _, s := range g.Train {
			if KILPV08ValidateTarget(s.Target, s.Target.Seed, r.TrainingProtocolHash, g.Before, 3) != nil {
				t.Fatal("invalid training target")
			}
		}
	}
	if len(r.Development) != 5 {
		t.Fatal("missing variants")
	}
	names := []string{KILPV08Uniform, KILPV08Frozen, KILPV08Policy, KILPV08Value, KILPV08Learned}
	for i, v := range r.Development {
		if v.Name != names[i] || v.Nodes != 3*len(p.Development) || v.Evaluations != v.Nodes || v.ReferenceEvaluations != 8*len(p.Development) || v.OptimalHits+v.SuboptimalSeeds != len(p.Development) || len(v.Results) != len(p.Development) {
			t.Fatal("unmatched dev budget", v)
		}
		total, hits := 0, 0
		for j, s := range v.Results {
			seed := p.Development[j]
			if s.Target.Seed != seed || s.Target.MinusVisits+s.Target.PlusVisits != s.Nodes || s.Nodes != s.Evaluations || s.ReferenceEvaluations != 8 || s.ForwardCalls > 9*s.Nodes {
				t.Fatal("bad search budget")
			}
			best, opt := -100, -100
			for _, x := range s.Target.Expansions {
				v := KILPV08IndependentReward(seed, x.TerminalNode)
				if v != x.Reward {
					t.Fatal("fabricated terminal reward")
				}
				if v > best {
					best = v
				}
			}
			for k := 8; k <= 15; k++ {
				v := KILPV08IndependentReward(seed, k)
				if v > opt {
					opt = v
				}
			}
			if best != s.BestReward || opt != s.OptimalReward || s.Optimal != (best == opt) {
				t.Fatal("wrong independent score", s)
			}
			total += best
			if best == opt {
				hits++
			}
		}
		if total != v.TotalReward || hits != v.OptimalHits {
			t.Fatal("wrong aggregate")
		}
		if i < 2 && v.Version != r.Initial.Version || i >= 2 && v.Version != r.Final.Version {
			t.Fatal("wrong frozen weights")
		}
	}
	du, df := r.Development[4].TotalReward-r.Development[0].TotalReward, r.Development[4].TotalReward-r.Development[1].TotalReward
	if r.LearnedMinusUniform != du || r.LearnedMinusFrozen != df || r.MeasuredBetterThanUniform != (du > 0) || r.MeasuredBetterThanFrozen != (df > 0) {
		t.Fatal("forced improvement")
	}
	t.Logf("synthetic dev reward uniform/frozen/policy/value/learned=%d/%d/%d/%d/%d, loss %.6f -> %.6f then %.6f -> %.6f", r.Development[0].TotalReward, r.Development[1].TotalReward, r.Development[2].TotalReward, r.Development[3].TotalReward, r.Development[4].TotalReward, r.Generations[0].LossBefore, r.Generations[0].LossAfter, r.Generations[1].LossBefore, r.Generations[1].LossAfter)
}
func TestKILPV08ClippingAndFullTree(t *testing.T) {
	p := KILPV08Fixture()
	p.NodeBudget = 64
	p.EvaluatorBudget = 15
	p.Generations = 4
	p.UpdateBudget = 1
	r, e := KILPV08Compare(p, KILPV08DefaultCallbacks())
	if e != nil || r.EffectiveNodes != 14 || r.EffectiveGenerations != 1 || !r.NodeBudgetClipped || !r.EvaluatorBudgetClipped || !r.TrainingBudgetClipped {
		t.Fatal(r, e)
	}
	for _, v := range r.Development {
		if v.Nodes != 14*len(p.Development) || v.Evaluations != v.Nodes || v.SuboptimalSeeds != 0 {
			t.Fatal("complete tree must reach optimum", v)
		}
	}
	p.NodeBudget = 8
	p.EvaluatorBudget = 1
	r, e = KILPV08Compare(p, KILPV08DefaultCallbacks())
	if e != nil || r.EffectiveNodes != 1 || !r.NodeBudgetClipped || r.EvaluatorBudgetClipped {
		t.Fatal(r, e)
	}
}
func TestKILPV08StaleReorderedAndMutatedTargets(t *testing.T) {
	p := KILPV08Fixture()
	r, e := KILPV08Compare(p, KILPV08DefaultCallbacks())
	if e != nil {
		t.Fatal(e)
	}
	targets := []KILPV08Target{}
	for _, s := range r.Generations[0].Train {
		targets = append(targets, s.Target)
	}
	before := r.Generations[0].Before
	cb := KILPV08DefaultCallbacks()
	calls := 0
	cb.Update = func(w, g KILPV08Params, lr float64) (KILPV08Params, error) {
		calls++
		return KILPV08DefaultUpdate(w, g, lr)
	}
	if _, e := KILPV08ApplyTargets(p, r.Generations[0].After, targets, cb); e == nil {
		t.Fatal("stale generation accepted")
	}
	bad := append([]KILPV08Target(nil), targets...)
	bad[0], bad[1] = bad[1], bad[0]
	if _, e := KILPV08ApplyTargets(p, before, bad, cb); e == nil {
		t.Fatal("reordered seeds accepted")
	}
	for _, alter := range []func(*KILPV08Target){
		func(v *KILPV08Target) { v.Expansions[0].Reward++ },
		func(v *KILPV08Target) { v.Expansions[1].Node = v.Expansions[0].Node },
		func(v *KILPV08Target) { v.Expansions[0].TerminalNode = 15 - v.Expansions[0].TerminalNode + 8 },
		func(v *KILPV08Target) { v.PlusVisits++ },
		func(v *KILPV08Target) { v.Seed = p.Development[0] },
		func(v *KILPV08Target) { v.Version = "forged" },
	} {
		bad = append([]KILPV08Target(nil), targets...)
		bad[0] = KILPV08CloneTarget(bad[0])
		alter(&bad[0])
		if _, e := KILPV08ApplyTargets(p, before, bad, cb); e == nil {
			t.Fatal("malformed target accepted")
		}
	}
	if calls != 0 {
		t.Fatal("updated before full validation")
	}
	cb.Loss = func(w KILPV08Params, tr KILPV08Target) (float64, KILPV08Params, error) {
		tr.Expansions[0].Reward = 999
		return KILPV08DefaultLoss(w, tr)
	}
	old := targets[0].Expansions[0].Reward
	if _, e := KILPV08ApplyTargets(p, before, targets, cb); e != nil || targets[0].Expansions[0].Reward != old {
		t.Fatal("caller target mutation", e)
	}
}
func TestKILPV08GradientReverseNoLearning(t *testing.T) {
	p := KILPV08Fixture()
	r, e := KILPV08Compare(p, KILPV08DefaultCallbacks())
	if e != nil {
		t.Fatal(e)
	}
	target := r.Generations[0].Train[0].Target
	w := KILPV08Params{.1, -.2, .3, -.1, .2, -.3}
	_, grad, e := KILPV08DefaultLoss(w, target)
	if e != nil {
		t.Fatal(e)
	}
	for j := range w {
		a, b := w, w
		a[j] += 1e-6
		b[j] -= 1e-6
		la, _, _ := KILPV08DefaultLoss(a, target)
		lb, _, _ := KILPV08DefaultLoss(b, target)
		if math.Abs((la-lb)/2e-6-grad[j]) > 1e-7 {
			t.Fatal("actual gradient mismatch", j)
		}
	}
	cb := KILPV08DefaultCallbacks()
	cb.Update = func(w, g KILPV08Params, lr float64) (KILPV08Params, error) {
		for j := range w {
			w[j] += lr * g[j]
		}
		return w, nil
	}
	reversed, e := KILPV08Compare(p, cb)
	if e != nil {
		t.Fatal(e)
	}
	if !reversed.Generations[0].Ascent || reversed.Generations[0].LossAfter <= reversed.Generations[0].LossBefore {
		t.Fatal("reversed gradient not disclosed", reversed.Generations[0])
	}
	cb.Update = func(w, g KILPV08Params, lr float64) (KILPV08Params, error) { return w, nil }
	none, e := KILPV08Compare(p, cb)
	if e != nil {
		t.Fatal(e)
	}
	if none.Initial.Params != none.Final.Params || none.LearnedMinusFrozen != 0 || none.MeasuredBetterThanFrozen {
		t.Fatal("invented learning", none)
	}
	for _, g := range none.Generations {
		if g.Changed || g.LossBefore != g.LossAfter {
			t.Fatal("invented parameter update")
		}
	}
}
func TestKILPV08InvalidNoPartialOutput(t *testing.T) {
	for _, edit := range []func(*KILPV08Plan){
		func(p *KILPV08Plan) { p.Development[0] = p.Train[0] },
		func(p *KILPV08Plan) {
			p.Development[0].Initial = p.Train[0].Initial
			p.Development[0].Goal = p.Train[0].Goal
		},
		func(p *KILPV08Plan) { p.NodeBudget = 0 },
		func(p *KILPV08Plan) { p.EvaluatorBudget = 65 },
		func(p *KILPV08Plan) { p.Initial[0] = math.Inf(1) },
		func(p *KILPV08Plan) { p.LearningRate = math.NaN() },
		func(p *KILPV08Plan) { p.Train = nil },
		func(p *KILPV08Plan) { p.Train[0].Initial = 9 },
	} {
		p := KILPV08Fixture()
		edit(&p)
		r, e := KILPV08Compare(p, KILPV08DefaultCallbacks())
		if e == nil || r.Status != "INVALID" || len(r.Generations) != 0 || len(r.Development) != 0 {
			t.Fatal("partial invalid result", r, e)
		}
	}
	p := KILPV08Fixture()
	for _, edit := range []func(*KILPV08Callbacks){
		func(c *KILPV08Callbacks) { c.Forward = nil },
		func(c *KILPV08Callbacks) {
			c.Forward = func(KILPV08Params, KILPV08State) (KILPV08Prediction, error) {
				return KILPV08Prediction{math.NaN(), 0}, nil
			}
		},
		func(c *KILPV08Callbacks) {
			c.Loss = func(KILPV08Params, KILPV08Target) (float64, KILPV08Params, error) { return 0, KILPV08Params{17}, nil }
		},
		func(c *KILPV08Callbacks) {
			c.Update = func(KILPV08Params, KILPV08Params, float64) (KILPV08Params, error) { return KILPV08Params{9}, nil }
		},
	} {
		cb := KILPV08DefaultCallbacks()
		edit(&cb)
		r, e := KILPV08Compare(p, cb)
		if e == nil || r.Status != "INVALID" || len(r.Generations) != 0 || len(r.Development) != 0 {
			t.Fatal("partial callback failure")
		}
	}
}

// Varying only untouched development must not affect training targets, callback
// arguments, parameters, generation versions, or work census.
func TestKILPV08TrainingProtocolExcludesDevelopment(t *testing.T) {
	run := func(p KILPV08Plan) (KILPV08Report, []KILPV08Target) {
		cb := KILPV08DefaultCallbacks()
		original := cb.Loss
		args := []KILPV08Target{}
		cb.Loss = func(w KILPV08Params, target KILPV08Target) (float64, KILPV08Params, error) {
			args = append(args, KILPV08CloneTarget(target))
			return original(w, target)
		}
		r, e := KILPV08Compare(p, cb)
		if e != nil {
			t.Fatal(e)
		}
		return r, args
	}
	p := KILPV08Fixture()
	a, ta := run(p)
	p.Development[0] = KILPV08Seed{"unseen-dev-replaced", 0, 1, 912}
	p.Development = append(p.Development, KILPV08Seed{"new-dev", -1, 0, 913})
	b, tb := run(p)
	if a.ProtocolHash == b.ProtocolHash || a.TrainingProtocolHash != b.TrainingProtocolHash ||
		a.Initial != b.Initial || a.Final != b.Final || !reflect.DeepEqual(a.Generations, b.Generations) ||
		!reflect.DeepEqual(ta, tb) {
		t.Fatal("development affected training or audit digests")
	}
	// A changed train seed must change the training identity.
	p.Train[0].RolloutSeed++
	c, _ := run(p)
	if c.TrainingProtocolHash == a.TrainingProtocolHash || c.Initial.Version == a.Initial.Version {
		t.Fatal("training identity was not bound")
	}
}
