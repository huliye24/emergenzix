package historical

// T326.1 / #1471: frozen offline experiment manifest. The existing
// HistExperimentKey provides the logical key; this adapter binds extra
// research fields into its input summaries. It is not another registry,
// runner, data authorization, trading policy or KRA-EX07 outcome gate.

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"math"
	"regexp"
	"sort"
	"strings"
	"time"
)

const (
	JLM1471Schema           = "jiangliu.experiment.v1"
	JLM1471MaxManifestBytes = 128 * 1024
	JLM1471MaxFeatures      = 128
	JLM1471MaxArms          = 32
	JLM1471MaxSummaries     = 32
	JLM1471ReservedSummary  = "jlm_manifest.v1"
)

var (
	jlm1471ID  = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9_.:-]{0,127}$`)
	jlm1471Hex = regexp.MustCompile(`^[0-9a-f]+$`)
)

type JLM1471Feature struct {
	ID            string `json:"id"`
	ContentSHA256 string `json:"content_sha256"`
	EventAt       int64  `json:"event_at"`
	AvailableAt   int64  `json:"available_at"`
}

// A control is a candidate arm with a frozen control-specific specification;
// it still needs an explicit baseline. No arm contains executable source.
type JLM1471Arm struct {
	ID         string `json:"id"`
	Role       string `json:"role"` // BASELINE, CANDIDATE, NEGATIVE_CONTROL
	SpecSHA256 string `json:"spec_sha256"`
	CompareTo  string `json:"compare_to"`
}

type JLM1471Spec struct {
	Schema             string `json:"schema"`
	ExperimentID       string `json:"experiment_id"`
	Version            string `json:"version"`
	HypothesisID       string `json:"hypothesis_id"`
	PreregistrationID  string `json:"preregistration_id"`
	Market             string `json:"market"`
	TimeframeSeconds   int64  `json:"timeframe_seconds"`
	HorizonSeconds     int64  `json:"horizon_seconds"`
	DecisionAt         int64  `json:"decision_at"`
	DataAvailableAt    int64  `json:"data_available_at"`
	DataSnapshotSHA256 string `json:"data_snapshot_sha256"`
	CodeRevision       string `json:"code_revision"`
	ParameterSHA256    string `json:"parameter_sha256"`
	FeatureVersion     string `json:"feature_version"`
	FeatureSetSHA256   string `json:"feature_set_sha256"`
	CostModelSHA256    string `json:"cost_model_sha256"`
	MetricSchemaSHA256 string `json:"metric_schema_sha256"`
	// Reference to the frozen paired matrix used by KRA-EX07. The strategy
	// package's paired outcome gate must run separately; this metadata
	// contract neither imports that package nor duplicates its checks.
	PairedMatrixSHA256 string           `json:"paired_matrix_sha256"`
	SourceRefSHA256    string           `json:"source_ref_sha256"`
	RightsRefSHA256    string           `json:"rights_ref_sha256"`
	EvidenceClass      string           `json:"evidence_class"` // SYNTHETIC or HISTORICAL_METADATA
	Split              string           `json:"split"`          // DEVELOPMENT, VALIDATION, SEALED_OOS
	Features           []JLM1471Feature `json:"features"`
	Arms               []JLM1471Arm     `json:"arms"`
	BaselineIDs        []string         `json:"baseline_ids"`
}

type JLM1471Manifest struct {
	Request HistRequestV1 `json:"request"`
	Spec    JLM1471Spec   `json:"spec"`
}

type JLM1471RunIdentity struct {
	LogicalExperimentKey string
	Attempt              HistExperimentAttempt
}

// Matured metadata means only eligible for later outcome evaluation;
// neither a verified market label nor a profitable result is inferred.
type JLM1471Maturity struct {
	Status    string // PENDING, UNKNOWN, MATURE_METADATA_ONLY
	MaturesAt int64
}

func jlm1471Digest(s string, n int) bool {
	return len(s) == n && jlm1471Hex.MatchString(s) && strings.Trim(s, "0") != ""
}
func jlm1471Identifier(s string) bool { return jlm1471ID.MatchString(s) }
func jlm1471Number(v float64) bool    { return !math.IsNaN(v) && !math.IsInf(v, 0) && v >= 0 }
func jlm1471UTCSecond(t time.Time) bool {
	_, offset := t.Zone()
	return !t.IsZero() && offset == 0 && t.Nanosecond() == 0 && t.Unix() > 0 && t.Year() <= 9999
}

// Validate deliberately strengthens the legacy request's validation on the
// adapter boundary; existing HistRequestV1 behaviour is not modified.
// All times are UTC Unix seconds. Event <= available <= frozen cutoff <=
// decision; label maturity must remain *inside* the half-open frozen window.
func (m JLM1471Manifest) Validate() error {
	r, s := m.Request, m.Spec
	if err := r.Validate(); err != nil {
		return errors.New("INVALID historical request")
	}
	for _, id := range []string{r.RequestID, r.Source, r.Purpose, r.Contract, r.StrategyVersion, r.EngineVersion, r.Seed, s.ExperimentID, s.Version, s.HypothesisID, s.PreregistrationID, s.Market, s.FeatureVersion} {
		if !jlm1471Identifier(id) {
			return errors.New("INVALID opaque identity")
		}
	}
	if s.Schema != JLM1471Schema || (s.EvidenceClass != "SYNTHETIC" && s.EvidenceClass != "HISTORICAL_METADATA") {
		return errors.New("INVALID schema or evidence class")
	}
	switch s.Split {
	case "DEVELOPMENT", "VALIDATION", "SEALED_OOS":
	default:
		return errors.New("INVALID split")
	}
	for _, h := range []string{s.DataSnapshotSHA256, s.ParameterSHA256, s.FeatureSetSHA256, s.CostModelSHA256, s.MetricSchemaSHA256, s.PairedMatrixSHA256, s.SourceRefSHA256, s.RightsRefSHA256} {
		if !jlm1471Digest(h, 64) {
			return errors.New("INVALID frozen digest")
		}
	}
	if !jlm1471Digest(s.CodeRevision, 40) && !jlm1471Digest(s.CodeRevision, 64) {
		return errors.New("INVALID code revision")
	}
	if !jlm1471Number(r.Fee) || !jlm1471Number(r.Risk) || !jlm1471Number(r.Budget) {
		return errors.New("INVALID numeric request")
	}
	if !jlm1471UTCSecond(r.Start) || !jlm1471UTCSecond(r.End) || r.Start.Unix() >= r.End.Unix() ||
		r.DataCutoff < r.Start.Unix() || r.DataCutoff > s.DecisionAt ||
		s.DecisionAt < r.Start.Unix() || s.DecisionAt >= r.End.Unix() ||
		s.DataAvailableAt <= 0 || s.DataAvailableAt > r.DataCutoff ||
		s.TimeframeSeconds <= 0 || s.TimeframeSeconds > r.End.Unix()-r.Start.Unix() ||
		s.HorizonSeconds <= 0 || s.HorizonSeconds >= r.End.Unix()-s.DecisionAt {
		return errors.New("INVALID frozen time or maturity window")
	}
	if len(r.InputSummaries) < 3 || len(r.InputSummaries) > JLM1471MaxSummaries ||
		r.InputSummaries["costs"] != s.CostModelSHA256 ||
		r.InputSummaries["market"] == "" || r.InputSummaries["policy"] == "" {
		return errors.New("INVALID historical input bindings")
	}
	for k, v := range r.InputSummaries {
		if k == JLM1471ReservedSummary || !jlm1471Identifier(k) || !jlm1471Identifier(v) {
			return errors.New("INVALID opaque historical summary")
		}
	}
	if len(s.Features) == 0 || len(s.Features) > JLM1471MaxFeatures ||
		len(s.Arms) < 2 || len(s.Arms) > JLM1471MaxArms ||
		len(s.BaselineIDs) == 0 || len(s.BaselineIDs) >= len(s.Arms) {
		return errors.New("INVALID bounded cohort")
	}
	features := make(map[string]bool, len(s.Features))
	for _, f := range s.Features {
		if !jlm1471Identifier(f.ID) || features[f.ID] || !jlm1471Digest(f.ContentSHA256, 64) ||
			f.EventAt <= 0 || f.EventAt > f.AvailableAt || f.AvailableAt > r.DataCutoff {
			return errors.New("INVALID or unavailable feature")
		}
		features[f.ID] = true
	}
	baselines := make(map[string]bool, len(s.BaselineIDs))
	for _, id := range s.BaselineIDs {
		if !jlm1471Identifier(id) || baselines[id] {
			return errors.New("INVALID baseline identity")
		}
		baselines[id] = true
	}
	arms := make(map[string]bool, len(s.Arms))
	for _, a := range s.Arms {
		if !jlm1471Identifier(a.ID) || arms[a.ID] || !jlm1471Digest(a.SpecSHA256, 64) {
			return errors.New("INVALID arm identity or specification")
		}
		arms[a.ID] = true
		switch a.Role {
		case "BASELINE":
			if !baselines[a.ID] || a.CompareTo != "" {
				return errors.New("INVALID baseline arm")
			}
		case "CANDIDATE", "NEGATIVE_CONTROL":
			if baselines[a.ID] || !baselines[a.CompareTo] {
				return errors.New("INVALID unmatched comparison")
			}
		default:
			return errors.New("INVALID arm role")
		}
	}
	for id := range baselines {
		if !arms[id] {
			return errors.New("INVALID missing baseline arm")
		}
	}
	return nil
}

// LogicalKey uses HistExperimentKey, not a new hash algorithm. Lists are
// membership sets ordered by opaque ID; the frozen FeatureSetSHA256 and
// arm spec digests identify any evaluator-defined feature/operand order.
// RequestID is dispatch identity; Source and Budget are explicitly bound
// as experiment source and frozen work budget, rather than normalized away.
func (m JLM1471Manifest) LogicalKey() (string, error) {
	if err := m.Validate(); err != nil {
		return "", err
	}
	s := m.Spec
	s.Features = append([]JLM1471Feature(nil), s.Features...)
	s.Arms = append([]JLM1471Arm(nil), s.Arms...)
	s.BaselineIDs = append([]string(nil), s.BaselineIDs...)
	sort.Slice(s.Features, func(i, j int) bool { return s.Features[i].ID < s.Features[j].ID })
	sort.Slice(s.Arms, func(i, j int) bool { return s.Arms[i].ID < s.Arms[j].ID })
	sort.Strings(s.BaselineIDs)
	r := m.Request
	r.InputSummaries = make(map[string]string, len(m.Request.InputSummaries)+1)
	for k, v := range m.Request.InputSummaries {
		r.InputSummaries[k] = v
	}
	raw, err := json.Marshal(struct {
		Spec         JLM1471Spec `json:"spec"`
		Source       string      `json:"source"`
		FrozenBudget float64     `json:"frozen_budget"`
	}{s, r.Source, r.Budget})
	if err != nil || len(raw) > JLM1471MaxManifestBytes {
		return "", errors.New("INVALID canonical manifest")
	}
	r.InputSummaries[JLM1471ReservedSummary] = string(raw)
	return HistExperimentKey(r)
}

// BindAttempt retains an independently identified attempt, not an extra
// independent sample. The caller's existing ledger detects repeats; this
// stateless contract cannot attest that a worker actually executed anything.
func (m JLM1471Manifest) BindAttempt(a HistExperimentAttempt) (JLM1471RunIdentity, error) {
	k, err := m.LogicalKey()
	if err != nil {
		return JLM1471RunIdentity{}, err
	}
	if !a.Valid() || a.Request != k || a.Attempt == k || !jlm1471Identifier(a.Attempt) ||
		!jlm1471Identifier(a.Worker) || !jlm1471Identifier(a.Build) {
		return JLM1471RunIdentity{}, errors.New("INVALID experiment attempt binding")
	}
	return JLM1471RunIdentity{LogicalExperimentKey: k, Attempt: a}, nil
}

// Maturity never reads an outcome or clock. A missing or later-than-review
// availability timestamp is UNKNOWN once the forecast horizon is mature.
func (m JLM1471Manifest) Maturity(reviewAt, outcomeAvailableAt int64) (JLM1471Maturity, error) {
	if err := m.Validate(); err != nil {
		return JLM1471Maturity{}, err
	}
	if reviewAt < m.Spec.DecisionAt || outcomeAvailableAt < 0 {
		return JLM1471Maturity{}, errors.New("INVALID review timestamp")
	}
	due := m.Spec.DecisionAt + m.Spec.HorizonSeconds
	if reviewAt < due {
		return JLM1471Maturity{Status: "PENDING", MaturesAt: due}, nil
	}
	if outcomeAvailableAt == 0 || outcomeAvailableAt > reviewAt {
		return JLM1471Maturity{Status: "UNKNOWN", MaturesAt: due}, nil
	}
	if outcomeAvailableAt < due {
		return JLM1471Maturity{}, errors.New("INVALID premature outcome timestamp")
	}
	return JLM1471Maturity{Status: "MATURE_METADATA_ONLY", MaturesAt: due}, nil
}

// Decoder rejects duplicates, unknown fields (including nested request), null,
// multiple JSON values and oversized/deep input before accepting a manifest.
func DecodeJLM1471Manifest(raw []byte) (JLM1471Manifest, error) {
	fail := func() (JLM1471Manifest, error) { return JLM1471Manifest{}, errors.New("INVALID manifest encoding") }
	if len(raw) == 0 || len(raw) > JLM1471MaxManifestBytes {
		return fail()
	}
	d := json.NewDecoder(bytes.NewReader(raw))
	d.UseNumber()
	first, err := d.Token()
	if err != nil || first != json.Delim('{') {
		return fail()
	}
	if !jlm1471JSONValue(d, first, 0) {
		return fail()
	}
	if _, err = d.Token(); err != io.EOF {
		return fail()
	}
	// encoding/json permits case-insensitive field aliases and fills absent
	// numeric fields with zero. For this frozen schema, field presence and
	// exact spelling are part of the contract (zero may be a valid value).
	root, ok := jlm1471ExactKeys(raw, "request", "spec")
	if !ok {
		return fail()
	}
	if _, ok := jlm1471ExactKeys(root["request"], "request_id", "source", "purpose", "contract", "start", "end", "data_cutoff", "strategy_version", "engine_version", "fee", "risk", "seed", "budget", "input_summaries"); !ok {
		return fail()
	}
	spec, ok := jlm1471ExactKeys(root["spec"], "schema", "experiment_id", "version", "hypothesis_id", "preregistration_id", "market", "timeframe_seconds", "horizon_seconds", "decision_at", "data_available_at", "data_snapshot_sha256", "code_revision", "parameter_sha256", "feature_version", "feature_set_sha256", "cost_model_sha256", "metric_schema_sha256", "paired_matrix_sha256", "source_ref_sha256", "rights_ref_sha256", "evidence_class", "split", "features", "arms", "baseline_ids")
	if !ok {
		return fail()
	}
	for _, array := range []struct {
		name   string
		fields []string
	}{
		{"features", []string{"id", "content_sha256", "event_at", "available_at"}},
		{"arms", []string{"id", "role", "spec_sha256", "compare_to"}},
	} {
		var rows []json.RawMessage
		if json.Unmarshal(spec[array.name], &rows) != nil {
			return fail()
		}
		for _, row := range rows {
			if _, ok := jlm1471ExactKeys(row, array.fields...); !ok {
				return fail()
			}
		}
	}
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	var m JLM1471Manifest
	if dec.Decode(&m) != nil || m.Validate() != nil {
		return fail()
	}
	return m, nil
}

func jlm1471ExactKeys(raw json.RawMessage, names ...string) (map[string]json.RawMessage, bool) {
	var obj map[string]json.RawMessage
	if json.Unmarshal(raw, &obj) != nil || len(obj) != len(names) {
		return nil, false
	}
	for _, name := range names {
		if _, ok := obj[name]; !ok {
			return nil, false
		}
	}
	return obj, true
}

func jlm1471JSONValue(d *json.Decoder, tok json.Token, depth int) bool {
	if depth > 12 || tok == nil {
		return false
	}
	switch tok {
	case json.Delim('{'):
		keys := map[string]bool{}
		for d.More() {
			k, e := d.Token()
			s, ok := k.(string)
			if e != nil || !ok || keys[s] || len(keys) >= 256 {
				return false
			}
			keys[s] = true
			v, e := d.Token()
			if e != nil || !jlm1471JSONValue(d, v, depth+1) {
				return false
			}
		}
		last, e := d.Token()
		return e == nil && last == json.Delim('}')
	case json.Delim('['):
		count := 0
		for d.More() {
			count++
			if count > 256 {
				return false
			}
			v, e := d.Token()
			if e != nil || !jlm1471JSONValue(d, v, depth+1) {
				return false
			}
		}
		last, e := d.Token()
		return e == nil && last == json.Delim(']')
	case json.Delim('}'), json.Delim(']'):
		return false
	default:
		return true
	}
}
