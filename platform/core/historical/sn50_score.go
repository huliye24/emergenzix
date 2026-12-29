package historical

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"math"
	"math/big"
	"sort"
	"strings"
	"time"
)

// Legacy price-path diagnostic. No direction, return, horizon or economic
// conclusion can be inferred from this API.
type ScoreResult struct{ TotalPctError float64 }
type ScoreSynthCrypto struct{}

var ErrLengthMismatch = errors.New("simulated and settled price slices have different lengths")
var ErrZeroSettled = errors.New("settled price contains zero value, cannot compute percent error")

const (
	SN50MaxMagnitude      = 1e12 // bounded synthetic numerical contract, not a market threshold
	SN50MaxPath           = 4096
	SN50Higher            = "HIGHER_IS_BETTER"
	SN50Lower             = "LOWER_IS_BETTER"
	SN50PriceMAPE         = "PRICE_MAPE"
	SN50ReturnMAE         = "RETURN_ABS_ERROR"
	SN50DirectionAccuracy = "DIRECTION_ACCURACY"
	SN50StateAccuracy     = "STATE_ACCURACY"
	SN50Complete          = "COMPLETE"
	SN50Unknown           = "UNKNOWN"
	SN50Pending           = "PENDING"
	SN50Invalid           = "INVALID"
	SN50Failed            = "FAILED"
	SN50Missing           = "MISSING"
)

func SN50Digest(s string) bool     { return jlm1471Digest(s, 64) }
func SN50Identifier(s string) bool { return jlm1471Identifier(s) }
func SN50UnixSecond(s int64) bool  { return jlm1471UnixSecond(s) }
func SN50Finite(v float64) bool    { return !math.IsNaN(v) && !math.IsInf(v, 0) }
func SN50Bounded(v float64) bool   { return SN50Finite(v) && math.Abs(v) <= SN50MaxMagnitude }

func sn50RatFloat(v *big.Rat) (float64, bool) {
	x, _ := v.Float64()
	return x, SN50Bounded(x) && !(x == 0 && v.Sign() != 0)
}
func sn50PriceError(p, a float64) (*big.Rat, error) {
	if a == 0 {
		return nil, ErrZeroSettled
	}
	if !SN50Bounded(p) || !SN50Bounded(a) || p <= 0 || a <= 0 {
		return nil, errors.New("invalid positive price")
	}
	pr, ar := new(big.Rat).SetFloat64(p), new(big.Rat).SetFloat64(a)
	d := new(big.Rat).Sub(pr, ar)
	d.Abs(d).Quo(d, ar).Mul(d, big.NewRat(100, 1))
	if _, ok := sn50RatFloat(d); !ok {
		return nil, errors.New("price error out of bounds")
	}
	return d, nil
}
func (ScoreSynthCrypto) Score(sim, settled []float64, _ time.Time) (ScoreResult, error) {
	if len(sim) != len(settled) {
		return ScoreResult{}, ErrLengthMismatch
	}
	if len(sim) == 0 || len(sim) > SN50MaxPath {
		return ScoreResult{}, errors.New("empty or oversized price path")
	}
	sum := new(big.Rat)
	for i, p := range sim {
		x, err := sn50PriceError(p, settled[i])
		if err != nil {
			return ScoreResult{}, err
		}
		sum.Add(sum, x)
	}
	sum.Quo(sum, big.NewRat(int64(len(sim)), 1))
	v, ok := sn50RatFloat(sum)
	if !ok {
		return ScoreResult{}, errors.New("price path mean out of bounds")
	}
	return ScoreResult{v}, nil
}

// A metric has one direction, one horizon and one version. Price diagnostics
// are separate from prediction scores; none is an economic return.
type SN50MetricSpec struct {
	Kind           string
	Direction      string
	Version        string
	HorizonSeconds int64
	StateLabels    []string // explicit vocabulary only for state accuracy
}

