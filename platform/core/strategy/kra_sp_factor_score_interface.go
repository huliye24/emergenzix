package strategy

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"math"
)

const KRASP03MaxFactors = 256
const KRASP03MaxSpanMillis int64 = 315360000000

type KRASP03FactorSpec struct {
	ID, Schema, Version, Unit string
	Required                  bool
}
type KRASP03Plan struct {
	Scope, Market, Instrument, Venue, DatasetSHA, SplitSHA, ModelSHA, FitSHA, NormalizationSHA, FitDatasetSHA, FitSplitSHA, FitScope, Target, Semantics, ScoreUnit, TimeUnit string
	FrozenAt, TrainStart, TrainEnd, FitAvailableAt, ObservationAt, InputCutoff, DecisionAt, HorizonMillis, MaxScoreAgeMillis                                                 int64
	Factors                                                                                                                                                                  []KRASP03FactorSpec
}
type KRASP03Observation struct {
	ID, Schema, Version, Unit, Instrument, Venue, DatasetSHA, SplitSHA, Target, TimeUnit string
	At, InputCutoff, AvailableAt, HorizonMillis                                          int64
	Known                                                                                bool
	Value                                                                                float64
}
type KRASP03ScoreReceipt struct {
	PlanSHA, VectorSHA, ModelSHA, FitSHA, NormalizationSHA, Instrument, Venue, Target, Semantics, Unit, TimeUnit string
	HorizonMillis, ScoredAt, AvailableAt                                                                         int64
	Known                                                                                                        bool
	Value                                                                                                        float64
	ReceiptSHA                                                                                                   string
}
type KRASP03Report struct {
	Status, PlanSHA, VectorSHA, Semantics, Unit, Target string
	Expected, Received, Known, Unknown, RequiredMissing int
	HorizonMillis, DecisionAt                           int64
	ScoreKnown, ActualVerified, TradingPermitted        bool
	Score                                               float64
	Mask                                                []bool
}

