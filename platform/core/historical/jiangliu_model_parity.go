package historical

import (
	"fmt"
	"math"
	"math/big"
	"sort"
)

// T331.5 compares caller-supplied JLM1501 envelopes only. ManifestSHA256
// references an external frozen reference-vector manifest (T328/T329 once
// delivered); this adapter does not generate or authenticate that manifest,
// create a new output schema/registry, or evaluate a model.
const JLM1504MaxPairs = 256

type JLM1504Tolerance struct {
	MetricID string
	Unit     string
	Absolute float64
	Relative float64
}

type JLM1504Plan struct {
	ManifestSHA256       string
	ExpectedOutputSHA256 []string           // exact frozen JLM1501 expected roster
	Tolerances           []JLM1504Tolerance // one explicit pair per metric, no defaults
}

type JLM1504Pair struct {
	ExpectedSHA256 string
	Expected       *JLM1501Envelope
	ActualSHA256   string
	Actual         *JLM1501Envelope
}

type JLM1504ReasonCount struct {
	Code  string
	Count int
}

type JLM1504FieldReport struct {
	ID       string
	Matches  int
	Failures int
	// Exact rational strings avoid overflow and rounded false equality in
	// finite float64 inputs. Nil means no comparable numerical observation.
	MaxAbsoluteError  *string
	MaxRelativeError  *string
	RelativeUndefined int // zero expected denominator, including exact zero
	Reasons           []JLM1504ReasonCount
}

type JLM1504PairReport struct {
	ExpectedSHA256        string
	ActualSHA256          string // populated only for verified actual content
	ExpectedPayloadSHA256 string
	ActualPayloadSHA256   string
	Status                string // MATCH or FAIL, structural parity only
	Reasons               []string
}

type JLM1504Report struct {
	PlanSHA256     string
	ManifestSHA256 string
	Status         string
	ExpectedPairs  int
	MatchedPairs   int
	FailedPairs    int
	// Counts cover the frozen expected pair roster. Per-field statistics
	// inspect only digest-verified expected envelopes (plus unexpected actual
	// fields when comparable); unknown expected rosters cannot mint field IDs.
	InspectableExpectedPairs   int
	UninspectableExpectedPairs int
	FieldCoverageIncomplete    bool
	Pairs                      []JLM1504PairReport
	Channels                   []JLM1504FieldReport
	Metrics                    []JLM1504FieldReport
}

func jlm1504FiniteNonnegative(v float64) bool { return !math.IsNaN(v) && !math.IsInf(v, 0) && v >= 0 }
func jlm1504Canonical(p JLM1504Plan) (JLM1504Plan, error) {
	bad := fmt.Errorf("INVALID_TOLERANCE_PLAN")
	if !KILDA13SHA(p.ManifestSHA256) || len(p.ExpectedOutputSHA256) == 0 || len(p.ExpectedOutputSHA256) > JLM1504MaxPairs || len(p.Tolerances) > JLM1501MaxEntries {
		return JLM1504Plan{}, bad
	}
	seen := map[string]bool{}
	for _, h := range p.ExpectedOutputSHA256 {
		if !KILDA13SHA(h) || seen[h] {
			return JLM1504Plan{}, bad
		}
		seen[h] = true
	}
	ids := map[string]bool{}
	for _, t := range p.Tolerances {
		if !jlm01Identifier(t.MetricID) || !jlm01Identifier(t.Unit) || ids[t.MetricID] || !jlm1504FiniteNonnegative(t.Absolute) || !jlm1504FiniteNonnegative(t.Relative) {
			return JLM1504Plan{}, bad
		}
		ids[t.MetricID] = true
	}
	p.ExpectedOutputSHA256 = jlm1501SortedRefs(p.ExpectedOutputSHA256)
	p.Tolerances = append([]JLM1504Tolerance{}, p.Tolerances...)
	sort.Slice(p.Tolerances, func(i, j int) bool { return p.Tolerances[i].MetricID < p.Tolerances[j].MetricID })
	return p, nil
}

// The independently supplied plan SHA pins the exact external manifest,
// expected vector roster and preregistered tolerances. This is not proof of
// when preregistration happened; actual reference vectors remain external.
func JLM1504PlanSHA(p JLM1504Plan) (string, error) {
	q, err := jlm1504Canonical(p)
	if err != nil {
		return "", err
	}
	return jlm07Hash("JLM1504/tolerance-plan/v1", q)
}

