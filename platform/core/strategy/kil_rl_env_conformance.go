package strategy

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"math"
	"math/rand"
	"sort"
	"unicode/utf8"
)

// RL14 validates frozen synthetic development traces. It is not an expression
// evaluator, policy trainer, experiment scheduler, or evidence authenticator.
// In particular, the receipt score is caller-supplied evaluation evidence, not
// a reward guessed from tokens.
const (
	KILRL14Version       = "rl14-fixture-v1"
	KILRL14MaxTokens     = 512
	KILRL14MaxVocabulary = 64
	KILRL14MaxTrials     = 64
	KILRL14MaxEvalWork   = 4096
	KILRL14Random        = "RANDOM_LEGAL"
	KILRL14Proposal      = "GPT_OSS_PROPOSAL_TRACE"
	KILRL14Toy           = "TOY_POLICY_TRACE"
	KILRL14Pending       = "PENDING"
	KILRL14Invalid       = "INVALID"
	KILRL14Unknown       = "UNKNOWN"
	KILRL14Evaluated     = "EVALUATED"
	KILRL14FixtureOnly   = "FIXTURE_ONLY"
	KILRL14Hold          = "HOLD"
)

type KILRL14Token string

const (
	KILRL14TokenBegin KILRL14Token = "BEGIN"
	KILRL14TokenSEP   KILRL14Token = "SEP"
	KILRL14TokenEND   KILRL14Token = "END"
	KILRL14TokenAdd   KILRL14Token = "ADD"
	KILRL14TokenSub   KILRL14Token = "SUB"
	KILRL14TokenMul   KILRL14Token = "MUL"
	KILRL14TokenDiv   KILRL14Token = "DIV"
)

// Each operand is a declared feature or a finite typed literal. No arbitrary
// source text, function callbacks, or code execution is accepted.
type KILRL14Operand struct {
	Token     KILRL14Token
	Kind      string // FEATURE or CONSTANT
	Unit      string // PRICE, VOLUME or DIMENSIONLESS
	FeatureID string
	Literal   float64
}

// Frozen plan is synthetic only. All three arms have the same number of
// trials, maximum actions (including BEGIN/SEP/END and rejected attempts),
// evaluation work per trial, and total work cap. Times are UTC Unix ms.
type KILRL14Plan struct {
	Version, ExperimentID, Purpose                             string
	Synthetic                                                  bool
	DataSHA, SchemaSHA, EvaluatorSHA, CostSHA                  string
	BaselinePoolSHA, BaselineEvidenceSHA                       string
	BaselineScore                                              float64
	DevelopmentCutoff, ReviewCutoff                            int64
	Seed                                                       int64
	TrialsPerArm, MaxActions, MaxEvaluationWork, MaxWorkPerArm int
	Vocabulary                                                 []KILRL14Operand
}

// A mask contains the allowed subset of structurally legal actions. Empty,
// repeated, invalid or masked actions fail closed. The mask itself is frozen
// trace evidence and never changes caller memory.
type KILRL14Action struct {
	Token KILRL14Token
	Mask  []KILRL14Token
}

// Caller supplied evaluation receipt. ReceiptSHA is the canonical digest of
// the other fields; EvidenceSHA points to external evaluation evidence.
// Neither hash authenticates the source or proves that evaluation occurred.
type KILRL14Receipt struct {
	ID, PlanSHA, TraceSHA, ProgramSHA, DataSHA, SchemaSHA, EvaluatorSHA, CostSHA string
	BaselinePoolSHA, BaselineEvidenceSHA, CandidatePoolSHA, EvidenceSHA          string
	Outcome, Reason                                                              string
	BaselineScore, CandidateScore                                                float64
	DevelopmentCutoff, EvaluatedAt                                               int64
	WorkUnits                                                                    int
	ReceiptSHA                                                                   string
}

type KILRL14Trial struct {
	Actions []KILRL14Action
	Receipt *KILRL14Receipt
}

type KILRL14Arm struct {
	Kind   string
	Trials []KILRL14Trial
}

// Each legally applied action records a deterministic state-transition witness.
// Immediate token reward is exactly zero; only a linked, terminal development
// evaluation may produce a separate nonzero trial reward.
type KILRL14ActionReceipt struct {
	Index               int
	Token               KILRL14Token
	BeforeSHA, AfterSHA string
	ImmediateReward     float64
}

