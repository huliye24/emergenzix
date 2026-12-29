package strategy

import (
	"encoding/json"
	"math"
	"reflect"
	"strings"
	"testing"
)

func kilRL14TestSHA(c string) string { return strings.Repeat(c, 64) }
func kilRL14TestPlan(n int) KILRL14Plan {
	p := KILRL14Plan{
		Version: KILRL14Version, ExperimentID: "fixture-01", Purpose: "DEVELOPMENT", Synthetic: true,
		DataSHA: kilRL14TestSHA("a"), SchemaSHA: kilRL14TestSHA("b"), EvaluatorSHA: kilRL14TestSHA("c"), CostSHA: kilRL14TestSHA("d"),
		BaselinePoolSHA: kilRL14TestSHA("e"), BaselineEvidenceSHA: kilRL14TestSHA("f"),
		BaselineScore: 0.25, DevelopmentCutoff: 1000, ReviewCutoff: 2000, Seed: 41,
		TrialsPerArm: n, MaxActions: 8, MaxEvaluationWork: 12, MaxWorkPerArm: 20 * n,
		Vocabulary: []KILRL14Operand{
			{Token: "A", Kind: "FEATURE", Unit: "PRICE", FeatureID: "open"},
			{Token: "B", Kind: "FEATURE", Unit: "PRICE", FeatureID: "close"},
			{Token: "C", Kind: "CONSTANT", Unit: "DIMENSIONLESS", Literal: 2},
			{Token: "D", Kind: "FEATURE", Unit: "VOLUME", FeatureID: "volume"},
		},
	}
	return p
}
func kilRL14TestTrace() []KILRL14Action {
	tokens := []KILRL14Token{KILRL14TokenBegin, "B", "A", KILRL14TokenSub, "C", KILRL14TokenDiv, KILRL14TokenSEP, KILRL14TokenEND}
	out := make([]KILRL14Action, len(tokens))
	for i, v := range tokens {
		out[i] = KILRL14Action{v, []KILRL14Token{v}}
	}
	return out
}
func kilRL14TestReceipt(t *testing.T, p KILRL14Plan, kind string, ordinal int, trace []KILRL14Action, score float64) *KILRL14Receipt {
	t.Helper()
	ph, e := KILRL14PlanSHA(p)
	if e != nil {
		t.Fatal(e)
	}
	th, e := KILRL14TraceSHA(p, kind, ordinal, trace)
	if e != nil {
		t.Fatal(e)
	}
	pr, e := KILRL14ProgramSHA(p, trace)
	if e != nil {
		t.Fatal(e)
	}
	r := KILRL14Receipt{ProgramSHA: pr, ID: kind + "-" + string(rune('0'+ordinal)), PlanSHA: ph, TraceSHA: th,
		DataSHA: p.DataSHA, SchemaSHA: p.SchemaSHA, EvaluatorSHA: p.EvaluatorSHA, CostSHA: p.CostSHA,
		BaselinePoolSHA: p.BaselinePoolSHA, BaselineEvidenceSHA: p.BaselineEvidenceSHA,
		CandidatePoolSHA: kilRL14Hash("fixture/pool", pr), EvidenceSHA: kilRL14Hash("fixture/evidence", pr),
		Outcome: KILRL14Evaluated, BaselineScore: p.BaselineScore, CandidateScore: score,
		DevelopmentCutoff: p.DevelopmentCutoff, EvaluatedAt: p.ReviewCutoff, WorkUnits: 12}
	r.ReceiptSHA = KILRL14ReceiptSHA(r)
	return &r
}
func kilRL14TestArms(t *testing.T, p KILRL14Plan) []KILRL14Arm {
	t.Helper()
	out := []KILRL14Arm{{Kind: KILRL14Toy}, {Kind: KILRL14Proposal}, {Kind: KILRL14Random}}
	scores := []float64{-0.5, p.BaselineScore, 0.75}
	for a := range out {
		for i := 1; i <= p.TrialsPerArm; i++ {
			trace := kilRL14TestTrace()
			if out[a].Kind == KILRL14Proposal {
				trace[3] = KILRL14Action{KILRL14TokenAdd, []KILRL14Token{KILRL14TokenAdd}}
			}
			if out[a].Kind == KILRL14Toy {
				trace[3] = KILRL14Action{KILRL14TokenDiv, []KILRL14Token{KILRL14TokenDiv}}
				trace[5] = KILRL14Action{KILRL14TokenMul, []KILRL14Token{KILRL14TokenMul}}
			}
			out[a].Trials = append(out[a].Trials, KILRL14Trial{Actions: trace, Receipt: kilRL14TestReceipt(t, p, out[a].Kind, i, trace, scores[a])})
		}
	}
	return out
}
func kilRL14TestAudit(t *testing.T, p KILRL14Plan, a []KILRL14Arm) KILRL14Report {
	t.Helper()
	h, e := KILRL14PlanSHA(p)
	if e != nil {
		t.Fatal(e)
	}
	r, e := KILRL14Audit(p, h, a)
	if e != nil {
		t.Fatal(e)
	}
	return r
}
func TestKILRL14GoldenDevelopmentFixture(t *testing.T) {
	p := kilRL14TestPlan(2)
	a := kilRL14TestArms(t, p)
	report := kilRL14TestAudit(t, p, a)
	if report.Status != KILRL14FixtureOnly || len(report.Arms) != 3 {
		t.Fatalf("%+v", report)
	}
	want := []float64{0.5, 0, -0.75}
	for i, arm := range report.Arms {
		if arm.Evaluated != 2 || arm.Invalid != 0 || arm.Pending != 0 || arm.AttemptedActions != 16 || arm.EvaluationWork != 24 {
			t.Fatalf("arm budget or count: %+v", arm)
		}
		for _, r := range arm.Trials {
			if r.Status != KILRL14Evaluated || !r.RewardKnown || r.Reward != want[i] || !kilRL14SHA(r.ArchiveSHA) || !kilRL14SHA(r.TraceSHA) || !kilRL14SHA(r.ReceiptSHA) {
				t.Fatalf("expected actual delta and archive: %+v", r)
			}
		}
		for _, trial := range arm.Trials {
			if len(trial.Steps) != 8 {
				t.Fatal("missing state witnesses")
			}
			for j, step := range trial.Steps {
				if step.Index != j+1 || step.ImmediateReward != 0 || !kilRL14SHA(step.BeforeSHA) || !kilRL14SHA(step.AfterSHA) || j > 0 && step.BeforeSHA != trial.Steps[j-1].AfterSHA {
					t.Fatalf("invalid zero-reward state transition: %+v", step)
				}
			}
		}
		if arm.Trials[0].ArchiveSHA == arm.Trials[1].ArchiveSHA {
			t.Fatal("fresh BEGIN must have a distinct trial/archive identity")
		}
	}
	c1, _ := json.Marshal(report)
	a[0], a[2] = a[2], a[0]
	p.Vocabulary[0], p.Vocabulary[1] = p.Vocabulary[1], p.Vocabulary[0]
	c2, _ := json.Marshal(kilRL14TestAudit(t, p, a))
	if string(c1) != string(c2) {
		t.Fatal("canonical arm/plan order changed deterministic report")
	}
}
func TestKILRL14IntermediatePendingAndNoGuessedReward(t *testing.T) {
	p := kilRL14TestPlan(2)
	a := kilRL14TestArms(t, p)
	a[0].Trials[0].Actions = a[0].Trials[0].Actions[:4]
	a[0].Trials[0].Receipt = nil
	a[1].Trials[0].Receipt = nil
	r := kilRL14TestAudit(t, p, a)
	if r.Status != KILRL14Hold {
		t.Fatal("pending is not terminal")
	}
	for _, i := range []int{1, 2} {
		x := r.Arms[i]
		if x.Trials[0].Status != KILRL14Pending || x.Trials[0].RewardKnown || x.Trials[0].Reward != 0 || x.Trials[0].ArchiveSHA != "" {
			t.Fatalf("pending %+v", x)
		}
		if x.Trials[1].Reason != "PRIOR_EPISODE_PENDING" || x.Trials[1].RewardKnown {
			t.Fatalf("fresh BEGIN before archive %+v", x.Trials[1])
		}
	}
	// The old API cannot derive any reward from the purported golden sequence.
	legacy := KILRL14NewEpisode(7)
	for _, v := range []KILRL14Token{KILRL14TokenBegin, "A", "B", KILRL14TokenAdd, KILRL14TokenSEP, KILRL14TokenEND} {
		if e := legacy.AddToken(v); e != nil {
			t.Fatal(e)
		}
		if legacy.Score() != 0 {
			t.Fatal("token-only score")
		}
	}
	if !legacy.Finished() || legacy.AddToken("C") == nil {
		t.Fatal("END must seal the episode")
	}
}
func TestKILRL14IllegalAndBudgetFailuresRemainArchived(t *testing.T) {
	for _, caseTest := range []struct {
		name string
		mut  func(*KILRL14Trial)
		want string
	}{
		{"all_masked", func(x *KILRL14Trial) { x.Actions[2].Mask = nil }, "ALL_MASKED"},
		{"unknown_action", func(x *KILRL14Trial) { x.Actions[2].Token = "Z" }, "ILLEGAL_OR_MASKED_ACTION"},
		{"unknown_mask", func(x *KILRL14Trial) { x.Actions[2].Mask = []KILRL14Token{"Z"} }, "ILLEGAL_MASK"},
		{"duplicate_mask", func(x *KILRL14Trial) { x.Actions[2].Mask = []KILRL14Token{"A", "A"} }, "ILLEGAL_MASK"},
		{"type_mismatch", func(x *KILRL14Trial) { x.Actions[2] = KILRL14Action{"D", []KILRL14Token{"D"}} }, "ILLEGAL_MASK"},
		{"early_end", func(x *KILRL14Trial) { x.Actions[2] = KILRL14Action{KILRL14TokenEND, []KILRL14Token{KILRL14TokenEND}} }, "ILLEGAL_MASK"},
		{"repeated_begin", func(x *KILRL14Trial) { x.Actions[1] = x.Actions[0] }, "ILLEGAL_MASK"},
		{"overbudget", func(x *KILRL14Trial) { x.Actions = append(x.Actions, x.Actions[len(x.Actions)-1]) }, "ACTION_BUDGET"},
		{"premature_receipt", func(x *KILRL14Trial) { x.Actions = x.Actions[:4] }, "PREMATURE_RECEIPT"},
	} {
		t.Run(caseTest.name, func(t *testing.T) {
			p := kilRL14TestPlan(1)
			a := kilRL14TestArms(t, p)
			caseTest.mut(&a[0].Trials[0])
			r := kilRL14TestAudit(t, p, a)
			x := r.Arms[2]
			if len(x.Trials) != 1 || x.Invalid != 1 || x.Evaluated != 0 || x.Trials[0].Reason != caseTest.want || x.Trials[0].RewardKnown || x.Trials[0].ArchiveSHA == "" {
				t.Fatalf("negative trial lost: %+v", x)
			}
		})
	}
	// Explicit bounded marker budget: BEGIN itself consumes the first action.
	e := KILRL14NewEpisode(2)
	if e.AddToken(KILRL14TokenBegin) != nil || e.AddToken("A") != nil || e.AddToken(KILRL14TokenSEP) == nil {
		t.Fatal("marker bypassed budget")
	}
}
func TestKILRL14StaleBadAndNegativeReceipts(t *testing.T) {
	for _, caseTest := range []struct {
		name string
		mut  func(*KILRL14Receipt)
		want string
	}{
		{"stale", func(x *KILRL14Receipt) { x.EvaluatedAt = 999 }, "MISBOUND_OR_STALE_RECEIPT"},
		{"future", func(x *KILRL14Receipt) { x.EvaluatedAt = 2001 }, "MISBOUND_OR_STALE_RECEIPT"},
		{"different_trace", func(x *KILRL14Receipt) { x.TraceSHA = kilRL14TestSHA("3") }, "MISBOUND_OR_STALE_RECEIPT"},
		{"different_plan", func(x *KILRL14Receipt) { x.PlanSHA = kilRL14TestSHA("3") }, "MISBOUND_OR_STALE_RECEIPT"},
		{"different_data", func(x *KILRL14Receipt) { x.DataSHA = kilRL14TestSHA("3") }, "MISBOUND_OR_STALE_RECEIPT"},
		{"different_cost", func(x *KILRL14Receipt) { x.CostSHA = kilRL14TestSHA("3") }, "MISBOUND_OR_STALE_RECEIPT"},
		{"different_baseline", func(x *KILRL14Receipt) { x.BaselineScore = 0.5 }, "MISBOUND_OR_STALE_RECEIPT"},
		{"overwork", func(x *KILRL14Receipt) { x.WorkUnits = 13 }, "MISBOUND_OR_STALE_RECEIPT"},
		{"zero_work", func(x *KILRL14Receipt) { x.WorkUnits = 0 }, "INVALID_EVALUATED_SCORE"},
		{"false_success", func(x *KILRL14Receipt) { x.CandidatePoolSHA = x.BaselinePoolSHA }, "INVALID_EVALUATED_SCORE"},
		{"unknown_numeric", func(x *KILRL14Receipt) { x.Outcome = KILRL14Unknown; x.Reason = "DATA_MISSING" }, "INVALID_FAILURE_RECEIPT"},
	} {
		t.Run(caseTest.name, func(t *testing.T) {
			p := kilRL14TestPlan(1)
			a := kilRL14TestArms(t, p)
			x := a[0].Trials[0].Receipt
			caseTest.mut(x)
			x.ReceiptSHA = KILRL14ReceiptSHA(*x)
			r := kilRL14TestAudit(t, p, a).Arms[2].Trials[0]
			if r.Status != KILRL14Invalid || r.Reason != caseTest.want || r.RewardKnown || r.ArchiveSHA == "" {
				t.Fatalf("bad receipt accepted %+v", r)
			}
		})
	}
	p := kilRL14TestPlan(1)
	a := kilRL14TestArms(t, p)
	x := a[0].Trials[0].Receipt
	x.Outcome = KILRL14Invalid
	x.Reason = "INVALID_DATA"
	x.CandidatePoolSHA = ""
	x.CandidateScore = 0
	x.ReceiptSHA = KILRL14ReceiptSHA(*x)
	y := a[1].Trials[0].Receipt
	y.Outcome = KILRL14Unknown
	y.Reason = "DATA_MISSING"
	y.CandidatePoolSHA = ""
	y.CandidateScore = 0
	y.ReceiptSHA = KILRL14ReceiptSHA(*y)
	r := kilRL14TestAudit(t, p, a)
	if r.Arms[1].Trials[0].Status != KILRL14Unknown || r.Arms[2].Trials[0].Reason != "INVALID_DATA" || r.Arms[1].Trials[0].RewardKnown || r.Arms[2].Trials[0].RewardKnown {
		t.Fatalf("negative outcomes lost: %+v", r)
	}
	a = kilRL14TestArms(t, p)
	a[0].Trials[0].Receipt.CandidateScore = math.NaN()
	if q := kilRL14TestAudit(t, p, a).Arms[2].Trials[0]; q.Status != KILRL14Invalid || q.RewardKnown {
		t.Fatalf("NaN accepted %+v", q)
	}
}
func TestKILRL14EqualBudgetReplayIdentityAndNoMutation(t *testing.T) {
	p := kilRL14TestPlan(1)
	a := kilRL14TestArms(t, p)
	h, e := KILRL14PlanSHA(p)
	if e != nil {
		t.Fatal(e)
	}
	before, _ := json.Marshal(a)
	pbefore, _ := json.Marshal(p)
	first, e := KILRL14Audit(p, h, a)
	if e != nil {
		t.Fatal(e)
	}
	second, e := KILRL14Audit(p, h, a)
	if e != nil || !reflect.DeepEqual(first, second) {
		t.Fatal("non-deterministic report")
	}
	after, _ := json.Marshal(a)
	pafter, _ := json.Marshal(p)
	if string(before) != string(after) || string(pbefore) != string(pafter) {
		t.Fatal("caller data mutation")
	}
	a[0].Trials = nil
	if _, e := KILRL14Audit(p, h, a); e == nil {
		t.Fatal("unequal trial budgets accepted")
	}
	p.MaxWorkPerArm++
	if _, e := KILRL14PlanSHA(p); e == nil {
		t.Fatal("unmatched work cap accepted")
	}
	p = kilRL14TestPlan(1)
	p.Purpose = "SEALED_TEST"
	if _, e := KILRL14PlanSHA(p); e == nil {
		t.Fatal("heldout data admitted")
	}
	p = kilRL14TestPlan(1)
	p.Synthetic = false
	if _, e := KILRL14PlanSHA(p); e == nil {
		t.Fatal("non-fixture admitted")
	}
	p = kilRL14TestPlan(1)
	p.Vocabulary = append(p.Vocabulary, p.Vocabulary[0])
	if _, e := KILRL14PlanSHA(p); e == nil {
		t.Fatal("duplicate vocabulary admitted")
	}
}
func TestKILRL14RandomMaskAndReceiptReplay(t *testing.T) {
	p := kilRL14TestPlan(1)
	a := kilRL14TestArms(t, p)
	h, _ := KILRL14PlanSHA(p)
	// Two genuinely eligible next operands; selection is deterministic under
	// the frozen seed, not a claim about a real random sampler.
	mask := []KILRL14Token{"A", "B"}
	v, e := KILRL14RandomChoice(h, p.Seed, 1, 2, mask)
	if e != nil {
		t.Fatal(e)
	}
	v2, e := KILRL14RandomChoice(h, p.Seed, 1, 2, []KILRL14Token{"B", "A"})
	if e != nil || v != v2 {
		t.Fatal("mask order affected random choice")
	}
	trace := kilRL14TestTrace()
	trace[1] = KILRL14Action{Token: v, Mask: mask}
	a[2].Trials[0] = KILRL14Trial{Actions: trace, Receipt: kilRL14TestReceipt(t, p, KILRL14Random, 1, trace, 0.5)}
	if r := kilRL14TestAudit(t, p, a).Arms[0].Trials[0]; r.Status != KILRL14Evaluated {
		t.Fatalf("valid actual two-option random sample failed: %+v", r)
	}
	wrong := KILRL14Token("A")
	if v == wrong {
		wrong = "B"
	}
	a[2].Trials[0].Actions[1] = KILRL14Action{wrong, mask}
	if r := kilRL14TestAudit(t, p, a).Arms[0].Trials[0]; r.Reason != "RANDOM_TRACE_MISMATCH" {
		t.Fatalf("unseeded random claim %+v", r)
	}
	a = kilRL14TestArms(t, p)
	a[0].Trials[0].Receipt.ID = a[1].Trials[0].Receipt.ID
	a[0].Trials[0].Receipt.ReceiptSHA = KILRL14ReceiptSHA(*a[0].Trials[0].Receipt)
	r := kilRL14TestAudit(t, p, a)
	if r.Arms[1].Trials[0].RewardKnown || r.Arms[2].Trials[0].RewardKnown {
		t.Fatal("duplicate receipt accepted")
	}
}

