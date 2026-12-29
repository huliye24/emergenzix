package historical

// T331.2: model output metadata only. Unlike an experiment manifest or
// RDAP asset grant, this envelope binds already-produced caller summaries
// to an input snapshot and an opaque payload reference. No model evaluation,
// data access, rights admission or model promotion is performed here.

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"math"
	"sort"
	"time"
	"unicode/utf8"
)

const JLM1501Schema = "jiangliu.model-output.v1"
const JLM1501MaxJSON = 128 * 1024
const JLM1501MaxEntries = 64

type JLM1501EvidenceRef struct {
	ID            string    `json:"id"`
	SourceID      string    `json:"source_id"`
	SourceVersion string    `json:"source_version"`
	SHA256        string    `json:"sha256"`
	EventAt       time.Time `json:"event_at"`
	ObservedAt    time.Time `json:"observed_at"`
	AvailableAt   time.Time `json:"available_at"`
}

// JLM1501Channel reuses JLM01's independently supplied status vocabulary.
// The name identifies a channel; neither the name nor status implies the
// state of a different channel. Absence is not an inferred direction.
type JLM1501Channel struct {
	ID          string      `json:"id"`
	Status      JLM01Status `json:"status"`
	Reason      string      `json:"reason"`
	EvidenceIDs []string    `json:"evidence_ids"`
}

type JLM1501Metric struct {
	ID          string   `json:"id"`
	Unit        string   `json:"unit"`
	Status      string   `json:"status"` // KNOWN, MISSING, STALE, INVALID, UNKNOWN
	Value       *float64 `json:"value"`
	Reason      string   `json:"reason"`
	EvidenceIDs []string `json:"evidence_ids"`
}

// All timestamps are caller frozen UTC instants. AsOf is the input knowledge
// cutoff; ComputedAt and AvailableAt are model-output times. Evidence refs
// describe inputs available at or before AsOf; the payload reference is
// opaque metadata, not a locator that this contract resolves.
type JLM1501Envelope struct {
	SchemaVersion       string               `json:"schema_version"`
	ModelID             string               `json:"model_id"`
	ModelVersion        string               `json:"model_version"`
	RunID               string               `json:"run_id"`
	Instrument          string               `json:"instrument"`
	Timeframe           string               `json:"timeframe"`
	EventAt             time.Time            `json:"event_at"`
	ObservedAt          time.Time            `json:"observed_at"`
	AsOf                time.Time            `json:"as_of"`
	ComputedAt          time.Time            `json:"computed_at"`
	AvailableAt         time.Time            `json:"available_at"`
	DecisionAt          time.Time            `json:"decision_at"`
	InputSnapshotSHA256 string               `json:"input_snapshot_sha256"`
	PayloadSchema       string               `json:"payload_schema"`
	PayloadRef          string               `json:"payload_ref"`
	PayloadSHA256       string               `json:"payload_sha256"`
	Status              string               `json:"status"`
	Reason              string               `json:"reason"`
	EvidenceRefs        []JLM1501EvidenceRef `json:"evidence_refs"`
	Channels            []JLM1501Channel     `json:"channels"`
	Metrics             []JLM1501Metric      `json:"metrics"`
}

