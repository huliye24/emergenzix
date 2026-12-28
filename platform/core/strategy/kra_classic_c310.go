package strategy

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"sort"
)

const C310Max = 2048
const C310MaxAtoms int64 = 1000000000000

type C310Slot struct {
	ID, Category string
	StartAt      int64
}
type C310Plan struct {
	Scope, DatasetSHA, VersionSHA, LedgerSHA, RuleSHA, CashUnit string
	FrozenAt, Cutoff                                            int64
	Slots                                                       []C310Slot
}
type C310Receipt struct {
	ID, PlanSHA, SlotID, Category, SourceSHA, ArtifactSHA, Kind, CashUnit, ReceiptSHA string
	EventAt, AvailableAt                                                              int64
	AmountKnown, CostsKnown                                                           bool
	AmountAtoms, FeeAtoms, FundingDebitAtoms, SlipAtoms                               int64
}
type C310Pin struct {
	ReceiptID, ReceiptSHA, CheckerSHA string
	CheckedAt                         int64
}
type C310EntryReport struct {
	SlotID, Category, Status      string
	Known                         bool
	AmountAtoms, NetRealizedAtoms int64
}
type C310Report struct {
	PlanSHA, Status                                                                           string
	Expected, Received, Missing, Unsupported, Known                                           int
	RealizedKnown, UnrealizedKnown, GiftKnown, MarketingKnown                                 int
	RealizedExpected, UnrealizedExpected, GiftExpected, MarketingExpected                     int
	KnownRealizedNet, KnownUnrealized, KnownGift, KnownMarketing                              int64
	RealizedComplete, ActualVerified, PerformanceVerified, IndependentAlpha, TradingPermitted bool
	Entries                                                                                   []C310EntryReport
}

func c310SHA(s string) bool {
	if len(s) != 64 || s == "0000000000000000000000000000000000000000000000000000000000000000" {
		return false
	}
	b, e := hex.DecodeString(s)
	return e == nil && hex.EncodeToString(b) == s
}
func c310Hash(v any) string {
	b, _ := json.Marshal(v)
	h := sha256.Sum256(append([]byte("C310-synthetic-v1\x00"), b...))
	return hex.EncodeToString(h[:])
}
func c310Category(s string) bool {
	switch s {
	case "REALIZED_TRADE", "UNREALIZED_MARK", "TOKEN_GIFT", "MARKETING_REVENUE":
		return true
	}
	return false
}
func C310PlanSHA(p C310Plan) string {
	if p.Scope != "SYNTHETIC_EVIDENCE_ONLY" || p.CashUnit != "SYNTHETIC_CASH_ATOM" || !c310SHA(p.DatasetSHA) || !c310SHA(p.VersionSHA) || !c310SHA(p.LedgerSHA) || !c310SHA(p.RuleSHA) || p.FrozenAt <= 0 || p.Cutoff < p.FrozenAt || len(p.Slots) < 1 || len(p.Slots) > C310Max {
		return ""
	}
	seen := map[string]bool{}
	for _, v := range p.Slots {
		if !c310SHA(v.ID) || seen[v.ID] || !c310Category(v.Category) || v.StartAt <= p.FrozenAt || v.StartAt > p.Cutoff {
			return ""
		}
		seen[v.ID] = true
	}
	p.Slots = append([]C310Slot(nil), p.Slots...)
	sort.Slice(p.Slots, func(i, j int) bool { return p.Slots[i].ID < p.Slots[j].ID })
	return c310Hash(p)
}
func c310Bound(a int64) bool { return a >= -C310MaxAtoms && a <= C310MaxAtoms }
func C310ReceiptSHA(r C310Receipt) string {
	for _, h := range []string{r.ID, r.PlanSHA, r.SlotID, r.SourceSHA, r.ArtifactSHA} {
		if !c310SHA(h) {
			return ""
		}
	}
	if !c310Category(r.Category) || r.CashUnit != "SYNTHETIC_CASH_ATOM" || r.EventAt <= 0 || r.AvailableAt < r.EventAt || !c310Bound(r.AmountAtoms) || !c310Bound(r.FundingDebitAtoms) || r.FeeAtoms < 0 || !c310Bound(r.FeeAtoms) || r.SlipAtoms < 0 || !c310Bound(r.SlipAtoms) || (!r.AmountKnown && r.AmountAtoms != 0) || (!r.CostsKnown && (r.FeeAtoms != 0 || r.FundingDebitAtoms != 0 || r.SlipAtoms != 0)) {
		return ""
	}
	switch r.Kind {
	case "SYNTHETIC_SETTLEMENT", "SYNTHETIC_MARK", "SYNTHETIC_GIFT_RECEIPT", "SYNTHETIC_MARKETING_RECEIPT", "SCREENSHOT_ONLY":
	default:
		return ""
	}
	r.ReceiptSHA = ""
	return c310Hash(r)
}

