package historical

import (
	"encoding/json"
	"math"
	"reflect"
	"strings"
	"testing"
	"time"
)

func jlm1504Fixture() (JLM1501Envelope, JLM1501Envelope) {
	a, b := jlm1501Fixture(), jlm1501Fixture()
	// Same frozen logical run but distinct implementation output payload.
	b.PayloadRef = "go-output"
	b.PayloadSHA256 = strings.Repeat("f", 64)
	return a, b
}
func jlm1504Pair(t *testing.T, a, b JLM1501Envelope) JLM1504Pair {
	t.Helper()
	x, err := JLM1501Digest(a)
	if err != nil {
		t.Fatal(err)
	}
	y, err := JLM1501Digest(b)
	if err != nil {
		t.Fatal(err)
	}
	return JLM1504Pair{ExpectedSHA256: x, Expected: &a, ActualSHA256: y, Actual: &b}
}
func jlm1504Plan(pairs ...JLM1504Pair) JLM1504Plan {
	p := JLM1504Plan{ManifestSHA256: strings.Repeat("e", 64), Tolerances: []JLM1504Tolerance{{MetricID: "m", Unit: "ratio"}}}
	for _, q := range pairs {
		p.ExpectedOutputSHA256 = append(p.ExpectedOutputSHA256, q.ExpectedSHA256)
	}
	return p
}
func jlm1504CompareFixture(t *testing.T, p JLM1504Plan, pairs ...JLM1504Pair) JLM1504Report {
	t.Helper()
	sha, err := JLM1504PlanSHA(p)
	if err != nil {
		t.Fatal(err)
	}
	r, err := JLM1504Compare(p, sha, pairs)
	if err != nil {
		t.Fatal(err)
	}
	return r
}
func jlm1504HasReason(r JLM1504PairReport, reason string) bool {
	for _, s := range r.Reasons {
		if s == reason {
			return true
		}
	}
	return false
}
func jlm1504SetMetric(e *JLM1501Envelope, v float64) { e.Metrics[0].Value = &v }

func TestJLM1504ExactAndTolerance(t *testing.T) {
	for _, c := range []struct {
		name             string
		e, a, abs, rel   float64
		match            bool
		wantAbs, wantRel string
	}{
		{"exact", 4, 4, 0, 0, true, "0", "0"},
		{"absolute boundary", 4, 5, 1, 0, true, "1", "1/4"},
		{"relative boundary", 4, 5, 0, .25, true, "1", "1/4"},
		{"combined", 4, 5, .5, .125, true, "1", "1/4"},
		{"outside", 4, 5, .5, .0625, false, "1", "1/4"},
		{"negative reference", -4, -3, 0, .25, true, "1", "1/4"},
		{"zero", 0, 0, 0, 0, true, "0", ""},
		{"absolute at zero", 0, .125, .125, 1, true, "1/8", ""},
		{"relative cannot fill zero", 0, .125, 0, 1, false, "1/8", ""},
	} {
		t.Run(c.name, func(t *testing.T) {
			a, b := jlm1504Fixture()
			jlm1504SetMetric(&a, c.e)
			jlm1504SetMetric(&b, c.a)
			q := jlm1504Pair(t, a, b)
			p := jlm1504Plan(q)
			p.Tolerances[0].Absolute = c.abs
			p.Tolerances[0].Relative = c.rel
			r := jlm1504CompareFixture(t, p, q)
			if (r.Status == "MATCH") != c.match || len(r.Metrics) != 1 || r.ExpectedPairs != 1 {
				t.Fatalf("wrong parity result: %+v", r)
			}
			m := r.Metrics[0]
			if m.MaxAbsoluteError == nil || *m.MaxAbsoluteError != c.wantAbs {
				t.Fatalf("wrong abs: %+v", m)
			}
			if c.wantRel == "" {
				if m.MaxRelativeError != nil || m.RelativeUndefined != 1 {
					t.Fatal("undefined relative error collapsed")
				}
			} else if m.MaxRelativeError == nil || *m.MaxRelativeError != c.wantRel || m.RelativeUndefined != 0 {
				t.Fatal("wrong relative error")
			}
			if !c.match && !jlm1504HasReason(r.Pairs[0], "TOLERANCE_EXCEEDED") {
				t.Fatal("missing tolerance failure")
			}
		})
	}
	// Finite float64 extremes: subtraction and rel*expected can overflow
	// float64, yet exact rational comparison must not produce Inf<=Inf PASS.
	a, b := jlm1504Fixture()
	jlm1504SetMetric(&a, math.MaxFloat64)
	jlm1504SetMetric(&b, -math.MaxFloat64)
	q := jlm1504Pair(t, a, b)
	p := jlm1504Plan(q)
	p.Tolerances[0].Relative = 1.5
	r := jlm1504CompareFixture(t, p, q)
	if r.Status != "FAIL" || r.Metrics[0].MaxRelativeError == nil || *r.Metrics[0].MaxRelativeError != "2" {
		t.Fatal("overflow false pass")
	}
	// Smallest subnormal is still nonzero and distinct from actual zero.
	a, b = jlm1504Fixture()
	jlm1504SetMetric(&a, math.SmallestNonzeroFloat64)
	jlm1504SetMetric(&b, 0)
	q = jlm1504Pair(t, a, b)
	p = jlm1504Plan(q)
	r = jlm1504CompareFixture(t, p, q)
	if r.Status != "FAIL" || r.Metrics[0].MaxRelativeError == nil || *r.Metrics[0].MaxRelativeError != "1" {
		t.Fatal("subnormal lost")
	}
}