type KILRL14TrialResult struct {
	Arm                                                          string
	Trial                                                        int
	Status, Reason, TraceSHA, ProgramSHA, ReceiptSHA, ArchiveSHA string
	CandidatePoolSHA, EvidenceSHA                                string
	ClaimedOutcome, ClaimedReason                                string
	ClaimedScore                                                 float64
	AttemptedActions, EvaluationWork                             int
	EvaluationWorkKnown                                          bool
	ClaimedEvaluationWork                                        int
	BudgetExceeded                                               bool
	Steps                                                        []KILRL14ActionReceipt
	RewardKnown                                                  bool
	Reward                                                       float64
}

type KILRL14ArmResult struct {
	Kind                                 string
	Trials                               []KILRL14TrialResult
	Evaluated, Invalid, Unknown, Pending int
	AttemptedActions, EvaluationWork     int
}

type KILRL14Report struct {
	Status, PlanSHA string
	Arms            []KILRL14ArmResult
}

// A report deliberately contains no ranked winner, training result, inferred
// market return or authorization.
func kilRL14Finite(v float64) bool { return !math.IsNaN(v) && !math.IsInf(v, 0) }

func kilRL14ID(s string) bool {
	if len(s) == 0 || len(s) > 128 {
		return false
	}
	for _, c := range []byte(s) {
		if !(c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || c == '_' || c == '-' || c == '.' || c == ':') {
			return false
		}
	}
	return true
}

func kilRL14SHA(s string) bool {
	if len(s) != 64 || s == "0000000000000000000000000000000000000000000000000000000000000000" {
		return false
	}
	for _, c := range []byte(s) {
		if !(c >= '0' && c <= '9' || c >= 'a' && c <= 'f') {
			return false
		}
	}
	return true
}

func kilRL14Hash(domain string, v any) string {
	b, err := json.Marshal(v)
	if err != nil {
		return ""
	}
	h := sha256.New()
	h.Write([]byte(domain))
	h.Write([]byte{0})
	h.Write(b)
	return hex.EncodeToString(h.Sum(nil))
}

func kilRL14Reserved(t KILRL14Token) bool {
	switch t {
	case KILRL14TokenBegin, KILRL14TokenSEP, KILRL14TokenEND, KILRL14TokenAdd, KILRL14TokenSub, KILRL14TokenMul, KILRL14TokenDiv:
		return true
	}
	return false
}

func kilRL14Unit(s string) bool {
	return s == "PRICE" || s == "VOLUME" || s == "DIMENSIONLESS"
}

func KILRL14PlanSHA(p KILRL14Plan) (string, error) {
	errInvalid := errors.New("invalid RL14 frozen plan")
	if p.Version != KILRL14Version || p.Purpose != "DEVELOPMENT" || !p.Synthetic || !kilRL14ID(p.ExperimentID) ||
		p.DevelopmentCutoff <= 0 || p.ReviewCutoff < p.DevelopmentCutoff || !kilRL14Finite(p.BaselineScore) ||
		p.TrialsPerArm < 1 || p.TrialsPerArm > KILRL14MaxTrials || p.MaxActions < 4 || p.MaxActions > KILRL14MaxTokens ||
		p.MaxEvaluationWork < 1 || p.MaxEvaluationWork > KILRL14MaxEvalWork ||
		p.MaxWorkPerArm != p.TrialsPerArm*(p.MaxActions+p.MaxEvaluationWork) ||
		len(p.Vocabulary) == 0 || len(p.Vocabulary) > KILRL14MaxVocabulary {
		return "", errInvalid
	}
	for _, s := range []string{p.DataSHA, p.SchemaSHA, p.EvaluatorSHA, p.CostSHA, p.BaselinePoolSHA, p.BaselineEvidenceSHA} {
		if !kilRL14SHA(s) {
			return "", errInvalid
		}
	}
	seen := map[KILRL14Token]bool{}
	p.Vocabulary = append([]KILRL14Operand(nil), p.Vocabulary...)
	sort.Slice(p.Vocabulary, func(i, j int) bool { return p.Vocabulary[i].Token < p.Vocabulary[j].Token })
	for _, v := range p.Vocabulary {
		if !kilRL14ID(string(v.Token)) || kilRL14Reserved(v.Token) || seen[v.Token] || !kilRL14Unit(v.Unit) {
			return "", errInvalid
		}
		seen[v.Token] = true
		switch v.Kind {
		case "FEATURE":
			if !kilRL14ID(v.FeatureID) || math.Float64bits(v.Literal) != 0 {
				return "", errInvalid
			}
		case "CONSTANT":
			if v.FeatureID != "" || !kilRL14Finite(v.Literal) {
				return "", errInvalid
			}
		default:
			return "", errInvalid
		}
	}
	return kilRL14Hash("KILRL14/plan/v1", p), nil
}

