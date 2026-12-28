package strategy

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"math"
	"strings"
)

const C179MaxSlots = 4096
const C179MaxBP int64 = 1000000

type C179Identity struct{ Scope, Dataset, Version, Instrument, Venue, Source, Rule, RuleVersion, RewardUnit string }
type C179Slot struct {
	ID string
	At int64
}
type C179Plan struct {
	Identity                                   C179Identity
	FrozenAt, Cutoff, Horizon, RegistrationLag int64
	Slots                                      []C179Slot
}
type C179Signal struct {
	Identity              C179Identity
	ID, Status, Direction string
	EventAt, RegisteredAt int64
	PlanSHA               string
}
type C179Outcome struct {
	Identity                                     C179Identity
	ID, SignalSHA, Status                        string
	EventAt, AvailableAt, RawMoveBP, MarkStartAt int64
	PlanSHA                                      string
}
type C179Row struct {
	ID, RegistrationStatus, SignalSHA, Direction, OutcomeStatus string
	At, OutcomeAt, MarkStartAt                                  int64
	MoveKnown                                                   bool
	DirectionalMoveBP                                           int64
}
type C179Report struct {
	Cutoff                                                                                                                        int64
	Identity                                                                                                                      C179Identity
	PlanSHA                                                                                                                       string
	Expected, Due, NotDue, Registered, NoSignal, Missed, SignalFailed, UnknownRegistration, LateRegistration, PendingRegistration int
	OutcomeKnown, OutcomeFailed, OutcomeUnknown, OutcomePending, Gain, Loss, Flat                                                 int
	Rows                                                                                                                          []C179Row
	Capital, Execution, Economics, Costs, Source                                                                                  string
	ActualVerified                                                                                                                bool
}

func c179Token(s string) bool { return len(s) > 0 && len(s) <= 128 && strings.TrimSpace(s) == s }
func c179IdentityOK(id C179Identity) bool {
	if id.Scope != "SYNTHETIC_HOLDOUT" || id.RewardUnit != "RAW_SIMPLE_MOVE_BP" {
		return false
	}
	for _, s := range []string{id.Dataset, id.Version, id.Instrument, id.Venue, id.Source, id.Rule, id.RuleVersion} {
		if !c179Token(s) {
			return false
		}
	}
	return true
}
func c179Digest(s string) bool {
	if len(s) != 64 {
		return false
	}
	b, e := hex.DecodeString(s)
	return e == nil && hex.EncodeToString(b) == s && s != strings.Repeat("0", 64)
}

// The report cutoff is not part of the frozen experiment identity; the
// same registered receipt can be replayed at multiple historical cutoffs.
func C179PlanSHA(p C179Plan) string {
	if !c179IdentityOK(p.Identity) || p.FrozenAt <= 0 || p.Cutoff < p.FrozenAt || p.Horizon <= 0 || p.RegistrationLag < 0 || p.RegistrationLag >= p.Horizon || len(p.Slots) < 1 || len(p.Slots) > C179MaxSlots {
		return ""
	}
	slots := map[string]bool{}
	prev := p.FrozenAt
	for _, s := range p.Slots {
		if !c179Token(s.ID) || slots[s.ID] || s.At <= prev || s.At > math.MaxInt64-p.Horizon {
			return ""
		}
		slots[s.ID] = true
		prev = s.At
	}
	p.Cutoff = 0
	b, e := json.Marshal(p)
	if e != nil {
		return ""
	}
	h := sha256.Sum256(append([]byte("C179/frozen-plan/v1\x00"), b...))
	return hex.EncodeToString(h[:])
}
func C179SignalSHA(s C179Signal) string {
	if !c179IdentityOK(s.Identity) || !c179Digest(s.PlanSHA) || !c179Token(s.ID) || s.Status != "REGISTERED" || s.Direction != "LONG" && s.Direction != "SHORT" || s.EventAt <= 0 || s.RegisteredAt < s.EventAt {
		return ""
	}
	b, e := json.Marshal(s)
	if e != nil {
		return ""
	}
	h := sha256.Sum256(b)
	return hex.EncodeToString(h[:])
}

