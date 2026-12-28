package strategy

import (
	"errors"
	"strings"
)

const c211MaxPairs = 1024
const c211MaxOffsets = 64
const c211MaxOffset int64 = 30 * 24 * 60 * 60 * 1000
const c211MaxIV int64 = 1000000
const c211MaxTenor int64 = 3650 * 24 * 60 * 60 * 1000
const c211MaxTime int64 = 253402300799999

type C211Identity struct {
	DatasetVersion, Partition, Underlying, Venue, QuoteSource, OptionType, StrikeUnit, EventSource, EventVersion, MatchRuleID string
	StrikeTicks                                                                                                               int64
}
type C211Window struct {
	ID, EventRef       string
	AnchorAt, ExpiryAt int64
}
type C211PairPlan struct {
	ID             string
	Event, Control C211Window
}
type C211Plan struct {
	Identity                            C211Identity
	FrozenAt, Cutoff, HighIVThresholdBP int64
	Offsets                             []int64
	Pairs                               []C211PairPlan
}
type C211EventReceipt struct {
	Identity           C211Identity
	Window             C211Window
	Status, EvidenceID string
	AvailableAt        int64
} // EVENT_CONFIRMED, NO_EVENT_CONFIRMED only
type C211Mark struct {
	Identity              C211Identity
	Window                C211Window
	At, AvailableAt, IVBP int64
	Known                 bool
}
type C211WindowResult struct {
	Window                                                        C211Window
	EventReceiptKnown, Complete, HighIVKnown, HighIV              bool
	ExpectedPre, ExpectedPost, ValidPre, ValidPost, Missing, Late int
	PreIVSumBP, PostIVSumBP                                       int64 // available subset only
	DeltaNumeratorBP, DeltaDenominator                            int64 // exact post mean minus pre mean, complete only
	KnownAt, HighIVKnownAt                                        int64
}
type C211PairResult struct {
	ID                                           string
	Event, Control                               C211WindowResult
	Matched                                      bool
	DifferenceNumeratorBP, DifferenceDenominator int64 // paired event minus control delta, exact
}
type C211Report struct {
	Identity                                                                               C211Identity
	Scope, EconomicStatus                                                                  string
	FrozenAt, Cutoff, HighIVThresholdBP                                                    int64
	ExpectedPairs, MatchedPairs, UnknownPairs, HighIVEventPairs, HighIVUnknownMatchedPairs int
	Complete                                                                               bool
	MatchedDifferenceNumeratorBP, MatchedDifferenceDenominator                             int64 // arithmetic mean of matched pairs; UNKNOWN if none, not full-cohort unless Complete
	Pairs                                                                                  []C211PairResult
}

func c211ID(s string) bool  { return len(s) > 0 && len(s) <= 128 && strings.TrimSpace(s) == s }
func c211Time(t int64) bool { return t > 0 && t <= c211MaxTime }

type c211Key struct {
	ID string
	At int64
}

