package historical

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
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
	if !SN50UnixSecond(reviewAt) {
		return sn50Absent(SN50Invalid, "LABEL_IDENTITY_OR_REVIEW")
	}
	if l.AvailableAt == 0 || (SN50UnixSecond(l.AvailableAt) && l.AvailableAt > reviewAt) {
		return sn50Absent(SN50Unknown, "LABEL_NOT_AVAILABLE")
	}
	if SN50UnixSecond(k.TargetAt) && reviewAt < k.TargetAt {
		return sn50Absent(SN50Pending, "HORIZON_NOT_MATURE")
	}
	if !k.Valid() || k.HorizonSeconds != m.HorizonSeconds || reviewAt < k.DecisionAt || !SN50Digest(l.EvidenceSHA) {
		return sn50Absent(SN50Invalid, "LABEL_IDENTITY_OR_REVIEW")
	}
	if !SN50UnixSecond(l.AvailableAt) || l.AvailableAt < k.TargetAt {
		return sn50Absent(SN50Invalid, "PREMATURE_LABEL")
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
	if x := sn50PredictionGate(m, p); x.Status != SN50Complete {
		return x
	}
	if !SN50UnixSecond(reviewAt) || reviewAt < p.Key.DecisionAt {
		return sn50Absent(SN50Invalid, "LABEL_IDENTITY_OR_REVIEW")
	}
	if reviewAt < p.Key.TargetAt {
		return sn50Absent(SN50Pending, "HORIZON_NOT_MATURE")
	}
	if l.AvailableAt == 0 || (SN50UnixSecond(l.AvailableAt) && l.AvailableAt > reviewAt) {
		return sn50Absent(SN50Unknown, "LABEL_NOT_AVAILABLE")
	}
	if p.Key != l.Key {
		return sn50Absent(SN50Invalid, "LABEL_KEY_MISMATCH")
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
	if donor.AvailableAt == 0 || (SN50UnixSecond(donor.AvailableAt) && donor.AvailableAt > reviewAt) {
		return sn50Absent(SN50Unknown, "LABEL_NOT_AVAILABLE")
	}
	if SN50UnixSecond(donor.Key.TargetAt) && donor.Key.TargetAt > reviewAt {
		return sn50Absent(SN50Pending, "HORIZON_NOT_MATURE")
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

const (
	SN50MaxEconomicRows = 2048 // independent transport cap (no predictive evidence authority)
	SN50MaxLabelRows    = 256  // transport bound includes retrospective unavailable rows
	SN50MaxCohort       = 64   // JLM1471/KRAEX07 frozen fixture bound
	SN50MaxExternal     = 64
	SN50MinExternal     = 20
	SN50MaxBootstrap    = 256
	SN50Hold            = "HOLD"
	SN50FixtureOnly     = "FIXTURE_ONLY"
	SN50Unavailable     = "UNAVAILABLE"
)

type SN50Permutation struct{ SampleID, DonorID string }
type SN50ExternalSource struct{ SourceID, IndependenceID, SourceRefSHA, ModelVersion, FeatureVersion string }

// Existing JLM1471 typed manifest provides the logical key, data/version,
// arm specifications, and independently preregistered fixture roster.
// This adapter fixes one seed/forecast per expected fixture, and only
// adds scoring-specific metadata; it is not a new experiment registry.
type SN50CohortPlan struct {
	Manifest                  JLM1471Manifest
	Metric                    SN50MetricSpec
	WindowID                  string
	PreregisteredAt, ReviewAt int64
	Keys                      []SN50Key
	MaskArmIDs                [8]string
	ControlArmID              string
	Permutation               []SN50Permutation
	BootstrapSeed             int64
	BlockLength               float64
	Replicates                int
	ExternalSources           []SN50ExternalSource
	MinExternalSources        int
}

// Frozen mask semantics: 1 State64, 2 consensus divergence, 4 funding flow.
func SN50MaskSpecSHA(mask int, featureSetSHA string) (string, error) {
	if mask < 0 || mask > 7 || !SN50Digest(featureSetSHA) {
		return "", errors.New("invalid mask identity")
	}
	return SN50Hash("SN50/mask/v2", struct {
		Mask          int
		FeatureSetSHA string
	}{mask, featureSetSHA})
}
func SN50PermutationSHA(p []SN50Permutation) (string, error) {
	if len(p) < 2 || len(p) > SN50MaxCohort {
		return "", errors.New("permutation bound")
	}
	c := append([]SN50Permutation(nil), p...)
	sort.Slice(c, func(i, j int) bool { return c[i].SampleID < c[j].SampleID })
	seen, donors := map[string]bool{}, map[string]bool{}
	for _, x := range c {
		if !SN50Identifier(x.SampleID) || !SN50Identifier(x.DonorID) || x.SampleID == x.DonorID || seen[x.SampleID] || donors[x.DonorID] {
			return "", errors.New("permutation not a derangement")
		}
		seen[x.SampleID] = true
		donors[x.DonorID] = true
	}
	for d := range donors {
		if !seen[d] {
			return "", errors.New("permutation outside cohort")
		}
	}
	return SN50Hash("SN50/frozen-label-derangement/v2", c)
}

type SN50Stratum struct {
	Asset, WindowID, Direction, MarketState string
	HorizonSeconds                          int64
}

func sn50Stratum(k SN50Key) SN50Stratum {
	return SN50Stratum{k.Asset, k.WindowID, k.DirectionStratum, k.StateStratum, k.HorizonSeconds}
}
func sn50KeyLess(a, b SN50Key) bool {
	if a.Asset != b.Asset {
		return a.Asset < b.Asset
	}
	if a.HorizonSeconds != b.HorizonSeconds {
		return a.HorizonSeconds < b.HorizonSeconds
	}
	if a.WindowID != b.WindowID {
		return a.WindowID < b.WindowID
	}
	if a.DirectionStratum != b.DirectionStratum {
		return a.DirectionStratum < b.DirectionStratum
	}
	if a.StateStratum != b.StateStratum {
		return a.StateStratum < b.StateStratum
	}
	if a.DecisionAt != b.DecisionAt {
		return a.DecisionAt < b.DecisionAt
	}
	return a.SampleID < b.SampleID
}

type sn50BoundPlan struct {
	sha, manifestKey string
	keys             []SN50Key
	wanted           map[string]SN50Key
	donors           map[string]string
	armSpec          [8]string
	sources          []SN50ExternalSource
}

func sn50BindPlan(p SN50CohortPlan) (sn50BoundPlan, error) {
	bad := func() (sn50BoundPlan, error) {
		return sn50BoundPlan{}, errors.New("INVALID frozen SN50 manifest/cohort/metric design")
	}
	m := p.Manifest
	mk, err := m.LogicalKey()
	if err != nil || m.Spec.EvidenceClass != "SYNTHETIC" ||
		(m.Spec.Split != "DEVELOPMENT" && m.Spec.Split != "VALIDATION") ||
		!SN50Identifier(p.WindowID) || !SN50UnixSecond(p.PreregisteredAt) || !SN50UnixSecond(p.ReviewAt) ||
		p.PreregisteredAt > m.Spec.DecisionAt || len(p.Keys) < 2 || len(p.Keys) > SN50MaxCohort ||
		p.Metric.HorizonSeconds != m.Spec.HorizonSeconds || !SN50Finite(p.BlockLength) || p.BlockLength < 1 || p.BlockLength > float64(SN50MaxCohort) ||
		p.Replicates < 2 || p.Replicates > SN50MaxBootstrap || len(p.ExternalSources) > SN50MaxExternal ||
		p.MinExternalSources < SN50MinExternal || p.MinExternalSources > SN50MaxExternal {
		return bad()
	}
	mh, err := SN50MetricSHA(p.Metric)
	if err != nil || mh != m.Spec.MetricSchemaSHA256 {
		return bad()
	}
	ctrl, err := SN50PermutationSHA(p.Permutation)
	if err != nil || len(p.Permutation) != len(p.Keys) {
		return bad()
	}
	if len(m.Spec.Arms) != 9 || len(m.Spec.BaselineIDs) != 1 || m.Spec.BaselineIDs[0] != p.MaskArmIDs[0] ||
		len(m.Spec.PairedMatrix.Seeds) != 1 || len(m.Spec.PairedMatrix.FixtureIDs) != len(p.Keys) {
		return bad()
	}
	arms := map[string]JLM1471Arm{}
	for _, a := range m.Spec.Arms {
		arms[a.ID] = a
	}
	seenArm := map[string]bool{}
	out := sn50BoundPlan{manifestKey: mk, keys: append([]SN50Key(nil), p.Keys...), wanted: map[string]SN50Key{}, donors: map[string]string{}, sources: append([]SN50ExternalSource{}, p.ExternalSources...)}
	for mask, id := range p.MaskArmIDs {
		a, ok := arms[id]
		digest, e := SN50MaskSpecSHA(mask, m.Spec.FeatureSetSHA256)
		if !ok || seenArm[id] || e != nil || a.SpecSHA256 != digest ||
			(mask == 0 && (a.Role != "BASELINE" || a.CompareTo != "")) ||
			(mask > 0 && (a.Role != "CANDIDATE" || a.CompareTo != p.MaskArmIDs[0])) {
			return bad()
		}
		seenArm[id] = true
		out.armSpec[mask] = digest
	}
	c, ok := arms[p.ControlArmID]
	if !ok || seenArm[p.ControlArmID] || c.Role != "NEGATIVE_CONTROL" ||
		c.CompareTo != p.MaskArmIDs[0] || c.SpecSHA256 != ctrl {
		return bad()
	}
	type event struct {
		asset string
		time  int64
	}
	events := map[event]bool{}
	fixtures := map[string]bool{}
	for _, id := range m.Spec.PairedMatrix.FixtureIDs {
		fixtures[id] = true
	}
	for _, k := range out.keys {
		ev := event{k.Asset, k.DecisionAt}
		if !k.Valid() || k.Asset != m.Request.Contract || k.HorizonSeconds != p.Metric.HorizonSeconds || k.WindowID != p.WindowID || k.DataSHA != m.Spec.DataSnapshotSHA256 ||
			k.DecisionAt < m.Spec.DecisionAt || k.DecisionAt < p.PreregisteredAt || k.DecisionAt < p.Manifest.Request.Start.Unix() ||
			k.TargetAt >= m.Request.End.Unix() || p.ReviewAt < k.DecisionAt || events[ev] || !fixtures[k.SampleID] {
			return bad()
		}
		if _, ok := out.wanted[k.SampleID]; ok {
			return bad()
		}
		events[ev] = true
		out.wanted[k.SampleID] = k
	}
	for _, x := range p.Permutation {
		a, aok := out.wanted[x.SampleID]
		b, bok := out.wanted[x.DonorID]
		if !aok || !bok || a.Asset != b.Asset || a.HorizonSeconds != b.HorizonSeconds || a.WindowID != b.WindowID {
			return bad()
		}
		out.donors[x.SampleID] = x.DonorID
	}
	sort.Slice(out.keys, func(i, j int) bool { return sn50KeyLess(out.keys[i], out.keys[j]) })
	sort.Slice(out.sources, func(i, j int) bool { return out.sources[i].SourceID < out.sources[j].SourceID })
	ids, groups, refs := map[string]bool{}, map[string]bool{}, map[string]bool{}
	for _, s := range out.sources {
		if !SN50Identifier(s.SourceID) || !SN50Identifier(s.IndependenceID) || !SN50Digest(s.SourceRefSHA) ||
			!SN50Identifier(s.ModelVersion) || !SN50Identifier(s.FeatureVersion) || s.SourceID == m.Request.Source || s.IndependenceID == m.Request.Source ||
			s.SourceRefSHA == m.Spec.SourceRefSHA256 || ids[s.SourceID] || groups[s.IndependenceID] || refs[s.SourceRefSHA] {
			return bad()
		}
		ids[s.SourceID] = true
		groups[s.IndependenceID] = true
		refs[s.SourceRefSHA] = true
	}
	// The JLM logical key already commits to world, data, code, metric and
	// the exact mask/control arm specifications. Freeze scoring parameters
	// and the chronological key roster without duplicating that identity.
	out.sha, err = SN50Hash("SN50/cohort/v2", struct {
		Manifest, Metric, Window, Control string
		MaskArms                          [8]string
		PreregisteredAt, ReviewAt, Seed   int64
		Keys                              []SN50Key
		Block                             float64
		Replicates, MinSources            int
		Sources                           []SN50ExternalSource
	}{mk, mh, p.WindowID, ctrl, p.MaskArmIDs, p.PreregisteredAt, p.ReviewAt, p.BootstrapSeed, out.keys, p.BlockLength, p.Replicates, p.MinExternalSources, out.sources})
	if err != nil {
		return bad()
	}
	return out, nil
}
func SN50CohortSHA(p SN50CohortPlan) (string, error) { b, e := sn50BindPlan(p); return b.sha, e }

// Every explicit arm receipt carries its exact key, plan, mask spec and
// evidence identity. FAILED/MISSING never receives a synthetic zero score.
type SN50ArmReceipt struct {
	Key                                                     SN50Key
	PlanSHA, ArmID, ArmSpecSHA, EvidenceSHA, Status, Reason string
	Mask                                                    int
	Prediction                                              *SN50Prediction
}
type SN50ExternalReceipt struct {
	Key                                            SN50Key
	PlanSHA, SourceID, EvidenceSHA, Status, Reason string
	Prediction                                     *SN50Prediction
}

// Economic return is furnished independently by an existing net-cost ledger;
// it is not inferred from a prediction score, and never affects its ranking.
// It is a synthetic normalized return fraction, not an execution result.
type SN50EconomicReceipt struct {
	Key                                                                   SN50Key
	PlanSHA, ArmID, ArmSpecSHA, CostModelSHA, EvidenceSHA, Status, Reason string
	Mask                                                                  int
	AvailableAt                                                           int64
	NetReturn                                                             *float64
}
type SN50Cell struct {
	Key                                           SN50Key
	EvidenceSHA, LabelEvidenceSHA, Status, Reason string
	Known                                         bool
	Score                                         float64
}
type SN50Pair struct {
	Key                 SN50Key
	Baseline, Candidate float64
	Difference          SN50Difference
}
type SN50MaskResult struct {
	Mask, Expected, Scored, Matched      int
	DiscardReasons                       map[string]int
	Cells                                []SN50Cell
	Pairs                                []SN50Pair
	MeanKnown                            bool
	MeanDelta                            float64
	UncertaintyKnown                     bool
	UncertaintyMethod, UncertaintyReason string
	P025, P975                           float64
}
type SN50EconomicResult struct {
	Mask, Expected, Known, Matched int
	DiscardReasons                 map[string]int
	Cells                          []SN50Cell
	MeanKnown                      bool
	MeanNetReturn, MeanNetDelta    float64
}
type SN50ExternalCoverage struct {
	SourceID         string
	Expected, Scored int
	DiscardReasons   map[string]int
	Cells            []SN50Cell
}
type SN50ExternalRank struct {
	SourceID    string
	Rank        int
	MeanScore   float64
	OwnBaseline bool
}
type SN50ExternalResult struct {
	Status, Reason string
	Coverage       []SN50ExternalCoverage
	Ranking        []SN50ExternalRank
}
type SN50StratumResult struct {
	Stratum                                            SN50Stratum
	Expected, Matched, ControlMatched, EconomicMatched int
	Status, ControlStatus, EconomicStatus              string
	Masks, ControlMasks                                [8]SN50MaskResult
	Economic                                           [8]SN50EconomicResult
	External                                           SN50ExternalResult
}
type SN50Comparison struct {
	Status, Reason, PlanSHA, LogicalExperimentKey, MetricKind, MetricDirection, MetricClass string
	Expected, Matched                                                                       int
	EconomicEnvelopeReasons                                                                 map[string]int
	Strata                                                                                  []SN50StratumResult
}

type sn50MaskKey struct {
	id   string
	mask int
}
type sn50ExtKey struct{ id, source string }

func sn50Empty(k SN50Key, status, reason string) SN50Cell {
	return SN50Cell{Key: k, Status: status, Reason: reason}
}
func sn50Cell(k SN50Key, ev, lab string, x SN50Score) SN50Cell {
	return SN50Cell{Key: k, EvidenceSHA: ev, LabelEvidenceSHA: lab, Status: x.Status, Reason: x.Reason, Known: x.Known, Score: x.Value}
}
func sn50FailureStatus(status string) bool { return status == SN50Failed || status == SN50Missing }
func sn50PredictCell(p SN50CohortPlan, k SN50Key, ev, status, reason string, pred *SN50Prediction, source, model, features string, label *SN50Label, donor *SN50Label, control bool) SN50Cell {
	c := sn50Empty(k, status, reason)
	c.EvidenceSHA = ev
	if sn50FailureStatus(status) {
		if pred != nil || !SN50Identifier(reason) {
			c.Status = SN50Invalid
			c.Reason = "INVALID_FAILURE_RECEIPT"
		}
		return c
	}
	if status != SN50Complete || reason != "" || pred == nil || pred.Key != k || pred.EvidenceSHA != ev || pred.SourceID != source ||
		pred.ModelVersion != model || pred.FeatureVersion != features {
		c.Status = SN50Invalid
		c.Reason = "PREDICTION_VERSION_OR_RECEIPT"
		return c
	}
	// Own mask forecasts use the actual manifest's one frozen feature
	// snapshot; a later decision does not grant access to later revisions.
	// Independently declared external sources have their own provenance and
	// must still pass their per-forecast decision-time gate.
	if source == p.Manifest.Request.Source && pred.FeatureAvailableAt > p.Manifest.Request.DataCutoff {
		c.Status = SN50Invalid
		c.Reason = "FROZEN_FEATURE_CUTOFF"
		return c
	}
	if gate := sn50PredictionGate(p.Metric, *pred); gate.Status != SN50Complete {
		c.Status = gate.Status
		c.Reason = gate.Reason
		return c
	}
	if p.ReviewAt < k.TargetAt {
		c.Status = SN50Pending
		c.Reason = "HORIZON_NOT_MATURE"
		return c
	}
	if label == nil {
		c.Status = SN50Unknown
		c.Reason = "ABSENT_LABEL"
		return c
	}
	if control {
		if donor == nil {
			c.Status = SN50Unknown
			c.Reason = "ABSENT_PERMUTED_LABEL"
			return c
		}
		return sn50Cell(k, ev, donor.EvidenceSHA, SN50ScorePermutedLabel(p.Metric, *pred, *label, *donor, p.ReviewAt))
	}
	return sn50Cell(k, ev, label.EvidenceSHA, SN50ScoreForecast(p.Metric, *pred, *label, p.ReviewAt))
}
func sn50EconomicCell(p SN50CohortPlan, k SN50Key, r SN50EconomicReceipt) SN50Cell {
	c := sn50Empty(k, r.Status, r.Reason)
	c.EvidenceSHA = r.EvidenceSHA
	if r.CostModelSHA != p.Manifest.Spec.CostModelSHA256 {
		c.Status = SN50Invalid
		c.Reason = "ECONOMIC_COST_MISMATCH"
		return c
	}
	if r.AvailableAt != 0 && (!SN50UnixSecond(r.AvailableAt) || r.AvailableAt < k.TargetAt) {
		c.Status = SN50Invalid
		c.Reason = "PREMATURE_ECONOMIC_RECEIPT"
		return c
	}
	if p.ReviewAt < k.TargetAt {
		c.Status = SN50Pending
		c.Reason = "ECONOMIC_HORIZON_PENDING"
		return c
	}
	if r.AvailableAt == 0 || r.AvailableAt > p.ReviewAt {
		c.Status = SN50Unknown
		c.Reason = "ECONOMIC_UNAVAILABLE"
		return c
	}
	if sn50FailureStatus(r.Status) {
		if r.NetReturn != nil || !SN50Identifier(r.Reason) {
			c.Status = SN50Invalid
			c.Reason = "INVALID_ECONOMIC_FAILURE"
		}
		return c
	}
	if r.Status != SN50Complete || r.Reason != "" || r.NetReturn == nil ||
		!SN50Bounded(*r.NetReturn) || *r.NetReturn < -1 {
		c.Status = SN50Invalid
		c.Reason = "INVALID_ECONOMIC_RETURN"
		return c
	}
	c.Known = true
	c.Score = *r.NetReturn
	return c
}
func sn50Mean(xs []float64) (float64, bool) {
	if len(xs) == 0 {
		return 0, false
	}
	sum := new(big.Rat)
	for _, v := range xs {
		if !SN50Bounded(v) {
			return 0, false
		}
		sum.Add(sum, new(big.Rat).SetFloat64(v))
	}
	sum.Quo(sum, big.NewRat(int64(len(xs)), 1))
	f, _ := sum.Float64()
	return f, SN50Bounded(f) && !(f == 0 && sum.Sign() != 0)
}
func sn50AllKnown(cells [8]SN50Cell) bool {
	for _, c := range cells {
		if !c.Known {
			return false
		}
	}
	return true
}
func sn50ScoreReason(c SN50Cell) string {
	if c.Reason != "" {
		return c.Status + ":" + c.Reason
	}
	return c.Status
}

type sn50Case struct {
	key                        SN50Key
	primary, control, economic [8]SN50Cell
	external                   map[string]SN50Cell
}

func sn50Summaries(p SN50CohortPlan, rows []sn50Case, control bool) (out [8]SN50MaskResult, matched int) {
	for mask := 0; mask < 8; mask++ {
		out[mask] = SN50MaskResult{Mask: mask, Expected: len(rows), DiscardReasons: map[string]int{}}
	}
	for _, r := range rows {
		cells := r.primary
		complete := sn50AllKnown(r.primary)
		if control {
			cells = r.control
			complete = complete && sn50AllKnown(r.control)
		}
		var diffs [8]SN50Difference
		if complete {
			for m := range cells {
				d, err := SN50PairedDifference(p.Metric, cells[0].Score, cells[m].Score)
				if err != nil {
					complete = false
					break
				}
				diffs[m] = d
			}
		}
		if complete {
			matched++
		}
		for mask, c := range cells {
			x := &out[mask]
			x.Cells = append(x.Cells, c)
			if c.Known {
				x.Scored++
			}
			if complete {
				x.Pairs = append(x.Pairs, SN50Pair{r.key, cells[0].Score, c.Score, diffs[mask]})
				x.Matched++
			} else if !c.Known {
				x.DiscardReasons[sn50ScoreReason(c)]++
			} else {
				x.DiscardReasons["INCOMPLETE_MATCHED_COHORT"]++
			}
		}
	}
	for i := range out {
		x := &out[i]
		ds := make([]float64, len(x.Pairs))
		for j, r := range x.Pairs {
			ds[j] = r.Difference.Delta
		}
		x.MeanDelta, x.MeanKnown = sn50Mean(ds)
		x.UncertaintyReason = "INSUFFICIENT_MATCHED_ROWS_OR_BLOCK"
		if len(ds) >= 2 && float64(len(ds)) >= p.BlockLength && x.MeanKnown {
			x.UncertaintyReason = "BOOTSTRAP_UNAVAILABLE"
			b, e := StationaryBootstrapPairedMean(ds, p.BootstrapSeed, p.BlockLength, p.Replicates)
			if e == nil && SN50Bounded(b.P025) && SN50Bounded(b.P975) {
				x.UncertaintyKnown = true
				x.UncertaintyReason = ""
				x.UncertaintyMethod = "DESCRIPTIVE_STATIONARY_BOOTSTRAP_COMPLETE_CASES"
				x.P025 = b.P025
				x.P975 = b.P975
			}
		}
	}
	return
}
func sn50EconomicSummary(rows []sn50Case) (out [8]SN50EconomicResult, matched int) {
	var net, delta [8][]float64
	for i := range out {
		out[i] = SN50EconomicResult{Mask: i, Expected: len(rows), DiscardReasons: map[string]int{}}
	}
	for _, r := range rows {
		complete := sn50AllKnown(r.economic)
		if complete {
			for _, c := range r.economic {
				if !SN50Bounded(c.Score - r.economic[0].Score) {
					complete = false
					break
				}
			}
		}
		if complete {
			matched++
		}
		for i, c := range r.economic {
			x := &out[i]
			x.Cells = append(x.Cells, c)
			if c.Known {
				x.Known++
			}
			if complete {
				x.Matched++
				net[i] = append(net[i], c.Score)
				delta[i] = append(delta[i], c.Score-r.economic[0].Score)
			} else if !c.Known {
				x.DiscardReasons[sn50ScoreReason(c)]++
			} else {
				x.DiscardReasons["INCOMPLETE_ECONOMIC_COHORT"]++
			}
		}
	}
	for i := range out {
		x := &out[i]
		a, aok := sn50Mean(net[i])
		b, bok := sn50Mean(delta[i])
		if aok && bok {
			x.MeanKnown = true
			x.MeanNetReturn = a
			x.MeanNetDelta = b
		}
	}
	return
}
func sn50ExternalSummary(p SN50CohortPlan, rows []sn50Case, sources []SN50ExternalSource, matched int) SN50ExternalResult {
	out := SN50ExternalResult{Status: SN50Unavailable, Reason: "INSUFFICIENT_SOURCE_OR_COHORT_COVERAGE"}
	eligible := len(sources) >= p.MinExternalSources && matched == len(rows)
	ranks := make([]SN50ExternalRank, 0, len(sources)+1)
	for _, s := range sources {
		cov := SN50ExternalCoverage{SourceID: s.SourceID, Expected: len(rows), DiscardReasons: map[string]int{}}
		values := make([]float64, 0, len(rows))
		for _, r := range rows {
			c := r.external[s.SourceID]
			cov.Cells = append(cov.Cells, c)
			if c.Known {
				cov.Scored++
				values = append(values, c.Score)
			} else {
				cov.DiscardReasons[sn50ScoreReason(c)]++
			}
		}
		out.Coverage = append(out.Coverage, cov)
		mean, ok := sn50Mean(values)
		if !ok || cov.Scored != len(rows) {
			eligible = false
		}
		ranks = append(ranks, SN50ExternalRank{SourceID: s.SourceID, MeanScore: mean})
	}
	if !eligible {
		return out
	}
	own := make([]float64, len(rows))
	for i, r := range rows {
		own[i] = r.primary[0].Score
	}
	v, ok := sn50Mean(own)
	if !ok {
		return out
	}
	ranks = append(ranks, SN50ExternalRank{SourceID: p.Manifest.Request.Source, MeanScore: v, OwnBaseline: true})
	sort.Slice(ranks, func(i, j int) bool {
		if ranks[i].MeanScore == ranks[j].MeanScore {
			return ranks[i].SourceID < ranks[j].SourceID
		}
		if p.Metric.Direction == SN50Higher {
			return ranks[i].MeanScore > ranks[j].MeanScore
		}
		return ranks[i].MeanScore < ranks[j].MeanScore
	})
	for i := range ranks {
		if i > 0 && ranks[i].MeanScore == ranks[i-1].MeanScore {
			ranks[i].Rank = ranks[i-1].Rank
		} else {
			ranks[i].Rank = i + 1
		}
	}
	out.Status = SN50FixtureOnly
	out.Reason = ""
	out.Ranking = ranks
	return out
}

// No inference from undeclared rows or missing groups. Every preregistered
// fixture/mask is retained; summaries only use rows complete across all eight.
// The negative control uses the independently frozen label derangement, and
// a separate economic ledger panel never feeds predictive scores.
func CompareSynthScoresV2(p SN50CohortPlan, expectedSHA string, labels []SN50Label, receipts []SN50ArmReceipt, external []SN50ExternalReceipt, economic []SN50EconomicReceipt) (SN50Comparison, error) {
	b, err := sn50BindPlan(p)
	if err != nil || expectedSHA != b.sha || len(labels) > SN50MaxLabelRows || len(receipts) > len(b.keys)*8 || len(external) > len(b.keys)*len(b.sources) {
		return SN50Comparison{Status: "INVALID", Reason: "PLAN_OR_ENVELOPE"}, errors.New("invalid frozen comparison envelope")
	}
	invalid := func(reason string) (SN50Comparison, error) {
		return SN50Comparison{Status: "INVALID", Reason: reason, PlanSHA: b.sha, LogicalExperimentKey: b.manifestKey, Expected: len(b.keys)}, fmt.Errorf("invalid SN50 receipt: %s", reason)
	}
	keyOK := func(k SN50Key) bool { x, ok := b.wanted[k.SampleID]; return ok && x == k }
	seen := map[string]bool{}
	unique := func(d string) bool {
		if !SN50Digest(d) || seen[d] {
			return false
		}
		seen[d] = true
		return true
	}
	labelMap := map[string]SN50Label{}
	for _, l := range labels {
		// Retrospective rows outside the reviewed as-of evidence set are
		// excluded before any identity, payload, or digest inspection.
		// The absolute transport cap above bounds work independently.
		if l.AvailableAt == 0 || (SN50UnixSecond(l.AvailableAt) && l.AvailableAt > p.ReviewAt) {
			continue
		}
		if expected, ok := b.wanted[l.Key.SampleID]; ok && expected.TargetAt > p.ReviewAt {
			continue
		}
		if SN50UnixSecond(l.Key.TargetAt) && l.Key.TargetAt > p.ReviewAt {
			continue
		}
		if !keyOK(l.Key) || !unique(l.EvidenceSHA) {
			return invalid("LABEL_IDENTITY_OR_EVIDENCE")
		}
		if _, ok := labelMap[l.Key.SampleID]; ok {
			return invalid("DUPLICATE_LABEL")
		}
		labelMap[l.Key.SampleID] = l
	}
	armMap := map[sn50MaskKey]SN50ArmReceipt{}
	econMap := map[sn50MaskKey]SN50EconomicReceipt{}
	armOK := func(k SN50Key, mask int, plan, arm, armSpec, ev string) bool {
		return keyOK(k) && mask >= 0 && mask < 8 && plan == b.sha && p.MaskArmIDs[mask] == arm && b.armSpec[mask] == armSpec && unique(ev)
	}
	for _, r := range receipts {
		if !armOK(r.Key, r.Mask, r.PlanSHA, r.ArmID, r.ArmSpecSHA, r.EvidenceSHA) {
			return invalid("ARM_BINDING")
		}
		id := sn50MaskKey{r.Key.SampleID, r.Mask}
		if _, ok := armMap[id]; ok {
			return invalid("DUPLICATE_MASK_RECEIPT")
		}
		armMap[id] = r
	}
	sourceMap := map[string]SN50ExternalSource{}
	for _, s := range b.sources {
		sourceMap[s.SourceID] = s
	}
	extMap := map[sn50ExtKey]SN50ExternalReceipt{}
	for _, r := range external {
		if _, ok := sourceMap[r.SourceID]; !ok || !keyOK(r.Key) || r.PlanSHA != b.sha || !unique(r.EvidenceSHA) {
			return invalid("EXTERNAL_BINDING")
		}
		id := sn50ExtKey{r.Key.SampleID, r.SourceID}
		if _, ok := extMap[id]; ok {
			return invalid("DUPLICATE_EXTERNAL_RECEIPT")
		}
		extMap[id] = r
	}
	// Economic evidence is a separate, optional, retrospective panel. First
	// exclude all not-yet-visible rows, then audit visible identities in
	// its own ledger. A duplicate/colliding or malformed economic receipt
	// can make economic evidence unavailable, never invalidate valid
	// prediction labels/forecast receipts or manufacture an economic score.
	econBad := map[sn50MaskKey]string{}
	type econSlotAudit struct {
		count                                             int
		badAvailability, badBinding, badCost, badEvidence bool
		candidate                                         SN50EconomicReceipt
	}
	econSlots := map[sn50MaskKey]*econSlotAudit{}
	econOwners := map[string]map[sn50MaskKey]bool{}
	var econEnvelope map[string]int
	addEconEnvelope := func(reason string, n int) {
		if econEnvelope == nil {
			econEnvelope = map[string]int{}
		}
		econEnvelope[reason] += n
	}
	if len(economic) > SN50MaxEconomicRows {
		addEconEnvelope("ECONOMIC_TRANSPORT_BOUND", len(economic))
	} else {
		// Phase 1: collect every visible slot and all structurally bound
		// evidence ownership claims, including second arrivals for a slot.
		// Never pick a winning row based on its input arrival order.
		for _, r := range economic {
			if r.AvailableAt == 0 || (SN50UnixSecond(r.AvailableAt) && r.AvailableAt > p.ReviewAt) {
				continue
			}
			if expected, ok := b.wanted[r.Key.SampleID]; ok && expected.TargetAt > p.ReviewAt {
				continue
			}
			if SN50UnixSecond(r.Key.TargetAt) && r.Key.TargetAt > p.ReviewAt {
				continue
			}
			if !keyOK(r.Key) || r.Mask < 0 || r.Mask >= 8 {
				addEconEnvelope("ECONOMIC_UNREGISTERED_KEY_OR_MASK", 1)
				continue
			}
			id := sn50MaskKey{r.Key.SampleID, r.Mask}
			slot := econSlots[id]
			if slot == nil {
				slot = &econSlotAudit{}
				econSlots[id] = slot
			}
			slot.count++
			// An unlinked or invalid identity is diagnosed, but it cannot
			// establish ownership of another legitimate evidence digest.
			if !SN50UnixSecond(r.AvailableAt) || r.AvailableAt < r.Key.TargetAt {
				slot.badAvailability = true
				continue
			}
			if r.PlanSHA != b.sha || r.ArmID != p.MaskArmIDs[r.Mask] || r.ArmSpecSHA != b.armSpec[r.Mask] {
				slot.badBinding = true
				continue
			}
			if r.CostModelSHA != p.Manifest.Spec.CostModelSHA256 {
				slot.badCost = true
				continue
			}
			if !SN50Digest(r.EvidenceSHA) || seen[r.EvidenceSHA] {
				slot.badEvidence = true
				continue
			}
			if econOwners[r.EvidenceSHA] == nil {
				econOwners[r.EvidenceSHA] = map[sn50MaskKey]bool{}
			}
			econOwners[r.EvidenceSHA][id] = true
			slot.candidate = r // only consumed when count is exactly one
		}
		shared := map[sn50MaskKey]bool{}
		for _, owners := range econOwners {
			if len(owners) > 1 {
				for id := range owners {
					shared[id] = true
				}
			}
		}
		// Phase 2: audit the entire visible multiset with fixed reason
		// precedence. Every implicated distinct slot is quarantined before
		// any score or matched-economics denominator is accumulated.
		for id, slot := range econSlots {
			switch {
			case slot.count > 1:
				econBad[id] = "DUPLICATE_ECONOMIC_RECEIPT"
			case slot.badAvailability:
				econBad[id] = "INVALID_ECONOMIC_AVAILABILITY"
			case slot.badBinding:
				econBad[id] = "ECONOMIC_BINDING"
			case slot.badCost:
				econBad[id] = "ECONOMIC_COST_MISMATCH"
			case slot.badEvidence:
				econBad[id] = "ECONOMIC_EVIDENCE_IDENTITY"
			case shared[id]:
				econBad[id] = "DUPLICATE_ECONOMIC_EVIDENCE"
			default:
				econMap[id] = slot.candidate
			}
		}
	}
	getLabel := func(id string) *SN50Label {
		l, ok := labelMap[id]
		if !ok {
			return nil
		}
		return &l
	}
	all := make([]sn50Case, 0, len(b.keys))
	for _, k := range b.keys {
		r := sn50Case{key: k, external: map[string]SN50Cell{}}
		l, d := getLabel(k.SampleID), getLabel(b.donors[k.SampleID])
		for mask := 0; mask < 8; mask++ {
			id := sn50MaskKey{k.SampleID, mask}
			if a, ok := armMap[id]; ok {
				r.primary[mask] = sn50PredictCell(p, k, a.EvidenceSHA, a.Status, a.Reason, a.Prediction, p.Manifest.Request.Source, p.Manifest.Request.StrategyVersion, p.Manifest.Spec.FeatureVersion, l, nil, false)
				r.control[mask] = sn50PredictCell(p, k, a.EvidenceSHA, a.Status, a.Reason, a.Prediction, p.Manifest.Request.Source, p.Manifest.Request.StrategyVersion, p.Manifest.Spec.FeatureVersion, l, d, true)
			} else {
				r.primary[mask] = sn50Empty(k, SN50Missing, "ABSENT_MASK_RECEIPT")
				r.control[mask] = r.primary[mask]
			}
			if reason, ok := econBad[id]; ok {
				r.economic[mask] = sn50Empty(k, SN50Invalid, reason)
			} else if a, ok := econMap[id]; ok {
				r.economic[mask] = sn50EconomicCell(p, k, a)
			} else if p.ReviewAt < k.TargetAt {
				r.economic[mask] = sn50Empty(k, SN50Pending, "ECONOMIC_HORIZON_PENDING")
			} else {
				r.economic[mask] = sn50Empty(k, SN50Missing, "ABSENT_ECONOMIC_RECEIPT")
			}
		}
		for _, s := range b.sources {
			if a, ok := extMap[sn50ExtKey{k.SampleID, s.SourceID}]; ok {
				r.external[s.SourceID] = sn50PredictCell(p, k, a.EvidenceSHA, a.Status, a.Reason, a.Prediction, s.SourceID, s.ModelVersion, s.FeatureVersion, l, nil, false)
			} else {
				r.external[s.SourceID] = sn50Empty(k, SN50Missing, "ABSENT_EXTERNAL_RECEIPT")
			}
		}
		all = append(all, r)
	}
	out := SN50Comparison{Status: SN50FixtureOnly, PlanSHA: b.sha, LogicalExperimentKey: b.manifestKey, MetricKind: p.Metric.Kind, MetricDirection: p.Metric.Direction, MetricClass: p.Metric.Class(), Expected: len(all), EconomicEnvelopeReasons: econEnvelope}
	for i := 0; i < len(all); {
		stratum := sn50Stratum(all[i].key)
		j := i + 1
		for j < len(all) && sn50Stratum(all[j].key) == stratum {
			j++
		}
		rows := all[i:j]
		x := SN50StratumResult{Stratum: stratum, Expected: len(rows), Status: SN50FixtureOnly, ControlStatus: SN50FixtureOnly, EconomicStatus: SN50FixtureOnly}
		x.Masks, x.Matched = sn50Summaries(p, rows, false)
		x.ControlMasks, x.ControlMatched = sn50Summaries(p, rows, true)
		x.Economic, x.EconomicMatched = sn50EconomicSummary(rows)
		x.External = sn50ExternalSummary(p, rows, b.sources, x.ControlMatched)
		if x.Matched != len(rows) {
			x.Status = SN50Hold
			out.Status = SN50Hold
		}
		if x.ControlMatched != len(rows) {
			x.ControlStatus = SN50Hold
			out.Status = SN50Hold
		}
		if x.EconomicMatched != len(rows) || len(econEnvelope) != 0 {
			x.EconomicStatus = SN50Unavailable
		}
		out.Matched += x.Matched
		out.Strata = append(out.Strata, x)
		i = j
	}
	if out.Status == SN50Hold {
		out.Reason = "INCOMPLETE_PREREGISTERED_PAIRED_OR_CONTROL_COHORT; MATCHED SUBSET DESCRIPTIVE ONLY"
	}
	return out, nil
}

// SN50PairAuditJSON is a bounded data-only handoff for the KTB cache
// validator. It exports primary and negative-control paired score ledgers
// and exact claimed means, not the historical evaluator, bootstrap,
// external rankings or economic ledger. The KTB package stays independent
// (standard library/domain only) and rechecks orientation/denominators.
type SN50AuditCell struct {
	Status, Reason string
	Known          bool
	Score          float64
	DeltaKnown     bool
	Delta          float64
}
type SN50AuditRow struct {
	Key              SN50Key
	Primary, Control [8]SN50AuditCell
}
type SN50AuditSummary struct {
	Mask, Expected, Scored, Matched int
	MeanKnown                       bool
	MeanDelta                       float64
}
type SN50AuditStratum struct {
	Stratum                           SN50Stratum
	Expected, Matched, ControlMatched int
	Status, ControlStatus             string
	Primary, Control                  [8]SN50AuditSummary
	Rows                              []SN50AuditRow
}
type SN50PairAudit struct {
	Schema, PlanSHA, LogicalExperimentKey, MetricKind, MetricDirection, Status string
	Expected, Matched                                                          int
	Strata                                                                     []SN50AuditStratum
}

func sn50AuditSummary(m SN50MaskResult) SN50AuditSummary {
	return SN50AuditSummary{m.Mask, m.Expected, m.Scored, m.Matched, m.MeanKnown, m.MeanDelta}
}
func sn50AuditPairs(m SN50MaskResult) (map[SN50Key]SN50Pair, error) {
	if len(m.Pairs) != m.Matched || len(m.Pairs) > SN50MaxCohort {
		return nil, errors.New("invalid pair count")
	}
	out := map[SN50Key]SN50Pair{}
	for _, p := range m.Pairs {
		if _, ok := out[p.Key]; ok {
			return nil, errors.New("duplicate pair")
		}
		out[p.Key] = p
	}
	return out, nil
}
func sn50AuditCell(c SN50Cell, base SN50Cell, pairs map[SN50Key]SN50Pair) (SN50AuditCell, error) {
	if !c.Key.Valid() || len(c.Status) > 32 || len(c.Reason) > 128 || !SN50Bounded(c.Score) {
		return SN50AuditCell{}, errors.New("unbounded audit cell")
	}
	out := SN50AuditCell{Status: c.Status, Reason: c.Reason, Known: c.Known, Score: c.Score}
	if p, ok := pairs[c.Key]; ok {
		if p.Baseline != base.Score || p.Candidate != c.Score || !SN50Bounded(p.Difference.Delta) {
			return SN50AuditCell{}, errors.New("pair/cell value mismatch")
		}
		out.DeltaKnown = true
		out.Delta = p.Difference.Delta
		delete(pairs, c.Key)
	}
	return out, nil
}
func SN50PairAuditJSON(r SN50Comparison) ([]byte, string, error) {
	if !SN50Digest(r.PlanSHA) || !SN50Digest(r.LogicalExperimentKey) || r.Expected < 1 || r.Expected > SN50MaxCohort ||
		len(r.Strata) == 0 || len(r.Strata) > r.Expected || len(r.MetricKind) > 32 || len(r.MetricDirection) > 32 || (r.Status != SN50FixtureOnly && r.Status != SN50Hold) {
		return nil, "", errors.New("invalid comparison handoff")
	}
	a := SN50PairAudit{Schema: "sn50.pair-ledger.v2", PlanSHA: r.PlanSHA, LogicalExperimentKey: r.LogicalExperimentKey, MetricKind: r.MetricKind, MetricDirection: r.MetricDirection, Status: r.Status, Expected: r.Expected, Matched: r.Matched}
	total := 0
	for _, s := range r.Strata {
		if s.Expected < 1 || s.Expected > r.Expected-total {
			return nil, "", errors.New("invalid stratum cardinality")
		}
		total += s.Expected
		x := SN50AuditStratum{Stratum: s.Stratum, Expected: s.Expected, Matched: s.Matched, ControlMatched: s.ControlMatched, Status: s.Status, ControlStatus: s.ControlStatus}
		var primary, control [8]map[SN50Key]SN50Pair
		for i := 0; i < 8; i++ {
			if len(s.Masks[i].Cells) != s.Expected || len(s.ControlMasks[i].Cells) != s.Expected {
				return nil, "", errors.New("missing stratum cells")
			}
			x.Primary[i] = sn50AuditSummary(s.Masks[i])
			x.Control[i] = sn50AuditSummary(s.ControlMasks[i])
			var e error
			primary[i], e = sn50AuditPairs(s.Masks[i])
			if e != nil {
				return nil, "", e
			}
			control[i], e = sn50AuditPairs(s.ControlMasks[i])
			if e != nil {
				return nil, "", e
			}
		}
		for j := 0; j < s.Expected; j++ {
			key := s.Masks[0].Cells[j].Key
			if !key.Valid() || sn50Stratum(key) != s.Stratum {
				return nil, "", errors.New("misbound audit stratum")
			}
			row := SN50AuditRow{Key: key}
			for i := 0; i < 8; i++ {
				p, c := s.Masks[i].Cells[j], s.ControlMasks[i].Cells[j]
				if p.Key != key || c.Key != key {
					return nil, "", errors.New("misaligned pair ledger")
				}
				var e error
				row.Primary[i], e = sn50AuditCell(p, s.Masks[0].Cells[j], primary[i])
				if e != nil {
					return nil, "", e
				}
				row.Control[i], e = sn50AuditCell(c, s.ControlMasks[0].Cells[j], control[i])
				if e != nil {
					return nil, "", e
				}
			}
			x.Rows = append(x.Rows, row)
		}
		for i := 0; i < 8; i++ {
			if len(primary[i]) != 0 || len(control[i]) != 0 {
				return nil, "", errors.New("unmatched pair ledger row")
			}
		}
		a.Strata = append(a.Strata, x)
	}
	if total != r.Expected {
		return nil, "", errors.New("incomplete audit roster")
	}
	raw, e := json.Marshal(a)
	if e != nil {
		return nil, "", e
	}
	sum := sha256.Sum256(raw)
	return raw, hex.EncodeToString(sum[:]), nil
}