// EvaluateC179 is an immutable zero-capital synthetic signal/endpoint log.
// Rule and opportunity roster are frozen before any event. The endpoint
// mark interval begins exactly at the preregistered receipt time, before its
// fixed endpoint, so a move cannot predate a registered signal. Registration is
// separate from later endpoint receipt, and only an identical timely signal
// digest can bind a result. No trade/fill, account, PnL or economic claim.
func EvaluateC179(p C179Plan, signals []C179Signal, outcomes []C179Outcome) (C179Report, error) {
	var z C179Report
	id := p.Identity
	sha := C179PlanSHA(p)
	if sha == "" || len(signals) > C179MaxSlots || len(outcomes) > C179MaxSlots {
		return z, fmt.Errorf("invalid frozen C179 protocol")
	}
	slots := map[string]int64{}
	for _, s := range p.Slots {
		slots[s.ID] = s.At
	}
	by := map[string]C179Signal{}
	late := map[string]bool{}
	for _, s := range signals {
		if s.RegisteredAt > p.Cutoff {
			continue
		}
		at, ok := slots[s.ID]
		if ok && s.RegisteredAt > at+p.RegistrationLag {
			if s.Identity == id && s.EventAt == at && s.PlanSHA == sha {
				late[s.ID] = true
			}
			continue
		}
		if !ok || s.Identity != id || s.PlanSHA != sha || s.EventAt != at || s.EventAt > p.Cutoff || s.RegisteredAt < s.EventAt {
			return z, fmt.Errorf("invalid visible registration")
		}
		if _, ok := by[s.ID]; ok {
			return z, fmt.Errorf("duplicate registration")
		}
		switch s.Status {
		case "REGISTERED":
			if C179SignalSHA(s) == "" {
				return z, fmt.Errorf("invalid signal")
			}
		case "NO_SIGNAL", "MISSED", "FAILED", "UNKNOWN":
			if s.Direction != "" {
				return z, fmt.Errorf("non-signal carries direction")
			}
		default:
			return z, fmt.Errorf("invalid registration status")
		}
		by[s.ID] = s
	}
	results := map[string]C179Outcome{}
	for _, v := range outcomes {
		if v.AvailableAt > p.Cutoff {
			continue
		}
		at, ok := slots[v.ID]
		if !ok || v.Identity != id || v.PlanSHA != sha || v.EventAt != at+p.Horizon || v.EventAt > p.Cutoff || v.AvailableAt < v.EventAt {
			return z, fmt.Errorf("invalid visible endpoint")
		}
		if _, ok := results[v.ID]; ok {
			return z, fmt.Errorf("duplicate endpoint")
		}
		s, ok := by[v.ID]
		if !ok || s.Status != "REGISTERED" || v.SignalSHA != C179SignalSHA(s) || v.MarkStartAt != s.RegisteredAt || v.MarkStartAt >= v.EventAt {
			return z, fmt.Errorf("endpoint lacks matching preregistered signal")
		}
		switch v.Status {
		case "MARK":
			if v.RawMoveBP < -10000 || v.RawMoveBP > C179MaxBP {
				return z, fmt.Errorf("invalid endpoint move")
			}
		case "FAILED", "UNKNOWN":
			if v.RawMoveBP != 0 {
				return z, fmt.Errorf("unknown endpoint carries payload")
			}
		default:
			return z, fmt.Errorf("invalid endpoint status")
		}
		results[v.ID] = v
	}
	r := C179Report{Identity: id, PlanSHA: sha, Cutoff: p.Cutoff, Expected: len(p.Slots), Capital: "ZERO_CAPITAL_SYNTHETIC", Execution: "NO_EXECUTION", Economics: "UNKNOWN_NO_REALIZED_OUTCOME", Costs: "UNKNOWN_FEE_FUNDING_SLIPPAGE", Source: "UNVERIFIED_SYNTHETIC_FIXTURE"}
	for _, slot := range p.Slots {
		q := C179Row{ID: slot.ID, At: slot.At, OutcomeAt: slot.At + p.Horizon, RegistrationStatus: "UNKNOWN", OutcomeStatus: "NOT_APPLICABLE"}
		if slot.At > p.Cutoff {
			q.RegistrationStatus = "NOT_DUE"
			r.NotDue++
			r.Rows = append(r.Rows, q)
			continue
		}
		r.Due++
		s, ok := by[slot.ID]
		if !ok {
			if p.Cutoff < slot.At+p.RegistrationLag {
				q.RegistrationStatus = "PENDING_REGISTRATION"
				r.PendingRegistration++
			} else if late[slot.ID] {
				q.RegistrationStatus = "LATE"
				r.LateRegistration++
			} else {
				r.UnknownRegistration++
			}
		} else {
			q.RegistrationStatus = s.Status
			switch s.Status {
			case "MISSED":
				r.Missed++
			case "FAILED":
				r.SignalFailed++
			case "UNKNOWN":
				r.UnknownRegistration++
			case "NO_SIGNAL":
				r.NoSignal++
			case "REGISTERED":
				r.Registered++
				q.Direction = s.Direction
				q.SignalSHA = C179SignalSHA(s)
				q.MarkStartAt = s.RegisteredAt
				if q.OutcomeAt > p.Cutoff {
					q.OutcomeStatus = "PENDING"
					r.OutcomePending++
				} else if v, ok := results[slot.ID]; !ok || v.Status == "UNKNOWN" {
					q.OutcomeStatus = "UNKNOWN"
					r.OutcomeUnknown++
				} else if v.Status == "FAILED" {
					q.OutcomeStatus = "FAILED"
					r.OutcomeFailed++
				} else {
					q.OutcomeStatus = "MARK"
					q.MoveKnown = true
					q.DirectionalMoveBP = v.RawMoveBP
					if s.Direction == "SHORT" {
						q.DirectionalMoveBP = -q.DirectionalMoveBP
					}
					r.OutcomeKnown++
					if q.DirectionalMoveBP > 0 {
						r.Gain++
					} else if q.DirectionalMoveBP < 0 {
						r.Loss++
					} else {
						r.Flat++
					}
				}
			}
		}
		r.Rows = append(r.Rows, q)
	}
	return r, nil
}
