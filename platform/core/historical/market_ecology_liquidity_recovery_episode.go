package historical

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"math"
	"strings"
	"unicode"
	"unicode/utf8"
)

const ME276MaxSlots = 4096

type ME276Identity struct{ Scope, Dataset, Version, Source, Instrument, Venue, DepthUnit, SpreadUnit, TimeUnit string }
type ME276Event struct {
	ID                  string
	RegisteredAt, Start int64
	FirstSequence       uint64
	Count               int
}
type ME276Plan struct {
	Identity                                                                                                                                ME276Identity
	BaselineID                                                                                                                              string
	TrainingStart, TrainingEnd, BaselineAvailableAt, FrozenAt, Cutoff, Step, BaselineDepth, BaselineSpread, DepthThreshold, SpreadThreshold int64
	StabilitySlots                                                                                                                          int
	Events                                                                                                                                  []ME276Event
}
type ME276Snapshot struct {
	Identity               ME276Identity
	PlanSHA, EventID       string
	At, AvailableAt        int64
	Sequence               uint64
	Known, Complete        bool
	DepthLots, SpreadTicks int64
}
type ME276Recovery struct {
	Status                                                          string
	Recovered                                                       bool
	FirstAt, ConfirmedEventAt, ConfirmedAvailableAt, DurationMillis int64
}
type ME276Episode struct {
	ID                                    string
	Start, End                            int64
	Expected, Due, Known, Missing, NotDue int
	Depth, Spread, Both                   ME276Recovery
}
type ME276Report struct {
	BaselineStatus, ThresholdStatus       string // caller declarations, not independently authenticated
	Identity                              ME276Identity
	PlanSHA                               string
	Cutoff                                int64
	Expected, Due, Known, Missing, NotDue int
	Episodes                              []ME276Episode
	ActualVerified, TradingPermitted      bool
	Status                                string
}

func me276Token(s string) bool {
	return s != "" && len(s) <= 128 && utf8.ValidString(s) && strings.TrimSpace(s) == s && strings.IndexFunc(s, unicode.IsControl) < 0
}
func ME276PlanSHA(p ME276Plan) string {
	id := p.Identity
	if id.Scope != "SYNTHETIC_ENGINEERING" || id.DepthUnit != "BASE_LOTS" || id.SpreadUnit != "PRICE_TICKS" || id.TimeUnit != "UTC_UNIX_MS" || !me276Token(id.Dataset) || !me276Token(id.Version) || !me276Token(id.Source) || !me276Token(id.Instrument) || !me276Token(id.Venue) || !me276Token(p.BaselineID) || p.TrainingStart <= 0 || p.TrainingEnd <= p.TrainingStart || p.BaselineAvailableAt < p.TrainingEnd || p.FrozenAt < p.BaselineAvailableAt || p.Cutoff < p.FrozenAt || p.Step <= 0 || p.BaselineDepth <= 0 || p.BaselineDepth > 1e12 || p.BaselineSpread <= 0 || p.BaselineSpread > 1e12 || p.DepthThreshold <= 0 || p.DepthThreshold > 1e12 || p.SpreadThreshold <= 0 || p.SpreadThreshold > 1e12 || p.StabilitySlots < 1 || p.StabilitySlots > ME276MaxSlots || len(p.Events) < 1 || len(p.Events) > ME276MaxSlots {
		return ""
	}
	seen := map[string]bool{}
	total := 0
	prev := p.FrozenAt
	var seq uint64
	for _, e := range p.Events {
		if !me276Token(e.ID) || seen[e.ID] || e.RegisteredAt <= 0 || e.RegisteredAt > p.FrozenAt || e.Start <= prev || e.Count < 1 || e.Count > ME276MaxSlots-total || p.StabilitySlots > e.Count || e.FirstSequence <= seq || uint64(e.Count-1) > math.MaxUint64-e.FirstSequence || int64(e.Count-1) > (math.MaxInt64-e.Start)/p.Step {
			return ""
		}
		total += e.Count
		seen[e.ID] = true
		prev = e.Start + int64(e.Count-1)*p.Step
		seq = e.FirstSequence + uint64(e.Count-1)
	}
	p.Cutoff = 0
	b, e := json.Marshal(p)
	if e != nil {
		return ""
	}
	h := sha256.Sum256(append([]byte("ME276-plan-v1\x00"), b...))
	return hex.EncodeToString(h[:])
}

type me276Track struct {
	result  ME276Recovery
	streak  int
	firstAt int64
	gap     bool
}

