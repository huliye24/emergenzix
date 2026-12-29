package historical

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

// JLM01Schema is a descriptive snapshot schema, not a fitted market model.
const JLM01Schema = "jiangliu-state-v1"
const JLM01MaxJSONBytes = 64 * 1024

// JLM01Status is an independently supplied state for one direction. Its
// string representation is stable, and no numeric ordering is defined.
type JLM01Status string

const (
	JLM01Observe     JLM01Status = "OBSERVE"
	JLM01Candidate   JLM01Status = "CANDIDATE"
	JLM01Confirmed   JLM01Status = "CONFIRMED"
	JLM01Invalidated JLM01Status = "INVALIDATED"
	JLM01Unknown     JLM01Status = "UNKNOWN"
)

// JLM01Identity binds a snapshot and both channels to the same frozen market,
// bar and feature set revision. ProxyID on each channel identifies its own
// measured input; the channels need not use the same evidence.
type JLM01Identity struct {
	Symbol         string    `json:"symbol"`
	Timeframe      string    `json:"timeframe"`
	BarCloseAt     time.Time `json:"bar_close_at"`
	DataID         string    `json:"data_id"`
	FeatureSetID   string    `json:"feature_set_id"`
	FeatureVersion string    `json:"feature_version"`
}

// JLM01Coverage preserves its denominator rather than storing a rounded
// percentage. A known numerical zero is different from an absent observation.
type JLM01Coverage struct {
	Observed uint32 `json:"observed"`
	Expected uint32 `json:"expected"`
}

type JLM01Channel struct {
	Identity    JLM01Identity `json:"identity"`
	Status      JLM01Status   `json:"status"`
	AvailableAt *time.Time    `json:"available_at"`
	Coverage    JLM01Coverage `json:"coverage"`
	ProxyID     string        `json:"proxy_id"`
	ProxyValue  *float64      `json:"proxy_value"`
}

// JLM01Snapshot has distinct Bull and Bear channels, not a signed score or
// mutually exclusive regime. Missing channels are explicitly UNKNOWN, with
// their declared identity and denominator retained, nil timestamps/value,
// and zero observed evidence. The caller freezes MaxAge and decision time;
// PreviousBarClose, when present, is the immediately preceding observed bar
// in this stream, not a timestamp inferred from price movements.
type JLM01Snapshot struct {
	Schema           string        `json:"schema"`
	Identity         JLM01Identity `json:"identity"`
	DecisionAt       time.Time     `json:"decision_at"`
	MaxAge           time.Duration `json:"max_age_ns"`
	PreviousBarClose *time.Time    `json:"previous_bar_close"`
	Bull             JLM01Channel  `json:"bull"`
	Bear             JLM01Channel  `json:"bear"`
}

func jlm01Identifier(s string) bool {
	if len(s) == 0 || len(s) > 128 || !utf8.ValidString(s) || s != strings.TrimSpace(s) {
		return false
	}
	for _, r := range s {
		// Reject the replacement rune: Go's JSON decoder can turn an
		// unpaired UTF-16 surrogate into U+FFFD, silently collapsing
		// distinct opaque identities to the same string.
		if r == unicode.ReplacementChar || unicode.IsControl(r) {
			return false
		}
	}
	return true
}

func jlm01UTC(t time.Time) bool {
	return !t.IsZero() && t.Location() == time.UTC && t.Year() >= 1 && t.Year() <= 9999
}

func jlm01ValidIdentity(i JLM01Identity) bool {
	return jlm01Identifier(i.Symbol) && jlm01Identifier(i.Timeframe) &&
		jlm01UTC(i.BarCloseAt) && jlm01Identifier(i.DataID) &&
		jlm01Identifier(i.FeatureSetID) && jlm01Identifier(i.FeatureVersion)
}

func jlm01IdentityEqual(a, b JLM01Identity) bool {
	return a.Symbol == b.Symbol && a.Timeframe == b.Timeframe && a.BarCloseAt.Equal(b.BarCloseAt) &&
		a.DataID == b.DataID && a.FeatureSetID == b.FeatureSetID && a.FeatureVersion == b.FeatureVersion
}

func jlm01ValidateChannel(name string, c JLM01Channel, s JLM01Snapshot) error {
	if !jlm01ValidIdentity(c.Identity) || !jlm01IdentityEqual(c.Identity, s.Identity) {
		return fmt.Errorf("%s: identity mismatch", name)
	}
	switch c.Status {
	case JLM01Observe, JLM01Candidate, JLM01Confirmed, JLM01Invalidated, JLM01Unknown:
	default:
		return fmt.Errorf("%s: invalid status", name)
	}
	if !jlm01Identifier(c.ProxyID) || c.Coverage.Expected == 0 || c.Coverage.Observed > c.Coverage.Expected {
		return fmt.Errorf("%s: invalid evidence identity or coverage", name)
	}
	if c.ProxyValue != nil && (math.IsNaN(*c.ProxyValue) || math.IsInf(*c.ProxyValue, 0)) {
		return fmt.Errorf("%s: nonfinite proxy", name)
	}
	if c.Coverage.Observed == 0 {
		if c.AvailableAt != nil || c.ProxyValue != nil || c.Status != JLM01Unknown {
			return fmt.Errorf("%s: absent evidence must remain UNKNOWN", name)
		}
		return nil
	}
	// An observation cannot be known before its bar has closed or after the
	// decision that consumes it. A nil proxy may accompany partial evidence,
	// but cannot justify a non-UNKNOWN state in this contract.
	if c.AvailableAt == nil || !jlm01UTC(*c.AvailableAt) ||
		c.AvailableAt.Before(s.Identity.BarCloseAt) || c.AvailableAt.After(s.DecisionAt) {
		return fmt.Errorf("%s: invalid point-in-time availability", name)
	}
	if c.Status != JLM01Unknown && c.ProxyValue == nil {
		return fmt.Errorf("%s: missing proxy must remain UNKNOWN", name)
	}
	return nil
}

