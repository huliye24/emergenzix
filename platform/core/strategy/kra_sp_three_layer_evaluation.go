package strategy

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
)

const KRASP05MaxCount = 100000

type KRASP05Plan struct {
	Scope, Instrument, Venue, DatasetSHA, ObservationSHA, TargetSHA, WorldSHA, SupportSHA, BaselineSHA, CostSHA, RiskSHA string
	FrozenAt, FirstObservationAt, TargetEndAt, Cutoff                                                                    int64
	Expected                                                                                                             int
	MinICPPM                                                                                                             int64
	CashUnit                                                                                                             string
}
type KRASP05Identity struct {
	PlanSHA, ObservationSHA, TargetSHA, WorldSHA, SupportSHA string
	AvailableAt                                              int64
	Count                                                    int
}
type KRASP05Factor struct {
	Identity   KRASP05Identity
	DataStatus string
	ICKnown    bool
	ICPPM      int64
}

type KRASP05Combination struct {
	Identity                    KRASP05Identity
	BaselineSHA, Metric         string
	Known                       bool
	CandidateLoss, BaselineLoss int64
}
type KRASP05Execution struct {
	Identity                             KRASP05Identity
	CostSHA, RiskSHA, CashUnit           string
	Fills, NoFills, Unknown              int
	CashKnown, CostKnown, RiskKnown      bool
	GrossAtoms, CostAtoms, DrawdownAtoms int64
	RiskWithinFrozen                     bool
}
type KRASP05Report struct {
	PlanSHA, Factor, Combination, Execution, Overall, FirstLossOfEdge string
	FirstNotPassed                                                    string
	FactorSupport, CombinationSupport, ExecutionSupport               int
	ICKnown, CombinationKnown, NetKnown                               bool
	ICPPM, LossImprovement, NetAtoms                                  int64
	Support, Fills, NoFills, ExecutionUnknown                         int
	CausalAttribution, ActualVerified, DeploymentPermitted            bool
}

func kRASP05SHA(s string) bool {
	if len(s) != 64 || s == "0000000000000000000000000000000000000000000000000000000000000000" {
		return false
	}
	b, e := hex.DecodeString(s)
	return e == nil && hex.EncodeToString(b) == s
}
func kRASP05Token(s string) bool {
	if len(s) == 0 || len(s) > 128 {
		return false
	}
	for _, c := range s {
		if !(c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || c == '_' || c == '-') {
			return false
		}
	}
	return true
}
func KRASP05Digest(p KRASP05Plan) string {
	if p.Scope != "SYNTHETIC_PERPETUAL_DEVELOPMENT" || !kRASP05Token(p.Instrument) || !kRASP05Token(p.Venue) || p.CashUnit != "ATOM" || p.FrozenAt <= 0 || p.FirstObservationAt <= p.FrozenAt || p.TargetEndAt <= p.FirstObservationAt || p.Cutoff < p.TargetEndAt || p.Expected < 3 || p.Expected > KRASP05MaxCount || p.MinICPPM < 0 || p.MinICPPM > 1000000 {
		return ""
	}
	for _, h := range []string{p.DatasetSHA, p.ObservationSHA, p.TargetSHA, p.WorldSHA, p.SupportSHA, p.BaselineSHA, p.CostSHA, p.RiskSHA} {
		if !kRASP05SHA(h) {
			return ""
		}
	}
	b, _ := json.Marshal(p)
	h := sha256.Sum256(append([]byte("KRASP05-plan-v1\x00"), b...))
	return hex.EncodeToString(h[:])
}
func kRASP05Match(p KRASP05Plan, h string, i KRASP05Identity) bool {
	return i.PlanSHA == h && i.ObservationSHA == p.ObservationSHA && i.TargetSHA == p.TargetSHA && i.WorldSHA == p.WorldSHA && i.SupportSHA == p.SupportSHA && i.Count == p.Expected && i.AvailableAt >= p.TargetEndAt && i.AvailableAt <= p.Cutoff
}
func kRASP05Bound(v int64) bool { return v >= -1000000000000000 && v <= 1000000000000000 }

