package historical

import (
	"bytes"
	"math"
	"reflect"
	"strings"
	"testing"
	"time"
)

func jlm1501Fixture() JLM1501Envelope {
	now := time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)
	zero := 0.0
	return JLM1501Envelope{
		SchemaVersion: JLM1501Schema, ModelID: "model", ModelVersion: "v1", RunID: "run-1", Instrument: "BTCUSDT", Timeframe: "4h",
		EventAt: now, ObservedAt: now.Add(time.Second), AsOf: now.Add(2 * time.Second), ComputedAt: now.Add(3 * time.Second), AvailableAt: now.Add(4 * time.Second), DecisionAt: now.Add(5 * time.Second),
		InputSnapshotSHA256: strings.Repeat("a", 64), PayloadSchema: "external.v1", PayloadRef: "output-1", PayloadSHA256: strings.Repeat("b", 64), Status: "OK",
		EvidenceRefs: []JLM1501EvidenceRef{{ID: "e1", SourceID: "source", SourceVersion: "v1", SHA256: strings.Repeat("c", 64), EventAt: now, ObservedAt: now.Add(time.Second), AvailableAt: now.Add(time.Second)}, {ID: "e2", SourceID: "other", SourceVersion: "v2", SHA256: strings.Repeat("d", 64), EventAt: now, ObservedAt: now, AvailableAt: now}},
		Channels:     []JLM1501Channel{{ID: "bull", Status: JLM01Confirmed, EvidenceIDs: []string{"e1"}}, {ID: "bear", Status: JLM01Observe, EvidenceIDs: []string{"e2"}}},
		Metrics:      []JLM1501Metric{{ID: "m", Unit: "ratio", Status: "KNOWN", Value: &zero, EvidenceIDs: []string{"e1", "e2"}}},
	}
}

func TestJLM1501IndependentChannels(t *testing.T) {
	for _, c := range []struct {
		name           string
		bull, bear     JLM01Status
		status, reason string
	}{
		{"bull-only", JLM01Confirmed, JLM01Observe, "OK", ""},
		{"bear-only", JLM01Observe, JLM01Confirmed, "OK", ""},
		{"two-confirmed", JLM01Confirmed, JLM01Confirmed, "CONFLICT", "independent confirmation"},
		{"one-unknown", JLM01Unknown, JLM01Confirmed, "PARTIAL", "missing evidence"},
	} {
		t.Run(c.name, func(t *testing.T) {
			e := jlm1501Fixture()
			e.Channels[0].Status = c.bull
			e.Channels[1].Status = c.bear
			e.Status = c.status
			e.Reason = c.reason
			if c.bull == JLM01Unknown {
				e.Channels[0].Reason = "not observed"
				e.Channels[0].EvidenceIDs = nil
			}
			b, err := JLM1501Encode(e)
			if err != nil {
				t.Fatal(err)
			}
			got, err := JLM1501Decode(b)
			if err != nil {
				t.Fatal(err)
			}
			if got.Channels[0].ID != "bear" || got.Channels[0].Status != c.bear || got.Channels[1].ID != "bull" || got.Channels[1].Status != c.bull {
				t.Fatal("channel altered")
			}
		})
	}
	e := jlm1501Fixture()
	e.Channels = e.Channels[:1]
	b, err := JLM1501Encode(e)
	if err != nil {
		t.Fatal(err)
	}
	got, err := JLM1501Decode(b)
	if err != nil || len(got.Channels) != 1 || got.Channels[0].ID != "bull" {
		t.Fatal("absent channel was inferred")
	}
}

