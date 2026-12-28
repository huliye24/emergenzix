package strategy

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"sort"
)

const C312MaxAssets = 128
const C312MaxSignals = 11

type C312Asset struct {
	ID         string
	DecisionAt int64
}
type C312SignalSpec struct{ Kind, SourceSHA, RuleSHA string }
type C312Plan struct {
	Scope, DatasetSHA, VersionSHA, Policy, ReferenceSourceSHA string
	FrozenAt, AuditCutoff                                     int64
	Assets                                                    []C312Asset
	Signals                                                   []C312SignalSpec
}
type C312Signal struct {
	ID, PlanSHA, AssetID, Kind, SourceSHA, RuleSHA, ArtifactSHA, Verdict, ReceiptSHA string
	EventAt, AvailableAt                                                             int64
}
type C312Pin struct {
	AssetID, ReceiptID, ReceiptSHA, CheckerSHA string
	CheckedAt                                  int64
}
type C312Reference struct {
	ID, PlanSHA, AssetID, SourceSHA, ArtifactSHA, ReceiptSHA string
	ObservedAt, AvailableAt                                  int64
	Known, Risky                                             bool
}
type C312AssetReport struct {
	ID, Decision                      string
	Expected, Known, Unknown, Flagged int
	FlagKinds                         []string
	ReferenceKnown, ReferenceRisky    bool
}
type C312Report struct {
	PlanSHA, Status                                                                          string
	ExpectedAssets, Excluded, ManualReview, ReferenceKnown, ReferenceUnknown, TP, FP, FN, TN int
	Assets                                                                                   []C312AssetReport
	ActualVerified, CandidatePoolMutated, IndependentAlpha, TradingPermitted                 bool
}

func c312SHA(s string) bool {
	if len(s) != 64 || s == "0000000000000000000000000000000000000000000000000000000000000000" {
		return false
	}
	b, e := hex.DecodeString(s)
	return e == nil && hex.EncodeToString(b) == s
}
func c312Hash(v any) string {
	b, _ := json.Marshal(v)
	h := sha256.Sum256(append([]byte("C312-synthetic-v1\x00"), b...))
	return hex.EncodeToString(h[:])
}
func C312Kinds() []string {
	return []string{"C301_CONCENTRATION", "C302_ASSOCIATION_EVIDENCE", "C303_PROMOTION_EVENT", "C304_SYNCHRONY", "C305_CIRCULAR_TURNOVER", "C306_DEPTH_GAP", "C307_DEPTH_COLLAPSE", "C308_CONTRACT_AUTHORITY", "C309_SOCIAL_AUTHENTICITY", "C310_RETURN_AUTHENTICITY", "C311_EXTREME_COLLAPSE"}
}
func C312PlanSHA(p C312Plan) string {
	if p.Scope != "SYNTHETIC_DEFENSIVE_ONLY" || p.Policy != "ANY_PINNED_FLAG_EXCLUDE_ELSE_MANUAL_REVIEW" || !c312SHA(p.DatasetSHA) || !c312SHA(p.VersionSHA) || !c312SHA(p.ReferenceSourceSHA) || p.FrozenAt <= 0 || p.AuditCutoff < p.FrozenAt || len(p.Assets) < 1 || len(p.Assets) > C312MaxAssets || len(p.Signals) != C312MaxSignals {
		return ""
	}
	names := map[string]bool{}
	for _, k := range C312Kinds() {
		names[k] = true
	}
	seen := map[string]bool{}
	for _, x := range p.Signals {
		if len(x.Kind) > 64 || !names[x.Kind] || seen[x.Kind] || !c312SHA(x.SourceSHA) || !c312SHA(x.RuleSHA) || x.SourceSHA == p.ReferenceSourceSHA {
			return ""
		}
		seen[x.Kind] = true
	}
	seen = map[string]bool{}
	for _, x := range p.Assets {
		if !c312SHA(x.ID) || seen[x.ID] || x.DecisionAt <= p.FrozenAt || x.DecisionAt > p.AuditCutoff {
			return ""
		}
		seen[x.ID] = true
	}
	p.Assets = append([]C312Asset(nil), p.Assets...)
	p.Signals = append([]C312SignalSpec(nil), p.Signals...)
	sort.Slice(p.Assets, func(i, j int) bool { return p.Assets[i].ID < p.Assets[j].ID })
	sort.Slice(p.Signals, func(i, j int) bool { return p.Signals[i].Kind < p.Signals[j].Kind })
	return c312Hash(p)
}
func C312SignalSHA(x C312Signal) string {
	for _, h := range []string{x.ID, x.PlanSHA, x.AssetID, x.SourceSHA, x.RuleSHA, x.ArtifactSHA} {
		if !c312SHA(h) {
			return ""
		}
	}
	if len(x.Kind) > 64 || x.EventAt <= 0 || x.AvailableAt < x.EventAt || (x.Verdict != "FLAG" && x.Verdict != "NO_FLAG" && x.Verdict != "UNKNOWN") {
		return ""
	}
	x.ReceiptSHA = ""
	return c312Hash(x)
}
func C312ReferenceSHA(x C312Reference) string {
	for _, h := range []string{x.ID, x.PlanSHA, x.AssetID, x.SourceSHA, x.ArtifactSHA} {
		if !c312SHA(h) {
			return ""
		}
	}
	if x.ObservedAt <= 0 || x.AvailableAt < x.ObservedAt || (!x.Known && x.Risky) {
		return ""
	}
	x.ReceiptSHA = ""
	return c312Hash(x)
}

