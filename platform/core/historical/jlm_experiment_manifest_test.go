package historical

import (
	"encoding/json"
	"math"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/huliye24/emergenzix/platform/core/strategy"
)

func jlm1471TestDigest(c string) string { return strings.Repeat(c, 64) }
func jlm1471TestFixture() JLM1471Manifest {
	start := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	cutoff := start.Add(time.Hour).Unix()
	r := HistRequestV1{RequestID: "dispatch.1", Source: "synthetic.source", Purpose: "frozen.research", Contract: "BTCUSDT", Start: start, End: start.Add(24 * time.Hour), DataCutoff: cutoff, StrategyVersion: "strategy.v1", EngineVersion: "engine.v1", Fee: 0.001, Risk: 0.01, Seed: "seed.7", Budget: 100, InputSummaries: map[string]string{"market": "btc.fixture", "policy": jlm1471TestDigest("a"), "costs": jlm1471TestDigest("b")}}
	m := JLM1471Manifest{Request: r, Spec: JLM1471Spec{Schema: JLM1471Schema, ExperimentID: "SN50.fixture", Version: "v1", HypothesisID: "H0", PreregistrationID: "pre.1", Market: "BTC.SPOT", TimeframeSeconds: 900, HorizonSeconds: 3600, DecisionAt: cutoff, DataAvailableAt: cutoff - 1, DataSnapshotSHA256: jlm1471TestDigest("c"), CodeRevision: strings.Repeat("1", 40), ParameterSHA256: jlm1471TestDigest("d"), FeatureVersion: "features.v1", FeatureSetSHA256: jlm1471TestDigest("e"), CostModelSHA256: jlm1471TestDigest("b"), MetricSchemaSHA256: jlm1471TestDigest("f"), PairedMatrixSHA256: jlm1471TestDigest("1"), SourceRefSHA256: jlm1471TestDigest("2"), RightsRefSHA256: jlm1471TestDigest("3"), EvidenceClass: "SYNTHETIC", Split: "DEVELOPMENT", Features: []JLM1471Feature{{"price", jlm1471TestDigest("4"), cutoff - 60, cutoff - 30}, {"flow", jlm1471TestDigest("5"), cutoff - 90, cutoff}}, Arms: []JLM1471Arm{{"base", "BASELINE", jlm1471TestDigest("6"), ""}, {"challenger", "CANDIDATE", jlm1471TestDigest("7"), "base"}, {"placebo", "NEGATIVE_CONTROL", jlm1471TestDigest("8"), "base"}}, BaselineIDs: []string{"base"}}}
	m.Spec.PairedMatrix = strategy.KRAEX07Manifest{ExperimentID: m.Spec.ExperimentID, CompletenessEvidenceID: "h57.fixture.1", WorldID: "world.1", WorldManifestSHA256: jlm1471TestDigest("9"),
		DataSnapshotID: m.Spec.DataSnapshotSHA256, WindowStartUTC: r.Start, WindowEndUTC: r.End, CostModelID: m.Spec.CostModelSHA256, EvaluationSchemaID: m.Spec.MetricSchemaSHA256,
		Arms:  []strategy.KRAEX07ArmSpec{{ArmID: "base", Role: strategy.KRAEX07RoleBaseline}, {ArmID: "challenger", Role: strategy.KRAEX07RoleCandidate}, {ArmID: "placebo", Role: strategy.KRAEX07RoleCandidate}},
		Seeds: []uint64{7, 11}, FixtureIDs: []string{"path.1", "path.2"}, Attempt: 1, Source: "synthetic.source", AvailableAtUTC: time.Unix(cutoff-1, 0).UTC()}
	jlm1471TestRebindMatrix(&m)
	return m
}

// Update only after intentionally changing frozen design; tests separately
// assert that stale or freshly digested but mismatched matrices are rejected.
func jlm1471TestRebindMatrix(m *JLM1471Manifest) {
	p := &m.Spec.PairedMatrix
	p.DataSnapshotID = m.Spec.DataSnapshotSHA256
	p.WindowStartUTC, p.WindowEndUTC = m.Request.Start, m.Request.End
	p.CostModelID, p.EvaluationSchemaID = m.Spec.CostModelSHA256, m.Spec.MetricSchemaSHA256
	d, err := JLM1471PairedMatrixDigest(*p)
	if err != nil {
		panic(err)
	}
	m.Spec.PairedMatrixSHA256 = d
}