// Validate only structural metadata. The digest format does not authenticate
// any source, prove completeness, or verify bytes that were not supplied.
func JLM1501Validate(e JLM1501Envelope) error {
	bad := errors.New("JLM1501 INVALID envelope")
	if e.SchemaVersion != JLM1501Schema {
		return bad
	}
	for _, v := range []string{e.ModelID, e.ModelVersion, e.RunID, e.Instrument, e.Timeframe, e.PayloadSchema, e.PayloadRef} {
		if !jlm01Identifier(v) {
			return bad
		}
	}
	if !KILDA13SHA(e.InputSnapshotSHA256) || !KILDA13SHA(e.PayloadSHA256) {
		return bad
	}
	if !jlm1501Ordered(e.EventAt, e.ObservedAt, e.AsOf, e.ComputedAt, e.AvailableAt, e.DecisionAt) {
		return bad
	}
	switch e.Status {
	case "OK":
		if e.Reason != "" {
			return bad
		}
	case "PARTIAL", "CONFLICT", "UNKNOWN", "MISSING", "STALE", "INVALID":
		if !jlm01Identifier(e.Reason) {
			return bad
		}
	default:
		return bad
	}
	if len(e.EvidenceRefs) > JLM1501MaxEntries || len(e.Channels) > JLM1501MaxEntries || len(e.Metrics) > JLM1501MaxEntries ||
		(len(e.Channels) == 0 && len(e.Metrics) == 0 && e.Status == "OK") {
		return bad
	}
	refs := make(map[string]bool, len(e.EvidenceRefs))
	for _, r := range e.EvidenceRefs {
		if !jlm01Identifier(r.ID) || !jlm01Identifier(r.SourceID) || !jlm01Identifier(r.SourceVersion) || !KILDA13SHA(r.SHA256) || refs[r.ID] ||
			!jlm1501Ordered(r.EventAt, r.ObservedAt, r.AvailableAt, e.AsOf) {
			return bad
		}
		refs[r.ID] = true
	}
	channels := make(map[string]bool, len(e.Channels))
	for _, c := range e.Channels {
		if !jlm01Identifier(c.ID) || channels[c.ID] || !jlm1501Refs(c.EvidenceIDs, refs) {
			return bad
		}
		channels[c.ID] = true
		switch c.Status {
		case JLM01Observe, JLM01Candidate, JLM01Confirmed, JLM01Invalidated:
			if c.Reason != "" || len(c.EvidenceIDs) == 0 {
				return bad
			}
		case JLM01Unknown:
			if !jlm01Identifier(c.Reason) || e.Status == "OK" {
				return bad
			}
		default:
			return bad
		}
	}
	metrics := make(map[string]bool, len(e.Metrics))
	for _, m := range e.Metrics {
		if !jlm01Identifier(m.ID) || !jlm01Identifier(m.Unit) || metrics[m.ID] || !jlm1501Refs(m.EvidenceIDs, refs) {
			return bad
		}
		metrics[m.ID] = true
		switch m.Status {
		case "KNOWN":
			if m.Value == nil || math.IsNaN(*m.Value) || math.IsInf(*m.Value, 0) || m.Reason != "" || len(m.EvidenceIDs) == 0 {
				return bad
			}
		case "MISSING", "STALE", "INVALID", "UNKNOWN":
			if m.Value != nil || !jlm01Identifier(m.Reason) || e.Status == "OK" {
				return bad
			}
		default:
			return bad
		}
	}
	return nil
}

func jlm1501Ordered(ts ...time.Time) bool {
	for i, t := range ts {
		if !jlm01UTC(t) || (i > 0 && t.Before(ts[i-1])) {
			return false
		}
	}
	return true
}

func jlm1501Refs(ids []string, known map[string]bool) bool {
	if len(ids) > JLM1501MaxEntries {
		return false
	}
	seen := make(map[string]bool, len(ids))
	for _, id := range ids {
		if !jlm01Identifier(id) || seen[id] || !known[id] {
			return false
		}
		seen[id] = true
	}
	return true
}

func jlm1501SortedRefs(ids []string) []string {
	out := append([]string{}, ids...)
	sort.Strings(out)
	return out
}

// Encode canonicalizes unordered rosters without mutating caller slices.
// An explicit numeric zero remains a number; absent values are JSON null.
func JLM1501Encode(e JLM1501Envelope) ([]byte, error) {
	if err := JLM1501Validate(e); err != nil {
		return nil, err
	}
	e.EvidenceRefs = append([]JLM1501EvidenceRef{}, e.EvidenceRefs...)
	e.Channels = append([]JLM1501Channel{}, e.Channels...)
	e.Metrics = append([]JLM1501Metric{}, e.Metrics...)
	sort.Slice(e.EvidenceRefs, func(i, j int) bool { return e.EvidenceRefs[i].ID < e.EvidenceRefs[j].ID })
	sort.Slice(e.Channels, func(i, j int) bool { return e.Channels[i].ID < e.Channels[j].ID })
	sort.Slice(e.Metrics, func(i, j int) bool { return e.Metrics[i].ID < e.Metrics[j].ID })
	for i := range e.Channels {
		e.Channels[i].EvidenceIDs = jlm1501SortedRefs(e.Channels[i].EvidenceIDs)
	}
	for i := range e.Metrics {
		e.Metrics[i].EvidenceIDs = jlm1501SortedRefs(e.Metrics[i].EvidenceIDs)
	}
	raw, err := json.Marshal(e)
	if err != nil || len(raw) > JLM1501MaxJSON {
		return nil, errors.New("JLM1501 INVALID serialization")
	}
	return raw, nil
}