func TestJLM1501MetricNullVsZero(t *testing.T) {
	e := jlm1501Fixture()
	for _, s := range []string{"MISSING", "STALE", "INVALID", "UNKNOWN"} {
		e.Metrics = append(e.Metrics, JLM1501Metric{ID: s, Unit: "units", Status: s, Reason: "unavailable"})
	}
	e.Status = "PARTIAL"
	e.Reason = "incomplete"
	b, err := JLM1501Encode(e)
	if err != nil {
		t.Fatal(err)
	}
	got, err := JLM1501Decode(b)
	if err != nil {
		t.Fatal(err)
	}
	for _, m := range got.Metrics {
		if m.ID == "m" {
			if m.Value == nil || *m.Value != 0 || m.Status != "KNOWN" {
				t.Fatal("real zero lost")
			}
		} else if m.Value != nil || m.Status != m.ID {
			t.Fatal("missingness altered")
		}
	}
}

func TestJLM1501Reject(t *testing.T) {
	for _, c := range []struct {
		name string
		edit func(*JLM1501Envelope)
	}{
		{"schema", func(e *JLM1501Envelope) { e.SchemaVersion = "other" }},
		{"identity", func(e *JLM1501Envelope) { e.RunID = "" }},
		{"bad hash", func(e *JLM1501Envelope) { e.PayloadSHA256 = "wrong" }},
		{"zero hash", func(e *JLM1501Envelope) { e.InputSnapshotSHA256 = strings.Repeat("0", 64) }},
		{"future", func(e *JLM1501Envelope) { e.AvailableAt = e.DecisionAt.Add(time.Nanosecond) }},
		{"event after observed", func(e *JLM1501Envelope) { e.EventAt = e.AsOf }},
		{"observed after asof", func(e *JLM1501Envelope) { e.ObservedAt = e.ComputedAt }},
		{"computed before asof", func(e *JLM1501Envelope) { e.ComputedAt = e.EventAt }},
		{"late evidence", func(e *JLM1501Envelope) { e.EvidenceRefs[0].AvailableAt = e.AsOf.Add(time.Nanosecond) }},
		{"future evidence", func(e *JLM1501Envelope) { e.EvidenceRefs[0].EventAt = e.DecisionAt }},
		{"unbound evidence", func(e *JLM1501Envelope) { e.Channels[0].EvidenceIDs = []string{"absent"} }},
		{"duplicate ref", func(e *JLM1501Envelope) { e.Channels[0].EvidenceIDs = []string{"e1", "e1"} }},
		{"duplicate channel", func(e *JLM1501Envelope) { e.Channels = append(e.Channels, e.Channels[0]) }},
		{"duplicate metric", func(e *JLM1501Envelope) { e.Metrics = append(e.Metrics, e.Metrics[0]) }},
		{"duplicate evidence", func(e *JLM1501Envelope) { e.EvidenceRefs = append(e.EvidenceRefs, e.EvidenceRefs[0]) }},
		{"unknown no reason", func(e *JLM1501Envelope) { e.Status = "UNKNOWN" }},
		{"unknown channel no reason", func(e *JLM1501Envelope) {
			e.Status = "PARTIAL"
			e.Reason = "incomplete"
			e.Channels[0].Status = JLM01Unknown
		}},
		{"known missing", func(e *JLM1501Envelope) { e.Metrics[0].Value = nil }},
		{"missing filled zero", func(e *JLM1501Envelope) {
			e.Metrics[0].Status = "MISSING"
			e.Metrics[0].Reason = "missing"
			e.Status = "PARTIAL"
			e.Reason = "missing"
		}},
		{"nonfinite", func(e *JLM1501Envelope) { v := math.Inf(1); e.Metrics[0].Value = &v }},
		{"nan", func(e *JLM1501Envelope) { v := math.NaN(); e.Metrics[0].Value = &v }},
		{"oversized", func(e *JLM1501Envelope) { e.Channels = make([]JLM1501Channel, JLM1501MaxEntries+1) }},
	} {
		t.Run(c.name, func(t *testing.T) {
			e := jlm1501Fixture()
			c.edit(&e)
			if b, err := JLM1501Encode(e); b != nil || err == nil {
				t.Fatal("invalid accepted")
			}
		})
	}
}