func TestJLM1471KeyReuseAndImmutable(t *testing.T) {
	m := jlm1471TestFixture()
	before, _ := json.Marshal(m)
	k, e := m.LogicalKey()
	if e != nil || !jlm1471Digest(k, 64) {
		t.Fatal(k, e)
	}
	k2, e := m.LogicalKey()
	if e != nil || k2 != k {
		t.Fatal("not reproducible", e)
	}
	after, _ := json.Marshal(m)
	if string(after) != string(before) {
		t.Fatal("modified inputs")
	}
	m.Request.RequestID = "dispatch.2"
	m.Spec.Features[0], m.Spec.Features[1] = m.Spec.Features[1], m.Spec.Features[0]
	m.Spec.Arms[0], m.Spec.Arms[2] = m.Spec.Arms[2], m.Spec.Arms[0]
	p := &m.Spec.PairedMatrix
	p.Arms[0], p.Arms[2] = p.Arms[2], p.Arms[0]
	p.Seeds[0], p.Seeds[1] = p.Seeds[1], p.Seeds[0]
	p.FixtureIDs[0], p.FixtureIDs[1] = p.FixtureIDs[1], p.FixtureIDs[0]
	p.Attempt, p.CompletenessEvidenceID = 2, "h57.fixture.2"
	if got, e := m.LogicalKey(); e != nil || got != k {
		t.Fatal("dispatch or order changed logical key", got, e)
	}
	a := HistExperimentAttempt{Request: k, Attempt: "attempt.1", Worker: "cpu.fixture", Build: "build.v1", Generation: 1}
	b := a
	b.Attempt = "attempt.2"
	b.Generation = 2
	ra, e := m.BindAttempt(a)
	if e != nil {
		t.Fatal(e)
	}
	rb, e := m.BindAttempt(b)
	if e != nil || ra.LogicalExperimentKey != rb.LogicalExperimentKey || reflect.DeepEqual(ra.Attempt, rb.Attempt) {
		t.Fatal("attempts must differ without creating new logical experiment", e)
	}
	b.Request = jlm1471TestDigest("9")
	if _, e = m.BindAttempt(b); e == nil {
		t.Fatal("wrong request binding")
	}
}

func TestJLM1471FrozenIdentitySensitivity(t *testing.T) {
	base := jlm1471TestFixture()
	key, e := base.LogicalKey()
	if e != nil {
		t.Fatal(e)
	}
	cases := map[string]func(*JLM1471Manifest){
		"data": func(m *JLM1471Manifest) { m.Spec.DataSnapshotSHA256 = jlm1471TestDigest("9") },
		"code": func(m *JLM1471Manifest) { m.Spec.CodeRevision = strings.Repeat("2", 40) },
		"cost": func(m *JLM1471Manifest) {
			m.Spec.CostModelSHA256 = jlm1471TestDigest("9")
			m.Request.InputSummaries["costs"] = m.Spec.CostModelSHA256
		},
		"parameter":      func(m *JLM1471Manifest) { m.Spec.ParameterSHA256 = jlm1471TestDigest("9") },
		"feature":        func(m *JLM1471Manifest) { m.Spec.Features[0].ContentSHA256 = jlm1471TestDigest("9") },
		"feature_set":    func(m *JLM1471Manifest) { m.Spec.FeatureSetSHA256 = jlm1471TestDigest("9") },
		"cost_number":    func(m *JLM1471Manifest) { m.Request.Fee += 0.001 },
		"budget":         func(m *JLM1471Manifest) { m.Request.Budget++ },
		"seed":           func(m *JLM1471Manifest) { m.Request.Seed = "seed.8" },
		"source":         func(m *JLM1471Manifest) { m.Request.Source = "synthetic.other" },
		"window":         func(m *JLM1471Manifest) { m.Request.End = m.Request.End.Add(time.Hour) },
		"split":          func(m *JLM1471Manifest) { m.Spec.Split = "VALIDATION" },
		"baseline_spec":  func(m *JLM1471Manifest) { m.Spec.Arms[0].SpecSHA256 = jlm1471TestDigest("9") },
		"horizon":        func(m *JLM1471Manifest) { m.Spec.HorizonSeconds++ },
		"rights":         func(m *JLM1471Manifest) { m.Spec.RightsRefSHA256 = jlm1471TestDigest("9") },
		"matrix_seed":    func(m *JLM1471Manifest) { m.Spec.PairedMatrix.Seeds[0]++ },
		"matrix_world":   func(m *JLM1471Manifest) { m.Spec.PairedMatrix.WorldID = "world.2" },
		"matrix_fixture": func(m *JLM1471Manifest) { m.Spec.PairedMatrix.FixtureIDs[0] = "path.3" },
	}
	for name, mut := range cases {
		t.Run(name, func(t *testing.T) {
			m := jlm1471TestFixture()
			mut(&m)
			jlm1471TestRebindMatrix(&m)
			k, err := m.LogicalKey()
			if err != nil || k == key {
				t.Fatal("changed frozen input must change valid key", k, err)
			}
		})
	}
}