func (m SN50MetricSpec) Class() string {
	if m.Kind == SN50PriceMAPE {
		return "PRICE_DIAGNOSTIC"
	}
	return "PREDICTION"
}
func (m SN50MetricSpec) Validate() error {
	if !SN50Identifier(m.Version) || m.HorizonSeconds <= 0 || m.HorizonSeconds > 315360000 {
		return errors.New("invalid metric identity or horizon")
	}
	switch m.Kind {
	case SN50PriceMAPE, SN50ReturnMAE:
		if m.Direction != SN50Lower {
			return errors.New("loss must be lower-is-better")
		}
	case SN50DirectionAccuracy, SN50StateAccuracy:
		if m.Direction != SN50Higher {
			return errors.New("accuracy must be higher-is-better")
		}
	default:
		return errors.New("unsupported metric")
	}
	if m.Kind != SN50StateAccuracy {
		if len(m.StateLabels) != 0 {
			return errors.New("state vocabulary not applicable")
		}
		return nil
	}
	if len(m.StateLabels) < 2 || len(m.StateLabels) > 64 {
		return errors.New("invalid state vocabulary")
	}
	seen := map[string]bool{}
	for _, s := range m.StateLabels {
		if !SN50Identifier(s) || seen[s] || sn50UnknownState(s) {
			return errors.New("invalid/duplicate/unresolved state label")
		}
		seen[s] = true
	}
	return nil
}
func SN50Hash(domain string, v any) (string, error) {
	b, err := json.Marshal(v)
	if err != nil {
		return "", err
	}
	h := sha256.New()
	h.Write([]byte(domain))
	h.Write([]byte{0})
	h.Write(b)
	return hex.EncodeToString(h.Sum(nil)), nil
}
func SN50MetricSHA(m SN50MetricSpec) (string, error) {
	if err := m.Validate(); err != nil {
		return "", err
	}
	m.StateLabels = append([]string{}, m.StateLabels...)
	sort.Strings(m.StateLabels)
	return SN50Hash("SN50/metric/v2", m)
}

// Exact frozen sample identity. DirectionStratum and StateStratum are
// predeclared decision-time strata, never derived from realized outcomes.
type SN50Key struct {
	SampleID, Asset, WindowID, DirectionStratum, StateStratum string
	DataSHA, PathSHA                                          string
	DecisionAt, TargetAt, HorizonSeconds                      int64 // UTC Unix seconds
}

func (k SN50Key) Valid() bool {
	return SN50Identifier(k.SampleID) && SN50Identifier(k.Asset) && SN50Identifier(k.WindowID) &&
		SN50Identifier(k.DirectionStratum) && SN50Identifier(k.StateStratum) && SN50Digest(k.DataSHA) && SN50Digest(k.PathSHA) &&
		SN50UnixSecond(k.DecisionAt) && SN50UnixSecond(k.TargetAt) && k.HorizonSeconds > 0 && k.HorizonSeconds <= 315360000 &&
		k.TargetAt > k.DecisionAt && k.TargetAt-k.DecisionAt == k.HorizonSeconds
}

// Predicted return is a simple signed return fraction, not a price level or
// P&L; nil means absent. Price and state are separate optional observations.
type SN50Prediction struct {
	Key                                                             SN50Key
	SourceID, ModelVersion, FeatureVersion, EvidenceSHA             string
	FeatureEventAt, FeatureObservedAt, FeatureAvailableAt, IssuedAt int64
	Price, Return                                                   *float64
	State                                                           *string
}

// One shared realized label for all masks. Outcome time is never used to
// generate a forecast. Label availability before its target is invalid.
type SN50Label struct {
	Key                         SN50Key
	EvidenceSHA, Status, Reason string
	AvailableAt                 int64
	Price, Return               *float64
	State                       *string
}
type SN50Score struct {
	Status, Reason string
	Known          bool
	Value          float64
}