func kilRL14ArmKind(s string) bool {
	return s == KILRL14Random || s == KILRL14Proposal || s == KILRL14Toy
}

// Every trace (including a known failed trace) has a deterministic identity
// over the exact ordered action and supplied mask bytes. The absolute bound
// is checked before copying or hashing any caller-owned input.
func KILRL14TraceSHA(p KILRL14Plan, arm string, ordinal int, actions []KILRL14Action) (string, error) {
	planSHA, err := KILRL14PlanSHA(p)
	if err != nil || !kilRL14ArmKind(arm) || ordinal < 1 || ordinal > p.TrialsPerArm || len(actions) > KILRL14MaxTokens {
		return "", errors.New("invalid trace envelope")
	}
	snapshot := make([]KILRL14Action, len(actions))
	for i, a := range actions {
		if len(a.Token) > 128 || !utf8.ValidString(string(a.Token)) || len(a.Mask) > KILRL14MaxVocabulary+7 {
			return "", errors.New("unbounded action")
		}
		for _, m := range a.Mask {
			if len(m) > 128 || !utf8.ValidString(string(m)) {
				return "", errors.New("unbounded mask token")
			}
		}
		snapshot[i] = KILRL14Action{Token: a.Token, Mask: append([]KILRL14Token(nil), a.Mask...)}
	}
	return kilRL14Hash("KILRL14/trace/v1", struct {
		Plan, Arm string
		Ordinal   int
		Actions   []KILRL14Action
	}{planSHA, arm, ordinal, snapshot}), nil
}

// ProgramSHA identifies the frozen candidate formula independently of arm,
// trial, and policy mask. Distinct trace receipts for identical deterministic
// formulas cannot justify different candidate scores or evaluation evidence.
func KILRL14ProgramSHA(p KILRL14Plan, actions []KILRL14Action) (string, error) {
	ph, err := KILRL14PlanSHA(p)
	if err != nil || len(actions) < 4 || len(actions) > p.MaxActions {
		return "", errors.New("invalid program envelope")
	}
	tokens := make([]KILRL14Token, len(actions))
	for i, a := range actions {
		if !kilRL14ID(string(a.Token)) {
			return "", errors.New("invalid program token")
		}
		tokens[i] = a.Token
	}
	return kilRL14Hash("KILRL14/program/v1", struct {
		Plan   string
		Tokens []KILRL14Token
	}{ph, tokens}), nil
}

func KILRL14ReceiptSHA(r KILRL14Receipt) string {
	// Check string lengths before JSON encoding; hostile oversized receipt
	// bodies must never create an unbounded hashing workload.
	for _, s := range []string{r.ID, r.PlanSHA, r.TraceSHA, r.ProgramSHA, r.DataSHA, r.SchemaSHA, r.EvaluatorSHA, r.CostSHA,
		r.BaselinePoolSHA, r.BaselineEvidenceSHA, r.CandidatePoolSHA, r.EvidenceSHA, r.Outcome, r.Reason, r.ReceiptSHA} {
		if len(s) > 128 {
			return ""
		}
	}
	r.ReceiptSHA = ""
	return kilRL14Hash("KILRL14/receipt/v1", r)
}

