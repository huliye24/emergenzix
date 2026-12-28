package strategy

import (
	"errors"
	"math"
	"math/big"
	"strings"
)

const KRASP06MaxTicks int64 = 1000000000
const KRASP06MaxRows = 64

type KRASP06Fixture struct {
	ID, Family, Formula, ScoreMeaning, Target, DecisionRef string
	Lookback, WindowSlots, HorizonSlots                    int
	Features                                               []string
}

func KRASP06Catalog() []KRASP06Fixture {
	return []KRASP06Fixture{
		{"KRASP06-TREND-LOGRETURN", "TREND", "log(P_t/P_(t-1))", "DECIMAL_LOG_RETURN", "NEXT_LOG_RETURN", "ABSTAIN_NO_EXECUTION_REFERENCE", 1, 2, 1, []string{"CLOSE_TICKS"}},
		{"KRASP06-MEANREV-TSTDDEV", "MEAN_REVERSION", "(P_t-mean(P_(t-3:t-1)))/population_sd(P_(t-3:t-1))", "STANDARDIZED_DEVIATION", "NEXT_LOG_RETURN", "ABSTAIN_NO_EXECUTION_REFERENCE", 3, 4, 1, []string{"CLOSE_TICKS"}},
		{"KRASP06-FUNDING-NORM", "FUNDING_BASIS", "mean(FUNDING_PPM/1e6)/population_sd((MARK-INDEX)/INDEX)", "DIMENSIONLESS_FUNDING_PER_BASIS_DISPERSION", "NEXT_LOG_RETURN", "ABSTAIN_NO_EXECUTION_REFERENCE", 3, 3, 1, []string{"FUNDING_PPM", "MARK_TICKS", "INDEX_TICKS"}},
	}
}

type KRASP06Plan struct {
	Scope, SpecID, Instrument, Venue, Source, Version, TimeUnit string
	FrozenAt, LastEnd, StepMillis, DecisionAt                   int64
}
type KRASP06Observation struct {
	Instrument, Venue, Source, Version, TimeUnit, Feature string
	End, AvailableAt                                      int64
	Known                                                 bool
	Value                                                 int64
}
type KRASP06Report struct {
	Status, SpecID, ScoreMeaning, Target, DecisionRef, Decision string
	Expected, Known, Unknown                                    int
	TargetEnd                                                   int64
	ValueKnown, ActualVerified, TradingPermitted                bool
	Value                                                       float64
}

func kRASP06Token(s string) bool {
	return len(s) > 0 && len(s) <= 128 && strings.TrimSpace(s) == s && !strings.ContainsAny(s, "\x00\r\n\t")
}
func kRASP06Finite(v float64) bool { return !math.IsNaN(v) && !math.IsInf(v, 0) }
func kRASP06PopVariance(x []*big.Rat) *big.Rat {
	n := big.NewRat(int64(len(x)), 1)
	sum, squares := new(big.Rat), new(big.Rat)
	for _, v := range x {
		sum.Add(sum, v)
		squares.Add(squares, new(big.Rat).Mul(v, v))
	}
	mean := new(big.Rat).Quo(sum, n)
	return new(big.Rat).Sub(new(big.Rat).Quo(squares, n), new(big.Rat).Mul(mean, mean))
}

