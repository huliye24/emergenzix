package historical

import (
	"fmt"
	"math"
	"time"
)

// JLM02 is a caller-frozen synthetic evidence protocol, not a fitted market
// model, directional probability, strategy or order instruction. JLM01 owns
// shared channel status, T324 owns proposition/driver evidence, T331.2 owns
// output envelopes; this primitive only replays the Bull confirmation stages.
const JLM02Schema = "jiangliu-bull-confirmation-v1"
const JLM02MaxSlots = 4096

type JLM02Kind string

const (
	JLM02Observation    JLM02Kind = "OBSERVATION"
	JLM02Breakout       JLM02Kind = "BREAKOUT"
	JLM02Support        JLM02Kind = "SUPPORT"
	JLM02Pullback       JLM02Kind = "PULLBACK"
	JLM02Demand         JLM02Kind = "DEMAND"
	JLM02BreakoutFailed JLM02Kind = "BREAKOUT_FAILED"
	JLM02PullbackFailed JLM02Kind = "PULLBACK_FAILED"
	JLM02DemandLost     JLM02Kind = "DEMAND_LOST"
)

type JLM02Stage string

const (
	JLM02ObserveStage     JLM02Stage = "OBSERVE"
	JLM02CandidateStage   JLM02Stage = "CANDIDATE_BREAKOUT"
	JLM02WaitingStage     JLM02Stage = "WAITING_PULLBACK_SUPPORT"
	JLM02HeldStage        JLM02Stage = "PULLBACK_HELD"
	JLM02DemandStage      JLM02Stage = "DEMAND_CONFIRMING"
	JLM02ConfirmedStage   JLM02Stage = "CONFIRMED"
	JLM02InvalidatedStage JLM02Stage = "INVALIDATED"
	JLM02UnknownStage     JLM02Stage = "UNKNOWN"
)

type JLM02Expected struct {
	ID      string
	EventAt time.Time
}
type JLM02Thresholds struct {
	// All fractions are caller-defined synthetic normalized quantities in [0,1].
	// No price/volume thresholds are inferred or fitted by this contract.
	MinBreakoutClose, MinPullbackClose, MaxPullbackDepth float64
	MinParticipation, MinActiveBuy, MinDepthRecovery     float64
	RequireDepthRecovery                                 bool
	MinPullbackDuration, MaxPullbackDuration             time.Duration
	MinDemandDuration, MaxDemandGap, MaxEvidenceAge      time.Duration
	MinDemandSamples                                     int
}
type JLM02Plan struct {
	Schema, ID, Symbol, Timeframe, DataID, EvidenceDefinitionID string
	FrozenAt, Cutoff                                            time.Time
	Thresholds                                                  JLM02Thresholds
	Expected                                                    []JLM02Expected
}
type JLM02Evidence struct {
	PlanID, ID, DataID, SourceID                 string
	EventAt, ObservedAt, AvailableAt, ValidUntil time.Time
	Kind                                         JLM02Kind
	// Nil is missing, not a known zero. Measurements are independently
	// caller-supplied; no value can mirror or synthesize another feature.
	ClosePosition, PullbackDepth, Participation, ActiveBuy, DepthRecovery *float64
	PullbackDuration                                                      *time.Duration
}
type JLM02KnownMeasurements struct {
	ClosePosition, PullbackDepth, Participation, ActiveBuy, DepthRecovery, PullbackDuration bool
}

type JLM02SlotResult struct {
	SourceID                string
	AvailableAt, ValidUntil time.Time
	Known                   JLM02KnownMeasurements
	ID                      string
	EventAt                 time.Time
	Outcome, Reason         string
	StageAfter              JLM02Stage
}
type JLM02Report struct {
	Schema, PlanID, Symbol, Timeframe, DataID, EvidenceDefinitionID  string
	FrozenAt, Cutoff                                                 time.Time
	Thresholds                                                       JLM02Thresholds
	Stage, LastSupportedStage                                        JLM02Stage
	Status                                                           JLM01Status
	Reason                                                           string
	Expected, Due, NotDue, Observed, Missing, Stale, UnknownEvidence int
	DemandSamples                                                    int
	DemandSpan                                                       time.Duration
	EvidenceIncrements                                               []string
	Slots                                                            []JLM02SlotResult
}

