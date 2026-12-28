package strategy

import "fmt"

// T900x338TrendData is the legacy untyped historical series. It contains no
// closed-bar or actual availability evidence.
type T900x338TrendData struct {
	Period string
	Values []float64
}

// T900x338ConsistentTrend is retained for source compatibility but fails
// closed. Use C028AuditTrendConsensus with the typed C182 frozen protocol.
func T900x338ConsistentTrend(_ []T900x338TrendData) bool { return false }

const C028MaxFrames = 2 * C182MaxDecisions
const C028MaxBarsPerFrame = 12

type C028Report struct {
	Consensus                                                                                   C182Report
	BaselineKnown, BaselineUnknown, BaselineLong, BaselineShort, BaselineFlat                   int
	Matched, BothDirectionalAgree, BothFlat, ConsensusSuppressed, ConsensusUnknownBaselineKnown int
	Scope, EconomicStatus                                                                       string
}

// C028AuditTrendConsensus reuses the accepted C182 closed-candle direction
// evaluator (#495); this is a separate descriptive ablation audit, not
// another mechanism or alpha. A decision's unseen receipts are excluded
// before identity, duplicate, ordering or payload validation. Future-only
// frames are omitted. The physical bounds apply even to unseen envelopes.
// Fixed latest 4H/1H/30M slots, no fallback to older or incomplete bars.
// All times and identities are caller declarations, not authenticated data.
// No fills, economic performance, strategy selection or production settings.
func C028AuditTrendConsensus(p C182Plan, frames []C182Frame) (C028Report, error) {
	var zero C028Report
	if len(frames) > C028MaxFrames {
		return zero, fmt.Errorf("C028 frame budget")
	}
	visible := make([]C182Frame, 0, len(frames))
	for _, f := range frames {
		if len(f.Bars) > C028MaxBarsPerFrame {
			return zero, fmt.Errorf("C028 bar budget")
		}
		if f.DecisionAt > p.Cutoff {
			continue
		}
		v := C182Frame{DecisionAt: f.DecisionAt}
		for _, b := range f.Bars {
			if b.AvailableAt > f.DecisionAt || b.End > f.DecisionAt {
				continue
			}
			v.Bars = append(v.Bars, b)
		}
		if len(v.Bars) > 0 {
			visible = append(visible, v)
		}
	}
	base, e := EvaluateC182(p, visible)
	if e != nil {
		return zero, e
	}
	// In the same frozen instrument/source/venue/unit, candle closes at
	// identical end instants must agree across timeframes and decisions.
	// EvaluateC182 has already validated all remaining rows and chronology.
	// Open prices can differ because interval starts differ.
	closes := make(map[int64]int64)
	for _, f := range visible {
		for _, b := range f.Bars {
			if !b.Known {
				continue
			}
			if old, ok := closes[b.End]; ok && old != b.Close {
				return zero, fmt.Errorf("C028 conflicting same-end close")
			}
			closes[b.End] = b.Close
		}
	}
	r := C028Report{Consensus: base, Scope: "SYNTHETIC_C182_CONSENSUS_VS_SINGLE_30M_ABLATION", EconomicStatus: "NOT_EVALUATED_NO_EXECUTION_OR_FILL_PATH"}
	for _, v := range base.Rows {
		switch v.Single30M {
		case "LONG":
			r.BaselineLong++
		case "SHORT":
			r.BaselineShort++
		case "FLAT":
			r.BaselineFlat++
		case "UNKNOWN":
			r.BaselineUnknown++
			continue
		default:
			return zero, fmt.Errorf("C028 unexpected baseline verdict")
		}
		r.BaselineKnown++
		if v.Direction == "UNKNOWN" {
			r.ConsensusUnknownBaselineKnown++
			continue
		}
		r.Matched++
		switch {
		case v.Direction == v.Single30M && v.Direction == "FLAT":
			r.BothFlat++
		case v.Direction == v.Single30M && (v.Direction == "LONG" || v.Direction == "SHORT"):
			r.BothDirectionalAgree++
		case v.Direction == "FLAT" && (v.Single30M == "LONG" || v.Single30M == "SHORT"):
			r.ConsensusSuppressed++
		default:
			return zero, fmt.Errorf("C028 incompatible consensus and baseline")
		}
	}
	return r, nil
}