func TestKILRL14CrossArmDeterministicEvaluationConsistency(t *testing.T) {
	p := kilRL14TestPlan(1)
	a := kilRL14TestArms(t, p)
	same := kilRL14TestTrace()
	// Identical frozen program, data, evaluator, cost, baseline and linked pool
	// evidence cannot produce different deterministic evaluation scores.
	for i := 0; i < 2; i++ {
		a[i].Trials[0] = KILRL14Trial{Actions: same, Receipt: kilRL14TestReceipt(t, p, a[i].Kind, 1, same, float64(i))}
	}
	r := kilRL14TestAudit(t, p, a)
	if r.Status != KILRL14Hold {
		t.Fatal("contradictory frozen results not held")
	}
	for _, x := range r.Arms {
		if len(x.Trials) != 1 || x.Trials[0].Reason != "CONFLICTING_EVALUATION" || x.Trials[0].RewardKnown || x.EvaluationWork != 0 || x.Trials[0].EvaluationWorkKnown || x.Trials[0].ClaimedEvaluationWork != 12 || x.Trials[0].ArchiveSHA == "" {
			t.Fatalf("conflicting result not retained fail closed: %+v", x)
		}
	}
	// Same deterministic formula and score, separately bound trace IDs, is
	// legitimate repeated evidence rather than conflicting score claims.
	for i := 0; i < 2; i++ {
		a[i].Trials[0].Receipt = kilRL14TestReceipt(t, p, a[i].Kind, 1, same, 0.75)
	}
	r = kilRL14TestAudit(t, p, a)
	if r.Status != KILRL14FixtureOnly {
		t.Fatalf("identical candidate/evidence rejected: %+v", r)
	}
	for _, x := range r.Arms {
		if x.Evaluated != 1 || x.Trials[0].Reward != 0.5 || !x.Trials[0].EvaluationWorkKnown {
			t.Fatalf("same frozen score failed: %+v", x)
		}
	}
	// Different legal formulas may not borrow one another's candidate/evidence digest.
	a = kilRL14TestArms(t, p)
	a[0].Trials[0].Receipt.EvidenceSHA = a[1].Trials[0].Receipt.EvidenceSHA
	a[0].Trials[0].Receipt.ReceiptSHA = KILRL14ReceiptSHA(*a[0].Trials[0].Receipt)
	r = kilRL14TestAudit(t, p, a)
	if r.Status != KILRL14Hold || r.Arms[1].Trials[0].RewardKnown || r.Arms[2].Trials[0].RewardKnown || !r.Arms[0].Trials[0].RewardKnown {
		t.Fatalf("cross-program evidence reuse not isolated: %+v", r)
	}
}
func TestKILRL14ClaimedAndBoundWorkAreDistinct(t *testing.T) {
	for _, tc := range []struct {
		name string
		mut  func(*KILRL14Trial)
	}{
		{"stale", func(x *KILRL14Trial) {
			x.Receipt.EvaluatedAt = 999
			x.Receipt.ReceiptSHA = KILRL14ReceiptSHA(*x.Receipt)
		}},
		{"misbound", func(x *KILRL14Trial) {
			x.Receipt.TraceSHA = kilRL14TestSHA("3")
			x.Receipt.ReceiptSHA = KILRL14ReceiptSHA(*x.Receipt)
		}},
		{"premature", func(x *KILRL14Trial) { x.Actions = x.Actions[:3] }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			p := kilRL14TestPlan(1)
			a := kilRL14TestArms(t, p)
			tc.mut(&a[0].Trials[0])
			r := kilRL14TestAudit(t, p, a).Arms[2]
			x := r.Trials[0]
			if r.EvaluationWork != 0 || x.EvaluationWorkKnown || x.ClaimedEvaluationWork != 12 || x.ArchiveSHA == "" || x.RewardKnown {
				t.Fatalf("unbound work counted: %+v", r)
			}
		})
	}
	p := kilRL14TestPlan(1)
	a := kilRL14TestArms(t, p)
	x := a[0].Trials[0].Receipt
	x.Outcome = KILRL14Unknown
	x.Reason = "INVALID_DATA"
	x.CandidatePoolSHA = ""
	x.CandidateScore = 0
	x.ReceiptSHA = KILRL14ReceiptSHA(*x)
	r := kilRL14TestAudit(t, p, a).Arms[2]
	if r.EvaluationWork != 12 || !r.Trials[0].EvaluationWorkKnown || r.Trials[0].RewardKnown {
		t.Fatalf("bound negative outcome work lost: %+v", r)
	}
}