func TestJLM1501CanonicalAndStrictJSON(t *testing.T) {
	e := jlm1501Fixture()
	a, err := JLM1501Encode(e)
	if err != nil {
		t.Fatal(err)
	}
	h, err := JLM1501Digest(e)
	if err != nil {
		t.Fatal(err)
	}
	e.Channels[0], e.Channels[1] = e.Channels[1], e.Channels[0]
	e.EvidenceRefs[0], e.EvidenceRefs[1] = e.EvidenceRefs[1], e.EvidenceRefs[0]
	e.Metrics[0].EvidenceIDs[0], e.Metrics[0].EvidenceIDs[1] = e.Metrics[0].EvidenceIDs[1], e.Metrics[0].EvidenceIDs[0]
	before := append([]string(nil), e.Metrics[0].EvidenceIDs...)
	b, err := JLM1501Encode(e)
	if err != nil || !bytes.Equal(a, b) || !reflect.DeepEqual(before, e.Metrics[0].EvidenceIDs) || e.Channels[0].ID != "bear" {
		t.Fatal("canonical/mutation")
	}
	h2, err := JLM1501Digest(e)
	if err != nil || h != h2 {
		t.Fatal("unstable digest")
	}
	e.RunID = "different"
	h2, err = JLM1501Digest(e)
	if err != nil || h == h2 {
		t.Fatal("run not bound")
	}
	for _, x := range []string{
		strings.Replace(string(a), `"run_id":"run-1"`, `"run_id":"run-1","run_id":"run-2"`, 1),
		strings.Replace(string(a), `"unit":"ratio"`, `"unit":"ratio","unit":"u"`, 1),
		strings.Replace(string(a), `"unit":"ratio"`, `"Unit":"ratio"`, 1),
		strings.Replace(string(a), `"unit":"ratio",`, "", 1),
		strings.Replace(string(a), `"evidence_ids":["e1","e2"]`, `"evidence_ids":null`, 1),
		string(a) + " {}",
	} {
		if _, err := JLM1501Decode([]byte(x)); err == nil {
			t.Fatalf("invalid JSON accepted: %s", x)
		}
	}
}

func TestJLM1501WirePrecision(t *testing.T) {
	b, err := JLM1501Encode(jlm1501Fixture())
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct{ old, replacement string }{
		{`"available_at":"2026-01-01T12:00:04Z"`, `"available_at":"2026-01-01T12:00:05.0000000001Z"`},
		{`"available_at":"2026-01-01T12:00:01Z"`, `"available_at":"2026-01-01T12:00:02.0000000001Z"`},
		{`"decision_at":"2026-01-01T12:00:05Z"`, `"decision_at":"2026-01-01T12:00:05+00:00"`},
		{`"decision_at":"2026-01-01T12:00:05Z"`, `"decision_at":"2026-01-01T12:00:05,1Z"`},
		{`"value":0`, `"value":1e-999`},
		{`"value":0`, `"value":-1e-999`},
	} {
		if !strings.Contains(string(b), c.old) {
			t.Fatal("fixture mismatch")
		}
		raw := strings.Replace(string(b), c.old, c.replacement, 1)
		if _, err := JLM1501Decode([]byte(raw)); err == nil {
			t.Fatalf("wire precision collapsed: %s", c.replacement)
		}
	}
	for _, value := range []string{"0", "-0", "0.000", "0e-999"} {
		raw := strings.Replace(string(b), `"value":0`, `"value":`+value, 1)
		got, err := JLM1501Decode([]byte(raw))
		if err != nil || got.Metrics[0].Value == nil || *got.Metrics[0].Value != 0 {
			t.Fatalf("legitimate zero rejected: %s %v", value, err)
		}
	}
	e := jlm1501Fixture()
	e.DecisionAt = e.DecisionAt.Add(time.Nanosecond)
	wire, err := JLM1501Encode(e)
	if err != nil {
		t.Fatal(err)
	}
	got, err := JLM1501Decode(wire)
	if err != nil || !got.DecisionAt.Equal(e.DecisionAt) {
		t.Fatal("valid nanos precision lost")
	}
}