// Only caller-declared synthetic bookkeeping. A screenshot is never evidence;
// independent caller pin plus category-specific receipt is required. Gross
// realized trading atoms use pre-cost convention: net = gross - nonnegative
// fee - signed funding debit (negative means credit) - nonnegative slippage.
// No return rate, risk/drawdown/left-tail or holding period can be inferred from
// this isolated evidence audit; no funds movement, valuation or trading.
func C310Audit(p C310Plan, receipts []C310Receipt, pins []C310Pin) (C310Report, error) {
	bad := func() (C310Report, error) { return C310Report{}, fmt.Errorf("INVALID synthetic return evidence") }
	h := C310PlanSHA(p)
	if h == "" || len(receipts) > C310Max || len(pins) > C310Max {
		return bad()
	}
	slots := map[string]C310Slot{}
	for _, v := range p.Slots {
		slots[v.ID] = v
	}
	pm := map[string]C310Pin{}
	for _, v := range pins {
		if v.CheckedAt > p.Cutoff {
			continue
		}
		if !c310SHA(v.ReceiptID) || !c310SHA(v.ReceiptSHA) || !c310SHA(v.CheckerSHA) || v.CheckedAt <= 0 {
			return bad()
		}
		if _, ok := pm[v.ReceiptID]; ok {
			return bad()
		}
		pm[v.ReceiptID] = v
	}
	by := map[string]C310Receipt{}
	verified := map[string]bool{}
	ids := map[string]bool{}
	artifacts := map[string]bool{}
	for _, r := range receipts {
		if r.AvailableAt > p.Cutoff {
			continue
		}
		if !c310SHA(r.ReceiptSHA) || C310ReceiptSHA(r) != r.ReceiptSHA || r.PlanSHA != h || r.CashUnit != p.CashUnit || ids[r.ID] || artifacts[r.ArtifactSHA] {
			return bad()
		}
		v, ok := slots[r.SlotID]
		if !ok || v.Category != r.Category || r.EventAt < v.StartAt {
			return bad()
		}
		if _, ok := by[v.ID]; ok {
			return bad()
		}
		by[v.ID] = r
		ids[r.ID] = true
		artifacts[r.ArtifactSHA] = true
		pin, ok := pm[r.ID]
		if ok {
			if pin.ReceiptSHA != r.ReceiptSHA || pin.CheckedAt < r.AvailableAt || pin.CheckerSHA == r.SourceSHA {
				return bad()
			}
			verified[r.ID] = true
			delete(pm, r.ID)
		}
		if r.Category != "REALIZED_TRADE" && r.CostsKnown {
			return bad()
		}
	}
	if len(pm) > 0 {
		return bad()
	}
	out := C310Report{PlanSHA: h, Status: "SYNTHETIC_ACCOUNTING_EVIDENCE_ONLY", Expected: len(p.Slots)}
	for _, v := range p.Slots {
		q := C310EntryReport{SlotID: v.ID, Category: v.Category, Status: "UNKNOWN_MISSING"}
		switch v.Category {
		case "REALIZED_TRADE":
			out.RealizedExpected++
		case "UNREALIZED_MARK":
			out.UnrealizedExpected++
		case "TOKEN_GIFT":
			out.GiftExpected++
		case "MARKETING_REVENUE":
			out.MarketingExpected++
		}
		r, ok := by[v.ID]
		if !ok {
			out.Missing++
			out.Entries = append(out.Entries, q)
			continue
		}
		out.Received++
		if !verified[r.ID] || r.Kind == "SCREENSHOT_ONLY" {
			out.Unsupported++
			q.Status = "UNSUPPORTED_SCREENSHOT_OR_UNPINNED"
			out.Entries = append(out.Entries, q)
			continue
		}
		matching := map[string]string{"REALIZED_TRADE": "SYNTHETIC_SETTLEMENT", "UNREALIZED_MARK": "SYNTHETIC_MARK", "TOKEN_GIFT": "SYNTHETIC_GIFT_RECEIPT", "MARKETING_REVENUE": "SYNTHETIC_MARKETING_RECEIPT"}
		if r.Kind != matching[v.Category] {
			out.Unsupported++
			q.Status = "UNSUPPORTED_WRONG_RECEIPT_KIND"
			out.Entries = append(out.Entries, q)
			continue
		}
		if !r.AmountKnown || (v.Category == "REALIZED_TRADE" && !r.CostsKnown) {
			q.Status = "UNKNOWN_INCOMPLETE_AMOUNT_OR_COST"
			out.Entries = append(out.Entries, q)
			continue
		}
		q.Known = true
		q.AmountAtoms = r.AmountAtoms
		q.Status = "CALLER_PINNED_SYNTHETIC_EVIDENCE"
		out.Known++
		switch v.Category {
		case "REALIZED_TRADE":
			q.NetRealizedAtoms = r.AmountAtoms - r.FeeAtoms - r.FundingDebitAtoms - r.SlipAtoms
			out.KnownRealizedNet += q.NetRealizedAtoms
			out.RealizedKnown++
		case "UNREALIZED_MARK":
			out.KnownUnrealized += r.AmountAtoms
			out.UnrealizedKnown++
		case "TOKEN_GIFT":
			out.KnownGift += r.AmountAtoms
			out.GiftKnown++
		case "MARKETING_REVENUE":
			out.KnownMarketing += r.AmountAtoms
			out.MarketingKnown++
		}
		out.Entries = append(out.Entries, q)
	}
	// All per-row values are bounded 1e12; at most 2048 rows and 4 terms = 8.192e15 < int64.
	out.RealizedComplete = out.RealizedExpected > 0 && out.RealizedKnown == out.RealizedExpected
	sort.Slice(out.Entries, func(i, j int) bool { return out.Entries[i].SlotID < out.Entries[j].SlotID })
	return out, nil
}
