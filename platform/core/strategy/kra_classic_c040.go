package strategy

import (
	"errors"
	"math"
	"strings"
)

const c040MaxPrices = 100000
const c040MaxStress = 128
const c040YearMS int64 = 365 * 24 * 60 * 60 * 1000
const c040VarianceDenominator int64 = 100000000
const c040MaxVolBP int64 = 1000000
const c040MaxCostAtoms int64 = 1000000000

type T900x350KRAClassicC040 struct{ ImpliedVol float64 }

func c040Positive(x float64) bool { return x > 0 && !math.IsNaN(x) && !math.IsInf(x, 0) }
func c040LogReturn(a, b float64) float64 {
	// Near equality, subtract within a ratio and Log1p avoids cancellation
	// from subtracting log prices. Otherwise log difference avoids ratio overflow.
	d := b - a
	if math.Abs(d) <= a/2 {
		return math.Log1p(d / a)
	}
	return math.Log(b) - math.Log(a)
}

// RealizedVol retains the legacy ordinal population standard deviation.
// It is NOT annualized and cannot be compared to an unlabeled implied vol.
func (k *T900x350KRAClassicC040) RealizedVol(prices []float64) (float64, error) {
	if len(prices) < 2 || len(prices) > c040MaxPrices {
		return 0, errors.New("invalid price count")
	}
	for _, v := range prices {
		if !c040Positive(v) {
			return 0, errors.New("invalid price")
		}
	}
	n := 0
	mean, m2 := 0.0, 0.0
	for i := 1; i < len(prices); i++ {
		v := c040LogReturn(prices[i-1], prices[i])
		n++
		d := v - mean
		mean += d / float64(n)
		m2 += d * (v - mean)
	}
	if m2 < 0 || math.IsNaN(m2) || math.IsInf(m2, 0) {
		return 0, errors.New("invalid volatility")
	}
	return math.Sqrt(m2 / float64(n)), nil
}

// Premium is retained for compatibility but fails closed: its old input has
// no frozen horizon, annualization, actual availability or IV convention.
func (k *T900x350KRAClassicC040) Premium(_ []float64) (float64, error) {
	return 0, errors.New("explicit frozen IV/RV horizon and conventions required")
}
func (k *T900x350KRAClassicC040) Implied() float64 { return k.ImpliedVol }

type C040Identity struct{ Scope, DatasetVersion, Underlying, Venue, SpotSource, IVSource, OptionContract, OptionType, PriceUnit, IVConvention, RVConvention string }
type C040Plan struct {
	Identity                                              C040Identity
	FrozenAt, Start, ExpiryAt, Cutoff, StepMS, MaxIVAgeMS int64
	ExpectedPrices                                        int
	// Linear synthetic variance payoff, NOT an option, margin model or order.
	StressSide                                                                 int // +1 short variance (IVÂ²-RVÂ²), -1 long variance
	VarianceNotionalAtoms, InitialMarginAtoms, MaintenanceAtoms, TailLossAtoms int64
	Stress                                                                     []C040StressCase
}
type C040IV struct {
	Identity                                    C040Identity
	ExpiryAt, ObservedAt, AvailableAt, AnnualBP int64
	Known                                       bool
}
type C040Price struct {
	Identity        C040Identity
	At, AvailableAt int64
	Price           float64
	Known           bool
}
type C040StressCase struct {
	ID                                                    string
	Known                                                 bool
	RVAnnualBP, FeeAtoms, SlippageAtoms, FundingCostAtoms int64
}
type C040StressResult struct {
	ID                                                                     string
	Known, Negative, TailLoss, MaintenanceBreach                           bool
	RVAnnualBP, GrossNumerator, NetNumerator, EquityNumerator, Denominator int64
	FeeAtoms, SlippageAtoms, FundingCostAtoms                              int64
}
type C040Report struct {
	Identity                                                                                                             C040Identity
	Scope, EconomicStatus                                                                                                string
	FrozenAt, Start, ExpiryAt, Cutoff, StepMS, MaxIVAgeMS                                                                int64
	ExpectedPrices, ObservedPrices, MissingPrices, LatePrices, ExplicitUnknown, ExpectedReturns, ObservedAdjacentReturns int
	IVKnown, RVKnown, PremiumKnown                                                                                       bool
	IVAnnual, RVAnnual, IVMinusRV, IVVarianceMinusRVVariance                                                             float64
	StressSide                                                                                                           int
	VarianceNotionalAtoms, InitialMarginAtoms, MaintenanceAtoms, TailLossAtoms                                           int64
	ExpectedStress, KnownStress, UnknownStress, NegativeStress, TailLossStress, MaintenanceBreachStress                  int
	WorstNetKnown                                                                                                        bool
	WorstNetNumerator, StressDenominator                                                                                 int64
	Stress                                                                                                               []C040StressResult
}