func sn50Absent(status, reason string) SN50Score { return SN50Score{Status: status, Reason: reason} }
func sn50ValidReturn(v float64) bool             { return SN50Bounded(v) && v >= -1 }
func sn50UnknownState(s string) bool {
	switch strings.ToUpper(s) {
	case "UNKNOWN", "MISSING", "PENDING", "INVALID", "FAILED":
		return true
	}
	return false
}
func sn50StateKnown(m SN50MetricSpec, s string) bool {
	for _, v := range m.StateLabels {
		if s == v {
			return true
		}
	}
	return false
}
func sn50PredictionGate(m SN50MetricSpec, p SN50Prediction) SN50Score {
	k := p.Key
	if m.Validate() != nil || !k.Valid() || k.HorizonSeconds != m.HorizonSeconds || !SN50Identifier(p.SourceID) ||
		!SN50Identifier(p.ModelVersion) || !SN50Identifier(p.FeatureVersion) || !SN50Digest(p.EvidenceSHA) ||
		!SN50UnixSecond(p.FeatureEventAt) || !SN50UnixSecond(p.FeatureObservedAt) || !SN50UnixSecond(p.FeatureAvailableAt) || p.IssuedAt != k.DecisionAt ||
		p.FeatureEventAt > p.FeatureObservedAt || p.FeatureObservedAt > p.FeatureAvailableAt || p.FeatureAvailableAt > p.IssuedAt {
		return sn50Absent(SN50Invalid, "PREDICTION_IDENTITY_OR_PIT")
	}
	if p.Price != nil && (!SN50Bounded(*p.Price) || *p.Price <= 0) || p.Return != nil && !sn50ValidReturn(*p.Return) ||
		p.State != nil && !SN50Identifier(*p.State) {
		return sn50Absent(SN50Invalid, "INVALID_PREDICTION_VALUE")
	}
	return SN50Score{Status: SN50Complete}
}
func sn50LabelGate(m SN50MetricSpec, l SN50Label, reviewAt int64) SN50Score {
	k := l.Key
	if !k.Valid() || k.HorizonSeconds != m.HorizonSeconds || !SN50UnixSecond(reviewAt) || reviewAt < k.DecisionAt ||
		!SN50Digest(l.EvidenceSHA) {
		return sn50Absent(SN50Invalid, "LABEL_IDENTITY_OR_REVIEW")
	}
	if l.AvailableAt != 0 && (!SN50UnixSecond(l.AvailableAt) || l.AvailableAt < k.TargetAt) {
		return sn50Absent(SN50Invalid, "PREMATURE_LABEL")
	}
	if reviewAt < k.TargetAt {
		return sn50Absent(SN50Pending, "HORIZON_NOT_MATURE")
	}
	if l.AvailableAt == 0 || l.AvailableAt > reviewAt {
		return sn50Absent(SN50Unknown, "LABEL_NOT_AVAILABLE")
	}
	switch l.Status {
	case SN50Missing, SN50Failed:
		if !SN50Identifier(l.Reason) || l.Price != nil || l.Return != nil || l.State != nil {
			return sn50Absent(SN50Invalid, "MALFORMED_FAILED_LABEL")
		}
		return sn50Absent(l.Status, l.Reason)
	case SN50Complete:
		if l.Reason != "" {
			return sn50Absent(SN50Invalid, "UNEXPECTED_LABEL_REASON")
		}
	default:
		return sn50Absent(SN50Invalid, "INVALID_LABEL_STATUS")
	}
	// Outcome payload is only inspected after maturity and availability.
	if l.Price != nil && (!SN50Bounded(*l.Price) || *l.Price <= 0) || l.Return != nil && !sn50ValidReturn(*l.Return) ||
		l.State != nil && !SN50Identifier(*l.State) {
		return sn50Absent(SN50Invalid, "INVALID_LABEL_VALUE")
	}
	return SN50Score{Status: SN50Complete}
}
func sn50Sign(v float64) int {
	if v < 0 {
		return -1
	}
	if v > 0 {
		return 1
	}
	return 0
}
func sn50Value(m SN50MetricSpec, p SN50Prediction, l SN50Label) SN50Score {
	var v float64
	switch m.Kind {
	case SN50PriceMAPE:
		if p.Price == nil || l.Price == nil {
			return sn50Absent(SN50Unknown, "MISSING_PRICE")
		}
		r, err := sn50PriceError(*p.Price, *l.Price)
		if err != nil {
			return sn50Absent(SN50Invalid, "PRICE_ERROR_BOUNDS")
		}
		v, _ = sn50RatFloat(r)
	case SN50ReturnMAE:
		if p.Return == nil || l.Return == nil {
			return sn50Absent(SN50Unknown, "MISSING_RETURN")
		}
		r := new(big.Rat).Sub(new(big.Rat).SetFloat64(*p.Return), new(big.Rat).SetFloat64(*l.Return))
		r.Abs(r)
		var ok bool
		v, ok = sn50RatFloat(r)
		if !ok {
			return sn50Absent(SN50Invalid, "RETURN_ERROR_BOUNDS")
		}
	case SN50DirectionAccuracy:
		if p.Return == nil || l.Return == nil {
			return sn50Absent(SN50Unknown, "MISSING_RETURN_DIRECTION")
		}
		if sn50Sign(*p.Return) == sn50Sign(*l.Return) {
			v = 1
		}
	case SN50StateAccuracy:
		if p.State == nil || l.State == nil {
			return sn50Absent(SN50Unknown, "MISSING_STATE")
		}
		if sn50UnknownState(*p.State) || sn50UnknownState(*l.State) {
			return sn50Absent(SN50Unknown, "UNRESOLVED_STATE")
		}
		if !sn50StateKnown(m, *p.State) || !sn50StateKnown(m, *l.State) {
			return sn50Absent(SN50Invalid, "UNREGISTERED_STATE")
		}
		if *p.State == *l.State {
			v = 1
		}
	default:
		return sn50Absent(SN50Invalid, "UNKNOWN_METRIC")
	}
	return SN50Score{Status: SN50Complete, Known: true, Value: v}
}