func JLM1501Digest(e JLM1501Envelope) (string, error) {
	raw, err := JLM1501Encode(e)
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256(raw)
	return hex.EncodeToString(sum[:]), nil
}

// Wire times use canonical RFC3339Nano UTC spelling. Go's ordinary parser
// may silently truncate a fractional part beyond nanoseconds, collapsing a
// late input into the cutoff; require exact wire roundtrip before decoding.
func jlm1501WireTime(raw json.RawMessage) bool {
	var s string
	if json.Unmarshal(raw, &s) != nil || len(s) < 20 || len(s) > 30 {
		return false
	}
	t, err := time.Parse(time.RFC3339Nano, s)
	return err == nil && jlm01UTC(t) && t.Format(time.RFC3339Nano) == s
}

// Reject a lexically nonzero metric that underflows to floating zero.
// Ordinary finite float64 rounding remains the declared metric domain.
func jlm1501WireMetric(raw json.RawMessage) bool {
	raw = bytes.TrimSpace(raw)
	if bytes.Equal(raw, []byte("null")) {
		return true
	}
	var v float64
	if json.Unmarshal(raw, &v) != nil || math.IsNaN(v) || math.IsInf(v, 0) {
		return false
	}
	if v != 0 {
		return true
	}
	for _, c := range raw {
		if c == 'e' || c == 'E' {
			break
		}
		if c >= '1' && c <= '9' {
			return false
		}
	}
	return true
}

// Decode uses the existing strict JLM01 object reader for every versioned
// object, rejecting duplicate, missing, unknown, case-aliased and null
// required fields. Arrays are bounded before validating nested entries.
func JLM1501Decode(raw []byte) (JLM1501Envelope, error) {
	bad := errors.New("JLM1501 INVALID JSON")
	if len(raw) > JLM1501MaxJSON || !utf8.Valid(raw) {
		return JLM1501Envelope{}, bad
	}
	fields, err := jlm01Object(raw, []string{"schema_version", "model_id", "model_version", "run_id", "instrument", "timeframe", "event_at", "observed_at", "as_of", "computed_at", "available_at", "decision_at", "input_snapshot_sha256", "payload_schema", "payload_ref", "payload_sha256", "status", "reason", "evidence_refs", "channels", "metrics"})
	if err != nil {
		return JLM1501Envelope{}, err
	}
	for _, key := range []string{"event_at", "observed_at", "as_of", "computed_at", "available_at", "decision_at"} {
		if !jlm1501WireTime(fields[key]) {
			return JLM1501Envelope{}, bad
		}
	}
	for _, spec := range []struct {
		name     string
		keys     []string
		nullable []string
	}{
		{"evidence_refs", []string{"id", "source_id", "source_version", "sha256", "event_at", "observed_at", "available_at"}, nil},
		{"channels", []string{"id", "status", "reason", "evidence_ids"}, nil},
		{"metrics", []string{"id", "unit", "status", "value", "reason", "evidence_ids"}, []string{"value"}},
	} {
		var rows []json.RawMessage
		if err := json.Unmarshal(fields[spec.name], &rows); err != nil || len(rows) > JLM1501MaxEntries {
			return JLM1501Envelope{}, bad
		}
		for _, row := range rows {
			f, err := jlm01Object(row, spec.keys, spec.nullable...)
			if err != nil {
				return JLM1501Envelope{}, err
			}
			if spec.name == "evidence_refs" {
				for _, key := range []string{"event_at", "observed_at", "available_at"} {
					if !jlm1501WireTime(f[key]) {
						return JLM1501Envelope{}, bad
					}
				}
			}
			if spec.name == "metrics" && !jlm1501WireMetric(f["value"]) {
				return JLM1501Envelope{}, bad
			}
			if ids, ok := f["evidence_ids"]; ok {
				var vals []json.RawMessage
				if json.Unmarshal(ids, &vals) != nil || len(vals) > JLM1501MaxEntries {
					return JLM1501Envelope{}, bad
				}
				for _, v := range vals {
					var id string
					if json.Unmarshal(v, &id) != nil || !jlm01Identifier(id) {
						return JLM1501Envelope{}, bad
					}
				}
			}
		}
	}
	var e JLM1501Envelope
	if json.Unmarshal(raw, &e) != nil {
		return JLM1501Envelope{}, bad
	}
	if err := JLM1501Validate(e); err != nil {
		return JLM1501Envelope{}, err
	}
	return e, nil
}
