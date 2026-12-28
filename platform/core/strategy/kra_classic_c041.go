package strategy

import (
	"fmt"
	"github.com/huliye24/emergenzix/platform/core/domain"
	"math"
	"strings"
)

// T900x355ClassicC041Strategy retains the legacy API only. C041 is a
// synthetic feedback research diagnostic, not a trading strategy.
type T900x355ClassicC041Strategy struct{}

func T900x355NewClassicC041Strategy() *T900x355ClassicC041Strategy {
	return &T900x355ClassicC041Strategy{}
}
func (s *T900x355ClassicC041Strategy) ID() string   { return "kra_classic_c041" }
func (s *T900x355ClassicC041Strategy) Version() int { return 1 }
func (s *T900x355ClassicC041Strategy) String() string {
	return fmt.Sprintf("%s v%d", s.ID(), s.Version())
}
func (s *T900x355ClassicC041Strategy) OnBar(_ Context, b domain.Bar) []domain.Decision {
	return []domain.Decision{{Kind: domain.DecisionWait, Instrument: b.Instrument, Reason: "C041_SYNTHETIC_RESEARCH_ONLY"}}
}

const c041MaxSlots = 2048
const c041MaxTime int64 = 253402300799999
const c041InputBound = 1e6
const c041StateBound = 1e9

type C041Identity struct{ Scope, DatasetVersion, Instrument, ShockSource, Unit string }
type C041Plan struct {
	Identity                                                         C041Identity
	FrozenAt, Cutoff                                                 int64
	Slots                                                            []int64
	InitialDeviation, InitialReturn, InitialExpectation, Fundamental float64
	Momentum, Contrarian, FundamentalWeight, Impact                  float64
}
type C041Shock struct {
	Identity        C041Identity
	At, AvailableAt int64
	Known           bool
	ShockBP         float64
}
type C041Point struct {
	At                                                                     int64
	Deviation, Change, MomentumDemand, ContrarianDemand, FundamentalDemand float64
}
type C041Variant struct {
	Name, Status                                                                               string
	Expected, Completed                                                                        int
	Points                                                                                     []C041Point
	MetricsKnown, ReversionKnown                                                               bool
	FinalDeviation, MeanChange, Volatility, PeakAbsGap, FinalAbsGap, GapReduction, MaxDrawdown float64
}
type C041Report struct {
	Identity                                          C041Identity
	Status, Scope, EconomicStatus, C03ComparisonBasis string
	Expected, Observed, Missing, Late                 int
	NetMomentumCoefficient                            float64
	Feedback, NoDemand, C03                           C041Variant
	ActualVerified                                    bool
}

func c041ID(s string) bool {
	return len(s) > 0 && len(s) <= 128 && strings.TrimSpace(s) == s && !strings.ContainsAny(s, "\x00\t\r\n")
}
func c041Finite(x float64) bool   { return !math.IsNaN(x) && !math.IsInf(x, 0) }
func c041Bound(x, b float64) bool { return c041Finite(x) && math.Abs(x) <= b }
func c041Time(t int64) bool       { return t > 0 && t <= c041MaxTime }