// C211EventStudy compares a frozen, caller-matched event and no-event
// control using synthetic option IV on identical relative windows and
// maturity horizons. It never discovers events from future volatility,
// assumes an option fill, or reports PnL. Exact integer sums preserve
// direction without floating cancellation. Actual source verification,
// matched-control validity and independent OOS remain external.
func C211EventStudy(p C211Plan, receipts []C211EventReceipt, marks []C211Mark) (C211Report, error) {
	fail := func() (C211Report, error) { return C211Report{}, errors.New("invalid frozen C211 event study") }
	id := p.Identity
	for _, s := range []string{id.DatasetVersion, id.Underlying, id.Venue, id.QuoteSource, id.StrikeUnit, id.EventSource, id.EventVersion, id.MatchRuleID} {
		if !c211ID(s) {
			return fail()
		}
	}
	if (id.Partition != "SYNTHETIC" && id.Partition != "OFFLINE_DEVELOPMENT") || (id.OptionType != "CALL" && id.OptionType != "PUT") || id.StrikeTicks <= 0 || id.StrikeTicks > 1000000000000 || !c211Time(p.FrozenAt) || !c211Time(p.Cutoff) || p.Cutoff < p.FrozenAt || p.HighIVThresholdBP < 0 || p.HighIVThresholdBP > c211MaxIV || len(p.Pairs) == 0 || len(p.Pairs) > c211MaxPairs || len(p.Offsets) < 2 || len(p.Offsets) > c211MaxOffsets || len(receipts) > 2*len(p.Pairs) || len(marks) > 2*len(p.Pairs)*len(p.Offsets) {
		return fail()
	}
	pre, post := 0, 0
	for i, o := range p.Offsets {
		if o == 0 || o < -c211MaxOffset || o > c211MaxOffset || i > 0 && o <= p.Offsets[i-1] {
			return fail()
		}
		if o < 0 {
			pre++
		} else {
			post++
		}
	}
	if pre == 0 || post == 0 {
		return fail()
	}
	windows := map[string]C211Window{}
	roles := map[string]string{}
	pairs := map[string]bool{}
	refs := map[string]bool{}
	expected := map[c211Key]bool{}
	// Complete nonoverlapping windows across the common underlying prevent
	// double-counted observations as separate independent opportunities.
	type c211Span struct{ start, end int64 }
	var spans []c211Span
	for _, pair := range p.Pairs {
		if !c211ID(pair.ID) || pairs[pair.ID] {
			return fail()
		}
		pairs[pair.ID] = true
		for i, w := range []C211Window{pair.Event, pair.Control} {
			if !c211ID(w.ID) || !c211ID(w.EventRef) || refs[w.EventRef] || !c211Time(w.AnchorAt) || !c211Time(w.ExpiryAt) || w.ExpiryAt <= w.AnchorAt || w.ExpiryAt-w.AnchorAt > c211MaxTenor {
				return fail()
			}
			if _, ok := windows[w.ID]; ok {
				return fail()
			}
			start, end := w.AnchorAt+p.Offsets[0], w.AnchorAt+p.Offsets[len(p.Offsets)-1]
			if !c211Time(start) || !c211Time(end) || start <= p.FrozenAt || end >= w.ExpiryAt {
				return fail()
			}
			for _, s := range spans {
				if start <= s.end && s.start <= end {
					return fail()
				}
			}
			spans = append(spans, c211Span{start, end})
			windows[w.ID] = w
			refs[w.EventRef] = true
			if i == 0 {
				roles[w.ID] = "EVENT_CONFIRMED"
			} else {
				roles[w.ID] = "NO_EVENT_CONFIRMED"
			}
			for _, o := range p.Offsets {
				expected[c211Key{w.ID, w.AnchorAt + o}] = true
			}
		}
		if pair.Event.ExpiryAt-pair.Event.AnchorAt != pair.Control.ExpiryAt-pair.Control.AnchorAt {
			return fail()
		}
	}
	byReceipt := map[string]C211EventReceipt{}
	receiptIDs := map[string]bool{}
	for _, v := range receipts {
		w, ok := windows[v.Window.ID]
		if !ok || v.Identity != id || v.Window != w || v.Status != roles[w.ID] || !c211ID(v.EvidenceID) || receiptIDs[v.EvidenceID] || !c211Time(v.AvailableAt) || v.AvailableAt < w.AnchorAt {
			return fail()
		}
		if v.Status == "NO_EVENT_CONFIRMED" && v.AvailableAt < w.AnchorAt+p.Offsets[len(p.Offsets)-1] {
			return fail()
		}
		if _, ok := byReceipt[w.ID]; ok {
			return fail()
		}
		byReceipt[w.ID] = v
		receiptIDs[v.EvidenceID] = true
	}
	byMark := map[c211Key]C211Mark{}
	for _, m := range marks {
		w, ok := windows[m.Window.ID]
		k := c211Key{m.Window.ID, m.At}
		if !ok || m.Identity != id || m.Window != w || !expected[k] {
			return fail()
		}
		if _, ok := byMark[k]; ok {
			return fail()
		}
		if m.Known {
			if m.IVBP < 0 || m.IVBP > c211MaxIV || !c211Time(m.AvailableAt) || m.AvailableAt < m.At {
				return fail()
			}
		} else if m.IVBP != 0 || m.AvailableAt != 0 {
			return fail()
		}
		byMark[k] = m
	}
	evaluate := func(w C211Window) C211WindowResult {
		r := C211WindowResult{Window: w, ExpectedPre: pre, ExpectedPost: post}
		knownAt, preKnownAt := int64(0), int64(0)
		if v, ok := byReceipt[w.ID]; ok && v.AvailableAt <= p.Cutoff {
			r.EventReceiptKnown = true
			knownAt = v.AvailableAt
		}
		for _, o := range p.Offsets {
			m, ok := byMark[c211Key{w.ID, w.AnchorAt + o}]
			if !ok || !m.Known {
				r.Missing++
				continue
			}
			if m.AvailableAt > p.Cutoff {
				r.Late++
				continue
			}
			if m.AvailableAt > knownAt {
				knownAt = m.AvailableAt
			}
			if o < 0 {
				r.ValidPre++
				r.PreIVSumBP += m.IVBP
				if m.AvailableAt > preKnownAt {
					preKnownAt = m.AvailableAt
				}
			} else {
				r.ValidPost++
				r.PostIVSumBP += m.IVBP
			}
		}
		if r.ValidPre == pre && preKnownAt <= w.AnchorAt {
			r.HighIVKnown = true
			r.HighIVKnownAt = preKnownAt
			r.HighIV = r.PreIVSumBP >= p.HighIVThresholdBP*int64(pre)
		}
		if r.EventReceiptKnown && r.ValidPre == pre && r.ValidPost == post {
			r.Complete = true
			r.KnownAt = knownAt
			r.DeltaNumeratorBP = r.PostIVSumBP*int64(pre) - r.PreIVSumBP*int64(post)
			r.DeltaDenominator = int64(pre * post)
		}
		return r
	}
	out := C211Report{Identity: id, Scope: "SYNTHETIC_MATCHED_IV_EVENT_DIAGNOSTIC_NOT_CAUSAL_OR_ALPHA", EconomicStatus: "UNKNOWN_NO_EXECUTION_OR_PAYOFF_RECEIPTS", FrozenAt: p.FrozenAt, Cutoff: p.Cutoff, HighIVThresholdBP: p.HighIVThresholdBP, ExpectedPairs: len(p.Pairs)}
	for _, pair := range p.Pairs {
		v := C211PairResult{ID: pair.ID, Event: evaluate(pair.Event), Control: evaluate(pair.Control)}
		if v.Event.Complete && v.Control.Complete {
			v.Matched = true
			v.DifferenceNumeratorBP = v.Event.DeltaNumeratorBP - v.Control.DeltaNumeratorBP
			v.DifferenceDenominator = v.Event.DeltaDenominator
			out.MatchedPairs++
			out.MatchedDifferenceNumeratorBP += v.DifferenceNumeratorBP
			if !v.Event.HighIVKnown {
				out.HighIVUnknownMatchedPairs++
			} else if v.Event.HighIV {
				out.HighIVEventPairs++
			}
		} else {
			out.UnknownPairs++
		}
		out.Pairs = append(out.Pairs, v)
	}
	out.Complete = out.UnknownPairs == 0
	if out.MatchedPairs > 0 {
		out.MatchedDifferenceDenominator = int64(pre * post * out.MatchedPairs)
	}
	return out, nil
}