// Audit caller-supplied matched synthetic aggregate receipts only. Loss metric is paired mean loss in common caller atoms, lower is better. IC and net never justify causal attribution, real performance, or trading.
func KRASP05Audit(p KRASP05Plan, f *KRASP05Factor, c *KRASP05Combination, x *KRASP05Execution) (KRASP05Report, error) {
	bad := func() (KRASP05Report, error) {
		return KRASP05Report{}, fmt.Errorf("INVALID matched synthetic evidence")
	}
	h := KRASP05Digest(p)
	if h == "" {
		return bad()
	}
	r := KRASP05Report{PlanSHA: h, Factor: "UNKNOWN", Combination: "UNKNOWN", Execution: "UNKNOWN", Overall: "UNKNOWN", Support: p.Expected, ExecutionUnknown: p.Expected}
	dataValid := false
	if f != nil && f.Identity.AvailableAt <= p.Cutoff {
		if !kRASP05Match(p, h, f.Identity) || f.ICPPM < -1000000 || f.ICPPM > 1000000 || (!f.ICKnown && f.ICPPM != 0) {
			return bad()
		}
		switch f.DataStatus {
		case "VALID":
			dataValid = true
		case "INVALID", "UNKNOWN":
		default:
			return bad()
		}
		r.FactorSupport = f.Identity.Count
		r.ICKnown = f.ICKnown
		r.ICPPM = f.ICPPM
		if f.DataStatus == "INVALID" {
			r.Factor = "HOLD"
		} else if dataValid && f.ICKnown {
			r.Factor = "HOLD"
			if f.ICPPM > p.MinICPPM {
				r.Factor = "PASS"
			}
		}
	}
	if c != nil && c.Identity.AvailableAt <= p.Cutoff {
		if !kRASP05Match(p, h, c.Identity) || c.BaselineSHA != p.BaselineSHA || c.Metric != "PAIRED_MEAN_LOSS_ATOMS" || c.CandidateLoss < 0 || c.BaselineLoss < 0 || !kRASP05Bound(c.CandidateLoss) || !kRASP05Bound(c.BaselineLoss) || (!c.Known && (c.CandidateLoss != 0 || c.BaselineLoss != 0)) {
			return bad()
		}
		r.CombinationSupport = c.Identity.Count
		r.CombinationKnown = c.Known
		if c.Known {
			r.LossImprovement = c.BaselineLoss - c.CandidateLoss
			r.Combination = "HOLD"
			if dataValid && r.LossImprovement > 0 {
				r.Combination = "PASS"
			}
		}
	}
	if x != nil && x.Identity.AvailableAt <= p.Cutoff {
		if !kRASP05Match(p, h, x.Identity) || x.CostSHA != p.CostSHA || x.RiskSHA != p.RiskSHA || x.CashUnit != p.CashUnit || x.Fills < 0 || x.Fills > p.Expected || x.NoFills < 0 || x.NoFills > p.Expected-x.Fills || x.Unknown != p.Expected-x.Fills-x.NoFills || !kRASP05Bound(x.GrossAtoms) || x.CostAtoms < 0 || !kRASP05Bound(x.CostAtoms) || x.DrawdownAtoms < 0 || !kRASP05Bound(x.DrawdownAtoms) || (!x.CashKnown && x.GrossAtoms != 0) || (!x.CostKnown && x.CostAtoms != 0) || (!x.RiskKnown && (x.DrawdownAtoms != 0 || x.RiskWithinFrozen)) || (x.Fills == 0 && x.GrossAtoms != 0) {
			return bad()
		}
		r.ExecutionSupport = x.Identity.Count
		r.Fills = x.Fills
		r.NoFills = x.NoFills
		r.ExecutionUnknown = x.Unknown
		if x.Fills == 0 && x.Unknown == 0 {
			r.Execution = "HOLD"
		}
		if x.CashKnown && x.CostKnown && x.Unknown == 0 {
			r.NetKnown = true
			r.NetAtoms = x.GrossAtoms - x.CostAtoms
			if r.NetAtoms <= 0 {
				r.Execution = "HOLD"
			}
		}
		if x.RiskKnown && !x.RiskWithinFrozen {
			r.Execution = "HOLD"
		}
		if x.Fills > 0 && r.NetKnown && r.NetAtoms > 0 && x.RiskKnown && x.RiskWithinFrozen {
			r.Execution = "HOLD"
			if dataValid {
				r.Execution = "PASS"
			}
		}
	}
	for _, q := range []struct{ n, s string }{{"FACTOR", r.Factor}, {"COMBINATION", r.Combination}, {"EXECUTION", r.Execution}} {
		if q.s != "PASS" && r.FirstNotPassed == "" {
			r.FirstNotPassed = q.n
		}
		if q.s == "HOLD" {
			r.Overall = "HOLD"
		}
	}
	// FirstLossOfEdge is only a directly observed nonpositive/weak diagnostic in matched valid data; absence, invalid data, or risk refusal are not observed loss of edge.
	if dataValid {
		switch {
		case r.ICKnown && r.ICPPM <= p.MinICPPM:
			r.FirstLossOfEdge = "FACTOR"
		case r.CombinationKnown && r.LossImprovement <= 0:
			r.FirstLossOfEdge = "COMBINATION"
		case r.NetKnown && r.NetAtoms <= 0:
			r.FirstLossOfEdge = "EXECUTION"
		}
	}
	if r.Factor == "PASS" && r.Combination == "PASS" && r.Execution == "PASS" {
		r.Overall = "PASS"
	}
	return r, nil
}
