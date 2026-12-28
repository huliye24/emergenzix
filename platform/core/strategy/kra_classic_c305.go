package strategy

import (
	"errors"
	"strings"
	"unicode/utf8"
)

const C305MaxWindows = 1024
const C305MaxLots int64 = 1000000000000

type C305Identity struct{ Scope, Dataset, Version, Instrument, Venue, TapeSource, AuditSource, DepthSource, QuantityUnit, TimeUnit string }
type C305Window struct {
	ID         string
	Start, End int64
}
type C305Plan struct {
	Identity         C305Identity
	FrozenAt, Cutoff int64
	Windows          []C305Window
}
type C305Tape struct {
	Identity                              C305Identity
	WindowID, ReceiptID                   string
	Start, End, AvailableAt, ReportedLots int64
}
type C305Assessment struct {
	Identity                                                         C305Identity
	WindowID, ReceiptID, TapeReceiptID                               string
	Start, End, AvailableAt, CorroboratedLots, SuspectedCircularLots int64
}
type C305Depth struct {
	Identity                       C305Identity
	WindowID, ReceiptID            string
	At, AvailableAt, DisplayedLots int64
}
type C305Row struct {
	ID, Status, DepthStatus, RealLiquidityStatus                                           string
	TapeKnown, AssessmentKnown, DepthKnown                                                 bool
	ReportedLots, CorroboratedLots, SuspectedCircularLots, UnclassifiedLots, DisplayedLots int64
}
type C305Report struct {
	Identity                                                                                                          C305Identity
	Status, ActualSecurityStatus, ActualLiquidityStatus                                                               string
	Expected, Due, NotDue, TapeKnown, AssessmentKnown, DepthKnown, Incomplete, Suspected, CorroboratedOnly, EmptyTape int
	ObservedReportedLots, ObservedCorroboratedLots, ObservedSuspectedLots, ObservedUnclassifiedLots                   int64
	Rows                                                                                                              []C305Row
	ActualVerified, TradingPermitted                                                                                  bool
}

func c305ID(s string) bool {
	return len(s) > 0 && len(s) <= 128 && utf8.ValidString(s) && strings.TrimSpace(s) == s && !strings.ContainsAny(s, "\x00\r\n\t")
}
func c305Lots(n int64) bool { return n >= 0 && n <= C305MaxLots }