// Recovery is first qualifying run of the declared number of consecutive
// complete snapshots. A prior gap prevents knowing the first recovery;
// recovery already established survives later gaps. Right censoring only on
// a fully observed, ended window with no recovery. No imputed event/receipt.
func ME276Audit(p ME276Plan, rows []ME276Snapshot) (ME276Report, error) {
	var z ME276Report
	bad := func() (ME276Report, error) { return z, fmt.Errorf("invalid ME276 frozen synthetic episode") }
	sha := ME276PlanSHA(p)
	if sha == "" || len(rows) > 2*ME276MaxSlots {
		return bad()
	}
	events := map[string]ME276Event{}
	for _, e := range p.Events {
		events[e.ID] = e
	}
	by := map[uint64]ME276Snapshot{}
	var prevAt int64
	var prevSeq uint64
	for _, x := range rows {
		// An unreceived placeholder for a future event is not as-of evidence.
		if x.AvailableAt > p.Cutoff || (!x.Known && x.AvailableAt == 0 && x.At > p.Cutoff) {
			continue
		}
		if !me276Token(x.EventID) {
			return bad()
		}
		e, ok := events[x.EventID]
		if !ok || x.Identity != p.Identity || x.PlanSHA != sha || x.Sequence < e.FirstSequence || x.Sequence-e.FirstSequence >= uint64(e.Count) || x.At != e.Start+int64(x.Sequence-e.FirstSequence)*p.Step {
			return bad()
		}
		if x.At > p.Cutoff {
			return bad()
		}
		if prevAt != 0 && (x.At <= prevAt || x.Sequence <= prevSeq) {
			return bad()
		}
		prevAt = x.At
		prevSeq = x.Sequence
		if _, ok := by[x.Sequence]; ok {
			return bad()
		}
		if !x.Known {
			if x.AvailableAt != 0 || x.Complete || x.DepthLots != 0 || x.SpreadTicks != 0 {
				return bad()
			}
		} else if x.AvailableAt < x.At {
			return bad()
		} else if !x.Complete {
			if x.DepthLots != 0 || x.SpreadTicks != 0 {
				return bad()
			}
		} else if x.DepthLots < 0 || x.DepthLots > 1e12 || x.SpreadTicks <= 0 || x.SpreadTicks > 1e12 {
			return bad()
		}
		by[x.Sequence] = x
	}
	out := ME276Report{Identity: p.Identity, PlanSHA: sha, Cutoff: p.Cutoff, Status: "SYNTHETIC_RECOVERY_DIAGNOSTIC_ONLY", BaselineStatus: "CALLER_DECLARED_SYNTHETIC_TRAINING_BASELINE_NOT_AUTHENTICATED", ThresholdStatus: "CALLER_FROZEN_SYNTHETIC_THRESHOLDS_NOT_ESTIMATED"}
	for _, e := range p.Events {
		ep := ME276Episode{ID: e.ID, Start: e.Start, End: e.Start + int64(e.Count-1)*p.Step, Expected: e.Count}
		var tr [3]me276Track
		var evidenceAt int64
		for i := 0; i < e.Count; i++ {
			at := e.Start + int64(i)*p.Step
			seq := e.FirstSequence + uint64(i)
			if at > p.Cutoff {
				ep.NotDue++
				continue
			}
			ep.Due++
			x, ok := by[seq]
			if !ok || !x.Known || !x.Complete {
				ep.Missing++
				for j := range tr {
					if !tr[j].result.Recovered {
						tr[j].gap = true
						tr[j].streak = 0
					}
				}
				continue
			}
			ep.Known++
			if x.AvailableAt > evidenceAt {
				evidenceAt = x.AvailableAt
			}
			dep, spr := x.DepthLots >= p.DepthThreshold, x.SpreadTicks <= p.SpreadThreshold
			for j, yes := range [3]bool{dep, spr, dep && spr} {
				m := &tr[j]
				if m.result.Recovered || m.gap {
					continue
				}
				if !yes {
					m.streak = 0
					continue
				}
				if m.streak == 0 {
					m.firstAt = at
				}
				m.streak++
				if m.streak == p.StabilitySlots {
					m.result = ME276Recovery{"RECOVERED", true, m.firstAt, at, evidenceAt, m.firstAt - e.Start}
				}
			}
		}
		for j := range tr {
			m := &tr[j]
			if m.result.Recovered {
				continue
			}
			if m.gap {
				m.result.Status = "UNKNOWN_GAP"
			} else if ep.NotDue > 0 {
				m.result.Status = "PENDING"
			} else {
				m.result.Status = "RIGHT_CENSORED"
				m.result.DurationMillis = ep.End - ep.Start
			}
		}
		ep.Depth = tr[0].result
		ep.Spread = tr[1].result
		ep.Both = tr[2].result
		out.Expected += ep.Expected
		out.Due += ep.Due
		out.Known += ep.Known
		out.Missing += ep.Missing
		out.NotDue += ep.NotDue
		out.Episodes = append(out.Episodes, ep)
	}
	return out, nil
}