func TestJLM1504MetadataAndFieldMismatch(t *testing.T) {
	for _, c := range []struct {
		name, reason string
		edit         func(*JLM1501Envelope)
	}{
		{"unit", "METRIC_UNIT_MISMATCH", func(e *JLM1501Envelope) { e.Metrics[0].Unit = "other" }},
		{"version", "MODEL_IDENTITY_MISMATCH", func(e *JLM1501Envelope) { e.ModelVersion = "v2" }},
		{"run", "MODEL_IDENTITY_MISMATCH", func(e *JLM1501Envelope) { e.RunID = "another" }},
		{"payload schema", "MODEL_IDENTITY_MISMATCH", func(e *JLM1501Envelope) { e.PayloadSchema = "v2" }},
		{"input hash", "INPUT_HASH_MISMATCH", func(e *JLM1501Envelope) { e.InputSnapshotSHA256 = strings.Repeat("d", 64) }},
		{"time", "TIME_MISMATCH", func(e *JLM1501Envelope) { e.DecisionAt = e.DecisionAt.Add(time.Nanosecond) }},
		{"evidence revision", "EVIDENCE_IDENTITY_MISMATCH", func(e *JLM1501Envelope) { e.EvidenceRefs[0].SourceVersion = "v2" }},
		{"channel evidence", "CHANNEL_EVIDENCE_MISMATCH", func(e *JLM1501Envelope) { e.Channels[0].EvidenceIDs = []string{"e2"} }},
		{"metric evidence", "METRIC_EVIDENCE_MISMATCH", func(e *JLM1501Envelope) { e.Metrics[0].EvidenceIDs = []string{"e2"} }},
		{"classification", "CHANNEL_STATUS_MISMATCH", func(e *JLM1501Envelope) { e.Channels[0].Status = JLM01Candidate }},
		{"missing channel", "MISSING_CHANNEL", func(e *JLM1501Envelope) { e.Channels = e.Channels[1:] }},
		{"additional channel", "UNEXPECTED_CHANNEL", func(e *JLM1501Envelope) {
			e.Channels = append(e.Channels, JLM1501Channel{ID: "other", Status: JLM01Observe, EvidenceIDs: []string{"e1"}})
		}},
		{"missing metric", "MISSING_METRIC", func(e *JLM1501Envelope) { e.Metrics = nil }},
		{"additional metric", "UNEXPECTED_METRIC", func(e *JLM1501Envelope) { m := e.Metrics[0]; m.ID = "other"; e.Metrics = append(e.Metrics, m) }},
	} {
		t.Run(c.name, func(t *testing.T) {
			a, b := jlm1504Fixture()
			c.edit(&b)
			q := jlm1504Pair(t, a, b)
			r := jlm1504CompareFixture(t, jlm1504Plan(q), q)
			if r.Status != "FAIL" || !jlm1504HasReason(r.Pairs[0], c.reason) {
				t.Fatalf("wrong mismatch: %+v", r)
			}
		})
	}
	a, b := jlm1504Fixture()
	q := jlm1504Pair(t, a, b)
	p := jlm1504Plan(q)
	p.Tolerances = nil
	r := jlm1504CompareFixture(t, p, q)
	if r.Status != "FAIL" || !jlm1504HasReason(r.Pairs[0], "MISSING_TOLERANCE") {
		t.Fatal("missing tolerance defaulted")
	}
	p = jlm1504Plan(q)
	p.Tolerances[0].Unit = "wrong"
	r = jlm1504CompareFixture(t, p, q)
	if r.Status != "FAIL" || !jlm1504HasReason(r.Pairs[0], "TOLERANCE_UNIT_MISMATCH") {
		t.Fatal("wrong unit tolerance")
	}
}