func kRASP03Token(s string) bool {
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
func kRASP03SHA(s string) bool {
	if len(s) != 64 || s == "0000000000000000000000000000000000000000000000000000000000000000" {
		return false
	}
	b, e := hex.DecodeString(s)
	return e == nil && hex.EncodeToString(b) == s
}
func kRASP03Finite(v float64) bool { return !math.IsNaN(v) && !math.IsInf(v, 0) }
func kRASP03Hash(domain string, v any) string {
	b, e := json.Marshal(v)
	if e != nil {
		return ""
	}
	h := sha256.Sum256(append([]byte(domain+"\x00"), b...))
	return hex.EncodeToString(h[:])
}
func kRASP03Semantic(s, u string) bool {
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
func kRASP03ScoreBound(s string, v float64) bool {
	if !kRASP03Finite(v) {
		return false
	}
	switch s {
	case "PROBABILITY", "RANK":
		return v >= 0 && v <= 1
	case "RETURN_FORECAST":
		return v >= -1
	case "STANDARDIZED":
		return true
	}
	return false
}
func KRASP03PlanDigest(p KRASP03Plan) string {
	if p.Scope != "SYNTHETIC_DEVELOPMENT" || p.Market != "PERPETUAL" || p.TimeUnit != "UTC_UNIX_MS" || p.FitScope != "TRAIN_ONLY" || !kRASP03Semantic(p.Semantics, p.ScoreUnit) || p.TrainStart <= 0 || p.TrainEnd <= p.TrainStart || p.FitAvailableAt < p.TrainEnd || p.FrozenAt < p.FitAvailableAt || p.FrozenAt >= p.ObservationAt || p.InputCutoff < p.FrozenAt || p.InputCutoff > p.ObservationAt || p.DecisionAt < p.ObservationAt || p.HorizonMillis <= 0 || p.HorizonMillis > KRASP03MaxSpanMillis || p.ObservationAt > math.MaxInt64-p.HorizonMillis || p.DecisionAt >= p.ObservationAt+p.HorizonMillis || p.MaxScoreAgeMillis < 0 || p.MaxScoreAgeMillis > p.HorizonMillis || len(p.Factors) < 1 || len(p.Factors) > KRASP03MaxFactors {
		return ""
	}
	for _, x := range []string{p.Instrument, p.Venue, p.Target} {
		if !kRASP03Token(x) {
			return ""
		}
	}
	for _, x := range []string{p.DatasetSHA, p.SplitSHA, p.ModelSHA, p.FitSHA, p.NormalizationSHA, p.FitDatasetSHA, p.FitSplitSHA} {
		if !kRASP03SHA(x) {
			return ""
		}
	}
	if p.SplitSHA == p.FitSplitSHA {
		return ""
	}
	seen := map[string]bool{}
	required := false
	for _, f := range p.Factors {
		if !kRASP03Token(f.ID) || !kRASP03Token(f.Schema) || !kRASP03Token(f.Version) || !kRASP03Token(f.Unit) || seen[f.ID] {
			return ""
		}
		seen[f.ID] = true
		required = required || f.Required
	}
	if !required {
		return ""
	}
	return kRASP03Hash("KRASP03-plan-v1", p)
}

// Ordered input vector is exactly scoped to the frozen observation.
// Unknown slots must be explicit zero-payload masks; optional masked inputs
// may be consumed only if the frozen model declares them optional.
func KRASP03VectorDigest(p KRASP03Plan, rows []KRASP03Observation) string {
	plan := KRASP03PlanDigest(p)
	if plan == "" || len(rows) != len(p.Factors) {
		return ""
	}
	for j, r := range rows {
		f := p.Factors[j]
		if r.ID != f.ID || r.Schema != f.Schema || r.Version != f.Version || r.Unit != f.Unit || r.Instrument != p.Instrument || r.Venue != p.Venue || r.DatasetSHA != p.DatasetSHA || r.SplitSHA != p.SplitSHA || r.Target != p.Target || r.TimeUnit != p.TimeUnit || r.At != p.ObservationAt || r.InputCutoff != p.InputCutoff || r.HorizonMillis != p.HorizonMillis || !kRASP03Finite(r.Value) {
			return ""
		}
		if r.Known {
			if r.AvailableAt < r.At || r.AvailableAt > p.DecisionAt {
				return ""
			}
		} else if r.AvailableAt != 0 || r.Value != 0 {
			return ""
		}
	}
	return kRASP03Hash("KRASP03-vector-v1", struct {
		Plan string
		Rows []KRASP03Observation
	}{plan, rows})
}
func KRASP03ScoreDigest(s KRASP03ScoreReceipt) string {
	for _, x := range []string{s.PlanSHA, s.VectorSHA, s.ModelSHA, s.FitSHA, s.NormalizationSHA} {
		if !kRASP03SHA(x) {
			return ""
		}
	}
	for _, x := range []string{s.Instrument, s.Venue, s.Target} {
		if !kRASP03Token(x) {
			return ""
		}
	}
	if s.TimeUnit != "UTC_UNIX_MS" || !kRASP03Semantic(s.Semantics, s.Unit) || s.HorizonMillis <= 0 || s.HorizonMillis > KRASP03MaxSpanMillis || s.ScoredAt <= 0 || s.AvailableAt < s.ScoredAt || !s.Known || !kRASP03ScoreBound(s.Semantics, s.Value) {
		return ""
	}
	if s.ReceiptSHA != "" && !kRASP03SHA(s.ReceiptSHA) {
		return ""
	}
	s.ReceiptSHA = ""
	return kRASP03Hash("KRASP03-score-v1", s)
}

// Validate supplied model output, never perform fitting, forecast generation,
// probability calibration, factor calculation or conversion into positions.
// All SHA/times/masks are caller declarations and structural binding only.
func KRASP03Audit(p KRASP03Plan, rows []KRASP03Observation, score *KRASP03ScoreReceipt) (KRASP03Report, error) {
	bad := func() (KRASP03Report, error) {
		return KRASP03Report{Status: "INVALID"}, fmt.Errorf("invalid KRASP03 synthetic evidence")
	}
	plan := KRASP03PlanDigest(p)
	if plan == "" || len(rows) > KRASP03MaxFactors {
		return bad()
	}
	r := KRASP03Report{Status: "UNKNOWN", PlanSHA: plan, Semantics: p.Semantics, Unit: p.ScoreUnit, Target: p.Target, HorizonMillis: p.HorizonMillis, DecisionAt: p.DecisionAt, Expected: len(p.Factors), Received: len(rows)}
	if len(rows) == 0 && score == nil {
		r.Unknown = len(p.Factors)
		for _, f := range p.Factors {
			if f.Required {
				r.RequiredMissing++
			}
		}
		r.Mask = make([]bool, len(p.Factors))
		return r, nil
	}
	vector := KRASP03VectorDigest(p, rows)
	if vector == "" {
		return bad()
	}
	r.VectorSHA = vector
	latest := p.ObservationAt
	for j, v := range rows {
		r.Mask = append(r.Mask, v.Known)
		if v.Known {
			r.Known++
			if v.AvailableAt > latest {
				latest = v.AvailableAt
			}
		} else {
			r.Unknown++
			if p.Factors[j].Required {
				r.RequiredMissing++
			}
		}
	}
	if score == nil {
		return r, nil
	}
	s := *score
	if r.RequiredMissing > 0 || s.PlanSHA != plan || s.VectorSHA != vector || s.ModelSHA != p.ModelSHA || s.FitSHA != p.FitSHA || s.NormalizationSHA != p.NormalizationSHA || s.Instrument != p.Instrument || s.Venue != p.Venue || s.Target != p.Target || s.Semantics != p.Semantics || s.Unit != p.ScoreUnit || s.TimeUnit != p.TimeUnit || s.HorizonMillis != p.HorizonMillis || s.ScoredAt < latest || s.AvailableAt > p.DecisionAt || s.ScoredAt > p.DecisionAt || p.DecisionAt-s.ScoredAt > p.MaxScoreAgeMillis || s.ReceiptSHA == "" || s.ReceiptSHA != KRASP03ScoreDigest(s) {
		return bad()
	}
	r.Status = "SYNTHETIC_SCORE_RECEIPT_ONLY"
	r.ScoreKnown = true
	r.Score = s.Value
	return r, nil
}