// JLM01Validate rejects invalid snapshots atomically, without imputing data,
// selecting one direction, changing state or mutating the caller's fields.
func JLM01Validate(s JLM01Snapshot) error {
	if s.Schema != JLM01Schema || !jlm01ValidIdentity(s.Identity) {
		return fmt.Errorf("invalid schema or snapshot identity")
	}
	if !jlm01UTC(s.DecisionAt) || s.MaxAge <= 0 ||
		s.DecisionAt.Before(s.Identity.BarCloseAt) ||
		s.DecisionAt.After(s.Identity.BarCloseAt.Add(s.MaxAge)) {
		return fmt.Errorf("invalid or stale decision time")
	}
	if s.PreviousBarClose != nil && (!jlm01UTC(*s.PreviousBarClose) ||
		!s.PreviousBarClose.Before(s.Identity.BarCloseAt)) {
		return fmt.Errorf("non-increasing bar close")
	}
	if err := jlm01ValidateChannel("bull", s.Bull, s); err != nil {
		return err
	}
	return jlm01ValidateChannel("bear", s.Bear, s)
}

// JLM01Conflict reports simultaneous CONFIRMED states explicitly. This is a
// descriptive conflict, not an instruction to choose a side or invalidate one.
func JLM01Conflict(s JLM01Snapshot) (bool, error) {
	if err := JLM01Validate(s); err != nil {
		return false, err
	}
	return s.Bull.Status == JLM01Confirmed && s.Bear.Status == JLM01Confirmed, nil
}

// JLM01Encode validates before serializing a fixed struct deterministically.
func JLM01Encode(s JLM01Snapshot) ([]byte, error) {
	if err := JLM01Validate(s); err != nil {
		return nil, err
	}
	return json.Marshal(s)
}

// jlm01Object reads exactly the declared keys, rejecting duplicates, missing
// fields, case aliases, unknown fields and non-object values. Optional values
// are explicit null; every field must be present in the versioned format.
func jlm01Object(data []byte, keys []string, nullable ...string) (map[string]json.RawMessage, error) {
	allowed := make(map[string]bool, len(keys))
	for _, k := range keys {
		allowed[k] = true
	}
	mayBeNull := make(map[string]bool, len(nullable))
	for _, k := range nullable {
		mayBeNull[k] = true
	}
	d := json.NewDecoder(bytes.NewReader(data))
	first, err := d.Token()
	if err != nil || first != json.Delim('{') {
		return nil, fmt.Errorf("expected object")
	}
	out := make(map[string]json.RawMessage, len(keys))
	for d.More() {
		t, err := d.Token()
		key, ok := t.(string)
		if err != nil || !ok || !allowed[key] {
			return nil, fmt.Errorf("invalid object key")
		}
		if _, exists := out[key]; exists {
			return nil, fmt.Errorf("duplicate key %q", key)
		}
		var raw json.RawMessage
		if err := d.Decode(&raw); err != nil {
			return nil, fmt.Errorf("invalid value for %q: %w", key, err)
		}
		if bytes.Equal(bytes.TrimSpace(raw), []byte("null")) && !mayBeNull[key] {
			return nil, fmt.Errorf("null required field %q", key)
		}
		out[key] = raw
	}
	if end, err := d.Token(); err != nil || end != json.Delim('}') {
		return nil, fmt.Errorf("invalid object ending")
	}
	if len(out) != len(keys) {
		return nil, fmt.Errorf("missing object field")
	}
	if _, err := d.Token(); err != io.EOF {
		return nil, fmt.Errorf("trailing JSON")
	}
	return out, nil
}

func jlm01CheckIdentityJSON(data []byte) error {
	_, err := jlm01Object(data, []string{"symbol", "timeframe", "bar_close_at", "data_id", "feature_set_id", "feature_version"})
	return err
}

func jlm01CheckChannelJSON(data []byte) error {
	fields, err := jlm01Object(data, []string{"identity", "status", "available_at", "coverage", "proxy_id", "proxy_value"}, "available_at", "proxy_value")
	if err != nil {
		return err
	}
	if err := jlm01CheckIdentityJSON(fields["identity"]); err != nil {
		return err
	}
	_, err = jlm01Object(fields["coverage"], []string{"observed", "expected"})
	return err
}

// JLM01Decode accepts only the versioned, bounded shape. Explicit null proxy
// values remain absent; a numeric zero remains a known observation. A rejected
// input returns no partial snapshot.
func JLM01Decode(data []byte) (JLM01Snapshot, error) {
	if len(data) > JLM01MaxJSONBytes || !utf8.Valid(data) {
		return JLM01Snapshot{}, fmt.Errorf("invalid or oversized JSON")
	}
	fields, err := jlm01Object(data, []string{"schema", "identity", "decision_at", "max_age_ns", "previous_bar_close", "bull", "bear"}, "previous_bar_close")
	if err != nil {
		return JLM01Snapshot{}, err
	}
	if err := jlm01CheckIdentityJSON(fields["identity"]); err != nil {
		return JLM01Snapshot{}, err
	}
	if err := jlm01CheckChannelJSON(fields["bull"]); err != nil {
		return JLM01Snapshot{}, err
	}
	if err := jlm01CheckChannelJSON(fields["bear"]); err != nil {
		return JLM01Snapshot{}, err
	}
	var s JLM01Snapshot
	if err := json.Unmarshal(data, &s); err != nil {
		return JLM01Snapshot{}, err
	}
	if err := JLM01Validate(s); err != nil {
		return JLM01Snapshot{}, err
	}
	return s, nil
}
