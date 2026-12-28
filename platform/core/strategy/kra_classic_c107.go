package strategy

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"unicode/utf8"
)

const C107Limit int64 = 1000000000000
const C107Max = 4096

type C107Plan struct {
	Scope, Unit, FixtureID                   string
	FrozenAt, StartAt, Step, Cutoff, Initial int64
	Count                                    int
}
type C107Row struct {
	PlanSHA                                                  string
	EventAt, AvailableAt                                     int64
	Known                                                    bool
	GrossRealized, Fee, FundingDebit, Slip, WithdrawalMarker int64
}
type C107Checkpoint struct{ EventAt, NetSettlement, RetainedMargin, IsolatedMargin, ProtectedPool, WithdrawalMarker int64 }
type C107Report struct {
	PlanSHA, TotalsScope                                                                                                                                   string
	Cutoff                                                                                                                                                 int64
	Status                                                                                                                                                 string
	Expected, Received, Known, Missing, NotDue, PairedPrefix, WithdrawalMarkers                                                                            int
	Complete, RetainedExhausted, IsolatedExhausted, ActualVerified, TradingPermitted                                                                       bool
	RetainedMargin, IsolatedMargin, ProtectedPool, RetainedTotal, IsolatedTotal, NetSettled, RetainedMarginDrawdown, IsolatedMarginDrawdown, TotalDrawdown int64
	Checkpoints                                                                                                                                            []C107Checkpoint
}

// A matched accounting experiment, not portfolio sizing or an order simulator.
// The same exogenous synthetic settlement is posted to both arms. Positive net
// settlement is credited to the protected pool in the isolation arm, negative
// settlement debits its margin. A withdrawal marker is a ledger observation,
// never a transfer or an additional gain. Stop the paired prefix at first
// nonpositive margin; later counterfactual settlements are not presumed possible.
func C107Compare(p C107Plan, rows []C107Row) (C107Report, error) {
	bad := func() (C107Report, error) { return C107Report{}, fmt.Errorf("invalid synthetic isolation ledger") }
	h := C107PlanSHA(p)
	if h == "" || len(rows) > C107Max {
		return bad()
	}
	out := C107Report{PlanSHA: h, Cutoff: p.Cutoff, TotalsScope: "CONTIGUOUS_PREFIX_ONLY", Status: "UNKNOWN_INCOMPLETE_PAIRED_PATH", Expected: p.Count, RetainedMargin: p.Initial, IsolatedMargin: p.Initial}
	by := map[int64]C107Row{}
	bound := func(a int64) bool { return a >= -C107Limit && a <= C107Limit }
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
		if !bound(r.GrossRealized) || !bound(r.FundingDebit) || r.Fee < 0 || !bound(r.Fee) || r.Slip < 0 || !bound(r.Slip) || r.WithdrawalMarker < 0 || !bound(r.WithdrawalMarker) {
			return bad()
		}
		if !r.Known && (r.GrossRealized != 0 || r.FundingDebit != 0 || r.Fee != 0 || r.Slip != 0 || r.WithdrawalMarker != 0) {
			return bad()
		}
		by[r.EventAt] = r
	}
	peakR, peakI := p.Initial, p.Initial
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
		if i != out.PairedPrefix || out.RetainedExhausted || out.IsolatedExhausted {
			continue
		}
		net := r.GrossRealized - r.Fee - r.FundingDebit - r.Slip
		out.NetSettled += net
		out.PairedPrefix++
		out.RetainedMargin += net
		if net > 0 {
			out.ProtectedPool += net
		} else {
			out.IsolatedMargin += net
		}
		if r.WithdrawalMarker > 0 {
			out.WithdrawalMarkers++
		}
		out.Checkpoints = append(out.Checkpoints, C107Checkpoint{at, net, out.RetainedMargin, out.IsolatedMargin, out.ProtectedPool, r.WithdrawalMarker})
		if out.RetainedMargin > peakR {
			peakR = out.RetainedMargin
		}
		if out.IsolatedMargin > peakI {
			peakI = out.IsolatedMargin
		}
		if d := peakR - out.RetainedMargin; d > out.RetainedMarginDrawdown {
			out.RetainedMarginDrawdown = d
		}
		if d := peakI - out.IsolatedMargin; d > out.IsolatedMarginDrawdown {
			out.IsolatedMarginDrawdown = d
		}
		out.RetainedExhausted = out.RetainedMargin <= 0
		out.IsolatedExhausted = out.IsolatedMargin <= 0
	}
	out.RetainedTotal = out.RetainedMargin
	out.IsolatedTotal = out.IsolatedMargin + out.ProtectedPool
	out.TotalDrawdown = out.RetainedMarginDrawdown
	if out.RetainedExhausted || out.IsolatedExhausted {
		out.Status = "SYNTHETIC_MARGIN_EXHAUSTION"
	}
	if out.PairedPrefix == p.Count {
		out.Complete = true
		out.TotalsScope = "FULL_PATH"
		if !out.RetainedExhausted && !out.IsolatedExhausted {
			out.Status = "SYNTHETIC_COMPLETE"
		}
	}
	return out, nil
}

// PlanSHA binds the frozen synthetic ledger convention and all plan fields except
// report-only Cutoff; caller supplied hash is structural, not authenticated evidence.
func C107PlanSHA(p C107Plan) string {
	if p.Scope != "SYNTHETIC_ONLY" || p.Unit != "SYNTHETIC_CASH_ATOM" || len(p.FixtureID) < 1 || len(p.FixtureID) > 128 || !utf8.ValidString(p.FixtureID) || p.FrozenAt <= 0 || p.StartAt <= p.FrozenAt || p.StartAt > C107Limit || p.Step <= 0 || p.Step > C107Limit || p.Cutoff < p.FrozenAt || p.Initial <= 0 || p.Initial > C107Limit || p.Count < 1 || p.Count > C107Max {
		return ""
	}
	p.Cutoff = 0
	b, _ := json.Marshal(p)
	d := sha256.Sum256(append([]byte("C107-frozen-ledger-v1\x00"), b...))
	return hex.EncodeToString(d[:])
}
