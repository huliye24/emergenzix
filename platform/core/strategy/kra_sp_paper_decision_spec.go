package strategy

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"math"
)

const KRASP04MaxClock int64 = 315360000000

type KRASP04Authority struct{ ID, Version, ConstraintSHA, MaxHoldingSHA, PositionSHA, CostSHA, RiskSHA string }
type KRASP04Plan struct {
	Scope, Instrument, Venue, Version, ScoreSemantics, ScoreUnit, ScoreSpecSHA, SideConvention, InitialState, MissingPolicy, ConflictPolicy string
	EntryRuleSHA, ExitRuleSHA, AbstainRuleSHA                                                                                               string
	Authority                                                                                                                               KRASP04Authority
	FrozenAt, FirstDecisionAt, StepMillis, MaxHoldingMillis, MaxScoreAgeMillis                                                              int64
}
type KRASP04Contract struct {
	canonical, digest string
	plan              KRASP04Plan
}
type KRASP04Evidence struct {
	PlanSHA, Version, Instrument, Venue, ScoreSpecSHA  string
	Authority                                          KRASP04Authority
	From, To, Event                                    string
	DecisionAt, EnteredAt, ScoreAt, ScoreAvailableAt   int64
	ScoreKnown, DataKnown, EntryLong, EntryShort, Exit bool
	DataEventAt, DataAvailableAt                       int64
}
type KRASP04Report struct {
	Status, PlanSHA                        string
	ActualVerified, TradingPermitted       bool
	InitialStateChecked, LifecycleVerified bool
}

func kRASP04SHA(s string) bool {
	if len(s) != 64 || s == "0000000000000000000000000000000000000000000000000000000000000000" {
		return false
	}
	b, e := hex.DecodeString(s)
	return e == nil && hex.EncodeToString(b) == s
}
func kRASP04Token(s string) bool {
	if len(s) == 0 || len(s) > 128 {
		return false
	}
	for _, c := range s {
		if !(c >= 'A' && c <= 'Z' || c >= 'a' && c <= 'z' || c >= '0' && c <= '9' || c == '_' || c == '-' || c == '.') {
			return false
		}
	}
	return true
}
func kRASP04Semantics(s, u string) bool {
	switch s {
	case "PROBABILITY":
		return u == "PROBABILITY_0_1"
	case "RANK":
		return u == "PERCENTILE_0_1"
	case "STANDARDIZED":
		return u == "Z_SCORE"
	case "RETURN_FORECAST":
		return u == "DECIMAL_SIMPLE_RETURN"
	}
	return false
}

// Fixed declared simulation transition grammar (no evaluation of scores,
// entries, orders, positions or external policy). Entry/exit predicates and
// constraint authority are opaque immutable caller SHA references.
func KRASP04Build(p KRASP04Plan) (KRASP04Contract, error) {
	bad := func() (KRASP04Contract, error) {
		return KRASP04Contract{}, fmt.Errorf("INVALID_OR_INCOMPLETE_HOLD synthetic policy spec")
	}
	if p.Scope != "SYNTHETIC_PERPETUAL_SIMULATION" || p.InitialState != "FLAT" || p.SideConvention != "LONG_POSITIVE_SHORT_NEGATIVE" || !kRASP04Semantics(p.ScoreSemantics, p.ScoreUnit) || (p.MissingPolicy != "ABSTAIN_FLAT_HOLD_OPEN") || (p.ConflictPolicy != "EXIT_PRIORITY_ABSTAIN_ENTRY_TIE" && p.ConflictPolicy != "ABSTAIN_ON_CONFLICT") || p.FrozenAt <= 0 || p.FirstDecisionAt <= p.FrozenAt || p.StepMillis <= 0 || p.StepMillis > KRASP04MaxClock || p.MaxHoldingMillis <= 0 || p.MaxHoldingMillis > KRASP04MaxClock || p.MaxHoldingMillis%p.StepMillis != 0 || p.MaxScoreAgeMillis < 0 || p.MaxScoreAgeMillis > p.MaxHoldingMillis || p.FirstDecisionAt > math.MaxInt64-p.MaxHoldingMillis {
		return bad()
	}
	for _, v := range []string{p.Instrument, p.Venue, p.Version, p.Authority.ID, p.Authority.Version} {
		if !kRASP04Token(v) {
			return bad()
		}
	}
	for _, v := range []string{p.ScoreSpecSHA, p.EntryRuleSHA, p.ExitRuleSHA, p.AbstainRuleSHA, p.Authority.ConstraintSHA, p.Authority.MaxHoldingSHA, p.Authority.PositionSHA, p.Authority.CostSHA, p.Authority.RiskSHA} {
		if !kRASP04SHA(v) {
			return bad()
		}
	}
	if p.EntryRuleSHA == p.ExitRuleSHA || p.EntryRuleSHA == p.AbstainRuleSHA || p.ExitRuleSHA == p.AbstainRuleSHA {
		return bad()
	}
	b, _ := json.Marshal(p)
	h := sha256.Sum256(append([]byte("KRASP04-declarative-v1\x00"), b...))
	return KRASP04Contract{string(b), hex.EncodeToString(h[:]), p}, nil
}
func (c KRASP04Contract) KRASP04Digest() string    { return c.digest }
func (c KRASP04Contract) KRASP04Canonical() string { return c.canonical }

