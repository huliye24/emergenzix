package strategy

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"unicode/utf8"
)

const C109Limit int64 = 1000000000000
const C109Max = 4096

type C109Plan struct {
	Scope, Unit, FixtureID                   string
	FrozenAt, StartAt, Step, Cutoff, Initial int64
	Count                                    int
}
type C109Row struct {
	PlanSHA                                                              string
	EventAt, AvailableAt                                                 int64
	Known                                                                bool
	ExternalFlow, GrossRealized, Fee, FundingDebit, Slip, UnrealizedMark int64
}
type C109Report struct {
	PlanSHA, TotalsScope                                                                                                                                                         string
	Cutoff                                                                                                                                                                       int64
	Status                                                                                                                                                                       string
	Expected, Received, Known, Missing, NotDue, Prefix                                                                                                                           int
	Complete, ActualVerified, TradingPermitted                                                                                                                                   bool
	PeakEquity, LastPrefixEquity, PeakToLast, TerminalEquity, NetFlow, RealizedNet, TerminalUnrealized, NetEconomicChange, RawCheckpointDrawdown, FlowAdjustedCheckpointDrawdown int64
}

// All atoms are declared synthetic cash units. The unrealized mark is a stock,
// not a change; external cash flows are signed, funding debit may be negative.
// Realized means net settlement ledger entries, not withdrawn or actual profit.
// Peak is a checkpoint mark, and terminal values are only defined for a full
// contiguous path. Flow-adjusted drawdown is additive cash-flow adjustment,
// not time-weighted return or intraperiod risk.
func C109Audit(p C109Plan, rows []C109Row) (C109Report, error) {
	bad := func() (C109Report, error) { return C109Report{}, fmt.Errorf("invalid synthetic equity ledger") }
	h := C109PlanSHA(p)
	if h == "" || len(rows) > C109Max {
		return bad()
	}
	out := C109Report{PlanSHA: h, Cutoff: p.Cutoff, TotalsScope: "CONTIGUOUS_PREFIX_ONLY", Status: "UNKNOWN_INCOMPLETE_PATH", Expected: p.Count, PeakEquity: p.Initial, LastPrefixEquity: p.Initial}
	by := map[int64]C109Row{}
	bounded := func(v int64) bool { return v >= -C109Limit && v <= C109Limit }
	for _, r := range rows {
		if r.AvailableAt > p.Cutoff {
			continue
		}
		if r.PlanSHA != h || r.EventAt < p.StartAt || r.EventAt > p.StartAt+int64(p.Count-1)*p.Step || (r.EventAt-p.StartAt)%p.Step != 0 || r.AvailableAt < r.EventAt {
			return bad()
		}
		if _, ok := by[r.EventAt]; ok {
			return bad()
		}
		if !bounded(r.ExternalFlow) || !bounded(r.GrossRealized) || !bounded(r.UnrealizedMark) || !bounded(r.FundingDebit) || r.Fee < 0 || !bounded(r.Fee) || r.Slip < 0 || !bounded(r.Slip) {
			return bad()
		}
		if !r.Known && (r.ExternalFlow != 0 || r.GrossRealized != 0 || r.UnrealizedMark != 0 || r.FundingDebit != 0 || r.Fee != 0 || r.Slip != 0) {
			return bad()
		}
		by[r.EventAt] = r
	}
	adjPeak := p.Initial
	for i := 0; i < p.Count; i++ {
		at := p.StartAt + int64(i)*p.Step
		if at > p.Cutoff {
			out.NotDue++
			continue
		}
		r, ok := by[at]
		if !ok {
			out.Missing++
			continue
		}
		out.Received++
		if !r.Known {
			continue
		}
		out.Known++
		if i != out.Prefix {
			continue
		}
		out.Prefix++
		out.NetFlow += r.ExternalFlow
		out.RealizedNet += r.GrossRealized - r.Fee - r.FundingDebit - r.Slip
		equity := p.Initial + out.NetFlow + out.RealizedNet + r.UnrealizedMark
		adjusted := equity - out.NetFlow
		if equity > out.PeakEquity {
			out.PeakEquity = equity
		}
		if adjusted > adjPeak {
			adjPeak = adjusted
		}
		if d := out.PeakEquity - equity; d > out.RawCheckpointDrawdown {
			out.RawCheckpointDrawdown = d
		}
		if d := adjPeak - adjusted; d > out.FlowAdjustedCheckpointDrawdown {
			out.FlowAdjustedCheckpointDrawdown = d
		}
		out.LastPrefixEquity = equity
		if i == p.Count-1 {
			out.TerminalUnrealized = r.UnrealizedMark
		}
	}
	out.PeakToLast = out.PeakEquity - out.LastPrefixEquity
	if out.Prefix == p.Count {
		out.Complete = true
		out.TotalsScope = "FULL_PATH"
		out.Status = "SYNTHETIC_COMPLETE"
		out.TerminalEquity = out.LastPrefixEquity
		out.NetEconomicChange = out.TerminalEquity - p.Initial - out.NetFlow
	}
	return out, nil
}

// PlanSHA binds the frozen synthetic ledger convention and all plan fields except
// report-only Cutoff; caller supplied hash is structural, not authenticated evidence.
func C109PlanSHA(p C109Plan) string {
	if p.Scope != "SYNTHETIC_ONLY" || p.Unit != "SYNTHETIC_CASH_ATOM" || len(p.FixtureID) < 1 || len(p.FixtureID) > 128 || !utf8.ValidString(p.FixtureID) || p.FrozenAt <= 0 || p.StartAt <= p.FrozenAt || p.Step <= 0 || p.Step > C109Limit || p.StartAt > C109Limit || p.Cutoff < p.FrozenAt || p.Count < 1 || p.Count > C109Max || p.Initial <= 0 || p.Initial > C109Limit {
		return ""
	}
	p.Cutoff = 0
	b, _ := json.Marshal(p)
	d := sha256.Sum256(append([]byte("C109-frozen-ledger-v1\x00"), b...))
	return hex.EncodeToString(d[:])
}