func TestKILRL14NegativeOutcomeEvidenceCollision(t *testing.T) {
	for _, outcome := range []string{KILRL14Unknown, KILRL14Invalid} {
		t.Run(outcome, func(t *testing.T) {
			p := kilRL14TestPlan(1)
			a := kilRL14TestArms(t, p)
			x := a[0].Trials[0].Receipt
			x.Outcome = outcome
			x.Reason = "DATA_MISSING"
			x.CandidatePoolSHA = ""
			x.CandidateScore = 0
			x.EvidenceSHA = a[1].Trials[0].Receipt.EvidenceSHA
			x.ReceiptSHA = KILRL14ReceiptSHA(*x)
			r := kilRL14TestAudit(t, p, a)
			if r.Status != KILRL14Hold || !r.Arms[0].Trials[0].RewardKnown {
				t.Fatalf("unrelated arm not isolated: %+v", r)
			}
			for _, i := range []int{1, 2} {
				a := r.Arms[i]
				z := a.Trials[0]
				if z.Reason != "CONFLICTING_EVALUATION" || z.RewardKnown || z.EvaluationWorkKnown || a.EvaluationWork != 0 || z.ClaimedEvaluationWork != 12 || z.ArchiveSHA == "" {
					t.Fatalf("collision accepted or lost: %+v", a)
				}
			}
			if z := r.Arms[2].Trials[0]; z.ClaimedOutcome != outcome || z.ClaimedReason != "DATA_MISSING" {
				t.Fatalf("claimed negative evidence lost: %+v", z)
			}
		})
	}
	// Identical negative terminal claims across a repeated deterministic formula
	// and distinct trace receipts are retained; changing the reason conflicts.
	p := kilRL14TestPlan(1)
	a := kilRL14TestArms(t, p)
	trace := kilRL14TestTrace()
	for i := 0; i < 2; i++ {
		x := kilRL14TestReceipt(t, p, a[i].Kind, 1, trace, 0)
		x.Outcome = KILRL14Invalid
		x.Reason = "DATA_MISSING"
		x.CandidatePoolSHA = ""
		x.CandidateScore = 0
		x.ReceiptSHA = KILRL14ReceiptSHA(*x)
		a[i].Trials[0] = KILRL14Trial{Actions: trace, Receipt: x}
	}
	// Random arm uses a different legal program so the repeated negatives are
	// tested without a conflicting deterministic evaluated outcome.
	randomTrace := kilRL14TestTrace()
	randomTrace[3] = KILRL14Action{KILRL14TokenAdd, []KILRL14Token{KILRL14TokenAdd}}
	a[2].Trials[0] = KILRL14Trial{Actions: randomTrace, Receipt: kilRL14TestReceipt(t, p, KILRL14Random, 1, randomTrace, 0.5)}
	r := kilRL14TestAudit(t, p, a)
	if r.Status != KILRL14FixtureOnly || r.Arms[1].Trials[0].Reason != "DATA_MISSING" || !r.Arms[1].Trials[0].EvaluationWorkKnown || !r.Arms[2].Trials[0].EvaluationWorkKnown {
		t.Fatalf("identical negative claims lost: %+v", r)
	}
	a[0].Trials[0].Receipt.Reason = "OTHER_FAILURE"
	a[0].Trials[0].Receipt.ReceiptSHA = KILRL14ReceiptSHA(*a[0].Trials[0].Receipt)
	r = kilRL14TestAudit(t, p, a)
	if r.Status != KILRL14Hold || r.Arms[1].Trials[0].EvaluationWorkKnown || r.Arms[2].Trials[0].EvaluationWorkKnown {
		t.Fatalf("inconsistent terminal failure reason accepted: %+v", r)
	}
}
