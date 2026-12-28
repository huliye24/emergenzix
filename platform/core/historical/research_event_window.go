package historical

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"math/big"
	"sort"
	"unicode/utf8"
)

const ResearchEventMax = 256
const ResearchEventSlotsMax = 64
const ResearchEventLimit int64 = 1000000000000

type ResearchEventSpec struct {
	ID, Series string
	EventAt    int64
}
type ResearchEventPlan struct {
	Scope, FixtureID, Unit    string
	FrozenAt, Cutoff, PostLag int64
	Offsets                   []int64
	Events                    []ResearchEventSpec
}
type ResearchEventMark struct {
	PlanSHA, EventID             string
	Offset, EventAt, AvailableAt int64
	Known                        bool
	Value                        int64
}
type ResearchEventEntry struct {
	ID, Status, ExactPreMean, ExactPostMean, ExactChange    string
	Expected, Known, Missing, Late, NotDue, ExplicitUnknown int
	Complete                                                bool
}
type ResearchEventReport struct {
	PlanSHA, Unit, Status, ExactMeanChange                                                    string
	Cutoff                                                                                    int64
	ExpectedEvents, OverlapEvents, CompleteEvents, NegativeEvents, ZeroEvents, PositiveEvents int
	MeanKnown, ActualVerified                                                                 bool
	Entries                                                                                   []ResearchEventEntry
}

func revText(s string) bool { return len(s) > 0 && len(s) <= 128 && utf8.ValidString(s) }
func ResearchEventPlanSHA(p ResearchEventPlan) string {
	if p.Scope != "SYNTHETIC_ONLY" || !revText(p.FixtureID) || !revText(p.Unit) || p.FrozenAt <= 0 || p.Cutoff < p.FrozenAt || p.PostLag < 0 || p.PostLag > ResearchEventLimit || len(p.Events) < 1 || len(p.Events) > ResearchEventMax || len(p.Offsets) < 2 || len(p.Offsets) > ResearchEventSlotsMax {
		return ""
	}
	neg, pos := false, false
	for i, o := range p.Offsets {
		if o == 0 || o < -ResearchEventLimit || o > ResearchEventLimit || i > 0 && o <= p.Offsets[i-1] {
			return ""
		}
		if o < 0 {
			neg = true
		} else {
			pos = true
		}
	}
	if !neg || !pos {
		return ""
	}
	ids := map[string]bool{}
	for _, v := range p.Events {
		if !revText(v.ID) || !revText(v.Series) || ids[v.ID] || v.EventAt > ResearchEventLimit || v.EventAt <= p.FrozenAt || v.EventAt+p.Offsets[0] <= p.FrozenAt {
			return ""
		}
		ids[v.ID] = true
	}
	p.Events = append([]ResearchEventSpec(nil), p.Events...)
	sort.Slice(p.Events, func(i, j int) bool { return p.Events[i].ID < p.Events[j].ID })
	p.Cutoff = 0
	b, _ := json.Marshal(p)
	d := sha256.Sum256(append([]byte("event-window-frozen-v1\x00"), b...))
	return hex.EncodeToString(d[:])
}