// RandomChoice is a deterministic legal-mask sampler for replaying a synthetic
// random arm, not a source of candidate scores. Token order in the mask is
// normalized only for sampling; exact trace evidence preserves original order.
func KILRL14RandomChoice(planSHA string, seed int64, ordinal, step int, mask []KILRL14Token) (KILRL14Token, error) {
	if !kilRL14SHA(planSHA) || ordinal < 1 || ordinal > KILRL14MaxTrials || step < 1 || step > KILRL14MaxTokens || len(mask) == 0 || len(mask) > KILRL14MaxVocabulary+7 {
		return "", errors.New("invalid random mask or identity")
	}
	c := append([]KILRL14Token(nil), mask...)
	sort.Slice(c, func(i, j int) bool { return c[i] < c[j] })
	for i, t := range c {
		if !kilRL14ID(string(t)) || i > 0 && t == c[i-1] {
			return "", errors.New("invalid random mask token")
		}
	}
	key := kilRL14Hash("KILRL14/random/v1", struct {
		Plan          string
		Seed          int64
		Ordinal, Step int
	}{planSHA, seed, ordinal, step})
	b, e := hex.DecodeString(key)
	if e != nil || len(b) != 32 {
		return "", errors.New("invalid random seed digest")
	}
	r := rand.New(rand.NewSource(int64(binary.BigEndian.Uint64(b[:8]))))
	return c[r.Intn(len(c))], nil
}

type kilRL14State struct {
	phase string
	stack []string
}

func kilRL14Binary(t KILRL14Token, a, b string) (string, bool) {
	switch t {
	case KILRL14TokenAdd, KILRL14TokenSub:
		if a == b {
			return a, true
		}
	case KILRL14TokenMul:
		if a == "DIMENSIONLESS" {
			return b, true
		}
		if b == "DIMENSIONLESS" {
			return a, true
		}
	case KILRL14TokenDiv:
		if b == "DIMENSIONLESS" {
			return a, true
		}
		if a == b {
			return "DIMENSIONLESS", true
		}
	}
	return "", false
}

func (s *kilRL14State) legal(t KILRL14Token, vocab map[KILRL14Token]KILRL14Operand) bool {
	switch s.phase {
	case "":
		return t == KILRL14TokenBegin
	case "BUILD":
		if _, ok := vocab[t]; ok {
			return true
		}
		if t == KILRL14TokenSEP {
			return len(s.stack) == 1
		}
		if len(s.stack) < 2 {
			return false
		}
		_, ok := kilRL14Binary(t, s.stack[len(s.stack)-2], s.stack[len(s.stack)-1])
		return ok
	case "SEALED":
		return t == KILRL14TokenEND
	default:
		return false
	}
}
func (s *kilRL14State) apply(t KILRL14Token, vocab map[KILRL14Token]KILRL14Operand) {
	switch t {
	case KILRL14TokenBegin:
		s.phase = "BUILD"
	case KILRL14TokenSEP:
		s.phase = "SEALED"
	case KILRL14TokenEND:
		s.phase = KILRL14Pending
	default:
		if v, ok := vocab[t]; ok {
			s.stack = append(s.stack, v.Unit)
			return
		}
		n := len(s.stack)
		u, _ := kilRL14Binary(t, s.stack[n-2], s.stack[n-1])
		s.stack = append(s.stack[:n-2], u)
	}
}

// Legacy source-compatible token-only episode, explicitly unable to establish
// a score. New conformance callers should use KILRL14Audit.
type KILRL14Episode struct {
	budget, attempts int
	failed           bool
	s                kilRL14State
}

func KILRL14NewEpisode(budget int) *KILRL14Episode { return &KILRL14Episode{budget: budget} }
func (e *KILRL14Episode) Finished() bool           { return e != nil && e.s.phase == KILRL14Pending }
func (e *KILRL14Episode) Score() float64           { return 0 }
func (e *KILRL14Episode) AddToken(t KILRL14Token) error {
	if e == nil || e.failed || e.budget < 1 || e.budget > KILRL14MaxTokens || e.attempts >= e.budget {
		return errors.New("invalid or exhausted token-only episode")
	}
	e.attempts++
	vocab := map[KILRL14Token]KILRL14Operand{
		"A": {Unit: "DIMENSIONLESS"}, "B": {Unit: "DIMENSIONLESS"}, "C": {Unit: "DIMENSIONLESS"},
	}
	if !e.s.legal(t, vocab) {
		e.failed = true
		return errors.New("illegal token")
	}
	e.s.apply(t, vocab)
	return nil
}