type jlm1504Accumulator struct {
	matches, failures, relativeUndefined int
	abs, rel                             *big.Rat
	reasons                              map[string]int
}

func jlm1504Record(fields map[string]*jlm1504Accumulator, id, reason string, a, r *big.Rat, undefined bool) {
	f := fields[id]
	if f == nil {
		f = &jlm1504Accumulator{reasons: map[string]int{}}
		fields[id] = f
	}
	if reason == "" {
		f.matches++
	} else {
		f.failures++
		f.reasons[reason]++
	}
	if a != nil && (f.abs == nil || a.Cmp(f.abs) > 0) {
		f.abs = new(big.Rat).Set(a)
	}
	if r != nil && (f.rel == nil || r.Cmp(f.rel) > 0) {
		f.rel = new(big.Rat).Set(r)
	}
	if undefined {
		f.relativeUndefined++
	}
}
func jlm1504Fields(fields map[string]*jlm1504Accumulator) []JLM1504FieldReport {
	out := make([]JLM1504FieldReport, 0, len(fields))
	for id, a := range fields {
		r := JLM1504FieldReport{ID: id, Matches: a.matches, Failures: a.failures, RelativeUndefined: a.relativeUndefined, Reasons: []JLM1504ReasonCount{}}
		if a.abs != nil {
			v := a.abs.RatString()
			r.MaxAbsoluteError = &v
		}
		if a.rel != nil {
			v := a.rel.RatString()
			r.MaxRelativeError = &v
		}
		for code, n := range a.reasons {
			r.Reasons = append(r.Reasons, JLM1504ReasonCount{Code: code, Count: n})
		}
		sort.Slice(r.Reasons, func(i, j int) bool { return r.Reasons[i].Code < r.Reasons[j].Code })
		out = append(out, r)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out
}
func jlm1504SameIDs(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	x, y := jlm1501SortedRefs(a), jlm1501SortedRefs(b)
	for i := range x {
		if x[i] != y[i] {
			return false
		}
	}
	return true
}

func jlm1504Identity(a, b JLM1501Envelope) string {
	if a.SchemaVersion != b.SchemaVersion || a.ModelID != b.ModelID || a.ModelVersion != b.ModelVersion || a.RunID != b.RunID || a.Instrument != b.Instrument || a.Timeframe != b.Timeframe || a.PayloadSchema != b.PayloadSchema {
		return "MODEL_IDENTITY_MISMATCH"
	}
	if a.InputSnapshotSHA256 != b.InputSnapshotSHA256 {
		return "INPUT_HASH_MISMATCH"
	}
	if !a.EventAt.Equal(b.EventAt) || !a.ObservedAt.Equal(b.ObservedAt) || !a.AsOf.Equal(b.AsOf) || !a.ComputedAt.Equal(b.ComputedAt) || !a.AvailableAt.Equal(b.AvailableAt) || !a.DecisionAt.Equal(b.DecisionAt) {
		return "TIME_MISMATCH"
	}
	if len(a.EvidenceRefs) != len(b.EvidenceRefs) {
		return "EVIDENCE_IDENTITY_MISMATCH"
	}
	refs := map[string]JLM1501EvidenceRef{}
	for _, r := range a.EvidenceRefs {
		refs[r.ID] = r
	}
	for _, r := range b.EvidenceRefs {
		q, ok := refs[r.ID]
		if !ok || q.SourceID != r.SourceID || q.SourceVersion != r.SourceVersion || q.SHA256 != r.SHA256 || !q.EventAt.Equal(r.EventAt) || !q.ObservedAt.Equal(r.ObservedAt) || !q.AvailableAt.Equal(r.AvailableAt) {
			return "EVIDENCE_IDENTITY_MISMATCH"
		}
	}
	// Payload refs/digests are output-specific, permitted to differ under
	// numeric tolerance. Both separate envelope and payload hashes are
	// retained in the report; matching summaries never authenticates bytes.
	return ""
}

// Compare exact rational representations of caller float64 values. Accept
// iff |actual-expected| <= absTol + relTol*|expected|, including equality.
// Relative error is undefined at zero expected; absolute tolerance still
// applies, and missing values never call this helper.
func jlm1504Numeric(expected, actual float64, t JLM1504Tolerance) (string, *big.Rat, *big.Rat, bool) {
	e := new(big.Rat).SetFloat64(expected)
	a := new(big.Rat).SetFloat64(actual)
	diff := new(big.Rat).Abs(new(big.Rat).Sub(a, e))
	denom := new(big.Rat).Abs(e)
	limit := new(big.Rat).Add(new(big.Rat).SetFloat64(t.Absolute), new(big.Rat).Mul(new(big.Rat).SetFloat64(t.Relative), denom))
	var rel *big.Rat
	undefined := denom.Sign() == 0
	if !undefined {
		rel = new(big.Rat).Quo(diff, denom)
	}
	reason := ""
	if diff.Cmp(limit) > 0 {
		reason = "TOLERANCE_EXCEEDED"
	}
	return reason, diff, rel, undefined
}

func jlm1504ChannelMatch(a, b JLM1501Channel) string {
	if a.Status != b.Status || a.Reason != b.Reason {
		return "CHANNEL_STATUS_MISMATCH"
	}
	if !jlm1504SameIDs(a.EvidenceIDs, b.EvidenceIDs) {
		return "CHANNEL_EVIDENCE_MISMATCH"
	}
	if a.Status == JLM01Unknown {
		return "UNRESOLVED_CHANNEL"
	}
	return ""
}

func jlm1504MetricMatch(a, b JLM1501Metric, t JLM1504Tolerance, hasTolerance bool) (string, *big.Rat, *big.Rat, bool) {
	if a.Unit != b.Unit {
		return "METRIC_UNIT_MISMATCH", nil, nil, false
	}
	if a.Status != b.Status || a.Reason != b.Reason {
		return "METRIC_STATUS_MISMATCH", nil, nil, false
	}
	if !jlm1504SameIDs(a.EvidenceIDs, b.EvidenceIDs) {
		return "METRIC_EVIDENCE_MISMATCH", nil, nil, false
	}
	if !hasTolerance {
		return "MISSING_TOLERANCE", nil, nil, false
	}
	if t.Unit != a.Unit {
		return "TOLERANCE_UNIT_MISMATCH", nil, nil, false
	}
	if a.Status != "KNOWN" {
		return "UNRESOLVED_METRIC", nil, nil, false
	}
	// Validated envelopes guarantee nonnil, finite KNOWN values.
	return jlm1504Numeric(*a.Value, *b.Value, t)
}

// Compare all registered expected outputs, not just pairs delivered by a
// caller. Missing expected pairs stay explicit failures; duplicate/unregistered
// pair identities are invalid plans rather than silently double counted.
// Every actual envelope is checked against its supplied digest before content
// comparison. This is structural/numerical parity, not market validation.
func JLM1504Compare(p JLM1504Plan, expectedPlanSHA string, pairs []JLM1504Pair) (JLM1504Report, error) {
	bad := fmt.Errorf("INVALID_PLAN_BINDING_OR_PAIR_ROSTER")
	p, err := jlm1504Canonical(p)
	if err != nil || len(pairs) > JLM1504MaxPairs {
		return JLM1504Report{}, bad
	}
	sha, err := JLM1504PlanSHA(p)
	if err != nil || !KILDA13SHA(expectedPlanSHA) || expectedPlanSHA != sha {
		return JLM1504Report{}, bad
	}
	registered := map[string]bool{}
	for _, h := range p.ExpectedOutputSHA256 {
		registered[h] = true
	}
	byExpected := map[string]JLM1504Pair{}
	for _, r := range pairs {
		if !KILDA13SHA(r.ExpectedSHA256) || !registered[r.ExpectedSHA256] {
			return JLM1504Report{}, bad
		}
		if _, exists := byExpected[r.ExpectedSHA256]; exists {
			return JLM1504Report{}, bad
		}
		byExpected[r.ExpectedSHA256] = r
	}
	tolerances := map[string]JLM1504Tolerance{}
	for _, t := range p.Tolerances {
		tolerances[t.MetricID] = t
	}
	out := JLM1504Report{PlanSHA256: sha, ManifestSHA256: p.ManifestSHA256, Status: "MATCH", ExpectedPairs: len(p.ExpectedOutputSHA256), Pairs: []JLM1504PairReport{}}
	channels, metrics := map[string]*jlm1504Accumulator{}, map[string]*jlm1504Accumulator{}
	for _, h := range p.ExpectedOutputSHA256 {
		q := JLM1504PairReport{ExpectedSHA256: h, Status: "MATCH", Reasons: []string{}}
		reasons := map[string]bool{}
		add := func(reason string) {
			if reason != "" {
				reasons[reason] = true
			}
		}
		failExpected := func(e *JLM1501Envelope, reason string) {
			add(reason)
			for _, c := range e.Channels {
				jlm1504Record(channels, c.ID, reason, nil, nil, false)
			}
			for _, m := range e.Metrics {
				jlm1504Record(metrics, m.ID, reason, nil, nil, false)
			}
		}
		pair, present := byExpected[h]
		if !present || pair.Expected == nil {
			out.UninspectableExpectedPairs++
			add("MISSING_EXPECTED_PAIR")
		} else {
			a, b := pair.Expected, pair.Actual
			ed, eerr := JLM1501Digest(*a)
			if eerr != nil || ed != h {
				out.UninspectableExpectedPairs++
				add("INVALID_EXPECTED_ENVELOPE")
			} else {
				out.InspectableExpectedPairs++
				q.ExpectedPayloadSHA256 = a.PayloadSHA256
				if b == nil {
					failExpected(a, "MISSING_ACTUAL_ENVELOPE")
				} else {
					ad, aerr := JLM1501Digest(*b)
					if aerr != nil || !KILDA13SHA(pair.ActualSHA256) || ad != pair.ActualSHA256 {
						failExpected(a, "INVALID_ACTUAL_ENVELOPE")
					} else {
						q.ActualSHA256 = ad
						q.ActualPayloadSHA256 = b.PayloadSHA256
						if reason := jlm1504Identity(*a, *b); reason != "" {
							failExpected(a, reason)
						} else {
							if a.Status != b.Status || a.Reason != b.Reason {
								add("ENVELOPE_STATUS_MISMATCH")
							}
							// Matching conflict is semantic parity; unresolved overall
							// output cannot be promoted to a passing comparison.
							if a.Status != "OK" && a.Status != "CONFLICT" || b.Status != "OK" && b.Status != "CONFLICT" {
								add("UNRESOLVED_ENVELOPE")
							}
							bch := map[string]JLM1501Channel{}
							for _, c := range b.Channels {
								bch[c.ID] = c
							}
							for _, c := range a.Channels {
								actual, exists := bch[c.ID]
								reason := "MISSING_CHANNEL"
								if exists {
									reason = jlm1504ChannelMatch(c, actual)
									delete(bch, c.ID)
								}
								jlm1504Record(channels, c.ID, reason, nil, nil, false)
								add(reason)
							}
							for id := range bch {
								jlm1504Record(channels, id, "UNEXPECTED_CHANNEL", nil, nil, false)
								add("UNEXPECTED_CHANNEL")
							}
							bm := map[string]JLM1501Metric{}
							for _, m := range b.Metrics {
								bm[m.ID] = m
							}
							for _, m := range a.Metrics {
								actual, exists := bm[m.ID]
								if !exists {
									jlm1504Record(metrics, m.ID, "MISSING_METRIC", nil, nil, false)
									add("MISSING_METRIC")
									continue
								}
								delete(bm, m.ID)
								tol, hasTol := tolerances[m.ID]
								reason, abs, rel, undefined := jlm1504MetricMatch(m, actual, tol, hasTol)
								jlm1504Record(metrics, m.ID, reason, abs, rel, undefined)
								add(reason)
							}
							for id := range bm {
								jlm1504Record(metrics, id, "UNEXPECTED_METRIC", nil, nil, false)
								add("UNEXPECTED_METRIC")
							}
							if len(a.Channels) == 0 && len(a.Metrics) == 0 {
								add("MISSING_COMPARABLE_FIELDS")
							}
						}
					}
				}
			}
		}
		for reason := range reasons {
			q.Reasons = append(q.Reasons, reason)
		}
		sort.Strings(q.Reasons)
		if len(q.Reasons) > 0 {
			q.Status = "FAIL"
			out.FailedPairs++
			out.Status = "FAIL"
		} else {
			out.MatchedPairs++
		}
		out.Pairs = append(out.Pairs, q)
	}
	out.FieldCoverageIncomplete = out.UninspectableExpectedPairs != 0
	out.Channels = jlm1504Fields(channels)
	out.Metrics = jlm1504Fields(metrics)
	return out, nil
}