// Defensive aggregate evidence census only. Caller supplies synthetic tape,
// independent audit classifications and displayed depth receipts; no trade,
// graph, wallet, person or market manipulation inference is performed.
// Suspicion is not proof; corroborated turnover is not realizable liquidity,
// and absence of suspicion never certifies a market. No thresholds,
// execution, real security claims, actual strategy or external access.
func C305Audit(p C305Plan, tapes []C305Tape, assessments []C305Assessment, depths []C305Depth) (C305Report, error) {
	bad := func() (C305Report, error) {
		return C305Report{}, errors.New("invalid C305 defensive synthetic evidence")
	}
	id := p.Identity
	if id.Scope != "SYNTHETIC_DEFENSIVE" || id.QuantityUnit != "BASE_LOTS" || id.TimeUnit != "UTC-ms" || !c305ID(id.Dataset) || !c305ID(id.Version) || !c305ID(id.Instrument) || !c305ID(id.Venue) || !c305ID(id.TapeSource) || !c305ID(id.AuditSource) || !c305ID(id.DepthSource) || id.TapeSource == id.AuditSource || id.TapeSource == id.DepthSource || id.AuditSource == id.DepthSource || p.FrozenAt <= 0 || p.Cutoff < p.FrozenAt || len(p.Windows) < 1 || len(p.Windows) > C305MaxWindows || len(tapes) > 2*C305MaxWindows || len(assessments) > 2*C305MaxWindows || len(depths) > 2*C305MaxWindows {
		return bad()
	}
	expected := map[string]C305Window{}
	prev := p.FrozenAt
	for _, w := range p.Windows {
		if !c305ID(w.ID) || w.Start < prev || w.Start <= p.FrozenAt || w.End <= w.Start {
			return bad()
		}
		if _, ok := expected[w.ID]; ok {
			return bad()
		}
		expected[w.ID] = w
		prev = w.End
	}
	tape := map[string]C305Tape{}
	audit := map[string]C305Assessment{}
	depth := map[string]C305Depth{}
	receipts := map[string]bool{}
	for _, x := range tapes {
		if x.AvailableAt > p.Cutoff {
			continue
		}
		if !c305ID(x.WindowID) || !c305ID(x.ReceiptID) {
			return bad()
		}
		w, ok := expected[x.WindowID]
		if !ok || x.Identity != id || w.End > p.Cutoff || x.Start != w.Start || x.End != w.End || x.AvailableAt < x.End || !c305Lots(x.ReportedLots) || receipts[x.ReceiptID] {
			return bad()
		}
		if _, ok := tape[x.WindowID]; ok {
			return bad()
		}
		receipts[x.ReceiptID] = true
		tape[x.WindowID] = x
	}
	for _, x := range assessments {
		if x.AvailableAt > p.Cutoff {
			continue
		}
		if !c305ID(x.WindowID) || !c305ID(x.ReceiptID) || !c305ID(x.TapeReceiptID) {
			return bad()
		}
		w, ok := expected[x.WindowID]
		if !ok || x.Identity != id || w.End > p.Cutoff || x.Start != w.Start || x.End != w.End || x.AvailableAt < x.End || !c305Lots(x.CorroboratedLots) || !c305Lots(x.SuspectedCircularLots) || receipts[x.ReceiptID] || x.TapeReceiptID == x.ReceiptID {
			return bad()
		}
		if _, ok := audit[x.WindowID]; ok {
			return bad()
		}
		if t, ok := tape[x.WindowID]; ok && (x.TapeReceiptID != t.ReceiptID || x.AvailableAt < t.AvailableAt || x.CorroboratedLots > t.ReportedLots || x.SuspectedCircularLots > t.ReportedLots-x.CorroboratedLots) {
			return bad()
		}
		receipts[x.ReceiptID] = true
		audit[x.WindowID] = x
	}
	for _, x := range depths {
		if x.AvailableAt > p.Cutoff {
			continue
		}
		if !c305ID(x.WindowID) || !c305ID(x.ReceiptID) {
			return bad()
		}
		w, ok := expected[x.WindowID]
		if !ok || x.Identity != id || w.End > p.Cutoff || x.At != w.End || x.AvailableAt < x.At || !c305Lots(x.DisplayedLots) || receipts[x.ReceiptID] {
			return bad()
		}
		if _, ok := depth[x.WindowID]; ok {
			return bad()
		}
		receipts[x.ReceiptID] = true
		depth[x.WindowID] = x
	}
	out := C305Report{Identity: id, Status: "UNKNOWN_OR_INCOMPLETE_DEFENSIVE_EVIDENCE", ActualSecurityStatus: "UNKNOWN_NO_ACTUAL_MARKET_AUTHENTICATION", ActualLiquidityStatus: "UNKNOWN_NO_ACTUAL_EXECUTABLE_LIQUIDITY", Expected: len(p.Windows)}
	for _, w := range p.Windows {
		r := C305Row{ID: w.ID, Status: "NOT_DUE", DepthStatus: "UNKNOWN", RealLiquidityStatus: "UNKNOWN"}
		if w.End > p.Cutoff {
			out.NotDue++
			out.Rows = append(out.Rows, r)
			continue
		}
		out.Due++
		t, tk := tape[w.ID]
		a, ak := audit[w.ID]
		d, dk := depth[w.ID]
		r.Status = "UNKNOWN_INCOMPLETE"
		if tk {
			r.TapeKnown = true
			out.TapeKnown++
			r.ReportedLots = t.ReportedLots
			out.ObservedReportedLots += t.ReportedLots
		}
		if dk {
			r.DepthKnown = true
			out.DepthKnown++
			r.DisplayedLots = d.DisplayedLots
			r.DepthStatus = "CALLER_DISPLAYED_DEPTH_ONLY"
		}
		if tk && ak {
			r.AssessmentKnown = true
			out.AssessmentKnown++
			r.CorroboratedLots = a.CorroboratedLots
			r.SuspectedCircularLots = a.SuspectedCircularLots
			r.UnclassifiedLots = t.ReportedLots - a.CorroboratedLots - a.SuspectedCircularLots
			out.ObservedCorroboratedLots += r.CorroboratedLots
			out.ObservedSuspectedLots += r.SuspectedCircularLots
			out.ObservedUnclassifiedLots += r.UnclassifiedLots
			switch {
			case r.SuspectedCircularLots > 0:
				r.Status = "CALLER_SUSPECTED_CIRCULAR_EVIDENCE_NOT_PROOF"
				out.Suspected++
			case r.ReportedLots == 0:
				r.Status = "EMPTY_REPORTED_TAPE"
				out.EmptyTape++
			case r.UnclassifiedLots == 0:
				r.Status = "CORROBORATED_TURNOVER_ONLY_NOT_LIQUIDITY"
				out.CorroboratedOnly++
			}
		} else if tk {
			r.UnclassifiedLots = t.ReportedLots
			out.ObservedUnclassifiedLots += t.ReportedLots
		}
		if !tk || !ak || !dk || r.UnclassifiedLots > 0 {
			out.Incomplete++
		}
		out.Rows = append(out.Rows, r)
	}
	if out.Incomplete == 0 && out.NotDue == 0 {
		out.Status = "COMPLETE_SYNTHETIC_EVIDENCE_CENSUS_ONLY"
	}
	return out, nil
}