func TestJLM1471RejectInvalidManifest(t *testing.T) {
	cases := map[string]func(*JLM1471Manifest){
		"late":                  func(m *JLM1471Manifest) { m.Spec.Features[0].AvailableAt = m.Spec.DecisionAt + 1 },
		"data_late":             func(m *JLM1471Manifest) { m.Spec.DataAvailableAt = m.Spec.DecisionAt + 1 },
		"future_cutoff":         func(m *JLM1471Manifest) { m.Request.DataCutoff++ },
		"event_after_arrival":   func(m *JLM1471Manifest) { m.Spec.Features[0].EventAt = m.Spec.Features[0].AvailableAt + 1 },
		"wrong_split":           func(m *JLM1471Manifest) { m.Spec.Split = "PAPER" },
		"duplicate_arm":         func(m *JLM1471Manifest) { m.Spec.Arms = append(m.Spec.Arms, m.Spec.Arms[0]) },
		"duplicate_feature":     func(m *JLM1471Manifest) { m.Spec.Features = append(m.Spec.Features, m.Spec.Features[0]) },
		"missing_baseline":      func(m *JLM1471Manifest) { m.Spec.BaselineIDs = []string{"ghost"} },
		"wrong_comparison":      func(m *JLM1471Manifest) { m.Spec.Arms[1].CompareTo = "ghost" },
		"baseline_as_candidate": func(m *JLM1471Manifest) { m.Spec.Arms[0].Role = "CANDIDATE" },
		"hash":                  func(m *JLM1471Manifest) { m.Spec.DataSnapshotSHA256 = strings.Repeat("0", 64) },
		"code":                  func(m *JLM1471Manifest) { m.Spec.CodeRevision = "unknown" },
		"nonfinite":             func(m *JLM1471Manifest) { m.Request.Fee = math.NaN() },
		"negative":              func(m *JLM1471Manifest) { m.Request.Budget = -1 },
		"missing_cost":          func(m *JLM1471Manifest) { m.Request.InputSummaries["costs"] = jlm1471TestDigest("1") },
		"reserved":              func(m *JLM1471Manifest) { m.Request.InputSummaries[JLM1471ReservedSummary] = "overlap" },
		"maturity_boundary":     func(m *JLM1471Manifest) { m.Spec.HorizonSeconds = m.Request.End.Unix() - m.Spec.DecisionAt },
		"unknown_rights":        func(m *JLM1471Manifest) { m.Spec.RightsRefSHA256 = "" },
		"invalid_timezone":      func(m *JLM1471Manifest) { m.Request.Start = m.Request.Start.In(time.FixedZone("offset", 3600)) },
		"bad_class":             func(m *JLM1471Manifest) { m.Spec.EvidenceClass = "LIVE" },
	}
	for name, mut := range cases {
		t.Run(name, func(t *testing.T) {
			m := jlm1471TestFixture()
			mut(&m)
			if k, err := m.LogicalKey(); err == nil || k != "" {
				t.Fatal("invalid manifest accepted", k, err)
			}
		})
	}
}

func TestJLM1471PairedMatrixBinding(t *testing.T) {
	cases := map[string]func(*JLM1471Manifest){
		"data":   func(m *JLM1471Manifest) { m.Spec.DataSnapshotSHA256 = jlm1471TestDigest("9") },
		"window": func(m *JLM1471Manifest) { m.Request.End = m.Request.End.Add(time.Hour) },
		"cost": func(m *JLM1471Manifest) {
			m.Spec.CostModelSHA256 = jlm1471TestDigest("9")
			m.Request.InputSummaries["costs"] = m.Spec.CostModelSHA256
		},
		"schema":        func(m *JLM1471Manifest) { m.Spec.MetricSchemaSHA256 = jlm1471TestDigest("9") },
		"arm":           func(m *JLM1471Manifest) { m.Spec.Arms[1].ID = "other" },
		"matrix_seed":   func(m *JLM1471Manifest) { m.Spec.PairedMatrix.Seeds[0]++ },
		"matrix_digest": func(m *JLM1471Manifest) { m.Spec.PairedMatrixSHA256 = jlm1471TestDigest("a") },
		"late_matrix": func(m *JLM1471Manifest) {
			m.Spec.PairedMatrix.AvailableAtUTC = time.Unix(m.Request.DataCutoff+1, 0).UTC()
		},
		"duplicate_seed":  func(m *JLM1471Manifest) { m.Spec.PairedMatrix.Seeds[0] = m.Spec.PairedMatrix.Seeds[1] },
		"invalid_attempt": func(m *JLM1471Manifest) { m.Spec.PairedMatrix.Attempt = 0 },
	}
	for name, mut := range cases {
		t.Run(name, func(t *testing.T) {
			m := jlm1471TestFixture()
			mut(&m)
			if k, e := m.LogicalKey(); e == nil || k != "" {
				t.Fatal("stale paired design accepted", k, e)
			}
		})
	}
	// A fresh digest of a separately valid but unmatched design must also
	// fail, rather than merely relying on digest mismatch detection.
	m := jlm1471TestFixture()
	m.Spec.PairedMatrix.Arms[1].ArmID = "not-the-challenger"
	d, err := JLM1471PairedMatrixDigest(m.Spec.PairedMatrix)
	if err != nil {
		t.Fatal(err)
	}
	m.Spec.PairedMatrixSHA256 = d
	if k, e := m.LogicalKey(); e == nil || k != "" {
		t.Fatal("fresh digest of wrong arm accepted", k, e)
	}
	m = jlm1471TestFixture()
	m.Spec.PairedMatrix.DataSnapshotID = jlm1471TestDigest("9")
	d, err = JLM1471PairedMatrixDigest(m.Spec.PairedMatrix)
	if err != nil {
		t.Fatal(err)
	}
	m.Spec.PairedMatrixSHA256 = d
	if k, e := m.LogicalKey(); e == nil || k != "" {
		t.Fatal("fresh digest of wrong data accepted", k, e)
	}
}