func kilRL14Archive(r KILRL14TrialResult) KILRL14TrialResult {
	r.ArchiveSHA = ""
	if r.Status != KILRL14Pending {
		r.ArchiveSHA = kilRL14Hash("KILRL14/archive/v1", r)
	}
	return r
}
func kilRL14Fail(r KILRL14TrialResult, reason string) KILRL14TrialResult {
	r.Status = KILRL14Invalid
	r.Reason = reason
	r.RewardKnown = false
	r.Reward = 0
	r.EvaluationWork = 0
	r.EvaluationWorkKnown = false
	return kilRL14Archive(r)
}

func kilRL14Trial(p KILRL14Plan, planSHA, arm string, ordinal int, t KILRL14Trial,
	receiptIDs, receiptDigests map[string]int, priorPending bool) KILRL14TrialResult {
	r := KILRL14TrialResult{Arm: arm, Trial: ordinal, AttemptedActions: len(t.Actions)}
	var err error
	r.TraceSHA, err = KILRL14TraceSHA(p, arm, ordinal, t.Actions)
	if err != nil {
		return kilRL14Fail(r, "TRACE_ENVELOPE")
	}
	if t.Receipt != nil {
		r.ReceiptSHA = KILRL14ReceiptSHA(*t.Receipt)
		r.ClaimedEvaluationWork = t.Receipt.WorkUnits
		r.BudgetExceeded = t.Receipt.WorkUnits > p.MaxEvaluationWork

	}
	if priorPending {
		return kilRL14Fail(r, "PRIOR_EPISODE_PENDING")
	}
	if len(t.Actions) > p.MaxActions {
		r.BudgetExceeded = true
		return kilRL14Fail(r, "ACTION_BUDGET")
	}
	vocab := make(map[KILRL14Token]KILRL14Operand, len(p.Vocabulary))
	for _, v := range p.Vocabulary {
		vocab[v.Token] = v
	}
	var s kilRL14State
	stateSHA := kilRL14Hash("KILRL14/start/v1", struct{ Plan, Trace string }{planSHA, r.TraceSHA})
	for i, a := range t.Actions {
		if len(a.Mask) == 0 {
			return kilRL14Fail(r, "ALL_MASKED")
		}
		seen := make(map[KILRL14Token]bool, len(a.Mask))
		for _, v := range a.Mask {
			if seen[v] || !s.legal(v, vocab) {
				return kilRL14Fail(r, "ILLEGAL_MASK")
			}
			seen[v] = true
		}
		if !seen[a.Token] {
			return kilRL14Fail(r, "ILLEGAL_OR_MASKED_ACTION")
		}
		if arm == KILRL14Random {
			want, e := KILRL14RandomChoice(planSHA, p.Seed, ordinal, i+1, a.Mask)
			if e != nil || want != a.Token {
				return kilRL14Fail(r, "RANDOM_TRACE_MISMATCH")
			}
		}
		s.apply(a.Token, vocab)
		// The rolling state witness commits to every applied transition; the
		// original typed stack and phase can be independently reconstructed.
		after := kilRL14Hash("KILRL14/state/v1", struct {
			Before, Phase    string
			Step, StackDepth int
			Token            KILRL14Token
		}{stateSHA, s.phase, i + 1, len(s.stack), a.Token})
		r.Steps = append(r.Steps, KILRL14ActionReceipt{Index: i + 1, Token: a.Token, BeforeSHA: stateSHA, AfterSHA: after})
		stateSHA = after
	}
	if s.phase != KILRL14Pending {
		if t.Receipt != nil {
			return kilRL14Fail(r, "PREMATURE_RECEIPT")
		}
		if len(t.Actions) == p.MaxActions {
			return kilRL14Fail(r, "UNFINISHED_AT_BUDGET")
		}
		r.Status = KILRL14Pending
		r.Reason = "INCOMPLETE_EXPRESSION"
		return r
	}
	r.ProgramSHA, err = KILRL14ProgramSHA(p, t.Actions)
	if err != nil || r.ProgramSHA == "" {
		return kilRL14Fail(r, "INVALID_PROGRAM_IDENTITY")
	}
	if t.Receipt == nil {
		r.Status = KILRL14Pending
		r.Reason = "NO_EVALUATION_RECEIPT"
		return r
	}
	x := *t.Receipt
	if !kilRL14ID(x.ID) || r.ReceiptSHA == "" || x.ReceiptSHA != r.ReceiptSHA || receiptIDs[x.ID] != 1 || receiptDigests[x.ReceiptSHA] != 1 ||
		x.PlanSHA != planSHA || x.TraceSHA != r.TraceSHA || x.ProgramSHA != r.ProgramSHA || x.DataSHA != p.DataSHA || x.SchemaSHA != p.SchemaSHA || x.EvaluatorSHA != p.EvaluatorSHA || x.CostSHA != p.CostSHA ||
		x.BaselinePoolSHA != p.BaselinePoolSHA || x.BaselineEvidenceSHA != p.BaselineEvidenceSHA ||
		math.Float64bits(x.BaselineScore) != math.Float64bits(p.BaselineScore) || !kilRL14SHA(x.EvidenceSHA) ||
		x.DevelopmentCutoff != p.DevelopmentCutoff || x.EvaluatedAt < p.DevelopmentCutoff || x.EvaluatedAt > p.ReviewCutoff ||
		x.WorkUnits < 0 || x.WorkUnits > p.MaxEvaluationWork {
		return kilRL14Fail(r, "MISBOUND_OR_STALE_RECEIPT")
	}
	r.ClaimedOutcome = x.Outcome
	r.ClaimedReason = x.Reason
	switch x.Outcome {
	case KILRL14Evaluated:
		if x.Reason != "" || x.WorkUnits == 0 || !kilRL14SHA(x.CandidatePoolSHA) || x.CandidatePoolSHA == p.BaselinePoolSHA ||
			!kilRL14Finite(x.CandidateScore) || !kilRL14Finite(x.CandidateScore-p.BaselineScore) {
			return kilRL14Fail(r, "INVALID_EVALUATED_SCORE")
		}
		r.Status = KILRL14Evaluated
		r.CandidatePoolSHA = x.CandidatePoolSHA
		r.EvidenceSHA = x.EvidenceSHA
		r.ClaimedScore = x.CandidateScore
		r.RewardKnown = true
		r.Reward = x.CandidateScore - p.BaselineScore
	case KILRL14Invalid, KILRL14Unknown:
		if !kilRL14ID(x.Reason) || x.CandidatePoolSHA != "" || math.Float64bits(x.CandidateScore) != 0 {
			return kilRL14Fail(r, "INVALID_FAILURE_RECEIPT")
		}
		r.Status = x.Outcome
		r.EvidenceSHA = x.EvidenceSHA
		r.Reason = x.Reason // explicit missing, never numeric success
	default:
		return kilRL14Fail(r, "UNKNOWN_RECEIPT_OUTCOME")
	}
	// Only structurally linked, valid terminal receipt claims count as bound
	// evaluation work. This is not an independent measurement of compute usage.
	r.EvaluationWork = x.WorkUnits
	r.EvaluationWorkKnown = true
	return kilRL14Archive(r)
}