func SN50ScoreForecast(m SN50MetricSpec, p SN50Prediction, l SN50Label, reviewAt int64) SN50Score {
	if p.Key != l.Key {
		return sn50Absent(SN50Invalid, "LABEL_KEY_MISMATCH")
	}
	if x := sn50PredictionGate(m, p); x.Status != SN50Complete {
		return x
	}
	if x := sn50LabelGate(m, l, reviewAt); x.Status != SN50Complete {
		return x
	}
	return sn50Value(m, p, l)
}

// Explicit retrospective negative control; caller must also validate the
// preregistered permutation and cohort. The original recipient and donor
// labels both pass maturity and PIT checks. No donor time/identity is
// rewritten and no permuted payload can enter a decision.
func SN50ScorePermutedLabel(m SN50MetricSpec, p SN50Prediction, recipient, donor SN50Label, reviewAt int64) SN50Score {
	if x := SN50ScoreForecast(m, p, recipient, reviewAt); !x.Known {
		return x
	}
	a, b := recipient.Key, donor.Key
	if a.SampleID == b.SampleID || a.Asset != b.Asset || a.WindowID != b.WindowID || a.HorizonSeconds != b.HorizonSeconds || a.DataSHA != b.DataSHA {
		return sn50Absent(SN50Invalid, "UNBOUND_PERMUTED_LABEL")
	}
	if x := sn50LabelGate(m, donor, reviewAt); x.Status != SN50Complete {
		return x
	}
	return sn50Value(m, p, donor)
}

// Absolute oriented improvement remains meaningful at a zero baseline.
// Relative percent improvement is optional and never fabricated at zero
// denominator or outside finite representable bounds.
type SN50Difference struct {
	Delta         float64
	RelativeKnown bool
	RelativePct   float64
}

func SN50PairedDifference(m SN50MetricSpec, base, candidate float64) (SN50Difference, error) {
	if m.Validate() != nil || !SN50Bounded(base) || !SN50Bounded(candidate) || base < 0 || candidate < 0 ||
		((m.Kind == SN50DirectionAccuracy || m.Kind == SN50StateAccuracy) && (base > 1 || candidate > 1)) {
		return SN50Difference{}, errors.New("invalid metric score")
	}
	d := new(big.Rat).Sub(new(big.Rat).SetFloat64(candidate), new(big.Rat).SetFloat64(base))
	if m.Direction == SN50Lower {
		d.Neg(d)
	}
	v, ok := sn50RatFloat(d)
	if !ok {
		return SN50Difference{}, errors.New("paired difference out of bounds")
	}
	out := SN50Difference{Delta: v}
	if base != 0 {
		r := new(big.Rat).Quo(d, new(big.Rat).SetFloat64(base))
		r.Mul(r, big.NewRat(100, 1))
		out.RelativePct, out.RelativeKnown = sn50RatFloat(r)
		if !out.RelativeKnown {
			out.RelativePct = 0
		}
	}
	return out, nil
}
