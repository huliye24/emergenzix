package strategy

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"math"
	"sort"
)

const KRASP01MaxItems = 256
const KRASP01MaxMillis int64 = 315360000000

type KRASP01Instrument struct{ ID, Venue, Base, Quote, Market string }
type KRASP01Feature struct {
	ID, Instrument, Schema, Version, Unit, Availability string
	MaxAgeMillis                                        int64
}
type KRASP01Factor struct {
	ID, Instrument, Schema, Version, Unit string
	Inputs                                []string
}
type KRASP01Parameter struct {
	ID    string
	Value float64
}
type KRASP01Spec struct {
	Scope, Card, Family, Version, Source, SourceSHA, Universe, DatasetSHA, SplitSHA, TimeUnit                                string
	FrozenAt, FirstObservationAt, StepMillis, LookbackMillis, ForecastHorizonMillis                                          int64
	Instruments                                                                                                              []KRASP01Instrument
	Features                                                                                                                 []KRASP01Feature
	Factors                                                                                                                  []KRASP01Factor
	Target, ScoreSemantics, ScoreUnit, Recipe, RecipeSHA, FitSHA, FitScope, TrainDatasetSHA, TrainSplitSHA, NormalizationSHA string
	TrainStart, TrainEnd, FitAvailableAt                                                                                     int64
	Parameters                                                                                                               []KRASP01Parameter
	DecisionLifecycleSHA, CostSHA, MarginSHA, RiskSHA, EvaluationSHA                                                         string
	Abstain                                                                                                                  bool
}

// Contract contains detached immutable canonical bytes as a string and digest.
// No runtime recipe, orders or evaluator.
type KRASP01Contract struct{ canonical, digest string }

func (s KRASP01Contract) KRASP01Hash() string          { return s.digest }
func (s KRASP01Contract) KRASP01CanonicalJSON() string { return s.canonical }
func kRASP01Token(s string) bool {
	if len(s) < 1 || len(s) > 128 {
		return false
	}
	for _, c := range s {
		if !(c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || c == '_' || c == '-' || c == '.' || c == '/') {
			return false
		}
	}
	return true
}
func kRASP01SHA(s string) bool {
	if len(s) != 64 || s == "0000000000000000000000000000000000000000000000000000000000000000" {
		return false
	}
	b, e := hex.DecodeString(s)
	return e == nil && hex.EncodeToString(b) == s
}
func kRASP01Card(s string) bool {
	if len(s) != 4 || s[0] != 'C' {
		return false
	}
	n := 0
	for j := 1; j < 4; j++ {
		if s[j] < '0' || s[j] > '9' {
			return false
		}
		n = n*10 + int(s[j]-'0')
	}
	return n >= 1 && n <= 312
}
func kRASP01Score(s, u string) bool {
	switch s {
	case "PROBABILITY":
		return u == "PROBABILITY_0_1"
	case "RANK":
		return u == "PERCENTILE_0_1"
	case "STANDARDIZED":
		return u == "Z_SCORE"
	case "RETURN_FORECAST":
		return u == "DECIMAL_SIMPLE_RETURN"
	}
	return false
}