// Frozen caller-declared synthetic event schedule, not evidence a real event
// occurred. Pre observations must be available by the declared event time;
// post observations by their observation time plus fixed lag. All intersecting
// inclusive windows of the same series are excluded, not selected by outcome.
// Mean is equal-weight among complete, non-overlapping event changes only.
func ResearchEventWindow(p ResearchEventPlan, marks []ResearchEventMark) (ResearchEventReport, error) {
	bad := func() (ResearchEventReport, error) {
		return ResearchEventReport{}, fmt.Errorf("invalid synthetic event window")
	}
	h := ResearchEventPlanSHA(p)
	if h == "" || len(marks) > ResearchEventMax*ResearchEventSlotsMax {
		return bad()
	}
	ev := map[string]ResearchEventSpec{}
	over := map[string]bool{}
	offset := map[int64]bool{}
	for _, o := range p.Offsets {
		offset[o] = true
	}
	for i, a := range p.Events {
		ev[a.ID] = a
		for _, b := range p.Events[:i] {
			if a.Series == b.Series && a.EventAt+p.Offsets[0] <= b.EventAt+p.Offsets[len(p.Offsets)-1] && b.EventAt+p.Offsets[0] <= a.EventAt+p.Offsets[len(p.Offsets)-1] {
				over[a.ID] = true
				over[b.ID] = true
			}
		}
	}
	type key struct {
		id string
		o  int64
	}
	by := map[key]ResearchEventMark{}
	late := map[key]bool{}
	deadline := func(v ResearchEventSpec, o int64) int64 {
		if o < 0 {
			return v.EventAt
		}
		return v.EventAt + o + p.PostLag
	}
	for _, m := range marks {
		if (!m.Known && m.AvailableAt == 0 && m.EventAt > p.Cutoff) || m.AvailableAt > p.Cutoff {
			continue
		}
		// Infer the own-decision deadline from the bounded envelope before
		// identity or economic payload. No overflow is possible after these
		// guards: timestamp <=2e12, offset magnitude <=1e12, lag <=1e12.
		if m.EventAt <= 0 || m.EventAt > 2*ResearchEventLimit || m.Offset == 0 || m.Offset < -ResearchEventLimit || m.Offset > ResearchEventLimit {
			return bad()
		}
		center := m.EventAt - m.Offset
		if center <= 0 || center > ResearchEventLimit {
			return bad()
		}
		due := m.EventAt + p.PostLag
		if m.Offset < 0 {
			due = center
		}
		if m.AvailableAt > due {
			if m.PlanSHA == h && revText(m.EventID) {
				if v, ok := ev[m.EventID]; ok && offset[m.Offset] && m.EventAt == v.EventAt+m.Offset {
					late[key{m.EventID, m.Offset}] = true
				}
			}
			continue
		}
		if !revText(m.EventID) {
			return bad()
		}
		v, ok := ev[m.EventID]
		if !ok || !offset[m.Offset] || m.EventAt != v.EventAt+m.Offset {
			return bad()
		}
		k := key{m.EventID, m.Offset}
		if m.PlanSHA != h || m.AvailableAt < m.EventAt || m.Value < -ResearchEventLimit || m.Value > ResearchEventLimit || !m.Known && m.Value != 0 {
			return bad()
		}
		if _, ok := by[k]; ok {
			return bad()
		}
		by[k] = m
	}
	out := ResearchEventReport{PlanSHA: h, Unit: p.Unit, Cutoff: p.Cutoff, ExpectedEvents: len(p.Events), Status: "UNKNOWN_NO_COMPLETE_EVENTS"}
	total := new(big.Rat)
	for _, v := range p.Events {
		q := ResearchEventEntry{ID: v.ID, Status: "UNKNOWN_INCOMPLETE", Expected: len(p.Offsets)}
		if over[v.ID] {
			q.Status = "EXCLUDED_OVERLAP"
			out.OverlapEvents++
			out.Entries = append(out.Entries, q)
			continue
		}
		var pre, post, npre, npost int64
		for _, o := range p.Offsets {
			if deadline(v, o) > p.Cutoff {
				q.NotDue++
				continue
			}
			k := key{v.ID, o}
			m, ok := by[k]
			if !ok {
				if late[k] {
					q.Late++
				} else {
					q.Missing++
				}
				continue
			}
			if !m.Known {
				q.ExplicitUnknown++
				continue
			}
			q.Known++
			if o < 0 {
				pre += m.Value
				npre++
			} else {
				post += m.Value
				npost++
			}
		}
		if q.Known == q.Expected {
			a := big.NewRat(pre, npre)
			b := big.NewRat(post, npost)
			d := new(big.Rat).Sub(b, a)
			q.ExactPreMean = a.RatString()
			q.ExactPostMean = b.RatString()
			q.ExactChange = d.RatString()
			q.Complete = true
			q.Status = "SYNTHETIC_COMPLETE"
			out.CompleteEvents++
			total.Add(total, d)
			switch d.Sign() {
			case -1:
				out.NegativeEvents++
			case 0:
				out.ZeroEvents++
			case 1:
				out.PositiveEvents++
			}
		}
		out.Entries = append(out.Entries, q)
	}
	sort.Slice(out.Entries, func(i, j int) bool { return out.Entries[i].ID < out.Entries[j].ID })
	if out.CompleteEvents > 0 {
		out.MeanKnown = true
		out.Status = "SYNTHETIC_COMPLETE_EVENTS_ONLY"
		out.ExactMeanChange = new(big.Rat).Quo(total, big.NewRat(int64(out.CompleteEvents), 1)).RatString()
	}
	return out, nil
}