func TestJLM1504UnknownAndNonfinite(t *testing.T) {
	for _, status := range []string{"UNKNOWN", "MISSING", "STALE", "INVALID"} {
		a, b := jlm1504Fixture()
		a.Status = "PARTIAL"
		a.Reason = "incomplete"
		a.Metrics[0].Status = status
		a.Metrics[0].Reason = "not known"
		a.Metrics[0].Value = nil
		b.Status = "PARTIAL"
		b.Reason = "incomplete"
		b.Metrics[0].Status = status
		b.Metrics[0].Reason = "not known"
		b.Metrics[0].Value = nil
		q := jlm1504Pair(t, a, b)
		r := jlm1504CompareFixture(t, jlm1504Plan(q), q)
		if r.Status != "FAIL" || !jlm1504HasReason(r.Pairs[0], "UNRESOLVED_METRIC") || r.Metrics[0].Matches != 0 || r.Metrics[0].MaxAbsoluteError != nil {
			t.Fatal("unresolved pair treated as match")
		}
		b.Metrics[0].Status = "KNOWN"
		b.Metrics[0].Reason = ""
		jlm1504SetMetric(&b, 0)
		q = jlm1504Pair(t, a, b)
		r = jlm1504CompareFixture(t, jlm1504Plan(q), q)
		if !jlm1504HasReason(r.Pairs[0], "METRIC_STATUS_MISMATCH") {
			t.Fatal("unresolved filled by zero")
		}
	}
	a, b := jlm1504Fixture()
	for _, e := range []*JLM1501Envelope{&a, &b} {
		e.Status = "PARTIAL"
		e.Reason = "unknown"
		e.Channels[0].Status = JLM01Unknown
		e.Channels[0].Reason = "unknown"
	}
	q := jlm1504Pair(t, a, b)
	r := jlm1504CompareFixture(t, jlm1504Plan(q), q)
	if r.Status != "FAIL" || !jlm1504HasReason(r.Pairs[0], "UNRESOLVED_CHANNEL") {
		t.Fatal("unknown channel passed")
	}
	a, b = jlm1504Fixture()
	q = jlm1504Pair(t, a, b)
	v := math.Inf(1)
	q.Actual.Metrics[0].Value = &v
	r = jlm1504CompareFixture(t, jlm1504Plan(q), q)
	if r.Status != "FAIL" || !jlm1504HasReason(r.Pairs[0], "INVALID_ACTUAL_ENVELOPE") || r.Metrics[0].Failures != 1 {
		t.Fatal("nonfinite accepted")
	}
	a, b = jlm1504Fixture()
	q = jlm1504Pair(t, a, b)
	q.ActualSHA256 = strings.Repeat("a", 64)
	r = jlm1504CompareFixture(t, jlm1504Plan(q), q)
	if r.Status != "FAIL" || !jlm1504HasReason(r.Pairs[0], "INVALID_ACTUAL_ENVELOPE") {
		t.Fatal("forged actual digest accepted")
	}
}