// KRASP01Build freezes the declared structural identity. Unordered universe,
// feature census and parameter sets are sorted only on detached copies;
// ordered factor vector and per-factor input lists deliberately keep order.
// SHA references and chronology are caller declarations, not authenticity.
// No fitting, executable formula, real data, trade or risk configuration.
func KRASP01Build(p KRASP01Spec) (KRASP01Contract, error) {
	invalid := func() (KRASP01Contract, error) {
		return KRASP01Contract{}, fmt.Errorf("INVALID_OR_INCOMPLETE_HOLD KRASP01 synthetic contract")
	}
	if p.Scope != "SYNTHETIC_DEVELOPMENT" || !kRASP01Card(p.Card) || p.TimeUnit != "UTC_UNIX_MS" || !p.Abstain || p.FitScope != "TRAIN_ONLY" || !kRASP01Score(p.ScoreSemantics, p.ScoreUnit) || p.TrainStart <= 0 || p.TrainEnd <= p.TrainStart || p.FitAvailableAt < p.TrainEnd || p.FrozenAt < p.FitAvailableAt || p.FrozenAt >= p.FirstObservationAt || p.StepMillis <= 0 || p.StepMillis > KRASP01MaxMillis || p.LookbackMillis <= 0 || p.LookbackMillis > KRASP01MaxMillis || p.LookbackMillis%p.StepMillis != 0 || p.LookbackMillis > p.FirstObservationAt || p.ForecastHorizonMillis <= 0 || p.ForecastHorizonMillis > KRASP01MaxMillis || p.ForecastHorizonMillis%p.StepMillis != 0 || p.FirstObservationAt > math.MaxInt64-p.ForecastHorizonMillis || len(p.Instruments) < 1 || len(p.Instruments) > KRASP01MaxItems || len(p.Features) < 1 || len(p.Features) > KRASP01MaxItems || len(p.Factors) < 1 || len(p.Factors) > KRASP01MaxItems || len(p.Parameters) > KRASP01MaxItems {
		return invalid()
	}
	for _, s := range []string{p.Family, p.Version, p.Source, p.Universe, p.Target} {
		if !kRASP01Token(s) {
			return invalid()
		}
	}
	for _, s := range []string{p.SourceSHA, p.DatasetSHA, p.SplitSHA, p.RecipeSHA, p.FitSHA, p.TrainDatasetSHA, p.TrainSplitSHA, p.NormalizationSHA, p.DecisionLifecycleSHA, p.CostSHA, p.MarginSHA, p.RiskSHA, p.EvaluationSHA} {
		if !kRASP01SHA(s) {
			return invalid()
		}
	}
	if p.SplitSHA == p.TrainSplitSHA {
		return invalid()
	}
	switch p.Recipe {
	case "LINEAR", "PRECOMPUTED_SCORE", "TREE_MODEL", "NEURAL_SCORE":
	default:
		return invalid()
	}
	byInstrument := map[string]bool{}
	for _, v := range p.Instruments {
		if !kRASP01Token(v.ID) || !kRASP01Token(v.Venue) || !kRASP01Token(v.Base) || !kRASP01Token(v.Quote) || v.Base == v.Quote || v.Market != "PERPETUAL" || byInstrument[v.ID] {
			return invalid()
		}
		byInstrument[v.ID] = true
	}
	features := map[string]KRASP01Feature{}
	for _, v := range p.Features {
		if !kRASP01Token(v.ID) || !kRASP01Token(v.Instrument) || !byInstrument[v.Instrument] || !kRASP01Token(v.Schema) || !kRASP01Token(v.Version) || !kRASP01Token(v.Unit) || v.Availability != "ACTUAL_RECEIPT_AS_OF" || v.MaxAgeMillis < 0 || v.MaxAgeMillis > p.LookbackMillis {
			return invalid()
		}
		if _, ok := features[v.ID]; ok {
			return invalid()
		}
		features[v.ID] = v
	}
	factors := map[string]bool{}
	for _, v := range p.Factors {
		if !kRASP01Token(v.ID) || !kRASP01Token(v.Instrument) || !byInstrument[v.Instrument] || !kRASP01Token(v.Schema) || !kRASP01Token(v.Version) || !kRASP01Token(v.Unit) || factors[v.ID] || len(v.Inputs) < 1 || len(v.Inputs) > KRASP01MaxItems {
			return invalid()
		}
		factors[v.ID] = true
		seen := map[string]bool{}
		for _, id := range v.Inputs {
			if !kRASP01Token(id) {
				return invalid()
			}
			f, ok := features[id]
			if !ok || seen[id] || f.Instrument != v.Instrument {
				return invalid()
			}
			seen[id] = true
		}
	}
	seen := map[string]bool{}
	for _, v := range p.Parameters {
		if !kRASP01Token(v.ID) || seen[v.ID] || math.IsNaN(v.Value) || math.IsInf(v.Value, 0) || math.Abs(v.Value) > 1e12 {
			return invalid()
		}
		seen[v.ID] = true
	}
	p.Instruments = append([]KRASP01Instrument(nil), p.Instruments...)
	p.Features = append([]KRASP01Feature(nil), p.Features...)
	p.Parameters = append([]KRASP01Parameter{}, p.Parameters...)
	p.Factors = append([]KRASP01Factor(nil), p.Factors...)
	for j := range p.Factors {
		p.Factors[j].Inputs = append([]string(nil), p.Factors[j].Inputs...)
	}
	for j := range p.Parameters {
		if p.Parameters[j].Value == 0 {
			p.Parameters[j].Value = 0
		}
	}
	sort.Slice(p.Instruments, func(i, j int) bool { return p.Instruments[i].ID < p.Instruments[j].ID })
	sort.Slice(p.Features, func(i, j int) bool { return p.Features[i].ID < p.Features[j].ID })
	sort.Slice(p.Parameters, func(i, j int) bool { return p.Parameters[i].ID < p.Parameters[j].ID })
	b, e := json.Marshal(p)
	if e != nil {
		return invalid()
	}
	h := sha256.Sum256(append([]byte("KRASP01-canonical-v2\x00"), b...))
	return KRASP01Contract{canonical: string(b), digest: hex.EncodeToString(h[:])}, nil
}