func jlm02UTC(t time.Time) bool    { return jlm01UTC(t) && time.Unix(0, t.UnixNano()).UTC().Equal(t) }
func jlm02Fraction(x float64) bool { return !math.IsNaN(x) && !math.IsInf(x, 0) && x >= 0 && x <= 1 }
func jlm02ThresholdOK(q JLM02Thresholds) bool {
	for _, x := range []float64{q.MinBreakoutClose, q.MinPullbackClose, q.MaxPullbackDepth, q.MinParticipation, q.MinActiveBuy, q.MinDepthRecovery} {
		if !jlm02Fraction(x) {
			return false
		}
	}
	// Positive-evidence gates cannot be trivially satisfied by a known zero.
	return q.MinBreakoutClose > 0 && q.MinPullbackClose > 0 && q.MinParticipation > 0 && q.MinActiveBuy > 0 && (!q.RequireDepthRecovery || q.MinDepthRecovery > 0) && q.MinPullbackDuration > 0 && q.MaxPullbackDuration >= q.MinPullbackDuration && q.MinDemandSamples >= 2 && q.MinDemandSamples <= JLM02MaxSlots && q.MinDemandDuration > 0 && q.MaxDemandGap > 0 && q.MaxEvidenceAge > 0
}
func jlm02Add(t time.Time, d time.Duration) (time.Time, bool) {
	u := t.Add(d)
	return u, jlm02UTC(u) && u.Sub(t) == d
}
func jlm02KnownKind(k JLM02Kind) bool {
	switch k {
	case JLM02Observation, JLM02Breakout, JLM02Support, JLM02Pullback, JLM02Demand, JLM02BreakoutFailed, JLM02PullbackFailed, JLM02DemandLost:
		return true
	}
	return false
}
func jlm02Negative(k JLM02Kind) bool {
	return k == JLM02BreakoutFailed || k == JLM02PullbackFailed || k == JLM02DemandLost
}
func jlm02Status(s JLM02Stage) JLM01Status {
	switch s {
	case JLM02ObserveStage:
		return JLM01Observe
	case JLM02ConfirmedStage:
		return JLM01Confirmed
	case JLM02InvalidatedStage:
		return JLM01Invalidated
	case JLM02UnknownStage:
		return JLM01Unknown
	default:
		return JLM01Candidate
	}
}
func jlm02Missing(x ...*float64) bool {
	for _, v := range x {
		if v == nil {
			return true
		}
	}
	return false
}
func JLM02Audit(p JLM02Plan, rows []JLM02Evidence) (JLM02Report, error) {
	bad := func() (JLM02Report, error) {
		return JLM02Report{Stage: JLM02UnknownStage, Status: JLM01Unknown, Reason: "INVALID"}, fmt.Errorf("invalid JLM02 frozen evidence")
	}
	if p.Schema != JLM02Schema || !jlm01Identifier(p.ID) || !jlm01Identifier(p.Symbol) || !jlm01Identifier(p.Timeframe) || !jlm01Identifier(p.DataID) || !jlm01Identifier(p.EvidenceDefinitionID) || !jlm02UTC(p.FrozenAt) || !jlm02UTC(p.Cutoff) || p.Cutoff.Before(p.FrozenAt) || !jlm02ThresholdOK(p.Thresholds) || len(p.Expected) > JLM02MaxSlots || len(rows) > 2*JLM02MaxSlots {
		return bad()
	}
	if !p.FrozenAt.Add(p.Cutoff.Sub(p.FrozenAt)).Equal(p.Cutoff) {
		return bad()
	}
	by := map[string]int{}
	for i, s := range p.Expected {
		if !jlm01Identifier(s.ID) || !jlm02UTC(s.EventAt) || !s.EventAt.After(p.FrozenAt) || (i > 0 && !s.EventAt.After(p.Expected[i-1].EventAt)) {
			return bad()
		}
		if !p.FrozenAt.Add(s.EventAt.Sub(p.FrozenAt)).Equal(s.EventAt) {
			return bad()
		}
		if _, ok := by[s.ID]; ok {
			return bad()
		}
		by[s.ID] = i
	}
	visible := make(map[int]JLM02Evidence, len(p.Expected))
	previous := -1
	var previousAvailable time.Time
	q := p.Thresholds
	for _, x := range rows {
		// Availability is the first as-of test. A trusted after-cutoff timestamp
		// excludes the entire row before identity, content, ordering or diagnostics.
		if jlm02UTC(x.AvailableAt) && x.AvailableAt.After(p.Cutoff) {
			continue
		}
		i, ok := by[x.ID]
		if !ok || x.PlanID != p.ID || x.DataID != p.DataID || !jlm01Identifier(x.SourceID) || !jlm02UTC(x.EventAt) || !jlm02UTC(x.ObservedAt) || !jlm02UTC(x.AvailableAt) || !jlm02UTC(x.ValidUntil) || !x.EventAt.Equal(p.Expected[i].EventAt) || x.ObservedAt.Before(x.EventAt) || x.AvailableAt.Before(x.ObservedAt) || x.ValidUntil.Before(x.AvailableAt) || x.EventAt.After(p.Cutoff) || x.AvailableAt.After(p.Cutoff) || !jlm02KnownKind(x.Kind) || i <= previous || (!previousAvailable.IsZero() && x.AvailableAt.Before(previousAvailable)) {
			return bad()
		}
		limit, ok := jlm02Add(x.EventAt, q.MaxEvidenceAge)
		if !ok || x.ValidUntil.After(limit) {
			return bad()
		}
		for _, v := range []*float64{x.ClosePosition, x.PullbackDepth, x.Participation, x.ActiveBuy, x.DepthRecovery} {
			if v != nil && !jlm02Fraction(*v) {
				return bad()
			}
		}
		if x.PullbackDuration != nil && *x.PullbackDuration < 0 {
			return bad()
		}
		visible[i] = x
		previous = i
		previousAvailable = x.AvailableAt
	}
	out := JLM02Report{Schema: p.Schema, PlanID: p.ID, Symbol: p.Symbol, Timeframe: p.Timeframe, DataID: p.DataID, EvidenceDefinitionID: p.EvidenceDefinitionID, FrozenAt: p.FrozenAt, Cutoff: p.Cutoff, Thresholds: p.Thresholds, Stage: JLM02ObserveStage, LastSupportedStage: JLM02ObserveStage, Expected: len(p.Expected), Slots: make([]JLM02SlotResult, 0, len(p.Expected))}
	var chainUntil, firstDemand, lastDemand, breakoutAt time.Time
	blocked := false
	setUnknown := func(reason string) {
		if out.Stage != JLM02InvalidatedStage {
			out.Stage = JLM02UnknownStage
			out.Reason = reason
			blocked = true
		}
	}
	fail := func(reason string) { out.Stage = JLM02InvalidatedStage; out.Reason = reason; blocked = true }
	advance := func(x JLM02Evidence, s JLM02Stage) {
		out.Stage = s
		out.LastSupportedStage = s
		out.Reason = ""
		out.EvidenceIncrements = append(out.EvidenceIncrements, x.ID)
		if chainUntil.IsZero() || x.ValidUntil.Before(chainUntil) {
			chainUntil = x.ValidUntil
		}
	}
	for i, s := range p.Expected {
		d := JLM02SlotResult{ID: s.ID, EventAt: s.EventAt, Outcome: "NOT_DUE"}
		if s.EventAt.After(p.Cutoff) {
			out.NotDue++
			d.StageAfter = out.Stage
			out.Slots = append(out.Slots, d)
			continue
		}
		out.Due++
		x, ok := visible[i]
		if !ok {
			out.Missing++
			d.Outcome = "MISSING"
			d.Reason = "AS_OF_EVIDENCE_ABSENT"
			setUnknown(d.Reason)
			d.StageAfter = out.Stage
			out.Slots = append(out.Slots, d)
			continue
		}
		out.Observed++
		d.SourceID = x.SourceID
		d.AvailableAt = x.AvailableAt
		d.ValidUntil = x.ValidUntil
		d.Known = JLM02KnownMeasurements{ClosePosition: x.ClosePosition != nil, PullbackDepth: x.PullbackDepth != nil, Participation: x.Participation != nil, ActiveBuy: x.ActiveBuy != nil, DepthRecovery: x.DepthRecovery != nil, PullbackDuration: x.PullbackDuration != nil}
		d.Outcome = "OBSERVED_NO_ADVANCE"
		if x.ValidUntil.Before(p.Cutoff) {
			out.Stale++
		}
		// Negative events are retained even after an unknown gap. If they are
		// already stale at this cutoff, they remain historical failure evidence;
		// they never advance or resurrect the experiment.
		if jlm02Negative(x.Kind) {
			d.Outcome = "INVALIDATED"
			d.Reason = string(x.Kind)
			fail(d.Reason)
		} else if blocked {
			d.Outcome = "BLOCKED"
			d.Reason = out.Reason
		} else if x.ValidUntil.Before(p.Cutoff) || (!chainUntil.IsZero() && chainUntil.Before(x.AvailableAt)) {
			d.Outcome = "STALE"
			d.Reason = "EVIDENCE_EXPIRED"
			setUnknown(d.Reason)
		} else {
			missing := false
			negative := false
			var next JLM02Stage
			active := out.Stage != JLM02ObserveStage
			retained := false
			// Evaluate repeated relevant evidence even when it is not the next
			// advancing event: a known contradiction must invalidate; missing
			// evidence cannot silently preserve a qualifying path.
			switch {
			case x.Kind == JLM02Breakout:
				missing = jlm02Missing(x.ClosePosition)
				if !missing {
					if *x.ClosePosition >= q.MinBreakoutClose {
						if !active {
							next = JLM02CandidateStage
							breakoutAt = x.EventAt
						} else {
							retained = true
						}
					} else if active {
						negative = true
					} else {
						d.Reason = "BREAKOUT_CLOSE_BELOW_THRESHOLD"
					}
				}
			case active && x.Kind == JLM02Support:
				missing = jlm02Missing(x.Participation) || (q.RequireDepthRecovery && jlm02Missing(x.DepthRecovery))
				if !missing {
					negative = *x.Participation < q.MinParticipation || (q.RequireDepthRecovery && *x.DepthRecovery < q.MinDepthRecovery)
					if !negative {
						if out.Stage == JLM02CandidateStage {
							next = JLM02WaitingStage
						} else {
							retained = true
						}
					}
				}
			case active && x.Kind == JLM02Pullback:
				missing = jlm02Missing(x.ClosePosition, x.PullbackDepth) || x.PullbackDuration == nil
				if !missing {
					if breakoutAt.IsZero() || *x.PullbackDuration > x.EventAt.Sub(breakoutAt) {
						return bad()
					}
					negative = *x.ClosePosition < q.MinPullbackClose || *x.PullbackDepth > q.MaxPullbackDepth || *x.PullbackDuration < q.MinPullbackDuration || *x.PullbackDuration > q.MaxPullbackDuration
					if !negative {
						if out.Stage == JLM02WaitingStage {
							next = JLM02HeldStage
						} else if out.Stage != JLM02CandidateStage {
							retained = true
						} else {
							d.Reason = "NO_ORDERED_STAGE_TRANSITION"
						}
					}
				}
			case (out.Stage == JLM02HeldStage || out.Stage == JLM02DemandStage || out.Stage == JLM02ConfirmedStage) && x.Kind == JLM02Demand:
				missing = jlm02Missing(x.Participation, x.ActiveBuy) || (q.RequireDepthRecovery && jlm02Missing(x.DepthRecovery))
				if !missing {
					negative = *x.Participation < q.MinParticipation || *x.ActiveBuy < q.MinActiveBuy || (q.RequireDepthRecovery && *x.DepthRecovery < q.MinDepthRecovery)
					if !negative {
						if !lastDemand.IsZero() && x.EventAt.Sub(lastDemand) > q.MaxDemandGap {
							d.Outcome = "UNKNOWN"
							d.Reason = "DEMAND_GAP"
							setUnknown(d.Reason)
						} else {
							if firstDemand.IsZero() {
								firstDemand = x.EventAt
							}
							lastDemand = x.EventAt
							out.DemandSamples++
							out.DemandSpan = x.EventAt.Sub(firstDemand)
							next = JLM02DemandStage
							if out.DemandSamples >= q.MinDemandSamples && out.DemandSpan >= q.MinDemandDuration {
								next = JLM02ConfirmedStage
							}
						}
					}
				}
			default:
				d.Reason = "NO_ORDERED_STAGE_TRANSITION"
			}
			if negative {
				d.Outcome = "INVALIDATED"
				d.Reason = "KNOWN_THRESHOLD_FAILURE"
				fail(d.Reason)
			} else if missing {
				out.UnknownEvidence++
				d.Outcome = "UNKNOWN"
				d.Reason = "REQUIRED_MEASUREMENT_MISSING"
				setUnknown(d.Reason)
			} else if (out.Stage == JLM02DemandStage || out.Stage == JLM02ConfirmedStage) && x.Kind != JLM02Demand {
				// Valid repeated support/pullback is not a demand observation;
				// it cannot fill a required contiguous demand sample.
				d.Outcome = "UNKNOWN"
				d.Reason = "DEMAND_SEQUENCE_INTERRUPTED"
				setUnknown(d.Reason)
			} else if next != "" && !blocked {
				advance(x, next)
				d.Outcome = "ADVANCED"
			} else if retained && !blocked {
				advance(x, out.Stage)
				d.Outcome = "RETAINED"
				d.Reason = "REPEATED_STRENGTH_NO_STAGE_CHANGE"
			}
		}
		d.StageAfter = out.Stage
		out.Slots = append(out.Slots, d)
	}
	if out.Due == 0 {
		setUnknown("NO_DUE_EVIDENCE")
	}
	if !blocked && !chainUntil.IsZero() && chainUntil.Before(p.Cutoff) {
		setUnknown("EVIDENCE_EXPIRED")
	}
	if !blocked && !lastDemand.IsZero() && p.Cutoff.Sub(lastDemand) > q.MaxDemandGap {
		setUnknown("DEMAND_GAP")
	}
	out.Status = jlm02Status(out.Stage)
	return out, nil
}