func TestJLM1504FrozenRosterAndDeterminism(t *testing.T) {
	a, b := jlm1504Fixture()
	jlm1504SetMetric(&a, 4)
	jlm1504SetMetric(&b, 5)
	q := jlm1504Pair(t, a, b)
	a, b = jlm1504Fixture()
	a.RunID = "run-2"
	b.RunID = "run-2"
	jlm1504SetMetric(&a, 4)
	jlm1504SetMetric(&b, 6)
	w := jlm1504Pair(t, a, b)
	p := jlm1504Plan(q, w)
	p.Tolerances[0].Absolute = 1
	sha, err := JLM1504PlanSHA(p)
	if err != nil {
		t.Fatal(err)
	}
	r := jlm1504CompareFixture(t, p, q, w)
	if r.ExpectedPairs != 2 || r.InspectableExpectedPairs != 2 || r.UninspectableExpectedPairs != 0 || r.FieldCoverageIncomplete || r.MatchedPairs != 1 || r.FailedPairs != 1 || r.Metrics[0].Matches != 1 || r.Metrics[0].Failures != 1 || *r.Metrics[0].MaxAbsoluteError != "2" || *r.Metrics[0].MaxRelativeError != "1/2" {
		t.Fatalf("wrong aggregate: %+v", r)
	}
	x, _ := json.Marshal(r)
	p.ExpectedOutputSHA256[0], p.ExpectedOutputSHA256[1] = p.ExpectedOutputSHA256[1], p.ExpectedOutputSHA256[0]
	w.Actual.Channels[0], w.Actual.Channels[1] = w.Actual.Channels[1], w.Actual.Channels[0]
	w.Actual.EvidenceRefs[0], w.Actual.EvidenceRefs[1] = w.Actual.EvidenceRefs[1], w.Actual.EvidenceRefs[0]
	y, err := JLM1504Compare(p, sha, []JLM1504Pair{w, q})
	if err != nil {
		t.Fatal(err)
	}
	z, _ := json.Marshal(y)
	if !reflect.DeepEqual(x, z) || w.Actual.Channels[0].ID != "bear" {
		t.Fatal("input ordering or mutation")
	}
	r, err = JLM1504Compare(p, sha, []JLM1504Pair{q})
	if err != nil || r.ExpectedPairs != 2 || r.FailedPairs != 1 || r.Status != "FAIL" || r.InspectableExpectedPairs != 1 || r.UninspectableExpectedPairs != 1 || !r.FieldCoverageIncomplete || r.Metrics[0].Matches != 1 || r.Metrics[0].Failures != 0 {
		t.Fatal("missing registered pair or field coverage gap lost")
	}
	if _, err = JLM1504Compare(p, sha, []JLM1504Pair{q, q}); err == nil {
		t.Fatal("duplicate pair accepted")
	}
	p.Tolerances[0].Absolute = 2
	if _, err = JLM1504Compare(p, sha, []JLM1504Pair{q, w}); err == nil {
		t.Fatal("post-hoc tolerance change accepted")
	}
	p.Tolerances[0].Absolute = math.NaN()
	if _, err = JLM1504PlanSHA(p); err == nil {
		t.Fatal("nonfinite tolerance accepted")
	}
}

func TestJLM1504IncompleteExpectedCoverage(t *testing.T) {
	a, b := jlm1504Fixture()
	q := jlm1504Pair(t, a, b)
	a, b = jlm1504Fixture()
	a.RunID = "different-vector"
	b.RunID = a.RunID
	w := jlm1504Pair(t, a, b)
	p := jlm1504Plan(q, w)
	corrupt := w
	copyOfExpected := *w.Expected
	copyOfExpected.PayloadSHA256 = strings.Repeat("b", 64)
	copyOfExpected.RunID = "mismatched"
	corrupt.Expected = &copyOfExpected
	r := jlm1504CompareFixture(t, p, q, corrupt)
	if r.Status != "FAIL" || r.InspectableExpectedPairs != 1 || r.UninspectableExpectedPairs != 1 || !r.FieldCoverageIncomplete || r.Metrics[0].Matches != 1 || r.Metrics[0].Failures != 0 {
		t.Fatal("invalid expected roster hidden or invented fields")
	}
	for _, c := range r.Channels {
		if c.Matches != 1 || c.Failures != 0 {
			t.Fatal("unexpected fabricated failure field")
		}
	}
	// A digest-verified expected envelope supplies a real field denominator
	// even when the actual output is absent; each known expected slot fails.
	w.Actual = nil
	r = jlm1504CompareFixture(t, p, q, w)
	if r.Status != "FAIL" || r.InspectableExpectedPairs != 2 || r.UninspectableExpectedPairs != 0 || r.FieldCoverageIncomplete || r.Metrics[0].Matches != 1 || r.Metrics[0].Failures != 1 {
		t.Fatal("missing actual vanished from verified denominator")
	}
	for _, c := range r.Channels {
		if c.Matches != 1 || c.Failures != 1 {
			t.Fatal("missing actual channel not counted")
		}
	}
}