func c040ID(s string) bool { return len(s) > 0 && len(s) <= 128 && strings.TrimSpace(s) == s }

// C040VolatilityStudy compares start-of-horizon implied annual volatility
// with complete fixed-grid ex-post RMS log returns annualized on 365 days.
// This is a descriptive volatility/variance spread, never a trade return.
// Separately frozen stress cases use an explicit hypothetical linear
// variance payoff; margin flag is terminal scenario equity only, not a
// liquidation model or actual exchange/provider margin rule.
func C040VolatilityStudy(p C040Plan, iv C040IV, rows []C040Price) (C040Report, error) {
	fail := func() (C040Report, error) {
		return C040Report{}, errors.New("invalid frozen C040 volatility horizon or stress")
	}
	id := p.Identity
	for _, s := range []string{id.DatasetVersion, id.Underlying, id.Venue, id.SpotSource, id.IVSource, id.OptionContract, id.PriceUnit} {
		if !c040ID(s) {
			return fail()
		}
	}
	if id.Scope != "SYNTHETIC_OFFLINE" || (id.OptionType != "CALL" && id.OptionType != "PUT") || id.IVConvention != "ANNUAL_DECIMAL_365D_BP" || id.RVConvention != "RMS_LOG_RETURN_365D" || p.FrozenAt <= 0 || p.Start < p.FrozenAt || p.ExpiryAt <= p.Start || p.Cutoff < p.FrozenAt || p.StepMS <= 0 || p.StepMS > c040YearMS || p.MaxIVAgeMS < 0 || p.ExpectedPrices < 3 || p.ExpectedPrices > c040MaxPrices || int64(p.ExpectedPrices-1) > math.MaxInt64/p.StepMS || p.ExpiryAt-p.Start != int64(p.ExpectedPrices-1)*p.StepMS || len(rows) > p.ExpectedPrices || (p.StressSide != 1 && p.StressSide != -1) || p.VarianceNotionalAtoms <= 0 || p.VarianceNotionalAtoms > 1000000 || p.InitialMarginAtoms <= 0 || p.InitialMarginAtoms > c040MaxCostAtoms || p.MaintenanceAtoms < 0 || p.MaintenanceAtoms > p.InitialMarginAtoms || p.TailLossAtoms <= 0 || p.TailLossAtoms > c040MaxCostAtoms || len(p.Stress) > c040MaxStress {
		return fail()
	}
	r := C040Report{Identity: id, Scope: "SYNTHETIC_ANNUAL_VOLATILITY_AND_LINEAR_VARIANCE_STRESS_NOT_REALIZED_RETURN", EconomicStatus: "UNKNOWN_NO_ACTUAL_OPTION_PAYOFF_OR_EXECUTION", FrozenAt: p.FrozenAt, Start: p.Start, ExpiryAt: p.ExpiryAt, Cutoff: p.Cutoff, StepMS: p.StepMS, MaxIVAgeMS: p.MaxIVAgeMS, ExpectedPrices: p.ExpectedPrices, ExpectedReturns: p.ExpectedPrices - 1, StressSide: p.StressSide, VarianceNotionalAtoms: p.VarianceNotionalAtoms, InitialMarginAtoms: p.InitialMarginAtoms, MaintenanceAtoms: p.MaintenanceAtoms, TailLossAtoms: p.TailLossAtoms, ExpectedStress: len(p.Stress), StressDenominator: c040VarianceDenominator}
	if iv.Identity != id || iv.ExpiryAt != p.ExpiryAt {
		return fail()
	}
	if iv.Known {
		if iv.ObservedAt <= 0 || iv.AvailableAt < iv.ObservedAt {
			return fail()
		}
		if iv.ObservedAt <= p.Start && iv.AvailableAt <= p.Start && iv.AvailableAt <= p.Cutoff && p.Start-iv.ObservedAt <= p.MaxIVAgeMS {
			if iv.AnnualBP < 0 || iv.AnnualBP > c040MaxVolBP {
				return fail()
			}
			r.IVKnown = true
			r.IVAnnual = float64(iv.AnnualBP) / 10000
		}
	} else if iv.ObservedAt != 0 || iv.AvailableAt != 0 || iv.AnnualBP != 0 {
		return fail()
	}
	vals := make([]float64, p.ExpectedPrices)
	known := make([]bool, p.ExpectedPrices)
	seen := map[int]bool{}
	for _, v := range rows {
		if v.Identity != id || v.At < p.Start || v.At > p.ExpiryAt || (v.At-p.Start)%p.StepMS != 0 {
			return fail()
		}
		i := int((v.At - p.Start) / p.StepMS)
		if seen[i] {
			return fail()
		}
		seen[i] = true
		if !v.Known {
			if v.AvailableAt != 0 || v.Price != 0 {
				return fail()
			}
			r.ExplicitUnknown++
			continue
		}
		if v.AvailableAt < v.At {
			return fail()
		}
		if v.AvailableAt > p.Cutoff {
			r.LatePrices++
			continue
		}
		if !c040Positive(v.Price) {
			return fail()
		}
		known[i] = true
		vals[i] = v.Price
		r.ObservedPrices++
	}
	r.MissingPrices = p.ExpectedPrices - r.ObservedPrices - r.LatePrices - r.ExplicitUnknown
	for i := 1; i < len(known); i++ {
		if known[i-1] && known[i] {
			r.ObservedAdjacentReturns++
		}
	}
	if r.ObservedPrices == p.ExpectedPrices {
		norm := 0.0
		for i := 1; i < len(vals); i++ {
			norm = math.Hypot(norm, c040LogReturn(vals[i-1], vals[i]))
		}
		r.RVKnown = true
		r.RVAnnual = norm / math.Sqrt(float64(r.ExpectedReturns)) * math.Sqrt(float64(c040YearMS)/float64(p.StepMS))
		if math.IsNaN(r.RVAnnual) || math.IsInf(r.RVAnnual, 0) {
			return fail()
		}
	}
	if r.IVKnown && r.RVKnown {
		r.PremiumKnown = true
		r.IVMinusRV = r.IVAnnual - r.RVAnnual
		r.IVVarianceMinusRVVariance = r.IVAnnual*r.IVAnnual - r.RVAnnual*r.RVAnnual
	}
	ids := map[string]bool{}
	for _, v := range p.Stress {
		if !c040ID(v.ID) || ids[v.ID] {
			return fail()
		}
		ids[v.ID] = true
		s := C040StressResult{ID: v.ID, Denominator: c040VarianceDenominator}
		if !v.Known {
			if v.RVAnnualBP != 0 || v.FeeAtoms != 0 || v.SlippageAtoms != 0 || v.FundingCostAtoms != 0 {
				return fail()
			}
		} else {
			if v.RVAnnualBP < 0 || v.RVAnnualBP > c040MaxVolBP || v.FeeAtoms < 0 || v.FeeAtoms > c040MaxCostAtoms || v.SlippageAtoms < 0 || v.SlippageAtoms > c040MaxCostAtoms || v.FundingCostAtoms < -c040MaxCostAtoms || v.FundingCostAtoms > c040MaxCostAtoms {
				return fail()
			}
			if r.IVKnown {
				s.Known = true
				s.RVAnnualBP = v.RVAnnualBP
				s.FeeAtoms = v.FeeAtoms
				s.SlippageAtoms = v.SlippageAtoms
				s.FundingCostAtoms = v.FundingCostAtoms
				s.GrossNumerator = int64(p.StressSide) * (iv.AnnualBP*iv.AnnualBP - v.RVAnnualBP*v.RVAnnualBP) * p.VarianceNotionalAtoms
				s.NetNumerator = s.GrossNumerator - (v.FeeAtoms+v.SlippageAtoms+v.FundingCostAtoms)*c040VarianceDenominator
				s.EquityNumerator = p.InitialMarginAtoms*c040VarianceDenominator + s.NetNumerator
				s.Negative = s.NetNumerator < 0
				s.TailLoss = s.NetNumerator <= -p.TailLossAtoms*c040VarianceDenominator
				s.MaintenanceBreach = s.EquityNumerator < p.MaintenanceAtoms*c040VarianceDenominator
				r.KnownStress++
				if s.Negative {
					r.NegativeStress++
				}
				if s.TailLoss {
					r.TailLossStress++
				}
				if s.MaintenanceBreach {
					r.MaintenanceBreachStress++
				}
				if !r.WorstNetKnown || s.NetNumerator < r.WorstNetNumerator {
					r.WorstNetKnown = true
					r.WorstNetNumerator = s.NetNumerator
				}
			}
		}
		if !s.Known {
			r.UnknownStress++
		}
		r.Stress = append(r.Stress, s)
	}
	return r, nil
}