// C041FeedbackExperiment is a deliberately simple synthetic log-price
// deviation system. At each scheduled slot, lagged change drives trend
// followers and contrarians; distance from a fixed fundamental drives
// fundamentalists. Exogenous shock and linear price impact update deviation.
// Controls use the same shock sequence: no-demand and the existing accepted
// C003 recurrence (shock added to price just before each C003 Step). C003's
// expectation has its own caller-frozen starting value, not a fitted signal.
// These are descriptive dynamical-system metrics, not realized P&L or orders.
func C041FeedbackExperiment(p C041Plan, rows []C041Shock) (C041Report, error) {
	fail := func() (C041Report, error) {
		return C041Report{}, fmt.Errorf("C041 invalid frozen synthetic experiment")
	}
	id := p.Identity
	if id.Scope != "SYNTHETIC_OFFLINE" || id.Unit != "LOG_PRICE_DEVIATION_BP" || !c041ID(id.DatasetVersion) || !c041ID(id.Instrument) || !c041ID(id.ShockSource) || !c041Time(p.FrozenAt) || !c041Time(p.Cutoff) || p.FrozenAt >= p.Cutoff || len(p.Slots) == 0 || len(p.Slots) > c041MaxSlots || len(rows) > len(p.Slots) {
		return fail()
	}
	for _, x := range []float64{p.InitialDeviation, p.InitialReturn, p.InitialExpectation, p.Fundamental} {
		if !c041Bound(x, c041InputBound) {
			return fail()
		}
	}
	for _, x := range []float64{p.Momentum, p.Contrarian, p.FundamentalWeight, p.Impact} {
		if !c041Finite(x) || x < 0 || x > 4 {
			return fail()
		}
	}
	slots := map[int64]bool{}
	prev := p.FrozenAt
	for _, t := range p.Slots {
		if !c041Time(t) || t <= prev || t > p.Cutoff {
			return fail()
		}
		slots[t] = true
		prev = t
	}
	by := map[int64]C041Shock{}
	prev = 0
	for _, r := range rows {
		if r.Identity != id || !slots[r.At] || r.At <= prev {
			return fail()
		}
		prev = r.At
		if r.Known {
			if !c041Time(r.AvailableAt) || r.AvailableAt < r.At || r.AvailableAt > p.Cutoff || !c041Bound(r.ShockBP, c041InputBound) {
				return fail()
			}
		} else if r.AvailableAt != 0 || r.ShockBP != 0 {
			return fail()
		}
		by[r.At] = r
	}
	n := len(p.Slots)
	out := C041Report{Identity: id, Status: "UNKNOWN", Scope: "SYNTHETIC_DYNAMICAL_SYSTEM_ONLY", EconomicStatus: "UNKNOWN_NO_POSITIONS_OR_CASH_FLOW", C03ComparisonBasis: "SAME_SHOCK_TO_PRICE_BEFORE_EXISTING_C003_STEP", Expected: n, NetMomentumCoefficient: p.Impact * (p.Momentum - p.Contrarian), Feedback: C041Variant{Name: "THREE_CLASS_FEEDBACK", Expected: n, Status: "UNKNOWN"}, NoDemand: C041Variant{Name: "SHOCK_ONLY_CONTROL", Expected: n, Status: "UNKNOWN"}, C03: C041Variant{Name: "C003_REFLEXIVITY_CONTROL", Expected: n, Status: "UNKNOWN"}}
	for _, at := range p.Slots {
		r, ok := by[at]
		if !ok || !r.Known {
			out.Missing++
		} else if r.AvailableAt != at {
			out.Late++
		} else {
			out.Observed++
		}
	}
	// All scenarios share the same expected denominator: no bridging missing
	// shocks or using a shock that became known after its scheduled slot.
	if out.Observed != n {
		return out, nil
	}
	model, e := KRAC003NewReflexivityModel(p.InitialDeviation, p.InitialExpectation, 1, p.Fundamental)
	if e != nil {
		return fail()
	}
	cur, change, control := p.InitialDeviation, p.InitialReturn, p.InitialDeviation
	fOK, nOK, cOK := true, true, true
	appendPoint := func(v *C041Variant, z C041Point) bool {
		for _, x := range []float64{z.Deviation, z.Change, z.MomentumDemand, z.ContrarianDemand, z.FundamentalDemand} {
			if !c041Bound(x, c041StateBound) {
				v.Status = "DIVERGED_BOUND"
				return false
			}
		}
		v.Points = append(v.Points, z)
		v.Completed++
		return true
	}
	for _, at := range p.Slots {
		shock := by[at].ShockBP
		if fOK {
			a, b, c := p.Momentum*change, -p.Contrarian*change, p.FundamentalWeight*(p.Fundamental-cur)
			newChange := shock + p.Impact*(a+b+c)
			next := cur + newChange
			fOK = appendPoint(&out.Feedback, C041Point{At: at, Deviation: next, Change: newChange, MomentumDemand: a, ContrarianDemand: b, FundamentalDemand: c})
			if fOK {
				cur, change = next, newChange
			}
		}
		if nOK {
			next := control + shock
			nOK = appendPoint(&out.NoDemand, C041Point{At: at, Deviation: next, Change: shock})
			if nOK {
				control = next
			}
		}
		if cOK {
			old := model.Price
			model.Price += shock
			model.Step()
			if !c041Bound(model.Expectation, c041StateBound) {
				cOK = false
				out.C03.Status = "DIVERGED_BOUND"
			} else {
				cOK = appendPoint(&out.C03, C041Point{At: at, Deviation: model.Price, Change: model.Price - old})
			}
		}
	}
	finish := func(v *C041Variant) {
		if v.Completed != n {
			return
		}
		v.Status = "COMPLETE_SYNTHETIC"
		v.MetricsKnown = true
		peak := p.InitialDeviation
		initialGap := math.Abs(p.InitialDeviation - p.Fundamental)
		v.PeakAbsGap = initialGap
		// Two-pass variance centered at the actual sample mean, never a return estimate.
		for _, z := range v.Points {
			v.MeanChange += z.Change
			if z.Deviation > peak {
				peak = z.Deviation
			}
			if peak-z.Deviation > v.MaxDrawdown {
				v.MaxDrawdown = peak - z.Deviation
			}
			if gap := math.Abs(z.Deviation - p.Fundamental); gap > v.PeakAbsGap {
				v.PeakAbsGap = gap
			}
		}
		v.MeanChange /= float64(n)
		for _, z := range v.Points {
			d := z.Change - v.MeanChange
			v.Volatility += d * d
		}
		v.Volatility = math.Sqrt(v.Volatility / float64(n))
		v.FinalDeviation = v.Points[n-1].Deviation
		v.FinalAbsGap = math.Abs(v.FinalDeviation - p.Fundamental)
		v.ReversionKnown = initialGap > 0
		v.GapReduction = initialGap - v.FinalAbsGap
	}
	finish(&out.Feedback)
	finish(&out.NoDemand)
	finish(&out.C03)
	out.Status = "SYNTHETIC_DYNAMICAL_COMPARISON"
	if !out.Feedback.MetricsKnown || !out.NoDemand.MetricsKnown || !out.C03.MetricsKnown {
		out.Status = "PARTIAL_DIVERGED_BOUND"
	}
	return out, nil
}