// Closed-form synthetic scalar reference. Every feature must be observed at
// its exact frozen closed slot and actually delivered by decision. Unit and
// feature name are inseparable. Funding cadence is one declared step per row;
// mean funding decimal divided by dispersion of dimensionless mark/index basis
// is a hypothesis, not a prediction or comparable score for summation.
// No composite mixing, thresholds or decision evaluation.
func KRASP06Evaluate(p KRASP06Plan, rows []KRASP06Observation) (KRASP06Report, error) {
	invalid := func() (KRASP06Report, error) {
		return KRASP06Report{Status: "INVALID", Decision: "ABSTAIN"}, errors.New("invalid KRASP06 synthetic fixture")
	}
	var spec KRASP06Fixture
	for _, s := range KRASP06Catalog() {
		if s.ID == p.SpecID {
			spec = s
			break
		}
	}
	if spec.ID == "" || p.Scope != "SYNTHETIC_PERPETUAL" || p.TimeUnit != "UTC_UNIX_MS" || !kRASP06Token(p.Instrument) || !kRASP06Token(p.Venue) || !kRASP06Token(p.Source) || !kRASP06Token(p.Version) || p.StepMillis <= 0 || p.StepMillis > math.MaxInt64/int64(spec.WindowSlots) || p.LastEnd <= int64(spec.WindowSlots)*p.StepMillis || p.FrozenAt <= 0 || p.FrozenAt >= p.LastEnd-int64(spec.WindowSlots)*p.StepMillis || p.DecisionAt < p.LastEnd || p.LastEnd > math.MaxInt64-int64(spec.HorizonSlots)*p.StepMillis || p.DecisionAt >= p.LastEnd+int64(spec.HorizonSlots)*p.StepMillis || len(rows) > KRASP06MaxRows {
		return invalid()
	}
	first := p.LastEnd - int64(spec.WindowSlots-1)*p.StepMillis
	type key struct {
		feature string
		end     int64
	}
	expected := map[key]bool{}
	for _, f := range spec.Features {
		for j := 0; j < spec.WindowSlots; j++ {
			expected[key{f, first + int64(j)*p.StepMillis}] = true
		}
	}
	by := map[key]KRASP06Observation{}
	for _, x := range rows {
		if x.AvailableAt > p.DecisionAt || x.End > p.DecisionAt {
			continue
		}
		if !kRASP06Token(x.Feature) {
			return invalid()
		}
		k := key{x.Feature, x.End}
		if !expected[k] || x.Instrument != p.Instrument || x.Venue != p.Venue || x.Source != p.Source || x.Version != p.Version || x.TimeUnit != p.TimeUnit {
			return invalid()
		}
		if _, ok := by[k]; ok {
			return invalid()
		}
		if x.Known {
			if x.AvailableAt < x.End {
				return invalid()
			}
			if x.Feature == "FUNDING_PPM" {
				if x.Value < -1000000 || x.Value > 1000000 {
					return invalid()
				}
			} else if x.Value <= 0 || x.Value > KRASP06MaxTicks {
				return invalid()
			}
		} else if x.Value != 0 || x.AvailableAt != 0 {
			return invalid()
		}
		by[k] = x
	}
	out := KRASP06Report{Status: "UNKNOWN", SpecID: spec.ID, ScoreMeaning: spec.ScoreMeaning, Target: spec.Target, DecisionRef: spec.DecisionRef, Decision: "ABSTAIN", TargetEnd: p.LastEnd + int64(spec.HorizonSlots)*p.StepMillis, Expected: len(expected)}
	for _, x := range by {
		if x.Known {
			out.Known++
		}
	}
	out.Unknown = out.Expected - out.Known
	if out.Unknown > 0 {
		return out, nil
	}
	get := func(f string, j int) int64 { return by[key{f, first + int64(j)*p.StepMillis}].Value }
	var value float64
	switch spec.Family {
	case "TREND":
		prev, cur := get("CLOSE_TICKS", 0), get("CLOSE_TICKS", 1)
		delta := cur - prev
		if delta >= -prev/2 && delta <= prev/2 {
			value = math.Log1p(float64(delta) / float64(prev))
		} else {
			value = math.Log(float64(cur) / float64(prev))
		}
	case "MEAN_REVERSION":
		var sum, squares int64
		for j := 0; j < 3; j++ {
			v := get("CLOSE_TICKS", j)
			sum += v
			squares += v * v
		}
		// Max 3*3*10^18 < MaxInt64; integer variance numerator exact.
		d := 3*squares - sum*sum
		if d <= 0 {
			return out, nil
		}
		value = float64(3*get("CLOSE_TICKS", 3)-sum) / math.Sqrt(float64(d))
	case "FUNDING_BASIS":
		basis := make([]*big.Rat, 3)
		var fund int64
		for j := 0; j < 3; j++ {
			mark, index := get("MARK_TICKS", j), get("INDEX_TICKS", j)
			basis[j] = big.NewRat(mark-index, index)
			fund += get("FUNDING_PPM", j)
		}
		variance := kRASP06PopVariance(basis)
		if variance.Sign() <= 0 {
			return out, nil
		}
		vf, _ := variance.Float64()
		if vf <= 0 || !kRASP06Finite(vf) {
			return out, nil
		}
		value = (float64(fund) / 3000000) / math.Sqrt(vf)
	}
	if !kRASP06Finite(value) {
		return out, nil
	}
	out.Status = "SYNTHETIC_SCALAR_REFERENCE_ONLY"
	out.ValueKnown = true
	out.Value = value
	return out, nil
}