// Pure defensive metadata gate, no actual asset admission, exclusion or risk
// configuration. Caller-pinned signal flags cause a synthetic exclude decision;
// missing/no flags always require manual review, never admit. Oracle labels
// are retrospective synthetic fixtures, used only for exclusion confusion
// counts. FN means manual review on risky fixture, NOT actual unsafe admission.
func C312Audit(p C312Plan, signals []C312Signal, pins []C312Pin, refs []C312Reference) (C312Report, error) {
	bad := func() (C312Report, error) { return C312Report{}, fmt.Errorf("INVALID synthetic defensive evidence") }
	h := C312PlanSHA(p)
	if h == "" || len(signals) > 2*C312MaxAssets*C312MaxSignals || len(pins) > 2*C312MaxAssets*C312MaxSignals || len(refs) > 2*C312MaxAssets {
		return bad()
	}
	assets := map[string]C312Asset{}
	specs := map[string]C312SignalSpec{}
	var latestDecision int64
	for _, x := range p.Assets {
		assets[x.ID] = x
		if x.DecisionAt > latestDecision {
			latestDecision = x.DecisionAt
		}
	}
	for _, x := range p.Signals {
		specs[x.Kind] = x
	}
	pm := map[string]C312Pin{}
	for _, x := range pins {
		if x.CheckedAt > latestDecision {
			continue
		}
		if !c312SHA(x.AssetID) {
			return bad()
		}
		a, ok := assets[x.AssetID]
		if !ok {
			return bad()
		}
		if x.CheckedAt > a.DecisionAt {
			continue
		}
		if !c312SHA(x.ReceiptID) || !c312SHA(x.ReceiptSHA) || !c312SHA(x.CheckerSHA) || x.CheckedAt <= 0 {
			return bad()
		}
		if _, ok := pm[x.ReceiptID]; ok {
			return bad()
		}
		pm[x.ReceiptID] = x
	}
	type key struct{ asset, kind string }
	seen := map[string]bool{}
	artifacts := map[string]bool{}
	by := map[key]string{}
	for _, x := range signals {
		if x.AvailableAt > latestDecision {
			continue
		}
		if !c312SHA(x.AssetID) {
			return bad()
		}
		a, ok := assets[x.AssetID]
		if !ok {
			return bad()
		}
		if x.AvailableAt > a.DecisionAt {
			continue
		}
		if !c312SHA(x.ReceiptSHA) || C312SignalSHA(x) != x.ReceiptSHA || x.PlanSHA != h || seen[x.ID] || artifacts[x.ArtifactSHA] || x.EventAt <= p.FrozenAt {
			return bad()
		}
		sp, ok := specs[x.Kind]
		if !ok || x.SourceSHA != sp.SourceSHA || x.RuleSHA != sp.RuleSHA {
			return bad()
		}
		k := key{x.AssetID, x.Kind}
		if _, ok := by[k]; ok {
			return bad()
		}
		seen[x.ID] = true
		artifacts[x.ArtifactSHA] = true
		pin, ok := pm[x.ID]
		verdict := "UNKNOWN"
		if ok {
			delete(pm, x.ID)
			if pin.CheckedAt <= a.DecisionAt {
				if pin.AssetID != x.AssetID || pin.ReceiptSHA != x.ReceiptSHA || pin.CheckedAt < x.AvailableAt || pin.CheckerSHA == x.SourceSHA || pin.CheckerSHA == p.ReferenceSourceSHA {
					return bad()
				}
				verdict = x.Verdict
			}
		}
		by[k] = verdict
	}
	// Unmatched pins may refer to later unavailable signal receipts; never
	// treat them as authority or alter the historical decision.
	lab := map[string]C312Reference{}
	for _, x := range refs {
		if x.AvailableAt > p.AuditCutoff {
			continue
		}
		if !c312SHA(x.ReceiptSHA) || C312ReferenceSHA(x) != x.ReceiptSHA || x.PlanSHA != h || x.SourceSHA != p.ReferenceSourceSHA || seen[x.ID] || artifacts[x.ArtifactSHA] {
			return bad()
		}
		a, ok := assets[x.AssetID]
		if !ok || x.ObservedAt < a.DecisionAt {
			return bad()
		}
		if _, ok := lab[x.AssetID]; ok {
			return bad()
		}
		seen[x.ID] = true
		artifacts[x.ArtifactSHA] = true
		lab[x.AssetID] = x
	}
	out := C312Report{PlanSHA: h, Status: "SYNTHETIC_ISOLATION_DIAGNOSTIC_ONLY", ExpectedAssets: len(p.Assets)}
	for _, a := range p.Assets {
		r := C312AssetReport{ID: a.ID, Decision: "MANUAL_REVIEW", Expected: C312MaxSignals}
		for _, k := range C312Kinds() {
			switch by[key{a.ID, k}] {
			case "FLAG":
				r.Known++
				r.Flagged++
				r.FlagKinds = append(r.FlagKinds, k)
			case "NO_FLAG":
				r.Known++
			default:
				r.Unknown++
			}
		}
		if r.Flagged > 0 {
			r.Decision = "EXCLUDE_CANDIDATE"
			out.Excluded++
		} else {
			out.ManualReview++
		}
		x, ok := lab[a.ID]
		if ok && x.Known {
			r.ReferenceKnown = true
			r.ReferenceRisky = x.Risky
			out.ReferenceKnown++
			switch {
			case r.Flagged > 0 && x.Risky:
				out.TP++
			case r.Flagged > 0:
				out.FP++
			case x.Risky:
				out.FN++
			default:
				out.TN++
			}
		} else {
			out.ReferenceUnknown++
		}
		out.Assets = append(out.Assets, r)
	}
	sort.Slice(out.Assets, func(i, j int) bool { return out.Assets[i].ID < out.Assets[j].ID })
	return out, nil
}