// Reject all sides of contradictory linked claims, regardless of arm order.
// Candidate formula and pool bind a single outcome/reason/score-presence and
// evidence digest in the frozen deterministic plan; the same evidence digest
// may not be reused to assert a different program or terminal outcome.
func kilRL14ReconcileEvaluations(report *KILRL14Report) {
	type signature struct {
		Program, Pool, Evidence, Outcome, Reason string
		ScorePresent                             bool
		Score                                    uint64
	}
	programs, pools, evidence := map[string]signature{}, map[string]signature{}, map[string]signature{}
	badProgram, badPool, badEvidence := map[string]bool{}, map[string]bool{}, map[string]bool{}
	observe := func(m map[string]signature, bad map[string]bool, key string, s signature) {
		if prev, ok := m[key]; ok && prev != s {
			bad[key] = true
		} else if !ok {
			m[key] = s
		}
	}
	// Include every structurally bound terminal receipt, even one reporting
	// INVALID or UNKNOWN. Malformed/unlinked claims never participate.
	for _, a := range report.Arms {
		for _, r := range a.Trials {
			if !r.EvaluationWorkKnown {
				continue
			}
			sig := signature{Program: r.ProgramSHA, Pool: r.CandidatePoolSHA, Evidence: r.EvidenceSHA, Outcome: r.ClaimedOutcome, Reason: r.ClaimedReason, ScorePresent: r.RewardKnown}
			if sig.ScorePresent {
				sig.Score = math.Float64bits(r.ClaimedScore)
			}
			observe(programs, badProgram, r.ProgramSHA, sig)
			if r.CandidatePoolSHA != "" {
				observe(pools, badPool, r.CandidatePoolSHA, sig)
			}
			observe(evidence, badEvidence, r.EvidenceSHA, sig)
		}
	}
	for i := range report.Arms {
		for j, r := range report.Arms[i].Trials {
			if r.EvaluationWorkKnown && (badProgram[r.ProgramSHA] || badPool[r.CandidatePoolSHA] || badEvidence[r.EvidenceSHA]) {
				// Claimed outcome, reason, score and work remain available in the
				// archived conflict record; none qualifies as a reconciled reward/work.
				report.Arms[i].Trials[j] = kilRL14Fail(r, "CONFLICTING_EVALUATION")
				report.Status = KILRL14Hold
			}
		}
	}
}