func TestJLM1471Maturity(t *testing.T) {
	m := jlm1471TestFixture()
	due := m.Spec.DecisionAt + m.Spec.HorizonSeconds
	for _, tc := range []struct {
		at, available int64
		want          string
	}{{due - 1, due, "PENDING"}, {due, 0, "UNKNOWN"}, {due, due + 1, "UNKNOWN"}, {due, due, "MATURE_METADATA_ONLY"}, {due + 10, due + 5, "MATURE_METADATA_ONLY"}} {
		v, e := m.Maturity(tc.at, tc.available)
		if e != nil || v.Status != tc.want || v.MaturesAt != due {
			t.Fatal(tc, v, e)
		}
	}
	for _, ts := range [][2]int64{{due, due - 1}, {due - 1, due - 1}, {math.MaxInt64, due}, {due, math.MaxInt64}, {due, -1}, {due, 253402300800}} {
		if _, e := m.Maturity(ts[0], ts[1]); e == nil {
			t.Fatal("invalid maturity metadata accepted", ts)
		}
	}
	if _, e := m.Maturity(m.Spec.DecisionAt-1, 0); e == nil {
		t.Fatal("past review accepted")
	}
}

func TestJLM1471StrictJSON(t *testing.T) {
	m := jlm1471TestFixture()
	raw, e := json.Marshal(m)
	if e != nil {
		t.Fatal(e)
	}
	n, e := DecodeJLM1471Manifest(raw)
	if e != nil {
		t.Fatal(e)
	}
	a, _ := m.LogicalKey()
	b, _ := n.LogicalKey()
	if a != b {
		t.Fatal("encoding changes identity")
	}
	s := string(raw)
	for name, raw := range map[string]string{
		"unknown":                strings.Replace(s, `"schema":"jiangliu.experiment.v1"`, `"unknown":"x","schema":"jiangliu.experiment.v1"`, 1),
		"duplicate":              strings.Replace(s, `"schema":"jiangliu.experiment.v1"`, `"schema":"junk","schema":"jiangliu.experiment.v1"`, 1),
		"matrix_case_alias":      strings.Replace(s, `"ArmID":"base"`, `"armid":"base"`, 1),
		"matrix_missing_attempt": strings.Replace(s, `"Attempt":1,`, ``, 1),
		"nested_unknown":         strings.Replace(s, `"request_id":"dispatch.1"`, `"request_extra":"x","request_id":"dispatch.1"`, 1),
		"case_alias":             strings.Replace(s, `"request_id":"dispatch.1"`, `"REQUEST_ID":"dispatch.1"`, 1),
		"missing_cost":           strings.Replace(s, `"fee":0.001,`, ``, 1),
		"missing_budget":         strings.Replace(s, `"budget":100,`, ``, 1),
		"missing_baseline_link":  strings.Replace(s, `,"compare_to":""`, ``, 1),
		"null":                   strings.Replace(s, `"hypothesis_id":"H0"`, `"hypothesis_id":null`, 1),
		"trailing":               s + " {}",
		"oversize":               strings.Repeat(" ", JLM1471MaxManifestBytes+1) + s,
	} {
		t.Run(name, func(t *testing.T) {
			if _, e := DecodeJLM1471Manifest([]byte(raw)); e == nil {
				t.Fatal("invalid encoding accepted")
			}
		})
	}
}