// A supplied hypothetical decision is checked against the predeclared
// grammar; nothing is emitted for execution. Terminal has no transitions
// except terminal hold. No unknown-data entry or ambiguous reversal.
// A later receipt checks just its caller-supplied state; it does not verify a full lifecycle.
func KRASP04Audit(c KRASP04Contract, e KRASP04Evidence) (KRASP04Report, error) {
	bad := func() (KRASP04Report, error) {
		return KRASP04Report{}, fmt.Errorf("INVALID synthetic decision declaration")
	}
	p := c.plan
	if c.digest == "" || e.PlanSHA != c.digest || e.Version != p.Version || e.Instrument != p.Instrument || e.Venue != p.Venue || e.ScoreSpecSHA != p.ScoreSpecSHA || e.Authority != p.Authority || e.DecisionAt < p.FirstDecisionAt || (e.DecisionAt-p.FirstDecisionAt)%p.StepMillis != 0 {
		return bad()
	}
	if e.DecisionAt == p.FirstDecisionAt && e.From != p.InitialState {
		return bad()
	}
	if e.DataKnown {
		if e.DataEventAt < p.FrozenAt || e.DataEventAt > e.DataAvailableAt || e.DataAvailableAt > e.DecisionAt {
			return bad()
		}
	} else if e.DataEventAt != 0 || e.DataAvailableAt != 0 {
		return bad()
	}
	hold := e.From == "LONG" || e.From == "SHORT"
	if e.From != "FLAT" && !hold && e.From != "TERMINAL" {
		return bad()
	}
	if hold {
		if e.EnteredAt < p.FirstDecisionAt || e.EnteredAt >= e.DecisionAt || (e.EnteredAt-p.FirstDecisionAt)%p.StepMillis != 0 || e.DecisionAt-e.EnteredAt > p.MaxHoldingMillis {
			return bad()
		}
	} else if e.EnteredAt != 0 {
		return bad()
	}
	if e.ScoreKnown {
		if (e.DataKnown && e.ScoreAt < e.DataAvailableAt) || e.ScoreAt < p.FrozenAt || e.ScoreAt > e.ScoreAvailableAt || e.ScoreAvailableAt > e.DecisionAt || e.DecisionAt-e.ScoreAt > p.MaxScoreAgeMillis {
			return bad()
		}
	} else if e.ScoreAt != 0 || e.ScoreAvailableAt != 0 {
		return bad()
	}
	if (!e.ScoreKnown || !e.DataKnown) && (e.EntryLong || e.EntryShort || e.Exit) {
		return bad()
	}
	ok := false
	if e.From == "TERMINAL" {
		ok = e.To == "TERMINAL" && e.Event == "TERMINAL_HOLD" && !e.EntryLong && !e.EntryShort && !e.Exit
	} else if hold && e.DecisionAt-e.EnteredAt == p.MaxHoldingMillis {
		// At the declared max endpoint, never represent ongoing exposure as a valid hold.
		// A purely descriptive terminal censor is required if the score/receipt is absent.
		if !e.ScoreKnown || !e.DataKnown {
			ok = e.To == "TERMINAL" && e.Event == "CENSORED_TERMINAL"
		} else {
			ok = e.To == "FLAT" && e.Event == "MAX_HOLD_EXIT"
		}
	} else if !e.ScoreKnown || !e.DataKnown {
		if hold {
			ok = e.To == e.From && e.Event == "HOLD_UNKNOWN"
		} else {
			ok = e.To == "FLAT" && e.Event == "ABSTAIN_UNKNOWN"
		}
	} else {
		tie := e.EntryLong && e.EntryShort
		conflict := e.Exit && (e.EntryLong || e.EntryShort)
		if conflict && p.ConflictPolicy == "EXIT_PRIORITY_ABSTAIN_ENTRY_TIE" && hold {
			ok = e.To == "FLAT" && e.Event == "EXIT"
		} else if tie || conflict {
			ok = e.To == e.From && e.Event == "ABSTAIN_CONFLICT"
		} else if e.From == "FLAT" {
			switch {
			case e.EntryLong:
				ok = e.To == "LONG" && e.Event == "ENTRY_LONG"
			case e.EntryShort:
				ok = e.To == "SHORT" && e.Event == "ENTRY_SHORT"
			case e.Exit:
				ok = e.To == "FLAT" && e.Event == "ABSTAIN"
			default:
				ok = e.To == "FLAT" && e.Event == "ABSTAIN"
			}
		} else if e.Exit {
			ok = e.To == "FLAT" && e.Event == "EXIT"
		} else {
			ok = e.To == e.From && e.Event == "HOLD"
		}
	}
	if !ok {
		return bad()
	}
	status := "SYNTHETIC_DECLARATION_ONLY"
	if !e.ScoreKnown || !e.DataKnown {
		status = "UNKNOWN"
	}
	return KRASP04Report{Status: status, PlanSHA: c.digest, InitialStateChecked: e.DecisionAt == p.FirstDecisionAt}, nil
}