// KILRL14Audit accepts exactly the three declared arms and records every trial
// in canonical arm order. Invalid and UNKNOWN trials remain in the comparison
// denominator. Pending episodes cannot be followed by a fresh valid episode.
// Equal *declared* caps are compared, not inferred equal realized compute cost.
func KILRL14Audit(p KILRL14Plan, expectedSHA string, arms []KILRL14Arm) (KILRL14Report, error) {
	planSHA, err := KILRL14PlanSHA(p)
	if err != nil || expectedSHA != planSHA || len(arms) != 3 {
		return KILRL14Report{Status: KILRL14Hold}, errors.New("invalid frozen comparison")
	}
	byKind := make(map[string]KILRL14Arm, 3)
	receiptIDs, receiptDigests := map[string]int{}, map[string]int{}
	for _, a := range arms {
		if !kilRL14ArmKind(a.Kind) || len(a.Trials) != p.TrialsPerArm {
			return KILRL14Report{Status: KILRL14Hold}, errors.New("missing or unequal trial budget")
		}
		if _, ok := byKind[a.Kind]; ok {
			return KILRL14Report{Status: KILRL14Hold}, errors.New("duplicate arm")
		}
		byKind[a.Kind] = a
		for _, t := range a.Trials {
			if len(t.Actions) > KILRL14MaxTokens {
				return KILRL14Report{Status: KILRL14Hold}, errors.New("unbounded trace")
			}
			if t.Receipt != nil && len(t.Receipt.ID) <= 128 && len(t.Receipt.ReceiptSHA) <= 128 {
				receiptIDs[t.Receipt.ID]++
				receiptDigests[t.Receipt.ReceiptSHA]++
			}
		}
	}
	report := KILRL14Report{Status: KILRL14FixtureOnly, PlanSHA: planSHA}
	for _, kind := range []string{KILRL14Random, KILRL14Proposal, KILRL14Toy} {
		a := KILRL14ArmResult{Kind: kind}
		priorPending := false
		for i, t := range byKind[kind].Trials {
			r := kilRL14Trial(p, planSHA, kind, i+1, t, receiptIDs, receiptDigests, priorPending)
			a.Trials = append(a.Trials, r)
			if r.Status == KILRL14Pending {
				priorPending = true
			}
		}
		report.Arms = append(report.Arms, a)
	}
	kilRL14ReconcileEvaluations(&report)
	for i := range report.Arms {
		a := &report.Arms[i]
		for _, r := range a.Trials {
			a.AttemptedActions += r.AttemptedActions
			a.EvaluationWork += r.EvaluationWork
			if r.BudgetExceeded {
				report.Status = KILRL14Hold
			}
			switch r.Status {
			case KILRL14Evaluated:
				a.Evaluated++
			case KILRL14Invalid:
				a.Invalid++
			case KILRL14Unknown:
				a.Unknown++
			case KILRL14Pending:
				a.Pending++
				report.Status = KILRL14Hold
			}
		}
		if a.AttemptedActions+a.EvaluationWork > p.MaxWorkPerArm {
			report.Status = KILRL14Hold
		}
	}
	return report, nil
}
